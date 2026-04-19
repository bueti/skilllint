package skilllint_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bueti/skilllint"
	_ "github.com/bueti/skilllint/rules"
)

// --- ApplyFixes mechanics ---

func TestApplyFixesEmptyNoOp(t *testing.T) {
	got, err := skilllint.ApplyFixes([]byte("hello"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Errorf("empty edits mutated data: %q", got)
	}
}

func TestApplyFixesReverseOrder(t *testing.T) {
	// Two non-overlapping edits. Descending StartByte application keeps
	// earlier offsets valid; forward order would be wrong.
	data := []byte("abcdefghij")
	edits := []skilllint.Edit{
		{StartByte: 2, EndByte: 4, Replacement: "X"},  // "ab" + "X" + "efghij"
		{StartByte: 6, EndByte: 8, Replacement: "YZ"}, // then "ef" + "YZ"
	}
	got, err := skilllint.ApplyFixes(data, edits)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abXefYZij" {
		t.Errorf("got %q, want %q", got, "abXefYZij")
	}
}

func TestApplyFixesOverlapRejected(t *testing.T) {
	edits := []skilllint.Edit{
		{StartByte: 2, EndByte: 6, Replacement: "X"},
		{StartByte: 4, EndByte: 8, Replacement: "Y"},
	}
	_, err := skilllint.ApplyFixes([]byte("abcdefghij"), edits)
	if err == nil {
		t.Fatal("expected overlap error")
	}
	if !strings.Contains(err.Error(), "overlap") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestApplyFixesOutOfRange(t *testing.T) {
	_, err := skilllint.ApplyFixes([]byte("abc"), []skilllint.Edit{
		{StartByte: 2, EndByte: 10, Replacement: "X"},
	})
	if err == nil {
		t.Fatal("expected out-of-range error")
	}
}

func TestApplyFixesReversedRange(t *testing.T) {
	_, err := skilllint.ApplyFixes([]byte("abc"), []skilllint.Edit{
		{StartByte: 2, EndByte: 1, Replacement: "X"},
	})
	if err == nil {
		t.Fatal("expected error for reversed range")
	}
}

func TestApplyFixesInsertion(t *testing.T) {
	got, err := skilllint.ApplyFixes([]byte("abc"), []skilllint.Edit{
		{StartByte: 1, EndByte: 1, Replacement: "XYZ"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "aXYZbc" {
		t.Errorf("got %q, want %q", got, "aXYZbc")
	}
}

func TestApplyFixesDeletion(t *testing.T) {
	got, err := skilllint.ApplyFixes([]byte("abcdef"), []skilllint.Edit{
		{StartByte: 2, EndByte: 4, Replacement: ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abef" {
		t.Errorf("got %q, want %q", got, "abef")
	}
}

// --- Rule fixer outputs ---

const nameFormatBrokenSkill = `---
name: My--Bad
description: Deploy builds to production environments. Use when the user asks to deploy or ship a build.
---

# overview

## body
`

func TestFixNameFormat(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "my-bad")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(path, []byte(nameFormatBrokenSkill), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := skilllint.New().FixFile(path, skilllint.FixOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Written {
		t.Errorf("expected file to be written")
	}
	if res.Fixes == 0 {
		t.Errorf("expected at least one fix")
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), `name: "my-bad"`) {
		t.Errorf("name not rewritten:\n%s", got)
	}
}

func TestFixDryRunDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "my-bad")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(path, []byte(nameFormatBrokenSkill), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := skilllint.New().FixFile(path, skilllint.FixOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Written {
		t.Errorf("DryRun should not write the file")
	}
	if res.Fixes == 0 {
		t.Errorf("should still count fixes in dry-run: %+v", res)
	}
	got, _ := os.ReadFile(path)
	if string(got) != nameFormatBrokenSkill {
		t.Errorf("file was mutated in dry-run:\n%s", got)
	}
}

const triggerDoubleSkill = `---
name: mytool
description: Use when the user asks to Use when the user asks to deploy the service.
---

# mytool

Body.
`

func TestFixTriggerDoublePrefix(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "mytool")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(path, []byte(triggerDoubleSkill), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := skilllint.New().FixFile(path, skilllint.FixOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Fixes == 0 {
		t.Errorf("expected a fix for the doubled trigger prefix:\n%+v", res)
	}
	got, _ := os.ReadFile(path)
	// Must not contain the doubled prefix anymore.
	if strings.Contains(string(got), "Use when the user asks to Use when the user asks") {
		t.Errorf("doubled prefix survived the fix:\n%s", got)
	}
	// Must still contain the author's intended text.
	if !strings.Contains(string(got), "deploy the service") {
		t.Errorf("fix stripped the author's payload:\n%s", got)
	}
}

const headingJumpSkill = `---
name: mytool
description: Deploy builds to production environments. Use when the user asks to deploy.
---

# mytool

### jumped

Body.
`

func TestFixHeadingLevelJumps(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "mytool")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(path, []byte(headingJumpSkill), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := skilllint.New().FixFile(path, skilllint.FixOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Fixes == 0 {
		t.Errorf("expected a fix for the H1→H3 jump:\n%+v", res)
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), "## jumped") {
		t.Errorf("heading not renumbered to H2:\n%s", got)
	}
	if strings.Contains(string(got), "### jumped") {
		t.Errorf("original H3 still present:\n%s", got)
	}
}

// --- Orchestration ---

func TestFixDirBatchesMultipleFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"one", "two"} {
		d := filepath.Join(dir, name)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		// Both files share the same broken-name pattern.
		src := strings.ReplaceAll(nameFormatBrokenSkill, "my-bad", name)
		src = strings.ReplaceAll(src, "My--Bad", "Upper--"+name)
		if err := os.WriteFile(filepath.Join(d, "SKILL.md"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	results, err := skilllint.New().FixDir(dir, skilllint.FixOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) < 2 {
		t.Errorf("expected results for both files, got %d", len(results))
	}
}

func TestFixIdempotentOnCleanFile(t *testing.T) {
	// A skill that already passes every rule shouldn't be touched by --fix.
	const clean = `---
name: mytool
description: Deploy builds to production. Use when the user asks to deploy, ship, or release.
---

# mytool

Body content.
`
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "mytool")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(path, []byte(clean), 0o644); err != nil {
		t.Fatal(err)
	}
	res, _ := skilllint.New().FixFile(path, skilllint.FixOptions{})
	if res.Fixes != 0 {
		t.Errorf("clean file should need no fixes: %+v", res)
	}
	if res.Written {
		t.Errorf("clean file should not be rewritten")
	}
}

func TestFixCascades(t *testing.T) {
	// Two heading jumps in a row. After fixing the first (H3 → H2), the
	// second (originally H5 after H3) becomes H5 after H2, which is still
	// a jump. The fix loop should iterate and resolve both.
	const src = `---
name: mytool
description: Deploy builds. Use when the user asks to deploy.
---

# mytool

### first

##### second
`
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "mytool")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := skilllint.New().FixFile(path, skilllint.FixOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Fixes < 2 {
		t.Errorf("expected at least 2 fixes across iterations, got %d", res.Fixes)
	}
	// Any remaining heading-level-jumps finding means the loop terminated
	// early or the renumber policy is wrong.
	for _, iss := range res.Remaining {
		if iss.Rule == "heading-level-jumps" {
			t.Errorf("heading jumps still present after fix:\n%v", res.Remaining)
			break
		}
	}
}

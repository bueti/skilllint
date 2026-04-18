package skilllint_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/bueti/skilllint"
	_ "github.com/bueti/skilllint/rules"
)

const goodSkill = `---
name: mytool
description: Deploy and roll back services. Use when the user asks to deploy, ship, release, or revert a build.
---

# mytool

## When to use

Use when the user asks to deploy or roll back a service.
`

const brokenSkill = `---
name: My--Bad
description: helps with things
---

# overview

### jumps to h3

Body text here.
`

func TestLintBytesGoodSkill(t *testing.T) {
	linter := skilllint.New()
	issues, err := linter.LintBytes("mytool/SKILL.md", []byte(goodSkill))
	if err != nil {
		t.Fatal(err)
	}
	if skilllint.HasErrors(issues) {
		t.Errorf("good skill produced errors: %+v", issues)
	}
}

func TestLintBytesBrokenSkill(t *testing.T) {
	linter := skilllint.New()
	issues, err := linter.LintBytes("my-bad/SKILL.md", []byte(brokenSkill))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"name-format":         true, // "My--Bad" fails the regex
		"name-matches-dir":    true, // name "My--Bad" ≠ dir "my-bad"
		"description-vague":   true, // "helps with things"
		"heading-level-jumps": true, // H1 → H3
	}
	seen := map[string]bool{}
	for _, iss := range issues {
		seen[iss.Rule] = true
	}
	for rule := range want {
		if !seen[rule] {
			t.Errorf("expected %s to fire, got issues: %+v", rule, issues)
		}
	}
}

func TestConfigOverridesSeverity(t *testing.T) {
	cfg := skilllint.Config{
		Rules: map[string]skilllint.RuleConfig{
			"name-format": {Severity: sevPtr(skilllint.SeverityWarning)},
		},
	}
	linter := skilllint.New(skilllint.WithConfig(cfg))
	issues, _ := linter.LintBytes("my-bad/SKILL.md", []byte(brokenSkill))
	for _, iss := range issues {
		if iss.Rule == "name-format" && iss.Severity != skilllint.SeverityWarning {
			t.Errorf("severity override not applied: %v", iss)
		}
	}
}

func TestConfigDisablesRule(t *testing.T) {
	cfg := skilllint.Config{
		Rules: map[string]skilllint.RuleConfig{
			"name-format": {Severity: sevPtr(skilllint.SeverityOff)},
		},
	}
	linter := skilllint.New(skilllint.WithConfig(cfg))
	issues, _ := linter.LintBytes("my-bad/SKILL.md", []byte(brokenSkill))
	for _, iss := range issues {
		if iss.Rule == "name-format" {
			t.Errorf("disabled rule still fired: %v", iss)
		}
	}
}

func TestSuppressByPath(t *testing.T) {
	cfg := skilllint.Config{
		Suppress: []skilllint.SuppressEntry{
			{Path: "my-bad/*", Rules: []string{"name-format", "description-vague"}},
		},
	}
	linter := skilllint.New(skilllint.WithConfig(cfg))
	issues, _ := linter.LintBytes("my-bad/SKILL.md", []byte(brokenSkill))
	for _, iss := range issues {
		if iss.Rule == "name-format" || iss.Rule == "description-vague" {
			t.Errorf("suppressed rule still fired: %v", iss)
		}
	}
}

func TestFormatText(t *testing.T) {
	linter := skilllint.New()
	issues, _ := linter.LintBytes("my-bad/SKILL.md", []byte(brokenSkill))
	var buf bytes.Buffer
	if err := skilllint.Write(&buf, issues, skilllint.FormatText); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "name-format") {
		t.Errorf("text output missing rule ID: %q", out)
	}
	if !strings.Contains(out, "error(s)") {
		t.Errorf("text output missing summary: %q", out)
	}
}

func TestFormatJSON(t *testing.T) {
	linter := skilllint.New()
	issues, _ := linter.LintBytes("my-bad/SKILL.md", []byte(brokenSkill))
	var buf bytes.Buffer
	if err := skilllint.Write(&buf, issues, skilllint.FormatJSON); err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Issues  []map[string]any `json:"issues"`
		Summary map[string]int   `json:"summary"`
	}
	if err := json.Unmarshal(buf.Bytes(), &payload); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, buf.String())
	}
	if payload.Summary["errors"] == 0 {
		t.Errorf("expected errors in summary: %s", buf.String())
	}
}

func TestFormatGitHubActions(t *testing.T) {
	linter := skilllint.New()
	issues, _ := linter.LintBytes("my-bad/SKILL.md", []byte(brokenSkill))
	var buf bytes.Buffer
	if err := skilllint.Write(&buf, issues, skilllint.FormatGitHubActions); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "::error ") {
		t.Errorf("expected ::error workflow command: %q", out)
	}
	if !strings.Contains(out, "file=") {
		t.Errorf("expected file= property: %q", out)
	}
}

func TestRegistryLookup(t *testing.T) {
	r, ok := skilllint.Lookup("name-length")
	if !ok {
		t.Fatal("name-length rule should be registered")
	}
	if r.Default != skilllint.SeverityError {
		t.Errorf("name-length should default to error, got %v", r.Default)
	}
	_, ok = skilllint.Lookup("does-not-exist")
	if ok {
		t.Errorf("nonexistent rule should not be found")
	}
}

func TestLintDir(t *testing.T) {
	linter := skilllint.New()
	issues, err := linter.LintDir("testdata/good")
	if err != nil {
		t.Fatal(err)
	}
	if skilllint.HasErrors(issues) {
		t.Errorf("testdata/good should be clean: %+v", issues)
	}
}

func sevPtr(s skilllint.Severity) *skilllint.Severity { return &s }

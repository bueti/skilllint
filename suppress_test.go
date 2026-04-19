package skilllint_test

import (
	"strings"
	"testing"

	"github.com/bueti/skilllint"
	_ "github.com/bueti/skilllint/rules"
)

const vagueSkill = `---
name: mytool
description: helps with things
---

# mytool

Body content goes here.
`

func TestInlineDisableSuppressesMatchingRule(t *testing.T) {
	src := strings.Replace(vagueSkill,
		"Body content goes here.",
		"<!-- skilllint:disable description-vague -->\nBody content goes here.",
		1)
	linter := skilllint.New()
	issues, _ := linter.LintBytes("mytool/SKILL.md", []byte(src))
	for _, iss := range issues {
		if iss.Rule == "description-vague" {
			t.Errorf("description-vague should be suppressed inline, still fired: %v", iss)
		}
	}
	// Sanity: another rule still fires so we know we're suppressing surgically.
	var sawTriggerMissing bool
	for _, iss := range issues {
		if iss.Rule == "trigger-missing" {
			sawTriggerMissing = true
		}
	}
	if !sawTriggerMissing {
		t.Errorf("expected trigger-missing to still fire with only description-vague disabled")
	}
}

func TestInlineDisableAcceptsCommasAndSpaces(t *testing.T) {
	src := `---
name: mytool
description: helps with things
---

<!-- skilllint:disable description-vague, trigger-missing -->

Body.
`
	linter := skilllint.New()
	issues, _ := linter.LintBytes("mytool/SKILL.md", []byte(src))
	for _, iss := range issues {
		if iss.Rule == "description-vague" || iss.Rule == "trigger-missing" {
			t.Errorf("rule %q should be suppressed: %v", iss.Rule, iss)
		}
	}
}

func TestInlineDisableCaseInsensitiveComment(t *testing.T) {
	// The SKILLLINT:DISABLE form should still be picked up — match is
	// case-insensitive on the directive, not the rule ID.
	src := `---
name: mytool
description: helps with things
---

<!-- SKILLLINT:DISABLE description-vague -->

Body.
`
	linter := skilllint.New()
	issues, _ := linter.LintBytes("mytool/SKILL.md", []byte(src))
	for _, iss := range issues {
		if iss.Rule == "description-vague" {
			t.Errorf("case-insensitive directive not honored: %v", iss)
		}
	}
}

func TestInlineDisableDoesNotAffectOtherFiles(t *testing.T) {
	// Disabling in one skill doesn't bleed into another linter invocation.
	disabled := strings.Replace(vagueSkill,
		"Body content goes here.",
		"<!-- skilllint:disable description-vague -->\nBody.",
		1)

	linter := skilllint.New()
	_, _ = linter.LintBytes("disabled/SKILL.md", []byte(disabled))
	issues, _ := linter.LintBytes("plain/SKILL.md", []byte(vagueSkill))
	var found bool
	for _, iss := range issues {
		if iss.Rule == "description-vague" {
			found = true
		}
	}
	if !found {
		t.Errorf("description-vague should still fire on a skill without the inline disable")
	}
}

func TestInlineDisableIgnoresGarbage(t *testing.T) {
	// A malformed directive should just fail to match — no panic, no silent
	// disabling of some other rule.
	src := `---
name: mytool
description: helps with things
---

<!-- skilllint:disable  -->
<!-- skilllint:disableevertyhing -->

Body.
`
	linter := skilllint.New()
	issues, _ := linter.LintBytes("mytool/SKILL.md", []byte(src))
	var found bool
	for _, iss := range issues {
		if iss.Rule == "description-vague" {
			found = true
		}
	}
	if !found {
		t.Errorf("malformed directives should not disable anything:\n%v", issues)
	}
}

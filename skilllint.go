// Package skilllint is a linter for agent skill files (SKILL.md per the
// agentskills.io specification). It follows the conventions of linters like
// golangci-lint and ruff: named rules, per-rule severity, config-driven
// enable/disable, multiple output formats.
//
// Typical use from the CLI:
//
//	skilllint lint .claude/skills
//
// Or as a library:
//
//	import (
//		"github.com/bueti/skilllint"
//		_ "github.com/bueti/skilllint/rules" // register built-in rules
//	)
//
//	issues, err := skilllint.New().LintDir(".claude/skills")
//
// See https://agentskills.io/specification for the underlying file format.
package skilllint

import (
	"fmt"

	"github.com/bueti/skilllint/parse"
)

// Severity classifies a finding. Rules declare a default severity, and the
// user's config can raise or lower it, or disable the rule entirely with
// SeverityOff.
//
// The zero value is SeverityUnset, not SeverityOff. This is deliberate:
// a rule that forgets to set Rule.Default would otherwise be silently
// disabled. Register panics on SeverityUnset and ParseSeverity returns it
// on unknown input so callers that ignore the error fail loud, not silent.
type Severity int

const (
	// SeverityUnset is the zero value. It is an error for a rule or a
	// resolved config entry to carry this value; downstream code should
	// treat it as a programming mistake.
	SeverityUnset Severity = iota
	// SeverityOff disables a rule. Issues from a disabled rule are never emitted.
	SeverityOff
	// SeverityWarning is a soft finding that doesn't fail the lint run.
	SeverityWarning
	// SeverityError is a hard finding that fails the lint run (exit code 1).
	SeverityError
)

// String returns a lowercase label suitable for text output.
func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "error"
	case SeverityWarning:
		return "warning"
	case SeverityOff:
		return "off"
	case SeverityUnset:
		return "unset"
	default:
		return "unknown"
	}
}

// ParseSeverity parses a severity label from config. Accepts "error",
// "warning", "warn", "off", "disabled". On unknown input it returns
// SeverityUnset (not SeverityOff) to fail closed on config typos — a
// caller that ignores the error still won't silently disable a rule.
func ParseSeverity(s string) (Severity, error) {
	switch s {
	case "error":
		return SeverityError, nil
	case "warning", "warn":
		return SeverityWarning, nil
	case "off", "disabled":
		return SeverityOff, nil
	default:
		return SeverityUnset, fmt.Errorf("unknown severity %q (expected error|warning|off)", s)
	}
}

// Issue is a single lint finding.
type Issue struct {
	Rule     string   // rule ID, e.g. "name-length"
	Severity Severity // as resolved by the linter (rule default + config overrides)
	Source   string   // file path relative to CWD when possible
	Line     int      // 1-based, 0 if unknown
	Column   int      // 1-based, 0 if unknown
	Field    string   // frontmatter field or "body" for body-scoped findings
	Message  string   // human-readable detail

	// Fix is an optional mechanical repair for this issue. Offsets reference
	// the original file bytes that were parsed into ctx.Skill.Raw. When
	// empty, the issue is report-only; the --fix CLI flag skips it and the
	// user has to resolve it by hand.
	Fix []Edit
}

// Edit is a single byte-range replacement against the original file bytes.
// Edits are applied in reverse StartByte order so earlier offsets stay
// valid. An empty Replacement deletes the range; StartByte == EndByte
// inserts without removing.
type Edit struct {
	StartByte   int
	EndByte     int
	Replacement string
}

// Rule is a single named check. Rules are registered at package init time
// via Register and then run by the Linter in registration order.
type Rule struct {
	// ID is a stable, kebab-case identifier used in config and output.
	ID string
	// Title is a one-line human-readable summary.
	Title string
	// Description is the long-form rationale, shown by `skilllint rules show`.
	Description string
	// Default is the severity applied when the user's config doesn't
	// override this rule. For spec hard limits use SeverityError; for soft
	// limits and quality checks use SeverityWarning.
	Default Severity
	// Check runs the rule against a parsed skill. Return zero or more
	// findings; the Linter fills in Rule / Severity / Source fields.
	Check CheckFunc
}

// CheckFunc runs a rule against a parsed skill.
type CheckFunc func(ctx *Context) []Issue

// Context carries the data a rule needs to make its decision.
type Context struct {
	// Skill is the parsed SKILL.md (frontmatter + body + metadata).
	Skill *parse.Skill
	// Source is the file path (for reporting).
	Source string
	// Options carries rule-specific configuration (e.g. the `min-length`
	// knob on `description-too-short`). Rules may ignore this entirely.
	Options map[string]any
}

// Option returns the option value for key, or the zero value for T if the
// key is missing or the wrong type.
func OptionAs[T any](ctx *Context, key string) (T, bool) {
	var zero T
	if ctx.Options == nil {
		return zero, false
	}
	v, ok := ctx.Options[key]
	if !ok {
		return zero, false
	}
	t, ok := v.(T)
	if !ok {
		return zero, false
	}
	return t, true
}

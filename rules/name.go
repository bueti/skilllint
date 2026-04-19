package rules

import (
	"fmt"
	"regexp"

	"github.com/bueti/skilllint"
)

// SpecNamePattern is the regex from the agentskills.io spec: lowercase
// alphanumerics joined by single hyphens, no leading/trailing/consecutive
// hyphens. Exported so external rules and tests can reuse it.
var SpecNamePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Spec limits, mirrored from https://agentskills.io/specification.
const (
	MaxNameLength          = 64
	MaxDescriptionLength   = 1024
	MaxCompatibilityLength = 500
	MaxBodyLines           = 500
	MaxBodyTokens          = 5000
)

var nameEmpty = skilllint.Rule{
	ID:          "name-empty",
	Title:       "name frontmatter must not be empty",
	Description: "Every SKILL.md requires a non-empty `name` field. Agent loaders use it as the skill's primary identifier; a blank name means the skill is unidentifiable.",
	Default:     skilllint.SeverityError,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		if ctx.Skill.Frontmatter.Name == "" {
			return []skilllint.Issue{{Field: "name", Message: "name is empty"}}
		}
		return nil
	},
}

var nameLength = skilllint.Rule{
	ID:          "name-length",
	Title:       "name must be at most 64 characters",
	Description: fmt.Sprintf("Per the spec, `name` is limited to %d characters.", MaxNameLength),
	Default:     skilllint.SeverityError,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		n := len(ctx.Skill.Frontmatter.Name)
		if n > MaxNameLength {
			return []skilllint.Issue{{
				Field:   "name",
				Message: fmt.Sprintf("name is %d chars; spec limit is %d", n, MaxNameLength),
			}}
		}
		return nil
	},
}

var nameFormat = skilllint.Rule{
	ID:          "name-format",
	Title:       "name must match the spec regex",
	Description: "Spec requires names to be lowercase a-z/0-9 joined by single hyphens, with no leading, trailing, or consecutive hyphens. Invalid names break agent loaders.\n\nAutofixable: --fix rewrites the name to its slugified form (uppercase → lowercase, disallowed characters collapsed to hyphens, consecutive and edge hyphens trimmed).",
	Default:     skilllint.SeverityError,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		name := ctx.Skill.Frontmatter.Name
		if name == "" {
			return nil // covered by name-empty
		}
		if SpecNamePattern.MatchString(name) {
			return nil
		}
		slug := slugify(name)
		msg := fmt.Sprintf("name %q does not match the spec regex (lowercase a-z/0-9, hyphens, no leading/trailing/consecutive hyphens)", name)
		if slug != "" && slug != name {
			msg = fmt.Sprintf("%s — suggested fix: %q", msg, slug)
		}
		iss := skilllint.Issue{Field: "name", Message: msg}
		if slug != "" && slug != name {
			if edit, ok := replaceFrontmatterValue(ctx.Skill.Raw, "name", slug); ok {
				iss.Fix = []skilllint.Edit{edit}
			}
		}
		return []skilllint.Issue{iss}
	},
}

var nameMatchesDir = skilllint.Rule{
	ID:          "name-matches-dir",
	Title:       "name must match the parent directory",
	Description: "The spec requires `name` to match the skill's directory basename. Mismatches confuse agent loaders that key on the directory.",
	Default:     skilllint.SeverityError,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		name := ctx.Skill.Frontmatter.Name
		dir := ctx.Skill.Dir
		if name == "" || dir == "" {
			return nil
		}
		if name != dir {
			return []skilllint.Issue{{
				Field:   "name",
				Message: fmt.Sprintf("name %q does not match parent directory %q", name, dir),
			}}
		}
		return nil
	},
}

package rules

import (
	"fmt"

	"github.com/bueti/skilllint"
)

var compatibilityLength = skilllint.Rule{
	ID:          "compatibility-length",
	Title:       "compatibility must be at most 500 characters",
	Description: fmt.Sprintf("The optional `compatibility` field is capped at %d characters. Use it for concise environment requirements, not detailed setup instructions.", MaxCompatibilityLength),
	Default:     skilllint.SeverityError,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		c := ctx.Skill.Frontmatter.Compatibility
		if c == "" {
			return nil
		}
		if n := len(c); n > MaxCompatibilityLength {
			return []skilllint.Issue{{
				Field:   "compatibility",
				Message: fmt.Sprintf("compatibility is %d chars; spec limit is %d", n, MaxCompatibilityLength),
			}}
		}
		return nil
	},
}

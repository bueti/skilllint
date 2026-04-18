package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bueti/skilllint"
)

var descriptionEmpty = skilllint.Rule{
	ID:          "description-empty",
	Title:       "description frontmatter must not be empty",
	Description: "The `description` field is what agents match against to decide whether to activate a skill. An empty description means the skill is effectively invisible.",
	Default:     skilllint.SeverityError,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		if strings.TrimSpace(ctx.Skill.Frontmatter.Description) == "" {
			return []skilllint.Issue{{Field: "description", Message: "description is empty"}}
		}
		return nil
	},
}

var descriptionLength = skilllint.Rule{
	ID:          "description-length",
	Title:       "description must be at most 1024 characters",
	Description: fmt.Sprintf("Per the spec, `description` is capped at %d characters.", MaxDescriptionLength),
	Default:     skilllint.SeverityError,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		n := len(ctx.Skill.Frontmatter.Description)
		if n > MaxDescriptionLength {
			return []skilllint.Issue{{
				Field:   "description",
				Message: fmt.Sprintf("description is %d chars; spec limit is %d", n, MaxDescriptionLength),
			}}
		}
		return nil
	},
}

// DefaultMinDescriptionLength is the floor below which agents struggle to
// match a skill by keyword overlap. Override via the rule's `min` option.
const DefaultMinDescriptionLength = 60

var descriptionTooShort = skilllint.Rule{
	ID:          "description-too-short",
	Title:       "description is too brief for reliable agent matching",
	Description: "Agents match skills by keyword overlap between the user's query and the description. Descriptions shorter than ~60 characters tend to lose to longer, richer alternatives. Set the `min` option to override.",
	Default:     skilllint.SeverityWarning,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		desc := strings.TrimSpace(ctx.Skill.Frontmatter.Description)
		if desc == "" {
			return nil // covered by description-empty
		}
		minLen := DefaultMinDescriptionLength
		if v, ok := skilllint.OptionAs[int](ctx, "min"); ok {
			minLen = v
		}
		if len(desc) < minLen {
			return []skilllint.Issue{{
				Field:   "description",
				Message: fmt.Sprintf("description is %d chars; at least %d recommended for reliable agent matching", len(desc), minLen),
			}}
		}
		return nil
	},
}

// vaguePhrases are generic openings that signal the description is
// boilerplate rather than action-oriented. Matched case-insensitively, with
// word boundaries on both sides.
var vaguePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^\s*helps?\s+with\b`),
	regexp.MustCompile(`(?i)^\s*a\s+(cli|tool|utility|command)\s+for\b`),
	regexp.MustCompile(`(?i)^\s*tools?\s+for\s+working\s+with\b`),
	regexp.MustCompile(`(?i)^\s*provides\s+(a|the)\s+\w+\s+for\b`),
}

var descriptionVague = skilllint.Rule{
	ID:          "description-vague",
	Title:       "description starts with a generic boilerplate phrase",
	Description: "Agents pick skills by description wording. Phrases like `\"Helps with PDFs\"` or `\"A CLI for data\"` rarely win over competitors — prefer action verbs and concrete nouns.",
	Default:     skilllint.SeverityWarning,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		desc := strings.TrimSpace(ctx.Skill.Frontmatter.Description)
		if desc == "" {
			return nil
		}
		for _, re := range vaguePatterns {
			if re.MatchString(desc) {
				return []skilllint.Issue{{
					Field:   "description",
					Message: "description starts with a vague boilerplate phrase; prefer action verbs and concrete keywords",
				}}
			}
		}
		return nil
	},
}

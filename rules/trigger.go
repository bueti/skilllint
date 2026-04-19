package rules

import (
	"regexp"

	"github.com/bueti/skilllint"
)

// triggerLangs matches phrasings authors commonly use to signal "when to
// use this skill." Matched case-insensitively anywhere in the description
// or body.
var triggerLangs = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\buse\s+when\b`),
	regexp.MustCompile(`(?i)\bwhen\s+to\s+use\b`),
	regexp.MustCompile(`(?i)\buse\s+this\s+when\b`),
	regexp.MustCompile(`(?i)\btrigger\b`),
}

var triggerMissing = skilllint.Rule{
	ID:          "trigger-missing",
	Title:       "description or body should tell the agent when to use the skill",
	Description: "Agents match skills by looking for \"when-to-use\" language — phrases like `\"Use when the user asks to …\"` or a `## When to use` section. Without it, matching relies on whatever keywords happen to appear in the description.",
	Default:     skilllint.SeverityWarning,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		combined := ctx.Skill.Frontmatter.Description + "\n" + ctx.Skill.Body
		for _, re := range triggerLangs {
			if re.MatchString(combined) {
				return nil
			}
		}
		return []skilllint.Issue{{
			Field:   "description",
			Message: "no \"when to use\" signal found in description or body (expected phrases like \"Use when the user asks…\" or a \"## When to use\" heading)",
		}}
	},
}

// triggerDoubleRe detects the bug skillgen v0.3 had: an author supplying a
// full-sentence trigger got the library's prefix applied twice.
var triggerDoubleRe = regexp.MustCompile(`(?i)use\s+when\s+the\s+user\s+asks\s+to\s+(use\s+when\s+the\s+user\s+asks)`)

// triggerDoublePeriodRe catches the related "trailing period collision"
// where a fragment ending in "." got another "." appended by the generator.
var triggerDoublePeriodRe = regexp.MustCompile(`\.\.+`)

var triggerDoublePrefix = skilllint.Rule{
	ID:          "trigger-double-prefix",
	Title:       "description contains a doubled \"Use when the user asks to Use when…\" prefix",
	Description: "Some generators concatenate a canned \"Use when the user asks to \" prefix onto the author's trigger. If the author already supplied a full sentence, the prefix gets applied twice, producing nonsense. Same class of bug produces a `..` double period when the fragment already ended in a period.\n\nAutofixable: --fix strips the redundant prefix / extra period from the description.",
	Default:     skilllint.SeverityError,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		desc := ctx.Skill.Frontmatter.Description
		if loc := triggerDoubleRe.FindStringSubmatchIndex(desc); loc != nil {
			// loc[0..1] covers the full match; loc[2..3] covers the
			// inner capture ("use when the user asks" starting the second
			// sentence). Replacing [loc[0], loc[2]) with "" leaves the
			// inner sentence in place, collapsing the double prefix.
			fixed := desc[:loc[0]] + desc[loc[2]:]
			iss := skilllint.Issue{
				Field:   "description",
				Message: "description contains a doubled \"Use when the user asks to Use when…\" prefix",
			}
			if edit, ok := replaceFrontmatterValue(ctx.Skill.Raw, "description", fixed); ok {
				iss.Fix = []skilllint.Edit{edit}
			}
			return []skilllint.Issue{iss}
		}
		// Double-period artefact — same class of bug, different symptom.
		if triggerDoublePeriodRe.MatchString(desc) {
			fixed := triggerDoublePeriodRe.ReplaceAllString(desc, ".")
			iss := skilllint.Issue{
				Field:   "description",
				Message: "description contains \"..\" — likely a trailing-period collision from a trigger-wrapping generator",
			}
			if edit, ok := replaceFrontmatterValue(ctx.Skill.Raw, "description", fixed); ok {
				iss.Fix = []skilllint.Edit{edit}
			}
			return []skilllint.Issue{iss}
		}
		return nil
	},
}

package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bueti/skilllint"
)

// EstimateTokens returns a rough token count for s using the bytes/4
// heuristic common for English prose. Not exact — actual tokenizers vary
// by model — but close enough for budget warnings.
func EstimateTokens(s string) int {
	if s == "" {
		return 0
	}
	return (len(s) + 3) / 4
}

var bodyTokens = skilllint.Rule{
	ID:          "body-tokens",
	Title:       "body should fit under ~5000 tokens",
	Description: fmt.Sprintf("The spec recommends keeping SKILL.md bodies under ~%d tokens. Longer bodies eat agent context on every activation. Move detail to the `references/` directory.", MaxBodyTokens),
	Default:     skilllint.SeverityWarning,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		tokens := EstimateTokens(ctx.Skill.Body)
		limit := MaxBodyTokens
		if v, ok := skilllint.OptionAs[int](ctx, "max"); ok {
			limit = v
		}
		if tokens > limit {
			return []skilllint.Issue{{
				Field:   "body",
				Message: fmt.Sprintf("body is ~%d tokens; spec recommends ≤ %d", tokens, limit),
			}}
		}
		return nil
	},
}

var bodyLines = skilllint.Rule{
	ID:          "body-lines",
	Title:       "body should fit under 500 lines",
	Description: fmt.Sprintf("The spec recommends keeping SKILL.md under ~%d lines. Split long content into referenced files.", MaxBodyLines),
	Default:     skilllint.SeverityWarning,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		lines := strings.Count(ctx.Skill.Body, "\n")
		if ctx.Skill.Body != "" && !strings.HasSuffix(ctx.Skill.Body, "\n") {
			lines++
		}
		limit := MaxBodyLines
		if v, ok := skilllint.OptionAs[int](ctx, "max"); ok {
			limit = v
		}
		if lines > limit {
			return []skilllint.Issue{{
				Field:   "body",
				Message: fmt.Sprintf("body is %d lines; spec recommends ≤ %d", lines, limit),
			}}
		}
		return nil
	},
}

var headingRe = regexp.MustCompile(`^(#{1,6})\s`)

var headingLevelJumps = skilllint.Rule{
	ID:          "heading-level-jumps",
	Title:       "heading levels should not skip (e.g. H1 → H3)",
	Description: "Skipped heading levels hurt agent comprehension and break document outlines. Go one level at a time.\n\nAutofixable: --fix renumbers the first jumped heading to one level below the previous heading. Cascading jumps resolve across iterations of the fix loop.",
	Default:     skilllint.SeverityWarning,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		var issues []skilllint.Issue
		bodyOffset := bodyByteOffset(ctx.Skill.Raw, ctx.Skill.Body)

		lastLevel := 0
		inFence := false
		lineStart := 0
		firstFixEmitted := false

		lines := strings.Split(ctx.Skill.Body, "\n")
		for i, line := range lines {
			// Advance lineStart past any previous lines (and their \n).
			if i > 0 {
				lineStart += len(lines[i-1]) + 1
			}

			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			m := headingRe.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			level := len(m[1])
			if lastLevel > 0 && level > lastLevel+1 {
				iss := skilllint.Issue{
					Field:   "body",
					Line:    ctx.Skill.BodyStartLine + i,
					Message: fmt.Sprintf("heading level jumped from H%d to H%d", lastLevel, level),
				}
				// Emit a Fix for only the first jump per iteration. The
				// fix changes this heading's level, which redefines
				// "previous" for the next heading in the outline —
				// fixing all jumps in one pass would produce a wrong
				// cascade. The fix loop handles subsequent jumps.
				if !firstFixEmitted && bodyOffset >= 0 {
					newHashes := strings.Repeat("#", lastLevel+1)
					iss.Fix = []skilllint.Edit{{
						StartByte:   bodyOffset + lineStart,
						EndByte:     bodyOffset + lineStart + level,
						Replacement: newHashes,
					}}
					firstFixEmitted = true
				}
				issues = append(issues, iss)
			}
			lastLevel = level
		}
		return issues
	},
}

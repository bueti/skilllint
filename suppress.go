package skilllint

import (
	"regexp"
	"strings"
)

// inlineDisableRe matches a skilllint directive embedded in the body as a
// Markdown-safe HTML comment. Rule IDs are comma- or whitespace-separated
// and stop at the first `-->`.
var inlineDisableRe = regexp.MustCompile(`(?i)<!--\s*skilllint:disable\s+([^>]+?)\s*-->`)

// parseInlineDisables collects rule IDs the body has asked to suppress.
// Multiple directives aggregate; duplicates are harmless. The scope is
// whole-file: a disable anywhere in the body turns the rule off for every
// issue the linter would otherwise raise against that skill.
//
// This intentionally does not support per-line scoping yet. Markdown allows
// HTML comments almost anywhere, but the comment's position relative to a
// specific finding is ambiguous — a comment at the top of the body could
// reasonably mean "this file" or "the next section." Config-based path
// suppression covers cross-file cases; file-wide inline disables cover the
// common "this one skill really does break the rule" case.
func parseInlineDisables(body string) map[string]bool {
	if body == "" {
		return nil
	}
	matches := inlineDisableRe.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil
	}
	out := map[string]bool{}
	for _, m := range matches {
		for _, id := range splitRuleList(m[1]) {
			out[id] = true
		}
	}
	return out
}

// splitRuleList turns "a, b c" into {"a", "b", "c"} — commas and whitespace
// both separate rule IDs so authors can write whichever reads better.
func splitRuleList(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

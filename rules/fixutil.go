package rules

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/bueti/skilllint"
)

// frontmatterRange is the half-open byte range of the YAML frontmatter
// content inside raw (not including the `---` delimiters themselves).
type frontmatterRange struct{ start, end int }

// extractFrontmatter locates the YAML header in raw. Returns nil when the
// file is malformed — the parser would have rejected it earlier, so this
// just guards against stale or hand-manipulated bytes during a fix loop.
func extractFrontmatter(raw []byte) *frontmatterRange {
	// Skip optional BOM.
	start := 0
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		start = 3
	}
	// Allow leading blank lines before the opening delimiter.
	for start < len(raw) {
		lineEnd := bytes.IndexByte(raw[start:], '\n')
		if lineEnd < 0 {
			return nil
		}
		line := strings.TrimRight(string(raw[start:start+lineEnd]), "\r")
		if strings.TrimSpace(line) == "" {
			start += lineEnd + 1
			continue
		}
		if line != "---" {
			return nil
		}
		start += lineEnd + 1 // start of YAML content
		break
	}
	// Find the closing delimiter.
	rest := raw[start:]
	closeIdx := bytes.Index(rest, []byte("\n---"))
	if closeIdx < 0 {
		// Check whether the very first line after the opener is `---`.
		if bytes.HasPrefix(rest, []byte("---")) {
			return &frontmatterRange{start: start, end: start}
		}
		return nil
	}
	return &frontmatterRange{start: start, end: start + closeIdx + 1}
}

// replaceFrontmatterValue returns an Edit that rewrites the `key: …` line
// in raw's frontmatter so the value becomes newValue, serialized as a
// YAML double-quoted scalar. Returns ok=false when the key isn't in the
// frontmatter, which shouldn't happen for keys the parser already
// surfaced via Frontmatter — but we guard anyway to keep fixers robust
// against unexpected inputs.
func replaceFrontmatterValue(raw []byte, key, newValue string) (skilllint.Edit, bool) {
	fm := extractFrontmatter(raw)
	if fm == nil {
		return skilllint.Edit{}, false
	}
	lineRe := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `:\s*.*$`)
	loc := lineRe.FindIndex(raw[fm.start:fm.end])
	if loc == nil {
		return skilllint.Edit{}, false
	}
	return skilllint.Edit{
		StartByte:   fm.start + loc[0],
		EndByte:     fm.start + loc[1],
		Replacement: key + ": " + yamlQuote(newValue),
	}, true
}

// yamlQuote produces a safe double-quoted YAML scalar. Newlines collapse to
// spaces so frontmatter stays single-line; that's fine for every field we
// actually emit (name, description — both single-line by spec).
func yamlQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return `"` + s + `"`
}

// slugify produces the spec-conformant form of a skill name: lowercase
// a-z/0-9 joined by single hyphens, no leading/trailing/consecutive
// hyphens. Characters outside the allowed set collapse into a single
// hyphen. Empty output means no lowercase-alphanumeric survived, in
// which case the caller should not offer a fix.
func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	b.Grow(len(s))
	prevDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// bodyByteOffset returns the absolute byte offset of the skill body within
// raw — essentially "where in the file does ctx.Skill.Body start?" Rules
// that produce body-scoped edits need this because Issue.Fix edits refer
// to the original file bytes, not body-relative offsets.
func bodyByteOffset(raw []byte, body string) int {
	if body == "" {
		return len(raw)
	}
	idx := bytes.Index(raw, []byte(body))
	if idx < 0 {
		return -1
	}
	return idx
}

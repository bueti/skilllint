package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/bueti/skilllint"
)

// pathRefRe matches relative path references the spec calls out in the
// "File references" section: `scripts/foo.sh`, `references/REFERENCE.md`,
// `assets/template.txt`. Conservative — we only follow references that
// start with one of these known roots to avoid flagging unrelated paths.
var pathRefRe = regexp.MustCompile(`(?m)\b((?:scripts|references|assets)/[A-Za-z0-9._\-/]+)`)

var scriptExists = skilllint.Rule{
	ID:          "script-exists",
	Title:       "referenced files under scripts/ / references/ / assets/ must exist",
	Description: "The spec says these three directories hold files the agent can load on demand. Bodies that reference a non-existent file mislead the agent when it tries to follow the link.",
	Default:     skilllint.SeverityWarning,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		if ctx.Skill.Path == "" {
			return nil // can't check from in-memory bytes
		}
		skillDir := filepath.Dir(ctx.Skill.Path)
		var issues []skilllint.Issue
		seen := map[string]bool{}
		matches := pathRefRe.FindAllStringSubmatch(ctx.Skill.Body, -1)
		for _, m := range matches {
			ref := m[1]
			if seen[ref] {
				continue
			}
			seen[ref] = true
			full := filepath.Join(skillDir, ref)
			if _, err := os.Stat(full); err != nil {
				if !os.IsNotExist(err) {
					continue
				}
				issues = append(issues, skilllint.Issue{
					Field:   "body",
					Message: fmt.Sprintf("body references %q but the file does not exist in the skill directory", ref),
				})
			}
		}
		return issues
	},
}

var orphanedFile = skilllint.Rule{
	ID:          "orphaned-file",
	Title:       "files under scripts/ / references/ / assets/ should be referenced by the body",
	Description: "Files the agent only loads on demand are useless if nothing tells it they exist. A file present in the skill directory but never mentioned in the body is probably dead weight or a documentation bug.",
	Default:     skilllint.SeverityWarning,
	Check: func(ctx *skilllint.Context) []skilllint.Issue {
		if ctx.Skill.Path == "" {
			return nil
		}
		skillDir := filepath.Dir(ctx.Skill.Path)
		var issues []skilllint.Issue
		for _, root := range []string{"scripts", "references", "assets"} {
			dir := filepath.Join(skillDir, root)
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue // directory doesn't exist, nothing to check
			}
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				rel := root + "/" + e.Name()
				if !strings.Contains(ctx.Skill.Body, rel) {
					issues = append(issues, skilllint.Issue{
						Field:   "body",
						Message: fmt.Sprintf("file %q exists in the skill directory but is not referenced by the body", rel),
					})
				}
			}
		}
		return issues
	},
}

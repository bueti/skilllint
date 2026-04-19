package skilllint

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bueti/skilllint/parse"
)

// Linter runs registered rules against parsed skills, applying the user's
// configuration to resolve per-rule severity and per-path suppressions.
type Linter struct {
	rules  []Rule
	config Config
}

// New returns a Linter that runs every rule currently in the registry, with
// the given config (empty config means each rule uses its default severity).
func New(opts ...Option) *Linter {
	l := &Linter{rules: Rules()}
	for _, o := range opts {
		o(l)
	}
	return l
}

// Option configures a Linter.
type Option func(*Linter)

// WithConfig installs the user's configuration (rule overrides + path
// suppressions). Passing a zero Config is equivalent to no option.
func WithConfig(c Config) Option {
	return func(l *Linter) { l.config = c }
}

// WithRules replaces the linter's rule set. Rarely needed — intended for
// tests and for filtered runs.
func WithRules(rs []Rule) Option {
	return func(l *Linter) {
		l.rules = append([]Rule(nil), rs...)
		sort.Slice(l.rules, func(i, j int) bool { return l.rules[i].ID < l.rules[j].ID })
	}
}

// LintBytes runs the rules against in-memory skill bytes.
func (l *Linter) LintBytes(source string, data []byte) ([]Issue, error) {
	s, err := parse.Bytes(data)
	if err != nil {
		return []Issue{{
			Rule:     "parse",
			Severity: SeverityError,
			Source:   source,
			Message:  err.Error(),
		}}, nil
	}
	s.Path = source
	if source != "" {
		s.Dir = filepath.Base(filepath.Dir(source))
	}
	return l.run(s), nil
}

// LintFile parses and lints a single SKILL.md file.
func (l *Linter) LintFile(path string) ([]Issue, error) {
	s, err := parse.File(path)
	if err != nil {
		return []Issue{{
			Rule:     "parse",
			Severity: SeverityError,
			Source:   path,
			Message:  err.Error(),
		}}, nil
	}
	return l.run(s), nil
}

// LintDir walks dir recursively and lints every SKILL.md it finds. The
// returned issues carry Source paths relative to dir where possible.
func (l *Linter) LintDir(dir string) ([]Issue, error) {
	var out []Issue
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Base(path) != "SKILL.md" {
			return nil
		}
		issues, lintErr := l.LintFile(path)
		if lintErr != nil {
			return lintErr
		}
		out = append(out, issues...)
		return nil
	})
	if err != nil {
		return out, fmt.Errorf("skilllint: walk %s: %w", dir, err)
	}
	sortIssues(out)
	return out, nil
}

func (l *Linter) run(s *parse.Skill) []Issue {
	inlineDisabled := parseInlineDisables(s.Body)

	var out []Issue
	for _, rule := range l.rules {
		if inlineDisabled[rule.ID] {
			continue
		}
		sev, opts := l.config.resolveRule(rule, s.Path)
		if sev == SeverityOff {
			continue
		}
		ctx := &Context{Skill: s, Source: s.Path, Options: opts}
		for _, iss := range rule.Check(ctx) {
			iss.Rule = rule.ID
			iss.Severity = sev
			if iss.Source == "" {
				iss.Source = s.Path
			}
			out = append(out, iss)
		}
	}
	sortIssues(out)
	return out
}

func sortIssues(issues []Issue) {
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].Source != issues[j].Source {
			return issues[i].Source < issues[j].Source
		}
		if issues[i].Line != issues[j].Line {
			return issues[i].Line < issues[j].Line
		}
		if issues[i].Severity != issues[j].Severity {
			return issues[i].Severity > issues[j].Severity // errors before warnings
		}
		return issues[i].Rule < issues[j].Rule
	})
}

// HasErrors reports whether any of the issues is at SeverityError.
func HasErrors(issues []Issue) bool {
	for _, iss := range issues {
		if iss.Severity == SeverityError {
			return true
		}
	}
	return false
}

// HasWarnings reports whether any of the issues is at SeverityWarning.
func HasWarnings(issues []Issue) bool {
	for _, iss := range issues {
		if iss.Severity == SeverityWarning {
			return true
		}
	}
	return false
}

// Counts returns the number of errors and warnings in issues.
func Counts(issues []Issue) (errors, warnings int) {
	for _, iss := range issues {
		switch iss.Severity {
		case SeverityError:
			errors++
		case SeverityWarning:
			warnings++
		}
	}
	return
}

// Rel returns a path relative to base if possible, otherwise the original.
// Exported because formatters use it too.
func Rel(base, target string) string {
	r, err := filepath.Rel(base, target)
	if err != nil {
		return target
	}
	// Normalize to forward slashes so output matches across platforms.
	return strings.ReplaceAll(r, string(filepath.Separator), "/")
}

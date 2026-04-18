package skilllint

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Format selects an output renderer for a set of Issues.
type Format string

const (
	// FormatText is the default one-line-per-issue output:
	//   path/to/SKILL.md:12: error name-length: name is 80 chars; spec limit is 64
	FormatText Format = "text"
	// FormatJSON emits a JSON array of issue objects plus a summary footer.
	FormatJSON Format = "json"
	// FormatGitHubActions emits `::error` / `::warning` workflow commands
	// that render inline on GitHub pull requests.
	FormatGitHubActions Format = "github-actions"
)

// Write renders issues to w using the chosen format.
func Write(w io.Writer, issues []Issue, f Format) error {
	switch f {
	case FormatText, "":
		return writeText(w, issues)
	case FormatJSON:
		return writeJSON(w, issues)
	case FormatGitHubActions:
		return writeGitHubActions(w, issues)
	default:
		return fmt.Errorf("skilllint: unknown format %q", f)
	}
}

func writeText(w io.Writer, issues []Issue) error {
	if len(issues) == 0 {
		_, err := fmt.Fprintln(w, "no issues")
		return err
	}
	for _, iss := range issues {
		loc := iss.Source
		if iss.Line > 0 {
			loc = fmt.Sprintf("%s:%d", loc, iss.Line)
			if iss.Column > 0 {
				loc = fmt.Sprintf("%s:%d", loc, iss.Column)
			}
		}
		if loc == "" {
			loc = "(unknown)"
		}
		field := ""
		if iss.Field != "" {
			field = "[" + iss.Field + "] "
		}
		if _, err := fmt.Fprintf(w, "%s: %s %s: %s%s\n",
			loc, iss.Severity, iss.Rule, field, iss.Message); err != nil {
			return err
		}
	}
	errs, warns := Counts(issues)
	_, err := fmt.Fprintf(w, "\n%d error(s), %d warning(s)\n", errs, warns)
	return err
}

type jsonPayload struct {
	Issues   []jsonIssue `json:"issues"`
	Summary  jsonSummary `json:"summary"`
}

type jsonIssue struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Source   string `json:"source,omitempty"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
	Field    string `json:"field,omitempty"`
	Message  string `json:"message"`
}

type jsonSummary struct {
	Total    int `json:"total"`
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
}

func writeJSON(w io.Writer, issues []Issue) error {
	payload := jsonPayload{
		Issues: make([]jsonIssue, 0, len(issues)),
	}
	for _, iss := range issues {
		payload.Issues = append(payload.Issues, jsonIssue{
			Rule:     iss.Rule,
			Severity: iss.Severity.String(),
			Source:   iss.Source,
			Line:     iss.Line,
			Column:   iss.Column,
			Field:    iss.Field,
			Message:  iss.Message,
		})
	}
	errs, warns := Counts(issues)
	payload.Summary = jsonSummary{
		Total:    len(issues),
		Errors:   errs,
		Warnings: warns,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

func writeGitHubActions(w io.Writer, issues []Issue) error {
	for _, iss := range issues {
		kind := "notice"
		switch iss.Severity {
		case SeverityError:
			kind = "error"
		case SeverityWarning:
			kind = "warning"
		}
		var props []string
		if iss.Source != "" {
			props = append(props, "file="+iss.Source)
		}
		if iss.Line > 0 {
			props = append(props, fmt.Sprintf("line=%d", iss.Line))
		}
		if iss.Column > 0 {
			props = append(props, fmt.Sprintf("col=%d", iss.Column))
		}
		title := iss.Rule
		if iss.Field != "" {
			title = iss.Rule + " (" + iss.Field + ")"
		}
		props = append(props, "title="+escapeWorkflowValue(title))

		if _, err := fmt.Fprintf(w, "::%s %s::%s\n",
			kind, strings.Join(props, ","), escapeWorkflowMessage(iss.Message)); err != nil {
			return err
		}
	}
	return nil
}

// escapeWorkflowValue escapes a value in a GitHub workflow-command property.
func escapeWorkflowValue(s string) string {
	s = strings.ReplaceAll(s, "%", "%25")
	s = strings.ReplaceAll(s, "\r", "%0D")
	s = strings.ReplaceAll(s, "\n", "%0A")
	s = strings.ReplaceAll(s, ":", "%3A")
	s = strings.ReplaceAll(s, ",", "%2C")
	return s
}

// escapeWorkflowMessage escapes the message body (colons and commas are fine).
func escapeWorkflowMessage(s string) string {
	s = strings.ReplaceAll(s, "%", "%25")
	s = strings.ReplaceAll(s, "\r", "%0D")
	s = strings.ReplaceAll(s, "\n", "%0A")
	return s
}

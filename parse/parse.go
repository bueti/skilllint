// Package parse reads SKILL.md files into a structured Skill value that
// rules can inspect. It handles YAML frontmatter (with the spec's fields +
// arbitrary keys) and keeps the raw body bytes for line-based reporting.
package parse

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Frontmatter is the typed subset of fields the linter cares about. Unknown
// keys are preserved in Extra so rules can check for spec-unknown fields if
// they want.
type Frontmatter struct {
	Name          string            `yaml:"name"`
	Description   string            `yaml:"description"`
	License       string            `yaml:"license,omitempty"`
	Compatibility string            `yaml:"compatibility,omitempty"`
	Metadata      map[string]string `yaml:"metadata,omitempty"`
	AllowedTools  string            `yaml:"allowed-tools,omitempty"`
	// Extra captures keys not known to the spec.
	Extra map[string]any `yaml:",inline"`
}

// Skill is a fully-parsed SKILL.md ready for rules to inspect.
type Skill struct {
	// Path is the absolute or relative file path the skill was read from.
	Path string
	// Dir is the basename of Path's parent directory. The spec requires
	// this to equal Frontmatter.Name.
	Dir string
	// Frontmatter is the typed YAML header.
	Frontmatter Frontmatter
	// Body is the Markdown content after the closing `---`.
	Body string
	// BodyStartLine is the 1-based line number in the original file where
	// Body begins. Rules doing line-based reporting can add this to body
	// line numbers to surface positions that point into the source file.
	BodyStartLine int
	// Raw is the original file bytes. Useful for rules that need to scan
	// the header or do byte-level checks.
	Raw []byte
}

// File reads and parses a SKILL.md file.
func File(path string) (*Skill, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("skilllint/parse: read %s: %w", path, err)
	}
	s, err := Bytes(data)
	if err != nil {
		return nil, fmt.Errorf("skilllint/parse: %s: %w", path, err)
	}
	s.Path = path
	s.Dir = filepath.Base(filepath.Dir(path))
	return s, nil
}

// Bytes parses SKILL.md content. The input must start with a `---`
// frontmatter delimiter or parsing fails — per the spec, the header is
// required. Path / Dir are left unset; callers that need them should use
// File instead.
func Bytes(data []byte) (*Skill, error) {
	s := &Skill{Raw: append([]byte(nil), data...)}

	// Locate the frontmatter delimiters. The spec doesn't forbid leading
	// whitespace but also doesn't bless it; we tolerate a UTF-8 BOM and
	// leading blank lines, but nothing else.
	content := stripBOM(data)
	start, end, bodyLine, err := frontmatterRange(content)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(content[start:end], &s.Frontmatter); err != nil {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}

	s.Body = string(content[end:])
	s.BodyStartLine = bodyLine
	return s, nil
}

// stripBOM returns data without a leading UTF-8 BOM if one is present.
func stripBOM(data []byte) []byte {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:]
	}
	return data
}

// frontmatterRange locates the bytes between the opening `---` line and the
// closing `---` line. Returns (startOfYAML, endOfYAML, bodyStartLine, err)
// where bodyStartLine is 1-based.
func frontmatterRange(data []byte) (int, int, int, error) {
	br := bufio.NewReader(bytes.NewReader(data))
	var off int // byte offset into data
	var line int

	// Skip leading blank lines, but require the very first non-blank line
	// to be `---`. That matches how real agent loaders parse.
	var yamlStart int
	var seenOpen bool
	for {
		b, err := br.ReadBytes('\n')
		if len(b) > 0 {
			line++
			trimmed := strings.TrimRight(string(b), "\r\n")
			if !seenOpen {
				if strings.TrimSpace(trimmed) == "" {
					off += len(b)
					continue
				}
				if trimmed == "---" {
					seenOpen = true
					off += len(b)
					yamlStart = off
					continue
				}
				return 0, 0, 0, fmt.Errorf("missing frontmatter: first non-blank line must be `---`, got %q", trimmed)
			}
			if trimmed == "---" {
				yamlEnd := off
				off += len(b)
				// Skip a single blank line after the closing delimiter so
				// BodyStartLine points at the first real body line.
				for {
					peek, err := br.ReadBytes('\n')
					if len(peek) == 0 {
						if err == io.EOF {
							return yamlStart, yamlEnd, line + 1, nil
						}
						break
					}
					line++
					if strings.TrimSpace(string(peek)) == "" {
						off += len(peek)
						continue
					}
					// peek was the first body line — rewind one line so the
					// caller sees it.
					return yamlStart, yamlEnd, line, nil
				}
				return yamlStart, yamlEnd, line + 1, nil
			}
			off += len(b)
			if err == io.EOF {
				break
			}
			continue
		}
		if err == io.EOF {
			break
		}
		return 0, 0, 0, err
	}

	if !seenOpen {
		return 0, 0, 0, fmt.Errorf("missing frontmatter: file is empty or has no `---` delimiters")
	}
	return 0, 0, 0, fmt.Errorf("missing frontmatter: no closing `---` delimiter")
}

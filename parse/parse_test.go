package parse

import (
	"strings"
	"testing"
)

func TestBytesHappyPath(t *testing.T) {
	src := "---\nname: foo\ndescription: bar\n---\n\n# heading\nbody\n"
	s, err := Bytes([]byte(src))
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	if s.Frontmatter.Name != "foo" {
		t.Errorf("name: got %q, want %q", s.Frontmatter.Name, "foo")
	}
	if s.Frontmatter.Description != "bar" {
		t.Errorf("description: got %q", s.Frontmatter.Description)
	}
	if !strings.Contains(s.Body, "# heading") {
		t.Errorf("body missing heading: %q", s.Body)
	}
	if s.BodyStartLine == 0 {
		t.Errorf("BodyStartLine should be > 0, got %d", s.BodyStartLine)
	}
}

func TestBytesOptionalFields(t *testing.T) {
	src := `---
name: tool
description: does things
license: Apache-2.0
compatibility: Requires git
metadata:
  author: team
  version: "1.0"
allowed-tools: Bash(git:*)
---

body
`
	s, err := Bytes([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if s.Frontmatter.License != "Apache-2.0" {
		t.Errorf("license = %q", s.Frontmatter.License)
	}
	if s.Frontmatter.Compatibility != "Requires git" {
		t.Errorf("compatibility = %q", s.Frontmatter.Compatibility)
	}
	if s.Frontmatter.Metadata["author"] != "team" {
		t.Errorf("metadata.author = %q", s.Frontmatter.Metadata["author"])
	}
	if s.Frontmatter.AllowedTools != "Bash(git:*)" {
		t.Errorf("allowed-tools = %q", s.Frontmatter.AllowedTools)
	}
}

func TestBytesMissingFrontmatter(t *testing.T) {
	_, err := Bytes([]byte("# just a heading\nno frontmatter\n"))
	if err == nil {
		t.Fatal("expected error for missing frontmatter")
	}
}

func TestBytesMissingClosingDelimiter(t *testing.T) {
	_, err := Bytes([]byte("---\nname: x\n\nbody continues forever\n"))
	if err == nil {
		t.Fatal("expected error for missing closing ---")
	}
}

func TestBytesToleratesBOM(t *testing.T) {
	src := "\ufeff---\nname: foo\ndescription: bar\n---\n\nbody\n"
	s, err := Bytes([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if s.Frontmatter.Name != "foo" {
		t.Errorf("name: %q", s.Frontmatter.Name)
	}
}

package skilllint

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// maxFixIterations caps the apply → re-lint loop so a pathological rule
// interaction can't spin forever. Five is enough for real cases — most
// rule cascades settle in one or two passes.
const maxFixIterations = 5

// ApplyFixes returns a new copy of data with every edit applied. Edits are
// sorted by StartByte descending before application so earlier offsets
// remain valid as later ones are rewritten. An overlap between any two
// edits causes ApplyFixes to return an error without touching data — the
// caller should re-run lint and apply the remaining fixes in a subsequent
// iteration.
func ApplyFixes(data []byte, edits []Edit) ([]byte, error) {
	if len(edits) == 0 {
		return data, nil
	}

	// Validate and sort. Validation catches both out-of-range and reversed
	// edits (StartByte > EndByte) which would otherwise corrupt the buffer.
	sorted := make([]Edit, 0, len(edits))
	for i, e := range edits {
		if e.StartByte < 0 || e.EndByte < e.StartByte || e.EndByte > len(data) {
			return nil, fmt.Errorf("skilllint: edit %d has invalid range [%d, %d) over %d bytes", i, e.StartByte, e.EndByte, len(data))
		}
		sorted = append(sorted, e)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].StartByte > sorted[j].StartByte })

	// Overlap check. After the descending sort, any sorted[i] whose EndByte
	// extends beyond sorted[i-1].StartByte overlaps its predecessor (which
	// will be written first and shift the later offsets).
	for i := 1; i < len(sorted); i++ {
		if sorted[i].EndByte > sorted[i-1].StartByte {
			return nil, fmt.Errorf("skilllint: edits [%d,%d) and [%d,%d) overlap",
				sorted[i].StartByte, sorted[i].EndByte,
				sorted[i-1].StartByte, sorted[i-1].EndByte)
		}
	}

	var buf bytes.Buffer
	buf.Grow(len(data))
	buf.Write(data)
	out := buf.Bytes()
	for _, e := range sorted {
		head := out[:e.StartByte]
		tail := out[e.EndByte:]
		replaced := make([]byte, 0, len(head)+len(e.Replacement)+len(tail))
		replaced = append(replaced, head...)
		replaced = append(replaced, e.Replacement...)
		replaced = append(replaced, tail...)
		out = replaced
	}
	return out, nil
}

// FixResult summarizes one file's fix pass.
type FixResult struct {
	// Source is the file path that was (or would be) rewritten.
	Source string
	// Fixes is the count of edits applied across all iterations.
	Fixes int
	// Remaining is the issues still present after fixing is done.
	Remaining []Issue
	// Written reports whether the file on disk was actually updated. False
	// when FixDir ran in dry-run mode or the file had no fixable issues.
	Written bool
}

// FixOptions controls FixFile / FixDir behavior.
type FixOptions struct {
	// DryRun, when true, computes edits and reports what would happen but
	// does not write files.
	DryRun bool
}

// FixFile applies available fixes to path and writes the result back to
// disk, iterating until no progress is made or maxFixIterations is reached.
// Remaining issues after the loop are returned for the caller to report.
func (l *Linter) FixFile(path string, opts FixOptions) (FixResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return FixResult{Source: path}, fmt.Errorf("skilllint: read %s: %w", path, err)
	}
	return l.fixBytes(path, data, opts, func(newData []byte) error {
		return os.WriteFile(path, newData, 0o644)
	})
}

// FixDir walks dir and applies fixes to every SKILL.md it finds, returning
// one FixResult per file that had at least one issue (fixable or not).
func (l *Linter) FixDir(dir string, opts FixOptions) ([]FixResult, error) {
	var results []FixResult
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Base(path) != "SKILL.md" {
			return nil
		}
		res, fxErr := l.FixFile(path, opts)
		if fxErr != nil {
			return fxErr
		}
		if res.Fixes > 0 || len(res.Remaining) > 0 {
			results = append(results, res)
		}
		return nil
	})
	return results, err
}

// fixBytes is the shared iteration loop behind FixFile / FixBytes. It takes
// a writer callback so FixFile can persist to disk while tests can intercept.
func (l *Linter) fixBytes(source string, data []byte, opts FixOptions, writer func([]byte) error) (FixResult, error) {
	current := append([]byte(nil), data...)
	totalFixes := 0

	for i := 0; i < maxFixIterations; i++ {
		issues, err := l.LintBytes(source, current)
		if err != nil {
			return FixResult{Source: source}, err
		}
		var edits []Edit
		for _, iss := range issues {
			edits = append(edits, iss.Fix...)
		}
		if len(edits) == 0 {
			return FixResult{
				Source:    source,
				Fixes:     totalFixes,
				Remaining: issues,
				Written:   totalFixes > 0 && !opts.DryRun,
			}, finalizeWrite(current, data, totalFixes, opts, writer)
		}

		next, err := ApplyFixes(current, edits)
		if err != nil {
			// Overlapping edits — report what we have and let the author
			// re-run after inspecting remaining issues.
			return FixResult{
				Source:    source,
				Fixes:     totalFixes,
				Remaining: issues,
				Written:   totalFixes > 0 && !opts.DryRun,
			}, finalizeWrite(current, data, totalFixes, opts, writer)
		}
		if bytes.Equal(next, current) {
			// No-progress safety net. Edits ran but the content is
			// unchanged — probably a rule emitting an empty fix.
			break
		}
		totalFixes += len(edits)
		current = next
	}

	// Final lint pass against whatever we converged on.
	finalIssues, err := l.LintBytes(source, current)
	if err != nil {
		return FixResult{Source: source}, err
	}

	return FixResult{
		Source:    source,
		Fixes:     totalFixes,
		Remaining: finalIssues,
		Written:   totalFixes > 0 && !opts.DryRun,
	}, finalizeWrite(current, data, totalFixes, opts, writer)
}

func finalizeWrite(current, original []byte, totalFixes int, opts FixOptions, writer func([]byte) error) error {
	if opts.DryRun || totalFixes == 0 {
		return nil
	}
	if bytes.Equal(current, original) {
		return nil
	}
	return writer(current)
}

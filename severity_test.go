package skilllint_test

import (
	"strings"
	"testing"

	"github.com/bueti/skilllint"
)

func TestParseSeverityKnownValues(t *testing.T) {
	cases := map[string]skilllint.Severity{
		"error":    skilllint.SeverityError,
		"warning":  skilllint.SeverityWarning,
		"warn":     skilllint.SeverityWarning,
		"off":      skilllint.SeverityOff,
		"disabled": skilllint.SeverityOff,
	}
	for in, want := range cases {
		got, err := skilllint.ParseSeverity(in)
		if err != nil {
			t.Errorf("%q returned unexpected error: %v", in, err)
		}
		if got != want {
			t.Errorf("ParseSeverity(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseSeverityUnknownFailsClosed(t *testing.T) {
	got, err := skilllint.ParseSeverity("warming") // typo for "warning"
	if err == nil {
		t.Fatal("expected error for unknown severity")
	}
	// Critical: must not return SeverityOff — a caller that ignores the
	// error would otherwise silently disable the rule.
	if got == skilllint.SeverityOff {
		t.Errorf("ParseSeverity returned SeverityOff on typo; should return SeverityUnset so ignored errors fail loud")
	}
	if got != skilllint.SeverityUnset {
		t.Errorf("got %v, want SeverityUnset", got)
	}
}

func TestSeverityUnsetIsZeroValue(t *testing.T) {
	var zero skilllint.Severity
	if zero != skilllint.SeverityUnset {
		t.Errorf("zero value should be SeverityUnset, got %v", zero)
	}
}

func TestRegisterPanicsOnUnsetDefault(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic on SeverityUnset Default")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, "SeverityUnset") {
			t.Errorf("unexpected panic message: %v", r)
		}
	}()
	skilllint.Register(skilllint.Rule{
		ID:    "test-unset-default",
		Title: "oops",
		// Default deliberately omitted -- should be SeverityUnset.
		Check: func(ctx *skilllint.Context) []skilllint.Issue { return nil },
	})
}

func TestRegisterPanicsOnMissingCheck(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on nil Check")
		}
	}()
	skilllint.Register(skilllint.Rule{
		ID:      "test-nil-check",
		Title:   "oops",
		Default: skilllint.SeverityWarning,
	})
}

func TestSeverityStringUnsetLabel(t *testing.T) {
	// The unset label is surfaced to humans via Format but never in normal
	// operation; make sure it has a recognizable label rather than "unknown".
	if got := skilllint.SeverityUnset.String(); got != "unset" {
		t.Errorf("SeverityUnset.String() = %q, want %q", got, "unset")
	}
}

func TestSeverityOrdering(t *testing.T) {
	// The internal ordering matters for sorted output (errors first).
	// SeverityUnset must sort below SeverityOff so any stray unset values
	// cluster at the low end rather than spraying across the output.
	if skilllint.SeverityUnset >= skilllint.SeverityOff ||
		skilllint.SeverityOff >= skilllint.SeverityWarning ||
		skilllint.SeverityWarning >= skilllint.SeverityError {
		t.Errorf("severity ordering is wrong: unset=%d off=%d warning=%d error=%d",
			skilllint.SeverityUnset, skilllint.SeverityOff,
			skilllint.SeverityWarning, skilllint.SeverityError)
	}
}

func TestParseSeverityErrorMentionsInput(t *testing.T) {
	_, err := skilllint.ParseSeverity("warming")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "warming") {
		t.Errorf("error should mention the bad input: %v", err)
	}
}

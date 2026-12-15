package config

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestEqualNormalized(t *testing.T) {
	base := Default()
	data, err := json.MarshalIndent(base, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	// Simulate a pre-v0.3.0 config file missing the "noUpdateCheck" field.
	legacy := bytes.ReplaceAll(data, []byte("  \"noUpdateCheck\": false,\n"), nil)
	if bytes.Contains(legacy, []byte("noUpdateCheck")) {
		t.Fatal("failed to remove noUpdateCheck from fixture")
	}

	parsedLegacy, err := Parse(legacy)
	if err != nil {
		t.Fatalf("Parse legacy: %v", err)
	}
	if !Equal(parsedLegacy, base) {
		t.Fatal("expected legacy config missing noUpdateCheck to equal normalized default")
	}

	// Simulate CRLF line endings and extra whitespace.
	crlf := strings.ReplaceAll(string(data), "\n", "\r\n") + "\r\n  "
	parsedCRLF, err := Parse([]byte(crlf))
	if err != nil {
		t.Fatalf("Parse CRLF: %v", err)
	}
	if !Equal(parsedCRLF, base) {
		t.Fatal("expected CRLF-formatted config to equal normalized default")
	}

	// Simulate reordered JSON keys.
	reordered := `{"bindings":` + mustJSON(t, base.Bindings) + `,"leaders":` + mustJSON(t, base.Leaders) +
		`,"timing":` + mustJSON(t, base.Timing) + `,"hint":` + mustJSON(t, base.Hint) +
		`,"disableInFullscreen":true,"disabledApps":[],"theme":"auto","language":"auto","enabled":true,"version":2}`
	parsedReordered, err := Parse([]byte(reordered))
	if err != nil {
		t.Fatalf("Parse reordered: %v", err)
	}
	if !Equal(parsedReordered, base) {
		t.Fatal("expected reordered config to equal normalized default")
	}

	// Actual value differences must not be reported equal.
	changedUpdate := *base
	changedUpdate.NoUpdateCheck = true
	if Equal(&changedUpdate, base) {
		t.Fatal("expected NoUpdateCheck change to differ")
	}

	changedTiming := *base
	changedTiming.Timing.HintDelayMs = base.Timing.HintDelayMs + 50
	if Equal(&changedTiming, base) {
		t.Fatal("expected HintDelayMs change to differ")
	}

	if Equal(nil, base) || Equal(base, nil) || !Equal(nil, nil) {
		t.Fatal("unexpected Equal result for nil Config")
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

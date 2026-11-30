package main

import (
	"bytes"
	"testing"
)

const sample = "# Title\n\nSome **bold** and *italic* text.\n\n```go\nfunc main() {}\n```\n"

func TestRenderColor(t *testing.T) {
	plain := render([]byte(sample), options{width: 80, padding: 2})
	if bytes.ContainsRune(plain, '\x1b') {
		t.Errorf("plain output has escape codes: %q", plain)
	}
	if !bytes.Contains(plain, []byte("bold")) {
		t.Errorf("plain output lost text: %q", plain)
	}

	colored := render([]byte(sample), options{width: 80, padding: 2, color: true})
	if !bytes.ContainsRune(colored, '\x1b') {
		t.Errorf("colored output has no escape codes: %q", colored)
	}
}

func TestUseColor(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm")

	for _, tc := range []struct {
		mode      string
		tty, want bool
	}{
		{"auto", true, true},
		{"auto", false, false},
		{"always", false, true},
		{"never", true, false},
	} {
		got, err := useColor(tc.mode, tc.tty)
		if err != nil || got != tc.want {
			t.Errorf("useColor(%q, %v) = %v, %v; want %v", tc.mode, tc.tty, got, err, tc.want)
		}
	}

	t.Setenv("NO_COLOR", "1")
	if got, _ := useColor("auto", true); got {
		t.Error("NO_COLOR was ignored")
	}
	if _, err := useColor("sometimes", true); err == nil {
		t.Error("invalid mode was accepted")
	}
}

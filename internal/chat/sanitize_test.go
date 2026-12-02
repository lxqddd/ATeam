package chat

import (
	"strings"
	"testing"
)

func TestContainsToolMarkup(t *testing.T) {
	for _, text := range []string{
		"<｜DSML｜ calls>\n<｜DSML｜ invoke name=\"Bash\">",
		"<|DSML| calls>",
		"< | dsml | invoke>",
	} {
		if !containsToolMarkup(text) {
			t.Fatalf("markup not detected: %q", text)
		}
	}
	if containsToolMarkup("DSML is a markup format used by DeepSeek.") {
		t.Fatal("plain mention of DSML should not be blocked")
	}
}

func TestToolMarkupScannerMatchesContainsToolMarkup(t *testing.T) {
	for _, text := range []string{
		"<｜DSML｜ calls>\n<｜DSML｜ invoke name=\"Bash\">",
		"<|DSML| calls>",
		"< | dsml | invoke>",
		`<|tool_call|>{"name":"read"}`,
		"<|toolcall|>",
		"plain text without markup",
		"DSML is a markup format used by DeepSeek.",
		"",
	} {
		cuts := []int{0, len(text)}
		for i := range text {
			if i > 0 {
				cuts = append(cuts, i)
			}
		}
		for _, cut := range cuts {
			scanner := newToolMarkupScanner()
			first := text[:cut]
			got := scanner.Scan(first)
			if want := containsToolMarkup(first); got != want {
				t.Fatalf("first part %q of %q: got %v, want %v", first, text, got, want)
			}
			if got {
				continue
			}
			got = scanner.Scan(text[cut:])
			if want := containsToolMarkup(text); got != want {
				t.Fatalf("after split at %d of %q: got %v, want %v", cut, text, got, want)
			}
		}
	}
}

func TestToolMarkupScannerRuneByRune(t *testing.T) {
	text := "前缀 <｜DSML｜ calls> 后缀"
	scanner := newToolMarkupScanner()
	var built strings.Builder
	detected := false
	for _, r := range text {
		if detected {
			break
		}
		built.WriteRune(r)
		got := scanner.Scan(string(r))
		if want := containsToolMarkup(built.String()); got != want {
			t.Fatalf("at %q: got %v, want %v", built.String(), got, want)
		}
		detected = got
	}
	if !detected {
		t.Fatal("markup split across runes was never detected")
	}
}

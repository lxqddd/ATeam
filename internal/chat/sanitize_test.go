package chat

import "testing"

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

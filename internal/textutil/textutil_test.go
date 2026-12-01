package textutil

import "testing"

func TestTruncateRunes(t *testing.T) {
	tests := []struct {
		name  string
		value string
		limit int
		want  string
	}{
		{name: "shorter than limit", value: "hello", limit: 10, want: "hello"},
		{name: "exactly at limit", value: "hello", limit: 5, want: "hello"},
		{name: "over limit", value: "hello", limit: 3, want: "hel…"},
		{name: "counts runes not bytes", value: "你好世界", limit: 2, want: "你好…"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := TruncateRunes(test.value, test.limit); got != test.want {
				t.Fatalf("TruncateRunes(%q, %d) = %q, want %q", test.value, test.limit, got, test.want)
			}
		})
	}
}

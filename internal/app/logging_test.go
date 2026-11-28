package app

import "testing"

func TestRedact(t *testing.T) {
	if got := Redact("sk-1234567890abcdef"); got != "sk-1***ef" {
		t.Fatalf("unexpected redaction: %s", got)
	}
	if got := Redact("short"); got != "***" {
		t.Fatalf("unexpected short redaction: %s", got)
	}
	if got := Redact(""); got != "" {
		t.Fatalf("unexpected empty redaction: %s", got)
	}
}

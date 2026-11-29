package app

import (
	"os"
	"path/filepath"
	"testing"
)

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

func TestRotatingWriterKeepsBackups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ateam.log")
	writer, err := newRotatingWriter(path, 10, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		if _, err := writer.Write([]byte("0123456789")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	for _, candidate := range []string{path, path + ".1", path + ".2", path + ".3"} {
		if _, err := os.Stat(candidate); err != nil {
			t.Fatalf("missing log file %s: %v", candidate, err)
		}
	}
	if _, err := os.Stat(path + ".4"); !os.IsNotExist(err) {
		t.Fatalf("unexpected extra backup: %v", err)
	}
}

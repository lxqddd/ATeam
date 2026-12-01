package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

func TestNewLoggerRedactsRegisteredSecrets(t *testing.T) {
	dir := t.TempDir()
	logger, redactor, closeLog, err := NewLogger(dir)
	if err != nil {
		t.Fatal(err)
	}
	const key = "sk-ant-api03-super-secret-value"
	redactor.Register(key)
	logger.Info("provider configured", "key", key, "name", "deepseek")
	logger.Warn(
		"provider test failed",
		"error", fmt.Errorf("401 unauthorized: key=%s", key),
	)
	logger.Info("inline " + key + " leaked")
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "ateam.log"))
	if err != nil {
		t.Fatal(err)
	}
	logged := string(data)
	if strings.Contains(logged, key) {
		t.Fatalf("secret leaked into log: %s", logged)
	}
	if !strings.Contains(logged, "[redacted]") {
		t.Fatalf("missing redaction marker: %s", logged)
	}
	if !strings.Contains(logged, "deepseek") ||
		!strings.Contains(logged, "401 unauthorized") {
		t.Fatalf("non-sensitive context was lost: %s", logged)
	}
}

func TestRedactorMasksUnregisteredKeyShapes(t *testing.T) {
	redactor := NewRedactor()
	text := redactor.Redact("upstream rejected sk-proj-abcdefgh12345678 while loading")
	if strings.Contains(text, "abcdefgh12345678") {
		t.Fatalf("unregistered key shape leaked: %s", text)
	}
	if !strings.Contains(text, "upstream rejected") ||
		!strings.Contains(text, "while loading") {
		t.Fatalf("non-sensitive text was lost: %s", text)
	}
	plain := "connect localhost:8080 failed"
	if got := redactor.Redact(plain); got != plain {
		t.Fatalf("plain text changed: %s", got)
	}
}

func TestRedactorReplacesRegisteredSecretsVerbatim(t *testing.T) {
	redactor := NewRedactor()
	const key = "a1b2c3d4e5f60718"
	redactor.Register(key)
	redactor.Register(key)
	if got := redactor.Redact("token=" + key + " invalid"); strings.Contains(got, key) {
		t.Fatalf("registered secret leaked: %s", got)
	}
	if got := redactor.Redact("nothing sensitive"); got != "nothing sensitive" {
		t.Fatalf("plain text changed: %s", got)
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

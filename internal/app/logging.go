package app

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

func NewLogger(root string) (*slog.Logger, func() error, error) {
	path := filepath.Join(root, "ateam.log")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, nil, err
	}
	writer := io.MultiWriter(os.Stderr, file)
	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	return slog.New(handler), file.Close, nil
}

func Redact(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 8 {
		return "***"
	}
	return secret[:4] + "***" + secret[len(secret)-2:]
}

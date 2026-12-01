package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

const (
	logMaxSize = 10 << 20
	logBackups = 3
)

// RedactedMarker replaces secret values in logs, errors and diagnostics.
const RedactedMarker = "[redacted]"

// apiKeyPattern catches API keys that were never registered with the
// Redactor, so a leaked key is still masked when its shape is recognized.
var apiKeyPattern = regexp.MustCompile(`sk-[A-Za-z0-9_-]{8,}`)

// Redactor masks secrets in text that reaches logs, error boundaries or
// exported diagnostics. It is safe for concurrent use; secrets registered
// later apply to subsequent calls.
type Redactor struct {
	mu      sync.RWMutex
	secrets []string
}

func NewRedactor() *Redactor {
	return &Redactor{}
}

func (r *Redactor) Register(secret string) {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.secrets {
		if existing == secret {
			return
		}
	}
	r.secrets = append(r.secrets, secret)
	// Longest first so a secret that contains another is masked whole.
	sort.Slice(r.secrets, func(i, j int) bool {
		return len(r.secrets[i]) > len(r.secrets[j])
	})
}

func (r *Redactor) RegisterAll(secrets []string) {
	for _, secret := range secrets {
		r.Register(secret)
	}
}

func (r *Redactor) Redact(text string) string {
	if text == "" {
		return ""
	}
	r.mu.RLock()
	secrets := append([]string(nil), r.secrets...)
	r.mu.RUnlock()
	for _, secret := range secrets {
		text = strings.ReplaceAll(text, secret, RedactedMarker)
	}
	return apiKeyPattern.ReplaceAllString(text, RedactedMarker)
}

type redactingHandler struct {
	next     slog.Handler
	redactor *Redactor
}

func (h redactingHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h redactingHandler) Handle(ctx context.Context, record slog.Record) error {
	redacted := slog.NewRecord(
		record.Time, record.Level, h.redactor.Redact(record.Message), record.PC,
	)
	record.Attrs(func(attr slog.Attr) bool {
		redacted.AddAttrs(h.redactAttr(attr))
		return true
	})
	return h.next.Handle(ctx, redacted)
}

func (h redactingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	redacted := make([]slog.Attr, len(attrs))
	for i, attr := range attrs {
		redacted[i] = h.redactAttr(attr)
	}
	return redactingHandler{next: h.next.WithAttrs(redacted), redactor: h.redactor}
}

func (h redactingHandler) WithGroup(name string) slog.Handler {
	return redactingHandler{next: h.next.WithGroup(name), redactor: h.redactor}
}

func (h redactingHandler) redactAttr(attr slog.Attr) slog.Attr {
	switch attr.Value.Kind() {
	case slog.KindString:
		return slog.String(attr.Key, h.redactor.Redact(attr.Value.String()))
	case slog.KindAny:
		if err, ok := attr.Value.Any().(error); ok {
			return slog.String(attr.Key, h.redactor.Redact(err.Error()))
		}
	case slog.KindGroup:
		group := attr.Value.Group()
		for i := range group {
			group[i] = h.redactAttr(group[i])
		}
		return slog.Attr{Key: attr.Key, Value: slog.GroupValue(group...)}
	}
	return attr
}

type rotatingWriter struct {
	mu      sync.Mutex
	path    string
	maxSize int64
	backups int
	file    *os.File
	size    int64
}

func newRotatingWriter(path string, maxSize int64, backups int) (*rotatingWriter, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	return &rotatingWriter{
		path: path, maxSize: maxSize, backups: backups,
		file: file, size: info.Size(),
	}, nil
}

func (w *rotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.maxSize > 0 && w.size+int64(len(p)) > w.maxSize {
		if err := w.rotateLocked(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *rotatingWriter) rotateLocked() error {
	if err := w.file.Close(); err != nil {
		return err
	}
	if err := os.Remove(fmt.Sprintf("%s.%d", w.path, w.backups)); err != nil &&
		!os.IsNotExist(err) {
		return err
	}
	for index := w.backups - 1; index >= 1; index-- {
		source := fmt.Sprintf("%s.%d", w.path, index)
		target := fmt.Sprintf("%s.%d", w.path, index+1)
		if err := os.Rename(source, target); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.Rename(w.path, w.path+".1"); err != nil && !os.IsNotExist(err) {
		return err
	}
	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	w.file = file
	w.size = 0
	return nil
}

func (w *rotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Close()
}

func NewLogger(root string) (*slog.Logger, *Redactor, func() error, error) {
	path := filepath.Join(root, "ateam.log")
	writer, err := newRotatingWriter(path, logMaxSize, logBackups)
	if err != nil {
		return nil, nil, nil, err
	}
	output := io.MultiWriter(os.Stderr, writer)
	redactor := NewRedactor()
	handler := redactingHandler{
		next: slog.NewJSONHandler(output, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
		redactor: redactor,
	}
	return slog.New(handler), redactor, writer.Close, nil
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

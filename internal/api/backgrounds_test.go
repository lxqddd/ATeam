package api

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func testBackgroundSource(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bg.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 40, 20))); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBackgroundServiceLifecycle(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	settings := store.NewSettingsRepo(db)
	dir := t.TempDir()
	source := testBackgroundSource(t)
	service := NewBackgroundService(settings, dir)
	service.openImage = func() (string, error) { return source, nil }

	state, err := service.PickBackground()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(state.Path, backgroundURLPrefix) {
		t.Fatalf("unexpected path: %q", state.Path)
	}
	filename := strings.TrimPrefix(state.Path, backgroundURLPrefix)
	filePath := filepath.Join(dir, filename)
	if _, err := os.Stat(filePath); err != nil {
		t.Fatal(err)
	}

	state, err = service.SetBackgroundStyle(0.5, 12)
	if err != nil {
		t.Fatal(err)
	}
	if state.Dim != 0.5 || state.Blur != 12 {
		t.Fatalf("unexpected style: %#v", state)
	}
	if _, err := service.SetBackgroundStyle(0.9, 4); err == nil {
		t.Fatal("expected dim validation error")
	}
	if _, err := service.SetBackgroundStyle(0.2, 31); err == nil {
		t.Fatal("expected blur validation error")
	}

	state, err = service.SetPreset("/backgrounds/preset-mist.svg")
	if err != nil {
		t.Fatal(err)
	}
	if state.Path != "/backgrounds/preset-mist.svg" {
		t.Fatalf("unexpected preset path: %q", state.Path)
	}
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Fatalf("old custom background was not removed: %v", err)
	}
	if _, err := service.SetPreset("/etc/passwd"); err == nil {
		t.Fatal("expected preset validation error")
	}

	state, err = service.ClearBackground()
	if err != nil {
		t.Fatal(err)
	}
	if state.Path != "" {
		t.Fatalf("background not cleared: %#v", state)
	}
}

func TestBackgroundServicePropagatesDialogError(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	service := NewBackgroundService(store.NewSettingsRepo(db), t.TempDir())
	service.openImage = func() (string, error) {
		return "", os.ErrPermission
	}
	if _, err := service.PickBackground(); err == nil {
		t.Fatal("expected dialog error")
	}
}

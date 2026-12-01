package api

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/store"
)

func newDataServiceForTest(t *testing.T) (*DataService, app.Dirs) {
	t.Helper()
	root := t.TempDir()
	dirs := app.Dirs{
		Root:        root,
		DB:          filepath.Join(root, "ateam.db"),
		Pi:          filepath.Join(root, "pi"),
		Sessions:    filepath.Join(root, "pi", "sessions"),
		Avatars:     filepath.Join(root, "avatars"),
		Backgrounds: filepath.Join(root, "backgrounds"),
	}
	for _, directory := range []string{
		dirs.Pi, dirs.Sessions, dirs.Avatars, dirs.Backgrounds,
	} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(dirs.DB)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	service := NewDataService(dirs, db, app.NewRedactor())
	service.piVersion = func() string { return "1.2.3" }
	return service, dirs
}

func readZipEntries(t *testing.T, path string) map[string]string {
	t.Helper()
	reader, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	entries := map[string]string{}
	for _, file := range reader.File {
		opened, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(opened)
		opened.Close()
		if err != nil {
			t.Fatal(err)
		}
		entries[file.Name] = string(body)
	}
	return entries
}

func TestExportDataIncludesDatabaseAndMedia(t *testing.T) {
	service, dirs := newDataServiceForTest(t)
	if err := os.WriteFile(
		filepath.Join(dirs.Avatars, "alice.png"), []byte("avatar"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(dirs.Backgrounds, "bg-1.jpg"), []byte("bg"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(dirs.Sessions, "session.jsonl"), []byte("session"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(dirs.Root, "secrets.json"), []byte("secret"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(dirs.Root, "auth.json"), []byte("secret"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(dirs.Root, "ateam.log"), []byte("log"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "export.zip")
	service.chooseSave = func(string) (string, error) { return destination, nil }

	path, err := service.ExportData()
	if err != nil {
		t.Fatal(err)
	}
	if path != destination {
		t.Fatalf("destination = %q", path)
	}
	entries := readZipEntries(t, destination)
	for _, expected := range []string{
		"ateam.db", "avatars/alice.png", "backgrounds/bg-1.jpg",
		"pi/sessions/session.jsonl", "manifest.json",
	} {
		if _, ok := entries[expected]; !ok {
			t.Fatalf("missing zip entry %s", expected)
		}
	}
	for _, forbidden := range []string{
		"secrets.json", "auth.json", "ateam.log",
	} {
		if _, ok := entries[forbidden]; ok {
			t.Fatalf("zip should not contain %s", forbidden)
		}
	}
	if len(entries["ateam.db"]) == 0 {
		t.Fatal("database snapshot is empty")
	}
}

func TestExportDiagnosticsOmitsDatabase(t *testing.T) {
	service, dirs := newDataServiceForTest(t)
	if err := os.WriteFile(
		filepath.Join(dirs.Root, "ateam.log"), []byte("hello"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "diagnostics.zip")
	service.chooseSave = func(string) (string, error) { return destination, nil }

	path, err := service.ExportDiagnostics()
	if err != nil {
		t.Fatal(err)
	}
	entries := readZipEntries(t, path)
	if _, ok := entries["diagnostics.json"]; !ok {
		t.Fatal("missing diagnostics.json")
	}
	if _, ok := entries["logs/ateam.log"]; !ok {
		t.Fatal("missing log")
	}
	if _, ok := entries["ateam.db"]; ok {
		t.Fatal("diagnostics should not include the database")
	}
	if body := entries["diagnostics.json"]; !contains(body, `"piVersion": "1.2.3"`) {
		t.Fatalf("unexpected diagnostics: %s", body)
	}
}

func TestOpenDataDirUsesInjectedOpener(t *testing.T) {
	service, dirs := newDataServiceForTest(t)
	opened := ""
	service.openPath = func(path string) error {
		opened = path
		return nil
	}
	if err := service.OpenDataDir(); err != nil {
		t.Fatal(err)
	}
	if opened != dirs.Root {
		t.Fatalf("opened %q, want %q", opened, dirs.Root)
	}
}

func contains(value, want string) bool {
	return len(value) >= len(want) &&
		(value == want || indexOfString(value, want) >= 0)
}

func indexOfString(value, want string) int {
	for i := 0; i+len(want) <= len(value); i++ {
		if value[i:i+len(want)] == want {
			return i
		}
	}
	return -1
}

func TestExportDiagnosticsRedactsSecrets(t *testing.T) {
	service, dirs := newDataServiceForTest(t)
	const key = "sk-ant-api03-log-secret"
	service.redactor.Register(key)
	logPath := filepath.Join(dirs.Root, "ateam.log")
	if err := os.WriteFile(
		logPath, []byte(`{"msg":"request failed key=`+key+`"}`), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		logPath+".1", []byte(`{"msg":"older failure key=`+key+`"}`), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "diagnostics.zip")
	service.chooseSave = func(string) (string, error) { return destination, nil }

	if _, err := service.ExportDiagnostics(); err != nil {
		t.Fatal(err)
	}
	entries := readZipEntries(t, destination)
	for _, name := range []string{"logs/ateam.log", "logs/ateam.log.1"} {
		body, ok := entries[name]
		if !ok {
			t.Fatalf("missing zip entry %s", name)
		}
		if strings.Contains(body, key) {
			t.Fatalf("secret leaked into %s: %s", name, body)
		}
		if !strings.Contains(body, "msg") {
			t.Fatalf("non-sensitive log content lost from %s: %s", name, body)
		}
	}
}

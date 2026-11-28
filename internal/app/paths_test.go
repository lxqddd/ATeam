package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureDirsAt(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ATeam")
	dirs, err := EnsureDirsAt(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		dirs.Root,
		dirs.Pi,
		dirs.Sessions,
		dirs.Avatars,
		dirs.Backgrounds,
	} {
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			t.Fatalf("expected directory %s, got err=%v", path, err)
		}
	}
	if dirs.DB != filepath.Join(root, "ateam.db") {
		t.Fatalf("unexpected db path: %s", dirs.DB)
	}
}

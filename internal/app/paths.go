package app

import (
	"fmt"
	"os"
	"path/filepath"
)

type Dirs struct {
	Root        string
	DB          string
	Pi          string
	Sessions    string
	Avatars     string
	Backgrounds string
}

func DataDir(base string) string {
	return filepath.Join(base, "ATeam")
}

func EnsureDirs() (Dirs, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return Dirs{}, fmt.Errorf("resolve user config dir: %w", err)
	}
	return EnsureDirsAt(DataDir(base))
}

func EnsureDirsAt(root string) (Dirs, error) {
	dirs := Dirs{
		Root:        root,
		DB:          filepath.Join(root, "ateam.db"),
		Pi:          filepath.Join(root, "pi"),
		Sessions:    filepath.Join(root, "pi", "sessions"),
		Avatars:     filepath.Join(root, "avatars"),
		Backgrounds: filepath.Join(root, "backgrounds"),
	}
	for _, dir := range []string{
		dirs.Root,
		dirs.Pi,
		dirs.Sessions,
		dirs.Avatars,
		dirs.Backgrounds,
	} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return Dirs{}, fmt.Errorf("create %s: %w", dir, err)
		}
	}
	return dirs, nil
}

package media

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestImage(t *testing.T, dir string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 128, A: 255})
		}
	}
	path := filepath.Join(dir, "source.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSaveAvatar(t *testing.T) {
	source := writeTestImage(t, t.TempDir())
	dir := filepath.Join(t.TempDir(), "avatars")

	publicPath, err := SaveAvatar(dir, "agent-1", source)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(publicPath, "/media/avatars/") {
		t.Fatalf("unexpected public path: %s", publicPath)
	}
	filename := filepath.Base(publicPath)
	data, err := os.ReadFile(filepath.Join(dir, filename))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != avatarSize || decoded.Bounds().Dy() != avatarSize {
		t.Fatalf("unexpected dimensions: %v", decoded.Bounds())
	}
}

func TestSaveAvatarReplacesOldFile(t *testing.T) {
	source := writeTestImage(t, t.TempDir())
	dir := filepath.Join(t.TempDir(), "avatars")

	if _, err := SaveAvatar(dir, "agent-1", source); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveAvatar(dir, "agent-1", source); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "agent-1-*.png"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("expected one avatar file, got %v", files)
	}
	if err := DeleteAvatar(dir, "agent-1"); err != nil {
		t.Fatal(err)
	}
	files, err = filepath.Glob(filepath.Join(dir, "agent-1-*.png"))
	if err != nil || len(files) != 0 {
		t.Fatalf("avatar was not deleted: %v %v", files, err)
	}
}

func TestSaveAvatarRejectsNonImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-image.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveAvatar(t.TempDir(), "agent-1", path); err == nil {
		t.Fatal("expected decode error")
	}
}

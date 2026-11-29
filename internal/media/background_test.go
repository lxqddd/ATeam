package media

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writeBackgroundSource(t *testing.T, dir string, width, height int) string {
	t.Helper()
	path := filepath.Join(dir, "source.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 120, A: 255})
		}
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

func TestSaveBackgroundResizesAndEncodes(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()
	source := writeBackgroundSource(t, sourceDir, 3000, 1000)

	filename, err := SaveBackground(targetDir, source)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(targetDir, filename)
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, err := jpeg.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != maxBackgroundEdge {
		t.Fatalf("width = %d, want %d", img.Bounds().Dx(), maxBackgroundEdge)
	}
	if img.Bounds().Dy() != 853 {
		t.Fatalf("height = %d, want 853", img.Bounds().Dy())
	}

	if err := DeleteBackground(targetDir, filename); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("background still exists: %v", err)
	}
	if err := DeleteBackground(targetDir, "../escape.jpg"); err == nil {
		t.Fatal("expected invalid filename error")
	}
}

func TestSaveBackgroundRejectsInvalidImage(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "not-an-image.png")
	if err := os.WriteFile(source, []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveBackground(t.TempDir(), source); err == nil {
		t.Fatal("expected decode error")
	}
}

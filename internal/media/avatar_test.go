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

// writePaddedTestImage writes a valid PNG whose file size is exactly size
// bytes. Trailing zero padding after the PNG IEND chunk is ignored by the
// decoder, so the file is still a decodable image.
func writePaddedTestImage(t *testing.T, dir string, size int64) string {
	t.Helper()
	path := writeTestImage(t, dir)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() > size {
		t.Fatalf("base image is %d bytes, larger than target size %d", info.Size(), size)
	}
	if err := os.Truncate(path, size); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSaveAvatarRejectsImageAboveTwoMegabytes(t *testing.T) {
	source := writePaddedTestImage(t, t.TempDir(), 2<<20+1)
	dir := filepath.Join(t.TempDir(), "avatars")

	_, err := SaveAvatar(dir, "agent-1", source)
	if err == nil {
		t.Fatal("expected an image above 2MB to be rejected")
	}
	if !strings.Contains(err.Error(), "2MB") {
		t.Fatalf("error should state the 2MB limit: %v", err)
	}
	files, globErr := filepath.Glob(filepath.Join(dir, "agent-1-*.png"))
	if globErr != nil {
		t.Fatal(globErr)
	}
	if len(files) != 0 {
		t.Fatalf("rejected avatar left files behind: %v", files)
	}
}

func TestSaveAvatarAcceptsImageAtTwoMegabyteLimit(t *testing.T) {
	source := writePaddedTestImage(t, t.TempDir(), 2<<20)
	dir := filepath.Join(t.TempDir(), "avatars")

	if _, err := SaveAvatar(dir, "agent-1", source); err != nil {
		t.Fatalf("an image of exactly 2MB should be accepted: %v", err)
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

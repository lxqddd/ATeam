package media

import (
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const avatarSize = 256
const maxAvatarSourceBytes = 2 << 20

func SaveAvatar(dir, agentID, sourcePath string) (string, error) {
	if strings.TrimSpace(agentID) == "" {
		return "", fmt.Errorf("agent id is required")
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		return "", err
	}
	if info.Size() > maxAvatarSourceBytes {
		return "", fmt.Errorf(
			"avatar image is too large (limit %dMB)", maxAvatarSourceBytes>>20,
		)
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		return "", err
	}
	defer source.Close()

	img, _, err := image.Decode(source)
	if err != nil {
		return "", fmt.Errorf("decode avatar: %w", err)
	}

	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	size := width
	if height < size {
		size = height
	}
	if size <= 0 {
		return "", fmt.Errorf("avatar image is empty")
	}
	crop := image.Rect(
		bounds.Min.X+(width-size)/2,
		bounds.Min.Y+(height-size)/2,
		bounds.Min.X+(width-size)/2+size,
		bounds.Min.Y+(height-size)/2+size,
	)
	destination := image.NewRGBA(image.Rect(0, 0, avatarSize, avatarSize))
	draw.CatmullRom.Scale(destination, destination.Bounds(), img, crop, draw.Over, nil)

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("%s-%d.png", sanitizeFilePart(agentID), time.Now().UnixNano())
	path := filepath.Join(dir, filename)
	temp, err := os.CreateTemp(dir, "avatar-*.png")
	if err != nil {
		return "", err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o644); err != nil {
		temp.Close()
		return "", err
	}
	if err := png.Encode(temp, destination); err != nil {
		temp.Close()
		return "", err
	}
	if err := temp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tempPath, path); err != nil {
		return "", err
	}

	oldFiles, _ := filepath.Glob(filepath.Join(dir, sanitizeFilePart(agentID)+"-*.png"))
	for _, old := range oldFiles {
		if old != path {
			_ = os.Remove(old)
		}
	}
	return "/media/avatars/" + filename, nil
}

func DeleteAvatar(dir, agentID string) error {
	files, err := filepath.Glob(filepath.Join(dir, sanitizeFilePart(agentID)+"-*.png"))
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func sanitizeFilePart(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			builder.WriteRune(r)
		default:
			builder.WriteByte('-')
		}
	}
	return strings.Trim(builder.String(), "-")
}

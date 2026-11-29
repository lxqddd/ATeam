package media

import (
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const maxBackgroundSourceBytes = 10 << 20
const maxBackgroundEdge = 2560

func SaveBackground(dir, sourcePath string) (string, error) {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return "", err
	}
	if info.Size() > maxBackgroundSourceBytes {
		return "", fmt.Errorf("background image is too large")
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		return "", err
	}
	defer source.Close()

	img, _, err := image.Decode(source)
	if err != nil {
		return "", fmt.Errorf("decode background: %w", err)
	}
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return "", fmt.Errorf("background image is empty")
	}

	destination := img
	if width > maxBackgroundEdge || height > maxBackgroundEdge {
		scale := float64(maxBackgroundEdge) / float64(width)
		if other := float64(maxBackgroundEdge) / float64(height); other < scale {
			scale = other
		}
		targetWidth := int(float64(width) * scale)
		targetHeight := int(float64(height) * scale)
		if targetWidth < 1 {
			targetWidth = 1
		}
		if targetHeight < 1 {
			targetHeight = 1
		}
		resized := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
		draw.CatmullRom.Scale(
			resized, resized.Bounds(), img, bounds, draw.Over, nil,
		)
		destination = resized
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("bg-%d.jpg", time.Now().UnixNano())
	temp, err := os.CreateTemp(dir, "background-*.jpg")
	if err != nil {
		return "", err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o644); err != nil {
		temp.Close()
		return "", err
	}
	if err := jpeg.Encode(temp, destination, &jpeg.Options{Quality: 88}); err != nil {
		temp.Close()
		return "", err
	}
	if err := temp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tempPath, filepath.Join(dir, filename)); err != nil {
		return "", err
	}
	return filename, nil
}

func DeleteBackground(dir, filename string) error {
	if filename == "" || filename != filepath.Base(filename) ||
		strings.ContainsAny(filename, `/\`) ||
		!strings.HasPrefix(filename, "bg-") {
		return fmt.Errorf("invalid background file")
	}
	path := filepath.Join(dir, filename)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

package main

import (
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

// thumbSize is the longest side of a thumbnail, in pixels.
const thumbSize = 400

// ~/.cache/family-tree/thumbs
func thumbDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "family-tree", "thumbs"), nil
}

func (cfg *config) generateThumbs() {
	cfg.logger.Info("generating thumbnails", "dir", cfg.thumbPath)
	start := time.Now()
	count := 0
	seen := make(map[string]any)
	for _, person := range cfg.people {
		for _, photo := range person.Data.Photos {
			if _, ok := seen[photo]; ok {
				continue
			}
			seen[photo] = nil

			strippedPath, ok := strings.CutPrefix(photo, "/data/")
			if !ok || !filepath.IsLocal(strippedPath) {
				cfg.logger.Warn("photo path must be inside /data/", "person", person.ID, "photo", photo)
				continue
			}
			inputPath := filepath.Join(cfg.dataPath, strippedPath)
			outputPath := filepath.Join(cfg.thumbPath, strings.TrimSuffix(strippedPath, filepath.Ext(strippedPath))+".jpg")
			if err := generateThumbnail(inputPath, outputPath); err != nil {
				cfg.logger.Warn("thumbnail failed", "photo", inputPath, "err", err)
				continue
			}
			count++
		}
	}
	cfg.logger.Info("thumbnails done", "ready", count, "took", time.Since(start).Round(time.Millisecond))
}

func generateThumbnail(inputPath, outputPath string) error {
	// Skip if the thumbnail exists and isn't older than the photo.
	srcInfo, err := os.Stat(inputPath)
	if err != nil {
		return err
	}
	if dstInfo, err := os.Stat(outputPath); err == nil && !dstInfo.ModTime().Before(srcInfo.ModTime()) {
		return nil
	}

	srcFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	// Decode the original image
	srcImg, _, err := image.Decode(srcFile)
	if err != nil {
		return err
	}

	// Fit the longest side to thumbSize, keeping the aspect ratio. Never scale up.
	bounds := srcImg.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w > thumbSize || h > thumbSize {
		if w >= h {
			w, h = thumbSize, max(1, h*thumbSize/w)
		} else {
			w, h = max(1, w*thumbSize/h), thumbSize
		}
	}

	// White background (JPEG has no transparency), then scale the photo onto it
	dstImg := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dstImg, dstImg.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dstImg, dstImg.Bounds(), srcImg, bounds, draw.Over, nil)

	// Save the thumbnail as JPEG
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}
	dstFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(dstFile, dstImg, &jpeg.Options{Quality: 85}); err != nil {
		dstFile.Close()
		return err
	}
	return dstFile.Close()
}

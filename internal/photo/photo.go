// Package photo copies a picture into the repo's journal assets and shrinks it
// so a journal never carries a 12 megapixel phone photo.
package photo

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// MaxEdge is the longest side kept, in pixels.
const MaxEdge = 1600

// Attach copies src into <root>/journal/assets as <date>-<n>.<ext>, downscaling
// when needed, and returns the repo-relative path to record in the journal.
func Attach(root, date, src string) (string, error) {
	f, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer f.Close()

	img, format, err := image.Decode(f)
	if err != nil {
		return "", fmt.Errorf("not an image: %w", err)
	}

	img = shrink(img)

	dir := filepath.Join(root, "journal", "assets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	ext := "png"
	switch format {
	case "jpeg":
		ext = "jpg"
	case "gif":
		ext = "gif"
	case "webp":
		ext = "webp"
	}

	name := date + "-" + strconv.Itoa(nextIndex(dir, date)) + "." + ext
	out := filepath.Join(dir, name)

	dst, err := os.Create(out)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if ext == "jpg" {
		err = jpeg.Encode(dst, img, &jpeg.Options{Quality: 85})
	} else {
		err = png.Encode(dst, img)
	}
	if err != nil {
		return "", err
	}

	return filepath.ToSlash(filepath.Join("journal", "assets", name)), nil
}

func shrink(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	longest := w
	if h > longest {
		longest = h
	}
	if longest <= MaxEdge {
		return img
	}

	scale := float64(MaxEdge) / float64(longest)
	nw := int(float64(w)*scale + 0.5)
	nh := int(float64(h)*scale + 0.5)
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	return dst
}

// nextIndex finds the next free <date>-<n> prefix in dir.
func nextIndex(dir, date string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 1
	}
	next := 1
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, date+"-") {
			continue
		}
		rest := strings.TrimPrefix(name, date+"-")
		if i := strings.IndexByte(rest, '.'); i > 0 {
			if n, err := strconv.Atoi(rest[:i]); err == nil && n >= next {
				next = n + 1
			}
		}
	}
	return next
}

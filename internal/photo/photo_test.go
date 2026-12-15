package photo

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 40, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestAttachShrinksAndNumbers(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "big.png")
	writePNG(t, src, 2400, 1200)

	rel, err := Attach(root, "2026-12-16", src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rel, "journal/assets/2026-12-16-1") {
		t.Fatalf("unexpected path %q", rel)
	}

	f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != MaxEdge || b.Dy() != MaxEdge/2 {
		t.Fatalf("got %dx%d, want %dx%d", b.Dx(), b.Dy(), MaxEdge, MaxEdge/2)
	}

	rel2, err := Attach(root, "2026-12-16", src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rel2, "journal/assets/2026-12-16-2") {
		t.Fatalf("second attach not numbered: %q", rel2)
	}
}

func TestAttachRejectsNonImage(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(src, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Attach(root, "2026-12-16", src); err == nil {
		t.Fatal("expected an error for a text file")
	}
}

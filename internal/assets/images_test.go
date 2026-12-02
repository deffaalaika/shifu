package assets

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, 0, color.RGBA{R: 200, A: 255})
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

func TestDownscale(t *testing.T) {
	src := t.TempDir()
	out := filepath.Join(src, "web")
	writePNG(t, filepath.Join(src, "big.png"), 2000, 100)
	writePNG(t, filepath.Join(src, "small.png"), 100, 100)
	m, err := Downscale(src, out, 1280)
	if err != nil {
		t.Fatal(err)
	}
	if m["big.png"] != "assets/web/big.jpg" || m["small.png"] != "assets/web/small.png" {
		t.Fatalf("mapping = %v", m)
	}
	f, err := os.Open(filepath.Join(out, "big.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := jpeg.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 1280 || cfg.Height != 64 {
		t.Fatalf("big.jpg is %dx%d, want 1280x64", cfg.Width, cfg.Height)
	}
	if _, err := os.Stat(filepath.Join(out, "small.png")); err != nil {
		t.Fatalf("small.png not copied: %v", err)
	}
}

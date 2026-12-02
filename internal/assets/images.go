// Package assets prepares screenshots for the website.
package assets

import (
	"image"
	"image/jpeg"
	_ "image/png" // register the PNG decoder
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

// Downscale copies the images in srcDir into outDir for the website. PNG and JPEG images
// wider than maxW become JPEGs maxW wide; everything else is copied unchanged. It returns
// file name -> path relative to the project folder ("assets/web/<name>"). Outputs newer
// than their source are reused.
func Downscale(srcDir, outDir string, maxW int) (map[string]string, error) {
	out := map[string]string{}
	entries, err := os.ReadDir(srcDir)
	if os.IsNotExist(err) {
		return out, nil
	} else if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		src := filepath.Join(srcDir, name)
		ext := strings.ToLower(filepath.Ext(name))
		target := name
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" {
			w, err := width(src)
			if err == nil && w > maxW {
				target = strings.TrimSuffix(name, filepath.Ext(name)) + ".jpg"
				dst := filepath.Join(outDir, target)
				if !fresh(src, dst) {
					if err := resize(src, dst, maxW); err != nil {
						return nil, err
					}
				}
				out[name] = "assets/web/" + target
				continue
			}
		}
		dst := filepath.Join(outDir, target)
		if !fresh(src, dst) {
			if err := copyFile(src, dst); err != nil {
				return nil, err
			}
		}
		out[name] = "assets/web/" + target
	}
	return out, nil
}

func width(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	return cfg.Width, err
}

func fresh(src, dst string) bool {
	s, err1 := os.Stat(src)
	d, err2 := os.Stat(dst)
	return err1 == nil && err2 == nil && !d.ModTime().Before(s.ModTime())
}

func resize(src, dst string, maxW int) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	b := img.Bounds()
	h := b.Dy() * maxW / b.Dx()
	if h < 1 {
		h = 1
	}
	scaled := image.NewRGBA(image.Rect(0, 0, maxW, h))
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), img, b, draw.Over, nil)
	o, err := os.Create(dst)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(o, scaled, &jpeg.Options{Quality: 80}); err != nil {
		o.Close()
		return err
	}
	return o.Close()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	o, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(o, in); err != nil {
		o.Close()
		return err
	}
	return o.Close()
}

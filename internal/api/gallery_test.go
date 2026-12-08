package api

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/disintegration/imaging"
)

func TestGalleryFilePathRejectsTraversal(t *testing.T) {
	directory := t.TempDir()
	valid, err := galleryFilePath(directory, "photo.jpg")
	if err != nil {
		t.Fatalf("galleryFilePath() valid error = %v", err)
	}
	if valid != filepath.Join(directory, "photo.jpg") {
		t.Fatalf("galleryFilePath() = %q", valid)
	}

	for _, name := range []string{"../photo.jpg", `..\photo.jpg`, "folder/photo.jpg", "photo.gif", ""} {
		if _, err := galleryFilePath(directory, name); err == nil {
			t.Fatalf("galleryFilePath() accepted %q", name)
		}
	}
}

func TestSaveOptimizedGalleryImageResizesJPEG(t *testing.T) {
	directory := t.TempDir()
	source := image.NewNRGBA(image.Rect(0, 0, 3000, 1200))
	for y := 0; y < source.Bounds().Dy(); y++ {
		for x := 0; x < source.Bounds().Dx(); x++ {
			source.SetNRGBA(x, y, color.NRGBA{R: uint8(x % 255), G: uint8(y % 255), B: 120, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, source, &jpeg.Options{Quality: 96}); err != nil {
		t.Fatalf("jpeg.Encode() error = %v", err)
	}

	name, err := saveOptimizedGalleryImage(bytes.NewReader(encoded.Bytes()), directory, "Моя фотография.jpeg")
	if err != nil {
		t.Fatalf("saveOptimizedGalleryImage() error = %v", err)
	}
	if filepath.Ext(name) != ".webp" {
		t.Fatalf("saved extension = %q", filepath.Ext(name))
	}
	file, err := os.Open(filepath.Join(directory, name))
	if err != nil {
		t.Fatalf("open saved image: %v", err)
	}
	defer file.Close()
	config, format, err := image.DecodeConfig(file)
	if err != nil {
		t.Fatalf("DecodeConfig() error = %v", err)
	}
	if format != "webp" || config.Width != galleryMaxDimension || config.Height != 819 {
		t.Fatalf("saved image = %s %dx%d", format, config.Width, config.Height)
	}
	saved, _ := os.ReadFile(filepath.Join(directory, name))
	t.Logf("JPEG %d bytes -> WebP %d bytes", encoded.Len(), len(saved))
	if len(saved) >= encoded.Len() {
		t.Fatal("photo was not compressed")
	}
	before, _, _ := image.Decode(bytes.NewReader(encoded.Bytes()))
	reference := imaging.Fit(before, galleryMaxDimension, galleryMaxDimension, imaging.Lanczos)
	after, _, err := image.Decode(bytes.NewReader(saved))
	if err != nil {
		t.Fatal(err)
	}
	var squared, lumaSquared float64
	for y := 0; y < reference.Bounds().Dy(); y++ {
		for x := 0; x < reference.Bounds().Dx(); x++ {
			a := color.NRGBAModel.Convert(reference.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(after.At(x, y)).(color.NRGBA)
			for _, d := range []float64{float64(a.R) - float64(b.R), float64(a.G) - float64(b.G), float64(a.B) - float64(b.B)} {
				squared += d * d
			}
			luma := .299*(float64(a.R)-float64(b.R)) + .587*(float64(a.G)-float64(b.G)) + .114*(float64(a.B)-float64(b.B))
			lumaSquared += luma * luma
		}
	}
	psnr := 10 * math.Log10(255*255/(squared/float64(reference.Bounds().Dx()*reference.Bounds().Dy()*3)))
	lumaPSNR := 10 * math.Log10(255*255/(lumaSquared/float64(reference.Bounds().Dx()*reference.Bounds().Dy())))
	t.Logf("resized reference vs WebP: RGB %.1f dB, luma %.1f dB PSNR", psnr, lumaPSNR)
	// This chroma-heavy sawtooth fixture stresses lossy 4:2:0 colour sampling.
	if psnr < 28 || lumaPSNR < 30 {
		t.Fatalf("unexpected quality regression: RGB %.1f / luma %.1f dB", psnr, lumaPSNR)
	}
}

func galleryTestJPEG(t *testing.T, orientation byte) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 120, 80))
	colors := []color.NRGBA{{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 0, 255}}
	for y := 0; y < 80; y++ {
		for x := 0; x < 120; x++ {
			index := 0
			if x >= 60 {
				index++
			}
			if y >= 40 {
				index += 2
			}
			img.SetNRGBA(x, y, colors[index])
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 98}); err != nil {
		t.Fatal(err)
	}
	if orientation == 0 {
		return b.Bytes()
	}
	exif := []byte{0xff, 0xe1, 0, 34, 'E', 'x', 'i', 'f', 0, 0, 'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 1, 3, 0, 1, 0, 0, 0, orientation, 0, 0, 0, 0, 0, 0, 0}
	return append(append(append([]byte{}, b.Bytes()[:2]...), exif...), b.Bytes()[2:]...)
}

func TestGalleryEXIFOrientations(t *testing.T) {
	// Corner order: top-left, top-right, bottom-left, bottom-right.
	want := [8][4]int{{0, 1, 2, 3}, {1, 0, 3, 2}, {3, 2, 1, 0}, {2, 3, 0, 1}, {0, 2, 1, 3}, {2, 0, 3, 1}, {3, 1, 2, 0}, {1, 3, 0, 2}}
	colors := []color.NRGBA{{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 0, 255}}
	for orientation := 1; orientation <= 8; orientation++ {
		t.Run(string(rune('0'+orientation)), func(t *testing.T) {
			dir := t.TempDir()
			name, err := saveOptimizedGalleryImage(bytes.NewReader(galleryTestJPEG(t, byte(orientation))), dir, "phone.jpg")
			if err != nil {
				t.Fatal(err)
			}
			data, _ := os.ReadFile(filepath.Join(dir, name))
			if bytes.Contains(data, []byte("Exif")) {
				t.Fatal("orientation metadata retained")
			}
			img, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			w, h := 120, 80
			if orientation >= 5 {
				w, h = h, w
			}
			if img.Bounds().Dx() != w || img.Bounds().Dy() != h {
				t.Fatalf("dimensions %v", img.Bounds())
			}
			points := [][2]int{{10, 10}, {w - 11, 10}, {10, h - 11}, {w - 11, h - 11}}
			for i, p := range points {
				got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
				expected := colors[want[orientation-1][i]]
				if math.Abs(float64(got.R)-float64(expected.R))+math.Abs(float64(got.G)-float64(expected.G))+math.Abs(float64(got.B)-float64(expected.B)) > 60 {
					t.Errorf("corner %d: %v want %v", i, got, expected)
				}
			}
		})
	}
}

func TestGalleryEditAndOptimize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "old.jpg")
	if err := os.WriteFile(path, galleryTestJPEG(t, 0), 0644); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	name, err := editGalleryImage(dir, "old.jpg", galleryRevision(info), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, name))
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != "jpeg" || config.Width != 80 || config.Height != 120 {
		t.Fatalf("rotation: %s %+v %v", format, config, err)
	}
	if _, err = editGalleryImage(dir, name, galleryRevision(info), 1, false); err == nil {
		t.Fatal("stale edit accepted")
	}
	info, _ = os.Stat(filepath.Join(dir, name))
	name, err = editGalleryImage(dir, name, galleryRevision(info), -1, true)
	if err != nil {
		t.Fatal(err)
	}
	if name != "old.webp" {
		t.Fatal(name)
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("old JPEG was not replaced")
	}
	data, _ = os.ReadFile(filepath.Join(dir, name))
	config, format, err = image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != "webp" || config.Width != 120 || config.Height != 80 {
		t.Fatalf("optimization: %s %+v %v", format, config, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("extra files left in gallery: %v", entries)
	}
	if _, err = editGalleryImage(dir, "../old.webp", "any", 1, true); err == nil {
		t.Fatal("traversal accepted")
	}
}

func TestGalleryTransparencyAndInvalidInput(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	source.SetNRGBA(10, 10, color.NRGBA{255, 0, 0, 128})
	var b bytes.Buffer
	if err := png.Encode(&b, source); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	name, err := saveOptimizedGalleryImage(&b, dir, "alpha.png")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, name))
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, a := img.At(0, 0).RGBA()
	if a != 0 {
		t.Fatal("transparency lost")
	}
	_, _, _, a = img.At(10, 10).RGBA()
	if a < 32000 || a > 34000 {
		t.Fatalf("alpha %d", a)
	}
	for _, data := range [][]byte{nil, []byte("not an image"), []byte("GIF89a")} {
		if _, err := saveOptimizedGalleryImage(bytes.NewReader(data), dir, "bad.jpg"); err == nil {
			t.Fatal("bad input accepted")
		}
	}
}

func TestSanitizeGalleryBaseName(t *testing.T) {
	if got := sanitizeGalleryBaseName("../Летний объект 2026.jpg"); got != "Летний-объект-2026" {
		t.Fatalf("sanitizeGalleryBaseName() = %q", got)
	}
}

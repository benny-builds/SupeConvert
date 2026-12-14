package engine

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsSVG(t *testing.T) {
	if !IsSVG("icon.svg") || !IsSVG("ICON.SVG") {
		t.Fatal("expected .svg and .SVG to be detected as SVG")
	}
	if IsSVG("photo.png") {
		t.Fatal("expected .png not to be detected as SVG")
	}
}

func TestDecodeSVG(t *testing.T) {
	dir := t.TempDir()
	svgPath := filepath.Join(dir, "test.svg")
	svgContent := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 50"><rect width="100" height="50" fill="#ff0000"/></svg>`
	if err := os.WriteFile(svgPath, []byte(svgContent), 0644); err != nil {
		t.Fatal(err)
	}

	img, err := DecodeSVG(svgPath, 0, 0)
	if err != nil {
		t.Fatalf("DecodeSVG failed: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != 100 || b.Dy() != 50 {
		t.Fatalf("expected 100x50, got %dx%d", b.Dx(), b.Dy())
	}

	scaled, err := DecodeSVG(svgPath, 200, 200)
	if err != nil {
		t.Fatalf("DecodeSVG scaled failed: %v", err)
	}
	sb := scaled.Bounds()
	if sb.Dx() != 200 || sb.Dy() != 100 {
		t.Fatalf("expected 200x100, got %dx%d", sb.Dx(), sb.Dy())
	}
}

func TestEncodeSVG(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "out.svg")

	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})

	if err := EncodeSVG(img, outPath); err != nil {
		t.Fatalf("EncodeSVG failed: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, `<svg xmlns="http://www.w3.org/2000/svg"`) || !strings.Contains(s, `data:image/png;base64,`) {
		t.Fatalf("unexpected SVG output: %s", s)
	}
}

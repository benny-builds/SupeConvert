package engine

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// IsSVG reports whether the file path has an .svg extension.
func IsSVG(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".svg")
}

// DecodeSVG rasterizes an SVG file into an RGBA image.
// If maxW or maxH is <= 0, the SVG's own ViewBox dimensions are used (defaulting to 512x512).
func DecodeSVG(path string, maxW, maxH int) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open svg: %w", err)
	}
	defer f.Close()

	icon, err := oksvg.ReadIconStream(f)
	if err != nil {
		return nil, fmt.Errorf("parse svg: %w", err)
	}

	vbW := icon.ViewBox.W
	vbH := icon.ViewBox.H
	if vbW <= 0 {
		vbW = 512
	}
	if vbH <= 0 {
		vbH = 512
	}

	w := int(math.Round(vbW))
	h := int(math.Round(vbH))
	if maxW > 0 && maxH > 0 {
		scale := math.Min(float64(maxW)/vbW, float64(maxH)/vbH)
		if scale > 0 {
			w = int(math.Max(1, math.Round(vbW*scale)))
			h = int(math.Max(1, math.Round(vbH*scale)))
		}
	}

	icon.SetTarget(0, 0, float64(w), float64(h))
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, rgba, rgba.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)
	icon.Draw(raster, 1.0)

	return rgba, nil
}

// EncodeSVG writes an image to an SVG file by embedding a base64-encoded PNG.
func EncodeSVG(img image.Image, outputPath string) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return fmt.Errorf("encode png for svg: %w", err)
	}

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())

	svg := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d"><image width="%d" height="%d" href="data:image/png;base64,%s"/></svg>`,
		w, h, w, h, w, h, encoded,
	)

	if err := os.WriteFile(outputPath, []byte(svg), 0644); err != nil {
		return fmt.Errorf("write svg: %w", err)
	}
	return nil
}

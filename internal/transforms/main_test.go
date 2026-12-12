package transforms

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func encodeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 120, G: 200, B: 80, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("failed to encode test png: %v", err)
	}
	return buf.Bytes()
}

func TestOpenImageFromReaderAndWriteTransformed(t *testing.T) {
	pngBytes := encodeTestPNG(t, 16, 12)

	img, err := OpenImageFromReader(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("OpenImageFromReader failed: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	tr := NewTransformer(logger)

	var out bytes.Buffer
	spec := &TransformSpec{
		Format: &FormatSpec{Format: "png", Quality: 75},
		Resize: &ResizeImageSpec{Width: 8, Height: 6},
	}

	res, err := tr.WriteTransformed(context.Background(), img, spec, &out)
	if err != nil {
		t.Fatalf("WriteTransformed failed: %v", err)
	}

	if res.Width != 8 || res.Height != 6 {
		t.Fatalf("expected dimensions 8x6, got %dx%d", res.Width, res.Height)
	}
	if res.BytesWritten != int64(out.Len()) || res.BytesWritten == 0 {
		t.Fatalf("expected BytesWritten=%d (>0), got %d", out.Len(), res.BytesWritten)
	}
}

func TestOpenImageRejectsOversizedHeaderBeforeDecoding(t *testing.T) {
	encoded := encodeTestPNG(t, maxImageDimension+1, 1)
	// Keep the PNG signature and IHDR but omit all pixel data.
	const pngHeaderSize = 33
	input := io.LimitReader(bytes.NewReader(encoded), pngHeaderSize)
	if _, err := OpenImageFromReader(input); err == nil || !strings.Contains(err.Error(), "16385x1 exceed limits") {
		t.Fatalf("expected a dimension limit error from the header, got %v", err)
	}
	if err := ValidateImageDimensions(8000, 8000); err == nil {
		t.Fatal("expected a pixel-count limit error")
	}
}

func TestProcessImageRotationClockwise(t *testing.T) {
	img := image.NewGray(image.Rect(10, 20, 13, 22))
	copy(img.Pix, []byte{1, 2, 3, 4, 5, 6})

	for _, tc := range []struct {
		angle  int
		size   image.Point
		pixels []byte
	}{
		{90, image.Pt(2, 3), []byte{4, 1, 5, 2, 6, 3}},
		{180, image.Pt(3, 2), []byte{6, 5, 4, 3, 2, 1}},
		{270, image.Pt(2, 3), []byte{3, 6, 2, 5, 1, 4}},
	} {
		out := ProcessImageRotation(img, &RotateSpec{AngleOfRotation: tc.angle})
		if got := out.Bounds().Size(); got != tc.size {
			t.Fatalf("rotation %d: got size %v, want %v", tc.angle, got, tc.size)
		}
		for i, want := range tc.pixels {
			r, _, _, _ := out.At(i%tc.size.X, i/tc.size.X).RGBA()
			if got := uint8(r >> 8); got != want {
				t.Errorf("rotation %d: pixel %d = %d, want %d", tc.angle, i, got, want)
			}
		}
	}
}

func TestProcessImageResizeAveragesSourceArea(t *testing.T) {
	img := image.NewRGBA(image.Rect(10, 20, 26, 21))
	for x := 10; x < 14; x++ {
		img.SetRGBA(x, 20, color.RGBA{R: 255, A: 255})
	}
	out := ProcessImageResize(img, &ResizeImageSpec{Width: 1, Height: 2})
	for y := range 2 {
		got := color.RGBAModel.Convert(out.At(0, y)).(color.RGBA)
		if want := (color.RGBA{R: 64, A: 64}); got != want {
			t.Errorf("pixel at (0,%d) = %v, want %v", y, got, want)
		}
	}
}

func TestProcessImageOrientation_NoBoundaryCorruption(t *testing.T) {
	// 3x2 image with distinct opaque corner colors
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	topLeft := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	topRight := color.RGBA{R: 0, G: 255, B: 0, A: 255}
	bottomLeft := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	bottomRight := color.RGBA{R: 255, G: 255, B: 0, A: 255}
	midTop := color.RGBA{R: 100, G: 100, B: 100, A: 255}
	midBot := color.RGBA{R: 200, G: 200, B: 200, A: 255}

	img.SetRGBA(0, 0, topLeft)
	img.SetRGBA(1, 0, midTop)
	img.SetRGBA(2, 0, topRight)
	img.SetRGBA(0, 1, bottomLeft)
	img.SetRGBA(1, 1, midBot)
	img.SetRGBA(2, 1, bottomRight)

	tests := []struct {
		angle  int
		wantTL color.RGBA
		wantTR color.RGBA
		wantBL color.RGBA
		wantBR color.RGBA
	}{
		{angle: 0, wantTL: topRight, wantTR: topLeft, wantBL: bottomRight, wantBR: bottomLeft},
		{angle: 180, wantTL: topRight, wantTR: topLeft, wantBL: bottomRight, wantBR: bottomLeft},
		{angle: 90, wantTL: bottomLeft, wantTR: bottomRight, wantBL: topLeft, wantBR: topRight},
		{angle: 45, wantTL: bottomRight, wantTR: bottomLeft, wantBL: topRight, wantBR: topLeft},
		{angle: 135, wantTL: bottomRight, wantTR: bottomLeft, wantBL: topRight, wantBR: topLeft},
	}

	for _, tc := range tests {
		out := ProcessImageOrientation(img, &FlipSpec{AngleofAxis: tc.angle})
		rgba := out.(*image.RGBA)

		// Verify no pixel has alpha == 0 (boundary off-by-one corruption)
		for y := 0; y < 2; y++ {
			for x := 0; x < 3; x++ {
				if rgba.RGBAAt(x, y).A == 0 {
					t.Fatalf("angle %d: pixel (%d,%d) has alpha=0 (boundary corruption)", tc.angle, x, y)
				}
			}
		}

		if got := rgba.RGBAAt(0, 0); got != tc.wantTL {
			t.Errorf("angle %d: TL got %+v, want %+v", tc.angle, got, tc.wantTL)
		}
		if got := rgba.RGBAAt(2, 0); got != tc.wantTR {
			t.Errorf("angle %d: TR got %+v, want %+v", tc.angle, got, tc.wantTR)
		}
		if got := rgba.RGBAAt(0, 1); got != tc.wantBL {
			t.Errorf("angle %d: BL got %+v, want %+v", tc.angle, got, tc.wantBL)
		}
		if got := rgba.RGBAAt(2, 1); got != tc.wantBR {
			t.Errorf("angle %d: BR got %+v, want %+v", tc.angle, got, tc.wantBR)
		}
	}
}

package transforms

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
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

package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 10, G: 20, B: 30, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("failed to encode png: %v", err)
	}
	return buf.Bytes()
}

func TestRunCLI_StdinStdoutStreaming(t *testing.T) {
	var logBuf bytes.Buffer
	Logger = slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	inBytes := makeTestPNG(t, 20, 10)
	var stdout bytes.Buffer

	opts := &ForgeOptions{
		Output:  "-",
		Format:  "png",
		Quality: 80,
		Resize:  "10x5",
		Crop:    "none",
		Filter:  "none",
		Flip:    -1,
	}

	err := runCLI(context.Background(), "-", opts, bytes.NewReader(inBytes), &stdout)
	if err != nil {
		t.Fatalf("runCLI failed: %v", err)
	}

	decoded, _, err := image.Decode(&stdout)
	if err != nil {
		t.Fatalf("failed to decode stdout image: %v", err)
	}
	if decoded.Bounds().Dx() != 10 || decoded.Bounds().Dy() != 5 {
		t.Fatalf("expected 10x5 output image, got %dx%d", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}

	logOutput := logBuf.String()
	for _, want := range []string{"image transformed successfully", "output=stdout", "width=10", "height=5", "size_bytes="} {
		if !strings.Contains(logOutput, want) {
			t.Errorf("expected summary log to contain %q, got %q", want, logOutput)
		}
	}
}

func TestRunCLI_FileOutputAndQuiet(t *testing.T) {
	tmpDir := t.TempDir()
	inPath := filepath.Join(tmpDir, "in.png")
	outPath := filepath.Join(tmpDir, "out.webp")

	if err := os.WriteFile(inPath, makeTestPNG(t, 12, 12), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	var logBuf bytes.Buffer
	Logger = slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelError}))

	opts := &ForgeOptions{
		Output:  outPath,
		Format:  "webp",
		Quality: 75,
		Resize:  "none",
		Crop:    "none",
		Filter:  "none",
		Flip:    -1,
		Quiet:   true,
	}

	if err := runCLI(context.Background(), inPath, opts, nil, nil); err != nil {
		t.Fatalf("runCLI failed: %v", err)
	}

	info, err := os.Stat(outPath)
	if err != nil {
		t.Fatalf("expected output file %s to exist: %v", outPath, err)
	}
	if info.Size() == 0 {
		t.Fatalf("expected non-empty output file")
	}
	if logBuf.Len() != 0 {
		t.Fatalf("expected no log output in quiet mode, got %q", logBuf.String())
	}
}

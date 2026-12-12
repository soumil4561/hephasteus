package main

import (
	"bytes"
	"context"
	"errors"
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

func TestCLI_RotateAndCropSyntax(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "input.png")
	output := filepath.Join(dir, "output.png")
	writeBatchFixture(t, source, makeTestPNG(t, 4, 2))

	for _, crop := range []string{"2x3+0+1", "2x3,0,1", "2x3,0+1"} {
		t.Run(crop, func(t *testing.T) {
			args := []string{"hephaestus", "--rotate", "90", "--crop", crop, "-o", output, source}
			err := newCommand().Run(context.Background(), commandArgs(args))
			if crop == "2x3,0+1" {
				if !errors.Is(err, ErrCropSpecInvalid) {
					t.Fatalf("expected invalid crop spec, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds().Size() != image.Pt(2, 3) {
				t.Errorf("output bounds = %v, want 2x3", img.Bounds())
			}
			if _, _, _, a := img.At(0, 2).RGBA(); a == 0 {
				t.Error("expected crop coordinates to apply to the rotated image")
			}
		})
	}

	args := []string{"hephaestus", "--rotate", "45", "-o", output, source}
	if err := newCommand().Run(context.Background(), commandArgs(args)); !errors.Is(err, ErrRotateSpecInvalid) {
		t.Fatalf("expected invalid rotate spec, got %v", err)
	}
}

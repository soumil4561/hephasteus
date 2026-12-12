package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBatchContinuesAfterFailedInputs(t *testing.T) {
	dir := t.TempDir()
	inputDir := filepath.Join(dir, "inputs")
	first := filepath.Join(inputDir, "first photo.png")
	second := filepath.Join(dir, "second.png")
	broken := filepath.Join(inputDir, "broken.png")
	output := filepath.Join(dir, "output.with.extension")
	png := makeTestPNG(t, 12, 8)
	writeBatchFixture(t, first, png)
	writeBatchFixture(t, second, png)
	writeBatchFixture(t, broken, []byte("invalid image"))

	args := []string{
		"hephaestus", filepath.Join(inputDir, "*.png"), second, filepath.Join(dir, "missing-*.png"),
		"-j", "1", "-o", output + string(os.PathSeparator), "-f", "jpeg", "--resize", "6x4",
	}
	err := newCommand().Run(context.Background(), commandArgs(args))
	if err == nil || err.Error() != "2 input(s) failed" {
		t.Fatalf("expected two failures, got %v", err)
	}
	for _, name := range []string{"first photo.jpeg", "second.jpeg"} {
		file, err := os.Open(filepath.Join(output, name))
		if err != nil {
			t.Fatal(err)
		}
		decoded, format, err := image.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if format != "jpeg" || decoded.Bounds().Size() != image.Pt(6, 4) {
			t.Errorf("%s decoded as %s with bounds %v", name, format, decoded.Bounds())
		}
	}
	if _, err := os.Stat(filepath.Join(output, "broken.jpeg")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected no output for the broken image, got %v", err)
	}
}

func TestBatchRejectsCollisionsAndProtectsInputs(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "out")
	first := filepath.Join(dir, "a", "logo.png")
	second := filepath.Join(dir, "b", "logo.jpg")
	source := filepath.Join(output, "source.png")
	good := filepath.Join(dir, "good.png")
	png := makeTestPNG(t, 12, 8)
	for _, path := range []string{first, second, source, good} {
		writeBatchFixture(t, path, png)
	}

	args := []string{"hephaestus", "-o", output, "-f", "png", "-j", "2", first, second, source, good}
	err := newCommand().Run(context.Background(), commandArgs(args))
	if err == nil || err.Error() != "3 input(s) failed" {
		t.Fatalf("expected three rejected inputs, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(output, "logo.png")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected no output for the collision, got %v", err)
	}
	if contents, err := os.ReadFile(source); err != nil || string(contents) != string(png) {
		t.Errorf("source image was changed, read error %v", err)
	}
	if _, err := os.Stat(filepath.Join(output, "good.png")); err != nil {
		t.Errorf("expected output for the unrelated input, got %v", err)
	}
}

func TestBatchRetainsInputsAfterStdinDash(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.png")
	output := filepath.Join(dir, "out")
	writeBatchFixture(t, source, makeTestPNG(t, 12, 8))

	args := []string{"hephaestus", "-f", "png", "-", source, "-j", "20", "-o", output + string(os.PathSeparator)}
	err := newCommand().Run(context.Background(), commandArgs(args))
	if err == nil || err.Error() != "1 input(s) failed" {
		t.Fatalf("expected stdin to fail in directory mode, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(output, "source.png")); err != nil {
		t.Errorf("expected output for the input after stdin, got %v", err)
	}
}

func TestFolderBatchMirrorsPathsAndAppliesOverrides(t *testing.T) {
	t.Setenv("HS_QUALITY_DEFAULT", "invalid transform environment default")
	dir := t.TempDir()
	source := filepath.Join(dir, "assets")
	output := filepath.Join(dir, "public", "images")
	config := filepath.Join(dir, "images.json")
	png := makeTestPNG(t, 12, 8)
	for _, path := range []string{"projects/a/cover.png", "projects/b/cover.png", "hero.png"} {
		writeBatchFixture(t, filepath.Join(source, path), png)
	}
	writeBatchFixture(t, filepath.Join(source, "README.txt"), []byte("ignored"))
	writeBatchFixture(t, config, []byte(`{
		"defaults": {"format": "png", "resize": "6x4"},
		"overrides": {"hero.png": {"format": "jpeg", "resize": "none", "rotate": 90}}
	}`))

	args := []string{"hephaestus", "batch", "--input-dir", source, "--output-dir", output, "--config", config, "-j", "20"}
	if err := newCommand().Run(context.Background(), commandArgs(args)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path   string
		format string
		size   image.Point
	}{
		{"projects/a/cover.png", "png", image.Pt(6, 4)},
		{"projects/b/cover.png", "png", image.Pt(6, 4)},
		{"hero.jpeg", "jpeg", image.Pt(8, 12)},
	} {
		data, err := os.ReadFile(filepath.Join(output, tc.path))
		if err != nil {
			t.Fatal(err)
		}
		img, format, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if format != tc.format || img.Bounds().Size() != tc.size {
			t.Errorf("%s decoded as %s with bounds %v", tc.path, format, img.Bounds())
		}
	}
	if _, err := os.Stat(filepath.Join(output, "README.webp")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("non-image file was processed: %v", err)
	}
}

func TestFolderBatchValidatesConfigAndCollisionsBeforeWriting(t *testing.T) {
	for _, tc := range []struct {
		name       string
		config     string
		secondFile string
		wantErr    string
	}{
		{"unmatched override", `{"overrides":{"missing.png":{"quality":90}}}`, "", "missing.png"},
		{"invalid key", `{"defaults":{"quailty":90}}`, "", "quailty"},
		{"invalid transform", `{"overrides":{"hero.png":{"quality":0}}}`, "", "hero.png"},
		{"output collision", `{}`, "hero.jpg", "output paths collide"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "assets")
			output := filepath.Join(dir, "public")
			config := filepath.Join(dir, "images.json")
			png := makeTestPNG(t, 12, 8)
			writeBatchFixture(t, filepath.Join(source, "hero.png"), png)
			if tc.secondFile != "" {
				writeBatchFixture(t, filepath.Join(source, tc.secondFile), png)
			}
			writeBatchFixture(t, config, []byte(tc.config))
			args := []string{"hephaestus", "batch", "--input-dir", source, "--output-dir", output, "--config", config}
			err := newCommand().Run(context.Background(), commandArgs(args))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tc.wantErr, err)
			}
			if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("expected no output directory, got %v", err)
			}
		})
	}
}

func writeBatchFixture(t *testing.T, path string, contents []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, contents, 0644); err != nil {
		t.Fatal(err)
	}
}

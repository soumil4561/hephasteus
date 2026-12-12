package main

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestInfoReadsSingleFileAndStdin(t *testing.T) {
	t.Setenv("HS_QUALITY_DEFAULT", "invalid transform default")
	png := makeTestPNG(t, 12, 8)
	path := filepath.Join(t.TempDir(), "source photo.png")
	writeBatchFixture(t, path, png)

	for _, input := range []string{path, "-"} {
		t.Run(filepath.Base(input), func(t *testing.T) {
			cmd := newCommand()
			var stdout, stderr bytes.Buffer
			cmd.Reader = bytes.NewReader(png)
			cmd.Writer, cmd.ErrWriter = &stdout, &stderr
			if err := cmd.Run(context.Background(), commandArgs([]string{"hephaestus", "info", input})); err != nil {
				t.Fatalf("info returned %v\n%s", err, &stderr)
			}
			want := fmt.Sprintf("%q\t12x8\tpng\tRGBA\n", input)
			if stdout.String() != want || stderr.Len() != 0 {
				t.Fatalf("stdout = %q, want %q; stderr = %q", stdout.String(), want, stderr.String())
			}
		})
	}
}

func TestInfoBatchReportsEachFailedInputAndContinues(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.png")
	first := filepath.Join(dir, "first.png")
	second := filepath.Join(dir, "second.png")
	missing := filepath.Join(dir, "missing-*.png")
	writeBatchFixture(t, bad, []byte("invalid image"))
	writeBatchFixture(t, first, makeTestPNG(t, 12, 8))
	writeBatchFixture(t, second, makeTestPNG(t, 6, 4))

	cmd := newCommand()
	var stdout, stderr bytes.Buffer
	cmd.Writer, cmd.ErrWriter = &stdout, &stderr
	args := []string{"hephaestus", "info", filepath.Join(dir, "*.png"), missing}
	err := cmd.Run(context.Background(), commandArgs(args))
	if err == nil || err.Error() != "2 input(s) failed" {
		t.Fatalf("expected two failures, got %v", err)
	}
	want := fmt.Sprintf("%q\t12x8\tpng\tRGBA\n%q\t6x4\tpng\tRGBA\n", first, second)
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	for _, input := range []string{bad, missing} {
		if !strings.Contains(stderr.String(), input) {
			t.Errorf("stderr = %q, want a diagnostic for %q", stderr.String(), input)
		}
	}
}

func TestInfoRejectsTransformFlagsAndMixedStdin(t *testing.T) {
	for _, args := range [][]string{
		{"info", "--resize", "4x3", "source.png"},
		{"--format", "jpeg", "info", "source.png"},
		{"info", "-o", "out.png", "source.png"},
		{"info", "-", "source.png"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			cmd := newCommand()
			var stdout, stderr bytes.Buffer
			cmd.Writer, cmd.ErrWriter = &stdout, &stderr
			if err := cmd.Run(context.Background(), commandArgs(append([]string{"hephaestus"}, args...))); err == nil {
				t.Fatal("expected usage error")
			}
			if stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
			}
		})
	}
}

package main

import (
	"context"
	"errors"
	"fmt"
	"hephaestus/internal/transforms"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type imageJob struct {
	input        string
	output       string
	stagedOutput string
}

func runInputs(ctx context.Context, inputs []string, options *ForgeOptions, stdin io.Reader, stdout io.Writer) error {
	if len(inputs) == 0 {
		Logger.ErrorContext(ctx, "input image path or glob is required")
		return ErrNoInputImage
	}
	if options.Jobs < 1 {
		err := errors.New("--jobs must be at least 1")
		Logger.ErrorContext(ctx, err.Error())
		return err
	}

	paths, failed := expandInputs(ctx, Logger, inputs)
	if len(paths) == 0 {
		return reportBatch(ctx, 0, failed)
	}

	output := options.Output
	if !isDirectoryOutput(output) {
		if len(inputs) == 1 && len(paths) == 1 {
			return runCLI(ctx, paths[0], options, stdin, stdout)
		}
		err := errors.New("multiple inputs require an output directory; use -o DIR/ to create one")
		Logger.ErrorContext(ctx, err.Error(), "output", output)
		return err
	}

	spec, err := parseTransformSpecs(ctx, options, "")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(output, 0755); err != nil {
		Logger.ErrorContext(ctx, "creating output directory failed", "output", output, "error", err)
		return err
	}
	output, err = absoluteLocation(output)
	if err != nil {
		Logger.ErrorContext(ctx, "resolving output directory failed", "output", options.Output, "error", err)
		return err
	}

	jobs, rejected := planJobs(ctx, paths, output, spec.Format.Format)
	if len(jobs) == 0 {
		return reportBatch(ctx, 0, failed+rejected)
	}
	stagingDir, err := os.MkdirTemp(output, ".hephaestus-*")
	if err != nil {
		Logger.ErrorContext(ctx, "creating temporary output directory failed", "output", output, "error", err)
		return err
	}
	defer os.RemoveAll(stagingDir)

	succeeded := runJobs(ctx, jobs, spec, stagingDir, options.Jobs)
	return reportBatch(ctx, succeeded, failed+rejected+len(jobs)-succeeded)
}

func isDirectoryOutput(output string) bool {
	if output == "-" {
		return false
	}
	if strings.HasSuffix(output, string(os.PathSeparator)) {
		return true
	}
	info, err := os.Stat(output)
	return err == nil && info.IsDir()
}

func expandInputs(ctx context.Context, log *slog.Logger, inputs []string) ([]string, int) {
	var paths []string
	failed := 0
	for _, input := range inputs {
		if !strings.ContainsAny(input, "*?[") {
			paths = append(paths, input)
			continue
		}
		if _, err := os.Lstat(input); err == nil {
			paths = append(paths, input)
			continue
		}
		matches, err := filepath.Glob(input)
		if err != nil || len(matches) == 0 {
			if err == nil {
				err = errors.New("no matching paths")
			}
			log.ErrorContext(ctx, "expanding input glob failed", "input", input, "error", err)
			failed++
			continue
		}
		paths = append(paths, matches...)
	}
	return paths, failed
}

func planJobs(ctx context.Context, paths []string, outputDir, format string) ([]imageJob, int) {
	jobs := make([]imageJob, 0, len(paths))
	inputLocations := make(map[string]bool, len(paths))
	outputCounts := make(map[string]int, len(paths))
	for _, input := range paths {
		if input == "-" {
			Logger.ErrorContext(ctx, "stdin requires a single input and a file or stdout destination", "input", input)
			continue
		}
		recordInputLocations(inputLocations, input)
		name := filepath.Base(input)
		if ext := filepath.Ext(name); ext != name {
			name = strings.TrimSuffix(name, ext)
		}
		output := filepath.Join(outputDir, name+"."+format)
		jobs = append(jobs, imageJob{input: input, output: output})
		outputCounts[output]++
	}

	ready := jobs[:0]
	for _, job := range jobs {
		switch {
		case outputCounts[job.output] > 1:
			Logger.ErrorContext(ctx, "multiple inputs map to the same output", "input", job.input, "output", job.output)
		case inputLocations[job.output]:
			Logger.ErrorContext(ctx, "output would replace an input image", "input", job.input, "output", job.output)
		default:
			ready = append(ready, job)
		}
	}
	return ready, len(paths) - len(ready)
}

func recordInputLocations(locations map[string]bool, input string) {
	// A symlink can be an input itself or point to another input location.
	dir, name := filepath.Split(input)
	if dir == "" {
		dir = "."
	}
	if parent, err := absoluteLocation(dir); err == nil {
		locations[filepath.Join(parent, name)] = true
	}
	if resolved, err := absoluteLocation(input); err == nil {
		locations[resolved] = true
	}
}

func absoluteLocation(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(resolved)
}

func runJobs(ctx context.Context, jobs []imageJob, spec *transforms.TransformSpec, stagingDir string, limit int) int {
	pending := make(chan imageJob)
	counts := make([]int, min(limit, len(jobs)))
	var workers sync.WaitGroup
	for i := range counts {
		workers.Go(func() {
			transformer := transforms.NewTransformer(Logger)
			for job := range pending {
				if runImage(ctx, job, spec, transformer, nil, nil) == nil {
					counts[i]++
				}
			}
		})
	}
	for _, job := range jobs {
		job.stagedOutput = filepath.Join(stagingDir, filepath.Base(job.output))
		pending <- job
	}
	close(pending)
	workers.Wait()

	succeeded := 0
	for _, count := range counts {
		succeeded += count
	}
	return succeeded
}

func reportBatch(ctx context.Context, succeeded, failed int) error {
	if failed > 0 {
		Logger.ErrorContext(ctx, "batch completed with failures", "succeeded", succeeded, "failed", failed)
		return fmt.Errorf("%d input(s) failed", failed)
	}
	Logger.InfoContext(ctx, "batch completed", "succeeded", succeeded)
	return nil
}

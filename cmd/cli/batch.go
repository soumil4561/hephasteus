package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hephaestus/internal/transforms"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/urfave/cli/v3"
)

type imageJob struct {
	input        string
	output       string
	spec         *transforms.TransformSpec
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

	jobs, rejected := planJobs(ctx, paths, output, spec)
	return runPlannedBatch(ctx, jobs, output, options.Jobs, failed+rejected)
}

func runPlannedBatch(ctx context.Context, jobs []imageJob, output string, limit, failed int) error {
	if len(jobs) == 0 {
		return reportBatch(ctx, 0, failed)
	}
	root, err := os.OpenRoot(output)
	if err != nil {
		Logger.ErrorContext(ctx, "opening output directory failed", "output", output, "error", err)
		return err
	}
	defer root.Close()
	stagingDir, err := os.MkdirTemp(output, ".hephaestus-*")
	if err != nil {
		Logger.ErrorContext(ctx, "creating temporary output directory failed", "output", output, "error", err)
		return err
	}
	defer os.RemoveAll(stagingDir)

	succeeded := runJobs(ctx, jobs, root, filepath.Base(stagingDir), limit)
	return reportBatch(ctx, succeeded, failed+len(jobs)-succeeded)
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

func planJobs(ctx context.Context, paths []string, outputDir string, spec *transforms.TransformSpec) ([]imageJob, int) {
	jobs := make([]imageJob, 0, len(paths))
	for _, input := range paths {
		if input == "-" {
			Logger.ErrorContext(ctx, "stdin requires a single input and a file or stdout destination", "input", input)
			continue
		}
		output := filepath.Join(outputDir, imageOutputName(input, spec.Format.Format))
		jobs = append(jobs, imageJob{input: input, output: output, spec: spec})
	}
	ready := validateJobs(ctx, jobs)
	return ready, len(paths) - len(ready)
}

func imageOutputName(path, format string) string {
	name := filepath.Base(path)
	if ext := filepath.Ext(name); ext != name {
		name = strings.TrimSuffix(name, ext)
	}
	return name + "." + format
}

func validateJobs(ctx context.Context, jobs []imageJob) []imageJob {
	inputLocations := make(map[string]bool, len(jobs))
	outputCounts := make(map[string]int, len(jobs))
	for _, job := range jobs {
		recordInputLocations(inputLocations, job.input)
		outputCounts[job.output]++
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
	return ready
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

func runJobs(ctx context.Context, jobs []imageJob, outputRoot *os.Root, stagingDir string, limit int) int {
	pending := make(chan imageJob)
	counts := make([]int, min(limit, len(jobs)))
	var workers sync.WaitGroup
	for i := range counts {
		workers.Go(func() {
			transformer := transforms.NewTransformer(Logger)
			for job := range pending {
				if runImage(ctx, job, transformer, outputRoot, nil, nil) == nil {
					counts[i]++
				}
			}
		})
	}
	for i, job := range jobs {
		job.stagedOutput = filepath.Join(stagingDir, fmt.Sprint(i))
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

type folderBatchConfig struct {
	Defaults  transformOverrides            `json:"defaults"`
	Overrides map[string]transformOverrides `json:"overrides"`
}

type transformOverrides struct {
	Format  *string `json:"format"`
	Quality *int    `json:"quality"`
	Resize  *string `json:"resize"`
	Crop    *string `json:"crop"`
	Filter  *string `json:"filter"`
	Flip    *int    `json:"flip"`
	Rotate  *int    `json:"rotate"`
}

func (override transformOverrides) apply(options ForgeOptions) ForgeOptions {
	options.Format = overrideValue(override.Format, options.Format)
	options.Quality = overrideValue(override.Quality, options.Quality)
	options.Resize = overrideValue(override.Resize, options.Resize)
	options.Crop = overrideValue(override.Crop, options.Crop)
	options.Filter = overrideValue(override.Filter, options.Filter)
	options.Flip = overrideValue(override.Flip, options.Flip)
	options.Rotate = overrideValue(override.Rotate, options.Rotate)
	return options
}

func overrideValue[T any](value *T, fallback T) T {
	if value != nil {
		return *value
	}
	return fallback
}

func newFolderBatchCommand() *cli.Command {
	return &cli.Command{
		Name:  "batch",
		Usage: "transform a directory tree with per-image JSON overrides",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "input-dir", Required: true, Usage: "source image directory"},
			&cli.StringFlag{Name: "output-dir", Required: true, Usage: "destination for the mirrored directory tree"},
			&cli.StringFlag{Name: "config", Usage: "JSON transform defaults and per-image overrides"},
			&cli.IntFlag{Name: "jobs", Aliases: []string{"j"}, Value: defaultForgeOptions().Jobs, Usage: "maximum number of images to process concurrently"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			configureLogger(false, false)
			if err := rejectRootFlags(cmd); err != nil {
				return err
			}
			jobs, output, err := prepareFolderBatch(ctx, cmd)
			if err != nil {
				fmt.Fprintln(cmd.Root().ErrWriter, err)
				return err
			}
			return runPlannedBatch(ctx, jobs, output, cmd.Int("jobs"), 0)
		},
	}
}

func prepareFolderBatch(ctx context.Context, cmd *cli.Command) ([]imageJob, string, error) {
	if cmd.NArg() != 0 {
		return nil, "", errors.New("batch uses --input-dir and accepts no positional arguments")
	}
	if cmd.Int("jobs") < 1 {
		return nil, "", errors.New("--jobs must be at least 1")
	}
	if cmd.String("input-dir") == "" || cmd.String("output-dir") == "" {
		return nil, "", errors.New("--input-dir and --output-dir must be non-empty")
	}
	source, err := absoluteLocation(cmd.String("input-dir"))
	if err != nil {
		return nil, "", fmt.Errorf("resolving input directory: %w", err)
	}
	info, err := os.Stat(source)
	if err != nil {
		return nil, "", err
	}
	if !info.IsDir() {
		return nil, "", fmt.Errorf("input path %q must be a directory", source)
	}
	output, err := filepath.Abs(cmd.String("output-dir"))
	if err != nil {
		return nil, "", err
	}
	output, err = prospectiveLocation(output)
	if err != nil {
		return nil, "", fmt.Errorf("resolving output directory: %w", err)
	}
	if withinDirectory(source, output) || withinDirectory(output, source) {
		return nil, "", errors.New("input and output directories must not overlap")
	}

	config, err := readFolderBatchConfig(cmd.String("config"))
	if err != nil {
		return nil, "", err
	}
	jobs, err := planFolderJobs(ctx, source, output, config)
	if err != nil {
		return nil, "", err
	}
	if len(jobs) > 0 {
		if err := os.MkdirAll(output, 0755); err != nil {
			return nil, "", err
		}
	}
	return jobs, output, nil
}

func readFolderBatchConfig(path string) (folderBatchConfig, error) {
	var config folderBatchConfig
	if path == "" {
		return config, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return config, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return config, fmt.Errorf("reading config %q: %w", path, err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return config, fmt.Errorf("config %q must contain exactly one JSON document", path)
	}
	return config, nil
}

func planFolderJobs(ctx context.Context, source, output string, config folderBatchConfig) ([]imageJob, error) {
	defaults := config.Defaults.apply(*defaultForgeOptions())
	defaultSpec, err := parseTransformSpecs(ctx, &defaults, "")
	if err != nil {
		return nil, fmt.Errorf("invalid batch defaults: %w", err)
	}
	unmatched := maps.Clone(config.Overrides)
	var jobs []imageJob
	err = filepath.WalkDir(source, func(input string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(input)) {
		case ".png", ".jpg", ".jpeg", ".webp":
		default:
			return nil
		}
		rel, err := filepath.Rel(source, input)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		spec := defaultSpec
		if override, ok := config.Overrides[key]; ok {
			options := override.apply(defaults)
			spec, err = parseTransformSpecs(ctx, &options, "")
			if err != nil {
				return fmt.Errorf("invalid override for %q: %w", key, err)
			}
			delete(unmatched, key)
		}
		dest := filepath.Join(output, filepath.Dir(rel), imageOutputName(rel, spec.Format.Format))
		jobs = append(jobs, imageJob{input: input, output: dest, spec: spec})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(unmatched) > 0 {
		return nil, fmt.Errorf("overrides match no discovered images: %q", slices.Sorted(maps.Keys(unmatched)))
	}
	if len(validateJobs(ctx, jobs)) != len(jobs) {
		return nil, errors.New("batch output paths collide")
	}
	if err := validateFolderDestinations(output, jobs); err != nil {
		return nil, err
	}
	return jobs, nil
}

func validateFolderDestinations(output string, jobs []imageJob) error {
	files := make(map[string]bool, len(jobs))
	for _, job := range jobs {
		files[job.output] = true
	}
	checked := map[string]bool{output: true}
	for _, job := range jobs {
		for dir := filepath.Dir(job.output); !checked[dir]; dir = filepath.Dir(dir) {
			if files[dir] {
				return fmt.Errorf("output path %q is also needed as a directory", dir)
			}
			info, err := os.Lstat(dir)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if err == nil && !info.IsDir() {
				return fmt.Errorf("output parent %q must be a directory", dir)
			}
			checked[dir] = true
		}
	}
	return nil
}

func prospectiveLocation(path string) (string, error) {
	resolved, err := absoluteLocation(path)
	parent := filepath.Dir(path)
	if !errors.Is(err, os.ErrNotExist) || parent == path {
		return resolved, err
	}
	resolved, err = prospectiveLocation(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, filepath.Base(path)), nil
}

func withinDirectory(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

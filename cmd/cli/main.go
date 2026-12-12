package main

import (
	"context"
	"errors"
	"fmt"
	"hephaestus/internal/logger"
	"hephaestus/internal/transforms"
	"image"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/urfave/cli/v3"
)

// to be injected using -ldflags="-X main.version=v0.0.1"
var version string = "v0.0.1"

type ForgeOptions struct {
	Output                 string
	Format                 string
	Quality                int
	Resize                 string
	Crop                   string
	Filter                 string
	Flip                   int
	Rotate                 int
	AllowUnknownExtensions bool
	Quiet                  bool
	Verbose                bool
	Jobs                   int
}

var Logger *slog.Logger

func HandlerFunc(ctx context.Context, cmd *cli.Command, options *ForgeOptions) error {
	configureLogger(options.Quiet, options.Verbose)
	if options.Output == stdinArg {
		options.Output = "-"
	}
	return runInputs(ctx, inputArgs(cmd), options, os.Stdin, os.Stdout)
}

func configureLogger(quiet, verbose bool) {
	logLevel := "info"
	format := logger.LogOutputFormatText
	if verbose {
		logLevel = "debug"
	}
	if quiet {
		logLevel = "error"
	}
	Logger = logger.New(logger.Config{
		Level:           logLevel,
		LogOutputFormat: &format,
	})
}

func runCLI(ctx context.Context, inputPath string, options *ForgeOptions, stdin io.Reader, stdout io.Writer) error {
	spec, err := ParseTransformSpecs(ctx, options)
	if err != nil {
		return err
	}
	job := imageJob{input: inputPath, output: options.Output, spec: spec}
	return runImage(ctx, job, transforms.NewTransformer(Logger), nil, stdin, stdout)
}

func runImage(ctx context.Context, job imageJob, transformer *transforms.Transformer, outputRoot *os.Root, stdin io.Reader, stdout io.Writer) error {
	var img image.Image
	var err error
	if job.input == "-" {
		img, err = transforms.OpenImageFromReader(stdin)
	} else {
		img, err = transforms.OpenImage(job.input)
	}
	if err != nil {
		Logger.ErrorContext(ctx, "opening source image failed", "input", job.input, "error", err)
		return ErrFailedToOpenImage
	}

	out := stdout
	var file *os.File
	if job.output != "-" {
		const flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
		if outputRoot == nil {
			file, err = os.OpenFile(job.output, flags, 0644)
		} else {
			file, err = outputRoot.OpenFile(job.stagedOutput, flags, 0644)
		}
		if err != nil {
			Logger.ErrorContext(ctx, "opening output image failed", "input", job.input, "output", job.output, "error", err)
			return ErrFailedToOpenOutput
		}
		out = file
	}

	result, err := transformer.WriteTransformed(ctx, img, job.spec, out)
	if file != nil {
		closeErr := file.Close()
		if closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}
	if err != nil {
		Logger.ErrorContext(ctx, "image transformation failed", "input", job.input, "output", job.output, "error", err)
		return err
	}
	if outputRoot != nil {
		if err := publishImage(outputRoot, job); err != nil {
			Logger.ErrorContext(ctx, "publishing output image failed", "input", job.input, "output", job.output, "error", err)
			return err
		}
	}

	outputTarget := job.output
	if outputTarget == "-" {
		outputTarget = "stdout"
	}
	Logger.InfoContext(ctx, "image transformed successfully",
		"input", job.input,
		"output", outputTarget,
		"format", job.spec.Format.Format,
		"width", result.Width,
		"height", result.Height,
		"size_bytes", result.BytesWritten,
	)

	return nil
}

func publishImage(root *os.Root, job imageJob) error {
	output, err := filepath.Rel(root.Name(), job.output)
	if err != nil {
		return err
	}
	if err := root.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return err
	}
	return root.Rename(job.stagedOutput, output)
}

// urfave/cli stops parsing at a bare dash and drops the arguments that follow it.
const stdinArg = "\x00"

func commandArgs(args []string) []string {
	args = slices.Clone(args)
	for i, arg := range args[1:] {
		if arg == "-" {
			args[i+1] = stdinArg
		}
	}
	return args
}

func inputArgs(cmd *cli.Command) []string {
	inputs := cmd.Args().Slice()
	for i, input := range inputs {
		if input == stdinArg {
			inputs[i] = "-"
		}
	}
	return inputs
}

type transformEnvSource struct {
	cli.ValueSource
	cli.EnvValueSource
	command *cli.Command
}

func (source transformEnvSource) Lookup() (string, bool) {
	// The root command reads environment defaults before dispatching to a subcommand.
	if args := source.command.Args(); args != nil && source.command.Command(args.First()) != nil {
		return "", false
	}
	return source.ValueSource.Lookup()
}

func defaultForgeOptions() *ForgeOptions {
	return &ForgeOptions{
		Format: "webp", Quality: 75, Resize: "none", Crop: "none", Filter: "none", Flip: -1,
		Jobs: min(4, runtime.GOMAXPROCS(0)),
	}
}

func newCommand() *cli.Command {
	options := defaultForgeOptions()

	cmd := &cli.Command{
		Name:                  "hephaestus",
		Version:               version,
		EnableShellCompletion: true,
		Usage:                 "transform or inspect images",
		ArgsUsage:             "<input-image-or-glob>...",
		Commands:              []*cli.Command{newInfoCommand(), newFolderBatchCommand()},
	}
	env := func(key string) cli.ValueSourceChain {
		source := cli.EnvVar(key)
		return cli.NewValueSourceChain(transformEnvSource{
			ValueSource:    source,
			EnvValueSource: source.(cli.EnvValueSource),
			command:        cmd,
		})
	}
	cmd.Flags = []cli.Flag{
		&cli.StringFlag{
			Name:        "output",
			Usage:       "output file, directory (required for multiple inputs), or - for stdout",
			Destination: &options.Output,
			Local:       true,
			Aliases:     []string{"o"},
		},
		&cli.IntFlag{
			Name:        "jobs",
			Local:       true,
			Aliases:     []string{"j"},
			Value:       options.Jobs,
			Usage:       "maximum number of images to process concurrently",
			Destination: &options.Jobs,
		},

		&cli.StringFlag{
			Name:        "format",
			Local:       true,
			Value:       options.Format,
			Usage:       "output format: webp|jpeg|png",
			Sources:     env("HS_FORMAT_DEFAULT"),
			Destination: &options.Format,
			Aliases:     []string{"f"},
		},

		&cli.IntFlag{
			Name:        "quality",
			Local:       true,
			Value:       options.Quality,
			Usage:       "compression quality (1–100, used for webp/jpeg)",
			Sources:     env("HS_QUALITY_DEFAULT"),
			Destination: &options.Quality,
			Aliases:     []string{"q"},
		},

		&cli.StringFlag{
			Name:        "resize",
			Local:       true,
			Value:       options.Resize,
			Usage:       "resize image to WIDTHxHEIGHT (example: 1600x900)",
			Sources:     env("HS_RESIZE_DEFAULT"),
			Destination: &options.Resize,
			Aliases:     []string{"r"},
		},

		&cli.StringFlag{
			Name:        "crop",
			Local:       true,
			Value:       options.Crop,
			Usage:       "crop image: WIDTHxHEIGHT+X+Y or WIDTHxHEIGHT,X,Y",
			Sources:     env("HS_CROP_DEFAULT"),
			Destination: &options.Crop,
			Aliases:     []string{"c"},
		},

		&cli.StringFlag{
			Name:        "filter",
			Local:       true,
			Value:       options.Filter,
			Usage:       "apply color filter: none|grayscale|invert|sepia",
			Sources:     env("HS_FILTER_DEFAULT"),
			Destination: &options.Filter,
			Aliases:     []string{"l"},
		},

		&cli.IntFlag{
			Name:        "flip",
			Local:       true,
			Value:       options.Flip,
			Usage:       "mirror across both axes (45|135), left-right (0|180), or top-bottom (90); -1 disables",
			Sources:     env("HS_FLIP_DEFAULT"),
			Destination: &options.Flip,
		},
		&cli.IntFlag{
			Name:        "rotate",
			Local:       true,
			Usage:       "rotate clockwise by 90, 180, or 270 degrees after mirroring (0 disables)",
			Sources:     env("HS_ROTATE_DEFAULT"),
			Destination: &options.Rotate,
		},
		&cli.BoolFlag{
			Name:        "allow-unknown-extensions",
			Local:       true,
			Value:       false,
			Usage:       "allow unknown extensions",
			Destination: &options.AllowUnknownExtensions,
			Sources:     env("HS_ALLOW_UNKNOWN_EXTENSIONS_DEFAULT"),
		},
		&cli.BoolFlag{
			Name:        "verbose",
			Local:       true,
			Usage:       "enable verbose logging",
			Destination: &options.Verbose,
		},
		&cli.BoolFlag{
			Name:        "quiet",
			Local:       true,
			Usage:       "suppress all output",
			Destination: &options.Quiet,
		},
	}
	cmd.Action = func(ctx context.Context, cmd *cli.Command) error {
		if !cmd.IsSet("output") {
			err := errors.New("--output is required to transform images")
			fmt.Fprintln(cmd.ErrWriter, err)
			return err
		}
		return HandlerFunc(ctx, cmd, options)
	}
	return cmd
}

func main() {
	if err := newCommand().Run(context.Background(), commandArgs(os.Args)); err != nil {
		os.Exit(1)
	}
}

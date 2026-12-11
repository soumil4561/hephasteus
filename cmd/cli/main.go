package main

import (
	"context"
	"hephaestus/internal/logger"
	"hephaestus/internal/transforms"
	"image"
	"io"
	"log/slog"
	"os"

	"github.com/urfave/cli/v3"
)

type ForgeOptions struct {
	Output                 string
	Format                 string
	Quality                int
	Resize                 string
	Crop                   string
	Filter                 string
	Flip                   int
	AllowUnknownExtensions bool
	Quiet                  bool
	Verbose                bool
}

var Logger *slog.Logger

func HandlerFunc(ctx context.Context, cmd *cli.Command, options *ForgeOptions) error {

	logLevel := "info"
	format := logger.LogOutputFormatText
	if options.Verbose {
		logLevel = "debug"
	}
	if options.Quiet {
		logLevel = "error"
	}
	Logger = logger.New(logger.Config{
		Level:           logLevel,
		LogOutputFormat: &format,
	})

	if cmd.Args().Len() < 1 {
		Logger.ErrorContext(ctx, "input image path is required: usage: hephaestus [options] <input-image>")
		return ErrNoInputImage
	}

	return runCLI(ctx, cmd.Args().Get(0), options, os.Stdin, os.Stdout)
}

func runCLI(ctx context.Context, inputPath string, options *ForgeOptions, stdin io.Reader, stdout io.Writer) error {
	//1. parse and validate everything
	spec, err := ParseTransformSpecs(ctx, options)
	if err != nil {
		return err
	}

	//2. try opening the image (supports "-" for stdin)
	var img image.Image
	if inputPath == "-" {
		img, err = transforms.OpenImageFromReader(stdin)
	} else {
		img, err = transforms.OpenImage(inputPath)
	}
	if err != nil {
		Logger.ErrorContext(ctx, "opening source image failed", "error", err)
		return ErrFailedToOpenImage
	}

	var out io.Writer
	if options.Output == "-" {
		out = stdout
	} else {
		imgFile, err := os.OpenFile(options.Output, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			Logger.ErrorContext(ctx, "opening output image failed", "error", err)
			return ErrFailedToOpenOutput
		}
		defer imgFile.Close()
		out = imgFile
	}

	//3. send for transformations
	transformer := transforms.NewTransformer(Logger)
	result, err := transformer.WriteTransformed(ctx, img, spec, out)
	if err != nil {
		Logger.ErrorContext(ctx, "Image transformation failed", "error", err)
		return err
	}

	outputTarget := options.Output
	if outputTarget == "-" {
		outputTarget = "stdout"
	}
	Logger.InfoContext(ctx, "image transformed successfully",
		"output", outputTarget,
		"format", spec.Format.Format,
		"width", result.Width,
		"height", result.Height,
		"size_bytes", result.BytesWritten,
	)

	return nil
}

func main() {
	options := &ForgeOptions{}

	cmd := &cli.Command{
		Name:                  "hephaestus",
		EnableShellCompletion: true,
		Usage:                 "transform image based on app specifications",
		ArgsUsage:             "<input-image>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "output",
				Usage:       "output filename",
				Destination: &options.Output,
				Required:    true,
				Aliases:     []string{"o"},
			},

			&cli.StringFlag{
				Name:        "format",
				Value:       "webp",
				Usage:       "output format: webp|jpeg|png",
				Sources:     cli.EnvVars("HS_FORMAT_DEFAULT"),
				Destination: &options.Format,
				Aliases:     []string{"f"},
			},

			&cli.IntFlag{
				Name:        "quality",
				Value:       75,
				Usage:       "compression quality (1–100, used for webp/jpeg)",
				Sources:     cli.EnvVars("HS_QUALITY_DEFAULT"),
				Destination: &options.Quality,
				Aliases:     []string{"q"},
			},

			&cli.StringFlag{
				Name:        "resize",
				Value:       "none",
				Usage:       "resize image to WIDTHxHEIGHT (example: 1600x900)",
				Sources:     cli.EnvVars("HS_RESIZE_DEFAULT"),
				Destination: &options.Resize,
				Aliases:     []string{"r"},
			},

			&cli.StringFlag{
				Name:        "crop",
				Value:       "none",
				Usage:       "crop image: WIDTHxHEIGHT+X+Y (example: 800x600+100+50)",
				Sources:     cli.EnvVars("HS_CROP_DEFAULT"),
				Destination: &options.Crop,
				Aliases:     []string{"c"},
			},

			&cli.StringFlag{
				Name:        "filter",
				Value:       "none",
				Usage:       "apply color filter: none|grayscale|invert|sepia",
				Sources:     cli.EnvVars("HS_FILTER_DEFAULT"),
				Destination: &options.Filter,
				Aliases:     []string{"l"},
			},

			&cli.IntFlag{
				Name:        "flip",
				Value:       -1,
				Usage:       "rotate image in degrees: 0|45|90|135|180 (-1 disables)",
				Sources:     cli.EnvVars("HS_FLIP_DEFAULT"),
				Destination: &options.Flip,
			},
			&cli.BoolFlag{
				Name:        "allow-unknown-extensions",
				Value:       false,
				Usage:       "allow unknown extensions",
				Destination: &options.AllowUnknownExtensions,
				Sources:     cli.EnvVars("HS_ALLOW_UNKNOWN_EXTENSIONS_DEFAULT"),
			},
			&cli.BoolFlag{
				Name:        "verbose",
				Usage:       "enable verbose logging",
				Destination: &options.Verbose,
			},
			&cli.BoolFlag{
				Name:        "quiet",
				Usage:       "suppress all output",
				Destination: &options.Quiet,
			},
		},

		Action: func(ctx context.Context, cmd *cli.Command) error {
			return HandlerFunc(ctx, cmd, options)
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		os.Exit(1)
	}
}

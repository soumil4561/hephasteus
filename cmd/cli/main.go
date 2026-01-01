package main

import (
	"context"
	"fmt"
	"hephaestus/internal/transforms"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

type ForgeOptions struct {
	Output  string
	Format  string
	Quality int
	Resize  string
	Crop    string
	Filter  string
	Flip    int
}

func HandlerFunc(ctx context.Context, cmd *cli.Command, options *ForgeOptions) error {
	//1. try opening the image
	image, err := transforms.OpenImage(cmd.Args().Get(0))
	if err != nil {
		return err
	}

	//2. parse and validate everything
	spec, err := ParseTransformSpecs(options)
	if err != nil {
		return err
	}

	imgFile, err := os.OpenFile(options.Output, os.O_CREATE|os.O_WRONLY, 0600)

	//3. send for transformations
	transforms.TransformImage(image, spec, imgFile)

	return nil
}

func main() {
	options := &ForgeOptions{}

	cmd := &cli.Command{
		Name:                  "hephaestus image-processor",
		EnableShellCompletion: true,
		Usage:                 "transform image based on app specifications",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "output",
				Usage:       "output filename",
				Destination: &options.Output,
			},

			&cli.StringFlag{
				Name:        "format",
				Value:       "webp",
				Usage:       "output format: webp|jpeg|png",
				Sources:     cli.EnvVars("CLI_FORMAT_DEFAULT"),
				Destination: &options.Format,
			},

			&cli.IntFlag{
				Name:        "quality",
				Value:       75,
				Usage:       "compression quality (1–100, used for webp/jpeg)",
				Sources:     cli.EnvVars("CLI_QUALITY_DEFAULT"),
				Destination: &options.Quality,
			},

			&cli.StringFlag{
				Name:        "resize",
				Value:       "none",
				Usage:       "resize image to WIDTHxHEIGHT (example: 1600x900)",
				Sources:     cli.EnvVars("CLI_RESIZE_DEFAULT"),
				Destination: &options.Resize,
			},

			&cli.StringFlag{
				Name:        "crop",
				Value:       "none",
				Usage:       "crop image: WIDTHxHEIGHT+X+Y (example: 800x600+100+50)",
				Sources:     cli.EnvVars("CLI_CROP_DEFAULT"),
				Destination: &options.Crop,
			},

			&cli.StringFlag{
				Name:        "filter",
				Value:       "none",
				Usage:       "apply color filter: none|grayscale|invert|sepia",
				Sources:     cli.EnvVars("CLI_FILTER_DEFAULT"),
				Destination: &options.Filter,
			},

			&cli.IntFlag{
				Name:        "flip",
				Value:       -1,
				Usage:       "rotate image in degrees: 0|45|90|135|180 (-1 disables)",
				Sources:     cli.EnvVars("CLI_FLIP_DEFAULT"),
				Destination: &options.Flip,
			},
		},

		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("Forge coming online....")
			return HandlerFunc(ctx, cmd, options)
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

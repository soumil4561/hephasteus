package main

import (
	"context"
	"errors"
	"fmt"
	"hephaestus/internal/transforms"
	"io"
	"log/slog"
	"os"
	"slices"

	"github.com/urfave/cli/v3"
)

const infoCommandName = "info"

func newInfoCommand() *cli.Command {
	return &cli.Command{
		Name:      infoCommandName,
		Usage:     "show image dimensions, format, and color model",
		ArgsUsage: "<input-image-or-glob>...",
		Description: "Print one line per image with its path, dimensions, format, and color model. " +
			"Use - as the sole input to read from stdin.",
		OnUsageError: func(_ context.Context, cmd *cli.Command, err error, _ bool) error {
			fmt.Fprintln(cmd.Root().ErrWriter, err)
			return err
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			root := cmd.Root()
			if err := rejectRootFlags(cmd); err != nil {
				return err
			}
			return runInfo(ctx, inputArgs(cmd), root.Reader, root.Writer, root.ErrWriter)
		},
	}
}

func rejectRootFlags(cmd *cli.Command) error {
	for _, flag := range cmd.Root().Flags {
		if flag.IsSet() {
			err := fmt.Errorf("--%s cannot be used before %s", flag.Names()[0], cmd.Name)
			fmt.Fprintln(cmd.Root().ErrWriter, err)
			return err
		}
	}
	return nil
}

func runInfo(ctx context.Context, inputs []string, stdin io.Reader, stdout, stderr io.Writer) error {
	log := slog.New(slog.NewTextHandler(stderr, nil))
	if len(inputs) == 0 {
		log.ErrorContext(ctx, "input image path or glob is required")
		return ErrNoInputImage
	}
	if len(inputs) > 1 && slices.Contains(inputs, "-") {
		err := errors.New("stdin must be the sole input to info")
		log.ErrorContext(ctx, err.Error())
		return err
	}

	paths, failed := expandInputs(ctx, log, inputs)
	if inputs[0] != "-" {
		stdin = nil
	}
	transformer := transforms.NewTransformer(log)
	for _, path := range paths {
		info, err := readImageInfo(ctx, transformer, path, stdin)
		if err != nil {
			log.ErrorContext(ctx, "reading image info failed", "input", path, "error", err)
			failed++
			continue
		}
		if _, err := fmt.Fprintf(stdout, "%q\t%dx%d\t%s\t%s\n", path, info.Width, info.Height, info.Format, info.ColorModel); err != nil {
			log.ErrorContext(ctx, "writing image info failed", "error", err)
			return err
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d input(s) failed", failed)
	}
	return nil
}

func readImageInfo(ctx context.Context, transformer *transforms.Transformer, path string, stdin io.Reader) (transforms.ImageInfo, error) {
	if stdin != nil {
		return transformer.GetImageInfo(ctx, stdin)
	}
	file, err := os.Open(path)
	if err != nil {
		return transforms.ImageInfo{}, err
	}
	defer file.Close()
	return transformer.GetImageInfo(ctx, file)
}

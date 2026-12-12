package main

import (
	"context"
	"hephaestus/internal/transforms"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var cropPattern = regexp.MustCompile(`^(\d+)x(\d+)([+,])(\d+)([+,])(\d+)$`)

func parseCropSpecs(ctx context.Context, crop string) (*transforms.CropImageSpec, error) {
	Logger.DebugContext(ctx, "starting crop spec parse", "crop", crop)
	if crop == "none" {
		return nil, nil
	}

	m := cropPattern.FindStringSubmatch(crop)
	if m == nil || m[3] != m[5] {
		Logger.ErrorContext(ctx, "invalid crop spec, expected WIDTHxHEIGHT+X+Y or WIDTHxHEIGHT,X,Y", "crop", crop)
		return nil, ErrCropSpecInvalid
	}

	width, err := strconv.Atoi(m[1])
	if err != nil {
		Logger.ErrorContext(ctx, "invalid crop width", "crop", crop, "err", err)
		return nil, ErrCropSpecConvertFailed
	}

	height, err := strconv.Atoi(m[2])
	if err != nil {
		Logger.ErrorContext(ctx, "invalid crop height", "crop", crop, "err", err)
		return nil, ErrCropSpecConvertFailed
	}

	x, err := strconv.Atoi(m[4])
	if err != nil {
		Logger.ErrorContext(ctx, "invalid crop x offset", "crop", crop, "err", err)
		return nil, ErrCropSpecConvertFailed
	}

	y, err := strconv.Atoi(m[6])
	if err != nil {
		Logger.ErrorContext(ctx, "invalid crop y offset", "crop", crop, "err", err)
		return nil, ErrCropSpecConvertFailed
	}

	if err := transforms.ValidateImageDimensions(width, height); err != nil {
		Logger.ErrorContext(ctx, "invalid crop dimensions", "crop", crop, "error", err)
		return nil, ErrCropSpecInvalid
	}

	Logger.DebugContext(ctx, "crop spec parse successfull", "crop", crop, "width", width, "height", height, "x", x, "y", y)

	return &transforms.CropImageSpec{
		Width:  width,
		Height: height,
		X:      x,
		Y:      y,
	}, nil
}

func parseResizeSpecs(ctx context.Context, resize string) (*transforms.ResizeImageSpec, error) {
	Logger.DebugContext(ctx, "starting resize spec parse", "resize", resize)
	if resize == "none" {
		return nil, nil
	}

	re := regexp.MustCompile(`^(\d+)x(\d+)$`)
	m := re.FindStringSubmatch(resize)
	if m == nil {
		Logger.ErrorContext(ctx, "invalid resize spec expected WIDTHxHEIGHT (e.g. 1600x900)", "resize", resize)
		return nil, ErrResizeSpecInvalid
	}

	width, err := strconv.Atoi(m[1])
	if err != nil {
		Logger.ErrorContext(ctx, "invalid resize width", "resize", resize, "width", m[1])
		return nil, ErrResizeSpecInvalid
	}

	height, err := strconv.Atoi(m[2])
	if err != nil {
		Logger.ErrorContext(ctx, "invalid resize height", "resize", resize, "err", err)
		return nil, ErrResizeSpecInvalid
	}
	if err := transforms.ValidateImageDimensions(width, height); err != nil {
		Logger.ErrorContext(ctx, "invalid resize dimensions", "resize", resize, "error", err)
		return nil, ErrResizeSpecInvalid
	}

	Logger.DebugContext(ctx, "resize spec parse successfull", "resize", resize, "width", width, "height", height)

	return &transforms.ResizeImageSpec{
		Width:  width,
		Height: height,
	}, nil
}

func parseFilterSpecs(ctx context.Context, filter string) (*transforms.FilterSpec, error) {
	Logger.DebugContext(ctx, "starting filter spec parse", "filter", filter)

	if filter == "none" {
		return nil, nil
	}
	var availableFilter = []string{"grayscale", "sepia", "invert"}
	filter = strings.ToLower(strings.TrimSpace(filter))
	if !slices.Contains(availableFilter, filter) {
		Logger.ErrorContext(ctx, "Invalid filter", "filter", filter)
		return nil, ErrFilterSpecInvalid
	}

	Logger.DebugContext(ctx, "filter spec parse successfull", "filter", filter)

	return &transforms.FilterSpec{
		Filter: filter,
	}, nil
}

func parseFormatSpecs(ctx context.Context, format string, quality int, outputFilename string, allowUnknownExtensions bool) (*transforms.FormatSpec, error) {
	Logger.DebugContext(ctx, "starting format spec parse", "format", format, "quality", quality, "outputFilename", outputFilename, "allowUnknownExtensions", allowUnknownExtensions)

	var availableFormats = []string{"jpeg", "jpg", "webp", "png"}
	var defaultFormat = "jpeg"
	//1. if format is specified use that
	format = strings.ToLower(format)
	if !slices.Contains(availableFormats, format) {
		Logger.ErrorContext(ctx, "Invalid format", "format", format)
		return nil, ErrFormatSpecInvalid
	}
	//2. infer from output filename extension (skip for stdout "-")
	if outputFilename != "-" {
		ext := path.Ext(outputFilename)
		if ext != "" {
			format = strings.TrimPrefix(ext, ".")
			format = strings.ToLower(format)
		}
	}
	if format == "" {
		format = defaultFormat
	} else if !slices.Contains(availableFormats, format) {
		if allowUnknownExtensions {
			format = defaultFormat
		} else {
			Logger.ErrorContext(ctx, "Invalid format", "format", format)
			return nil, ErrFormatSpecInvalid
		}
	}

	if quality < 1 || quality > 100 {
		Logger.ErrorContext(ctx, "quality should be an integer between 1 to 100", "quality", quality)
		return nil, ErrQualitySpecInvalid
	}

	Logger.DebugContext(ctx, "format spec parse successfull", "format", format, "quality", quality, "outputFilename", outputFilename, "allowUnknownExtensions", allowUnknownExtensions)

	return &transforms.FormatSpec{
		Format:  format,
		Quality: quality,
	}, nil
}

func parseFlipSpecs(ctx context.Context, angleOfAxis int) (*transforms.FlipSpec, error) {
	Logger.DebugContext(ctx, "starting flip spec parse", "angleOfAxis", angleOfAxis)
	if angleOfAxis == -1 {
		return nil, nil
	}
	if angleOfAxis < 0 || angleOfAxis > 180 || angleOfAxis%45 != 0 {
		Logger.ErrorContext(ctx, "flip axis can only be an integer between 0 to 180 divisible by 45", "angleOfAxis", angleOfAxis)
		return nil, ErrFlipSpecFailed
	}

	Logger.DebugContext(ctx, "flip spec parse successfull", "angleOfAxis", angleOfAxis)
	return &transforms.FlipSpec{
		AngleofAxis: angleOfAxis,
	}, nil
}

func parseOutputLocation(ctx context.Context, outputPath string) error {
	Logger.DebugContext(ctx, "destination path", "outputPath", outputPath)
	if outputPath == "-" {
		return nil
	}
	return os.MkdirAll(filepath.Dir(outputPath), 0755)
}

func ParseTransformSpecs(ctx context.Context, options *ForgeOptions) (*transforms.TransformSpec, error) {
	if err := parseOutputLocation(ctx, options.Output); err != nil {
		return nil, err
	}
	return parseTransformSpecs(ctx, options, options.Output)
}

func parseTransformSpecs(ctx context.Context, options *ForgeOptions, outputFilename string) (*transforms.TransformSpec, error) {
	spec := &transforms.TransformSpec{}
	var err error

	spec.Format, err = parseFormatSpecs(ctx, options.Format, options.Quality, outputFilename, options.AllowUnknownExtensions)
	if err != nil {
		return nil, err
	}

	spec.Filter, err = parseFilterSpecs(ctx, options.Filter)
	if err != nil {
		return nil, err
	}

	spec.Crop, err = parseCropSpecs(ctx, options.Crop)
	if err != nil {
		return nil, err
	}

	spec.Resize, err = parseResizeSpecs(ctx, options.Resize)
	if err != nil {
		return nil, err
	}

	spec.Flip, err = parseFlipSpecs(ctx, options.Flip)
	if err != nil {
		return nil, err
	}

	switch options.Rotate {
	case 0:
	case 90, 180, 270:
		spec.Rotate = &transforms.RotateSpec{AngleOfRotation: options.Rotate}
	default:
		Logger.ErrorContext(ctx, "rotate must be 90, 180, or 270 degrees (0 disables)", "rotate", options.Rotate)
		return nil, ErrRotateSpecInvalid
	}

	return spec, nil
}

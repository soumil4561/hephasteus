package main

import (
	"fmt"
	"hephaestus/internal/transforms"
	"regexp"
	"slices"
	"strconv"
)

func parseCropSpecs(crop string) (*transforms.CropImageSpec, error) {
	if crop == "none" {
		return nil, nil
	}

	re := regexp.MustCompile(`^(\d+)x(\d+)\+(\d+)\+(\d+)$`)
	m := re.FindStringSubmatch(crop)
	if m == nil {
		return nil, fmt.Errorf(
			"invalid crop spec %q, expected WIDTHxHEIGHT+X+Y (e.g. 800x600+100+50)",
			crop,
		)
	}

	width, err := strconv.Atoi(m[1])
	if err != nil {
		return nil, fmt.Errorf("invalid crop width: %w", err)
	}

	height, err := strconv.Atoi(m[2])
	if err != nil {
		return nil, fmt.Errorf("invalid crop height: %w", err)
	}

	x, err := strconv.Atoi(m[3])
	if err != nil {
		return nil, fmt.Errorf("invalid crop x offset: %w", err)
	}

	y, err := strconv.Atoi(m[4])
	if err != nil {
		return nil, fmt.Errorf("invalid crop y offset: %w", err)
	}

	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("crop width and height must be > 0")
	}

	return &transforms.CropImageSpec{
		Width:  width,
		Height: height,
		X:      x,
		Y:      y,
	}, nil
}

func parseResizeSpecs(resize string) (*transforms.ResizeImageSpec, error) {
	if resize == "none" {
		return nil, nil
	}

	re := regexp.MustCompile(`^(\d+)x(\d+)$`)
	m := re.FindStringSubmatch(resize)

	width, err := strconv.Atoi(m[1])
	if err != nil {
		return nil, fmt.Errorf("invalid crop width: %w", err)
	}

	height, err := strconv.Atoi(m[2])
	if err != nil {
		return nil, fmt.Errorf("invalid crop height: %w", err)
	}
	return &transforms.ResizeImageSpec{
		Width:  width,
		Height: height,
	}, nil
}

func parseFilterSpecs(filter string) (*transforms.FilterSpec, error) {
	if filter == "none" {
		return nil, nil
	}
	var availableFilter = []string{"grayscale", "sepia", "invert"}
	if !slices.Contains(availableFilter, filter) {
		return nil, fmt.Errorf("Invalid filter: %s", filter)
	}
	return &transforms.FilterSpec{
		Filter: filter,
	}, nil
}

func parseFormatSpecs(format string, quality int) (*transforms.FormatSpec, error) {
	var availableFormats = []string{"jpeg", "webp", "png"}
	if !slices.Contains(availableFormats, format) {
		return nil, fmt.Errorf("Invalid format: %s", format)
	}

	if quality < 1 || quality > 100 {
		return nil, fmt.Errorf("quality should be an integer between 1 to 100")
	}
	return &transforms.FormatSpec{
		Format:  format,
		Quality: quality,
	}, nil
}

func parseFlipSpecs(angleOfAxis int) (*transforms.FlipSpec, error) {
	if angleOfAxis == -1 {
		return nil, nil
	}
	if angleOfAxis < 0 || angleOfAxis > 180 || angleOfAxis%45 != 0 {
		return nil, fmt.Errorf("flip axis can only be an integer between 0 to 180 divisible by 45")
	}
	return &transforms.FlipSpec{
		AngleofAxis: angleOfAxis,
	}, nil
}

func ParseTransformSpecs(options *ForgeOptions) (*transforms.TransformSpec, error) {
	spec := &transforms.TransformSpec{}
	var err error

	spec.Format, err = parseFormatSpecs(options.Format, options.Quality)
	if err != nil {
		return nil, err
	}

	spec.Filter, err = parseFilterSpecs(options.Filter)
	if err != nil {
		return nil, err
	}

	spec.Crop, err = parseCropSpecs(options.Crop)
	if err != nil {
		return nil, err
	}

	spec.Resize, err = parseResizeSpecs(options.Resize)
	if err != nil {
		return nil, err
	}

	spec.Flip, err = parseFlipSpecs(options.Flip)
	if err != nil {
		return nil, err
	}

	return spec, nil
}

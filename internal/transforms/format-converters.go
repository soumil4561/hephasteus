package transforms

import (
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"github.com/chai2010/webp"
)

type FormatSpec struct {
	Format  string
	Quality int
}

var (
	ErrUnsupportedFormatSpec = errors.New("specified image format not supported")
)

func FormatConversionHandler(spec *FormatSpec, w io.Writer, image image.Image) error {
	switch spec.Format {
	case "jpeg", "jpg":
		return convertToJPG(w, image, spec.Quality)
	case "png":
		return convertToPNG(w, image)
	case "webp":
		return convertToWebp(w, image, spec.Quality)
	case "default":
		return ErrUnsupportedFormatSpec
	}
	return nil
}

func convertToPNG(w io.Writer, image image.Image) error {
	return png.Encode(w, image)
}

func convertToJPG(w io.Writer, image image.Image, quality int) error {
	return jpeg.Encode(w, image, &jpeg.Options{Quality: quality})
}

func convertToWebp(w io.Writer, image image.Image, quality int) error {
	return webp.Encode(w, image, &webp.Options{Quality: float32(quality)})
}

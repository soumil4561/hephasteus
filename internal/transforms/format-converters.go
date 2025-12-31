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
	Format string
}

var (
	ErrUnsupportedFormatSpec = errors.New("specified image format not supported")
)

func FormatConversionHandler(newFormat string, w io.Writer, image image.Image) error {
	switch newFormat {
	case "jpeg":
		return convertToJPG(w, image)
	case "png":
		return convertToPNG(w, image)
	case "webp":
		return convertToWebp(w, image)
	case "default":
		return ErrUnsupportedFormatSpec
	}
	return nil
}

func convertToPNG(w io.Writer, image image.Image) error {
	return png.Encode(w, image)
}

func convertToJPG(w io.Writer, image image.Image) error {
	return jpeg.Encode(w, image, &jpeg.Options{Quality: 75})
}

func convertToWebp(w io.Writer, image image.Image) error {
	return webp.Encode(w, image, &webp.Options{Quality: 75})
}

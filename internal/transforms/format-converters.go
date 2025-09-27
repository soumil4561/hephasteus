package transforms

import (
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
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

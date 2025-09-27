package transforms

import (
	"image"
	"image/color"
)

type basicRGBAFilterFunc func(float64, float64, float64) (uint8, uint8, uint8)

type ColorFilterSpec struct {
	Grayscale bool `json:"grayscale"`
	Invert    bool `json:"invert"`
	Sepia     bool `json:"sepia"`
}

func FilterConversionHandler(img image.Image, spec ColorFilterSpec) image.Image {
	switch {
	case spec.Grayscale:
		return processImageFilter(img, applyGrayscaleFilter)
	case spec.Invert:
		return processImageFilter(img, applyInvertFilter)
	case spec.Sepia:
		return processImageFilter(img, applySepiaFilter)
	default:
		return img // no filter
	}
}

func Clamp(v float64) uint8 {
	if v > 255 {
		return 255
	}
	if v < 0 {
		return 0
	}
	return uint8(v)
}

func processImageFilter(img image.Image, filterFunc basicRGBAFilterFunc) image.Image {
	bounds := img.Bounds()
	newImage := image.NewRGBA(bounds)
	for i := bounds.Min.X; i < bounds.Max.X; i++ {
		for j := bounds.Min.Y; j < bounds.Max.Y; j++ {
			ogColor := img.At(i, j)
			r, g, b, _ := ogColor.RGBA()

			r8 := float64(r >> 8)
			g8 := float64(g >> 8)
			b8 := float64(b >> 8)

			newR, newG, newB := filterFunc(r8, g8, b8)

			color := color.RGBA{newR, newG, newB, 255}
			newImage.Set(i, j, color)
		}
	}
	return newImage
}

func applySepiaFilter(r, g, b float64) (uint8, uint8, uint8) {
	newR := Clamp(0.393*r + 0.769*g + 0.189*b)
	newG := Clamp(0.349*r + 0.686*g + 0.168*b)
	newB := Clamp(0.272*r + 0.534*g + 0.131*b)
	return newR, newG, newB
}

func applyGrayscaleFilter(r, g, b float64) (uint8, uint8, uint8) {
	grayVal := Clamp(0.299*r + 0.587*g + 0.114*b)
	return grayVal, grayVal, grayVal
}

func applyInvertFilter(r, g, b float64) (uint8, uint8, uint8) {
	return 255 - uint8(r), 255 - uint8(g), 255 - uint8(b)
}

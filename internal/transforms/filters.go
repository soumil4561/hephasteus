package transforms

import (
	"image"
	"image/color"
)

type FilterSpec struct {
	Filter string
}

type rgbaFilterFunc func(r, g, b, a float64) (uint8, uint8, uint8, uint8)

func FilterConversionHandler(img image.Image, spec *FilterSpec) image.Image {
	if img == nil || spec == nil {
		return img
	}

	switch spec.Filter {
	case "grayscale":
		return processImageFilter(img, applyGrayscaleFilter)
	case "invert":
		return processImageFilter(img, applyInvertFilter)
	case "sepia":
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

func processImageFilter(img image.Image, filterFunc rgbaFilterFunc) image.Image {
	bounds := img.Bounds()
	newImage := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()

			r8 := float64(r >> 8)
			g8 := float64(g >> 8)
			b8 := float64(b >> 8)
			a8 := float64(a >> 8)

			newR, newG, newB, newA := filterFunc(r8, g8, b8, a8)
			newImage.SetRGBA(x, y, color.RGBA{R: newR, G: newG, B: newB, A: newA})
		}
	}

	return newImage
}

func applySepiaFilter(r, g, b, a float64) (uint8, uint8, uint8, uint8) {
	newR := Clamp(0.393*r + 0.769*g + 0.189*b)
	newG := Clamp(0.349*r + 0.686*g + 0.168*b)
	newB := Clamp(0.272*r + 0.534*g + 0.131*b)
	return newR, newG, newB, Clamp(a)
}

func applyGrayscaleFilter(r, g, b, a float64) (uint8, uint8, uint8, uint8) {
	grayVal := Clamp(0.299*r + 0.587*g + 0.114*b)
	return grayVal, grayVal, grayVal, Clamp(a)
}

func applyInvertFilter(r, g, b, a float64) (uint8, uint8, uint8, uint8) {
	return 255 - Clamp(r), 255 - Clamp(g), 255 - Clamp(b), Clamp(a)
}

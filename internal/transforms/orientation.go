package transforms

import (
	"image"
	"image/color"
	"image/draw"
	"log"
)

//flip
//rotate

type RotateSpec struct {
	AngleOfRotation int
}

type FlipSpec struct {
	AngleofAxis int //can be 0,45,90,135,180
}

type MirrorSpec struct {
	Position string //can be vertical/horizontal (it is flip only by either 0 or 90)
}

// func OrientationConversionHandler(img image.Image) image.Image {
// 	return nil
// }

type flipAxes struct {
	flipX bool
	flipY bool
}

var flipAxisMap = map[int]flipAxes{
	0:   {flipX: true, flipY: false}, // 0° axis (horizontal flip)
	45:  {flipX: true, flipY: true},  // 45° axis
	90:  {flipX: false, flipY: true}, // 90° axis (vertical flip)
	135: {flipX: true, flipY: true},  // 135° axis
	180: {flipX: true, flipY: false}, // 180° axis (horizontal flip)
}

func ProcessImageOrientation(img image.Image, spec *FlipSpec) image.Image {
	bounds := img.Bounds()
	newImage := image.NewRGBA(bounds)

	angleOfAxis := spec.AngleofAxis % 360
	axes, ok := flipAxisMap[angleOfAxis]

	if !ok {
		log.Printf("Incorrect angle of axis: %d", spec.AngleofAxis)
		return img
	}

	for i := bounds.Min.X; i < bounds.Max.X; i++ {
		srcX := i
		if axes.flipX {
			srcX = bounds.Max.X - 1 - (i - bounds.Min.X)
		}
		for j := bounds.Min.Y; j < bounds.Max.Y; j++ {
			srcY := j
			if axes.flipY {
				srcY = bounds.Max.Y - 1 - (j - bounds.Min.Y)
			}
			newImage.Set(i, j, img.At(srcX, srcY))
		}
	}

	return newImage
}

func ProcessImageRotation(img image.Image, spec *RotateSpec) image.Image {
	src := img.Bounds()
	w, h := src.Dx(), src.Dy()
	var bounds image.Rectangle
	switch spec.AngleOfRotation {
	case 90, 270:
		bounds = image.Rect(0, 0, h, w)
	case 180:
		bounds = image.Rect(0, 0, w, h)
	default:
		return img
	}

	var rotated draw.Image
	switch img.ColorModel() {
	case color.RGBA64Model, color.Alpha16Model:
		rotated = image.NewRGBA64(bounds)
	case color.NRGBA64Model, color.Gray16Model:
		rotated = image.NewNRGBA64(bounds)
	case color.RGBAModel, color.AlphaModel:
		rotated = image.NewRGBA(bounds)
	default:
		rotated = image.NewNRGBA(bounds)
	}

	for y := range h {
		for x := range w {
			pixel := img.At(src.Min.X+x, src.Min.Y+y)
			switch spec.AngleOfRotation {
			case 90:
				rotated.Set(h-1-y, x, pixel)
			case 180:
				rotated.Set(w-1-x, h-1-y, pixel)
			case 270:
				rotated.Set(y, w-1-x, pixel)
			}
		}
	}
	return rotated
}

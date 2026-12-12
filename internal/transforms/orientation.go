package transforms

import (
	"image"
	"log"
)

//flip
//rotate

type RotateSpec struct {
	AngleOfRotation int //will be modded by 360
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
	0:   {flipX: true, flipY: false},  // 0° axis (horizontal flip)
	45:  {flipX: true, flipY: true},   // 45° axis
	90:  {flipX: false, flipY: true},  // 90° axis (vertical flip)
	135: {flipX: true, flipY: true},   // 135° axis
	180: {flipX: true, flipY: false},  // 180° axis (horizontal flip)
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

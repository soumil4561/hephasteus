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

var flipMatrixMap = map[int][4]int{
	0:   {1, -1, 0, 1},  // 0° axis
	45:  {1, -1, 1, -1}, // 45° axis
	90:  {0, 1, 1, -1},  // 90° axis
	135: {-1, 1, -1, 1}, // 135° axis
	180: {-1, 1, 0, 1},  // 180° axis
}

func ProcessImageOrientation(img image.Image, spec *FlipSpec) image.Image {
	bounds := img.Bounds()
	newImage := image.NewRGBA(bounds)

	angleOfAxis := spec.AngleofAxis % 360
	coeffs, ok := flipMatrixMap[angleOfAxis]

	if !ok {
		log.Printf("Incorrect angle of axis: %d", spec.AngleofAxis)
		return img
	}

	for i := bounds.Min.X; i < bounds.Max.X; i++ {
		for j := bounds.Min.Y; j < bounds.Max.Y; j++ {
			pixel := img.At((coeffs[0]*bounds.Max.X)+(coeffs[1]*i), (coeffs[2]*bounds.Max.Y)+(coeffs[3]*j))
			newImage.Set(i, j, pixel)
		}
	}

	return newImage
}

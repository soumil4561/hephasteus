package transforms

import (
	"image"
	"image/color"
	"math"
)

type CropImageSpec struct {
	Width  int
	Height int
	X      int
	Y      int
}

type ResizeImageSpec struct {
	Width  int
	Height int
}

func ProcessImageResize(img image.Image, spec *ResizeImageSpec) image.Image {
	bounds := img.Bounds()
	scaleX := float64(bounds.Dx()) / float64(spec.Width)
	scaleY := float64(bounds.Dy()) / float64(spec.Height)
	newImage := image.NewRGBA(image.Rect(0, 0, spec.Width, spec.Height))

	for i := 0; i < spec.Width; i++ {
		for j := 0; j < spec.Height; j++ {
			xIn := (float64(i)+0.5)*scaleX - 0.5
			yIn := (float64(j)+0.5)*scaleY - 0.5

			x0 := int(math.Floor(xIn))
			x1 := x0 + 1
			y0 := int(math.Floor(yIn))
			y1 := y0 + 1

			dx := xIn - float64(x0)
			dy := yIn - float64(y0)

			r1, g1, b1, a1 := img.At(x0, y0).RGBA()
			r2, g2, b2, a2 := img.At(x1, y0).RGBA()
			r3, g3, b3, a3 := img.At(x0, y1).RGBA()
			r4, g4, b4, a4 := img.At(x1, y1).RGBA()

			r1f, g1f, b1f, af := float64(r1>>8), float64(g1>>8), float64(b1>>8), float64(a1>>8)
			r2f, g2f, b2f, a2f := float64(r2>>8), float64(g2>>8), float64(b2>>8), float64(a2>>8)
			r3f, g3f, b3f, a3f := float64(r3>>8), float64(g3>>8), float64(b3>>8), float64(a3>>8)
			r4f, g4f, b4f, a4f := float64(r4>>8), float64(g4>>8), float64(b4>>8), float64(a4>>8)

			r := (1-dx)*(1-dy)*r1f + dx*(1-dy)*r2f + (1-dx)*dy*r3f + dx*dy*r4f
			g := (1-dx)*(1-dy)*g1f + dx*(1-dy)*g2f + (1-dx)*dy*g3f + dx*dy*g4f
			b := (1-dx)*(1-dy)*b1f + dx*(1-dy)*b2f + (1-dx)*dy*b3f + dx*dy*b4f
			a := (1-dx)*(1-dy)*af + dx*(1-dy)*a2f + (1-dx)*dy*a3f + dx*dy*a4f

			newImage.Set(i, j, color.RGBA{
				Clamp(r), Clamp(g), Clamp(b), Clamp(a),
			})
		}
	}
	return newImage
}

func ProcessImageCrop(img image.Image, spec *CropImageSpec) image.Image {
	bounds := image.Rect(0, 0, spec.Width, spec.Height)
	newImage := image.NewRGBA(bounds)

	for i := 0; i < spec.Width; i++ {
		for j := 0; j < spec.Height; j++ {
			color := img.At(i+spec.X, j+spec.Y)
			newImage.Set(i, j, color)
		}
	}
	return newImage
}

package transforms

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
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
	dst := image.Rect(0, 0, spec.Width, spec.Height)
	src := img.Bounds()
	if spec.Width <= 0 || spec.Height <= 0 {
		return image.NewRGBA(image.Rectangle{})
	}
	if !src.Empty() && (dst.Dx() < src.Dx() || dst.Dy() < src.Dy()) {
		// Shrink before enlarging so mixed-axis resizes need only a small intermediate.
		shrunk := image.NewRGBA(image.Rect(0, 0, min(dst.Dx(), src.Dx()), min(dst.Dy(), src.Dy())))
		downscaleArea(shrunk, img)
		if shrunk.Bounds() == dst {
			return shrunk
		}
		img, src = shrunk, shrunk.Bounds()
	}
	resized := image.NewRGBA(dst)
	draw.ApproxBiLinear.Scale(resized, dst, img, src, draw.Src, nil)
	return resized
}

func downscaleArea(dst *image.RGBA, src image.Image) {
	bounds := src.Bounds()
	sw, sh := int64(bounds.Dx()), int64(bounds.Dy())
	dw, dh := int64(dst.Bounds().Dx()), int64(dst.Bounds().Dy())
	area := uint64(sw) * uint64(sh)
	channel := func(sum uint64) uint8 {
		return uint8((sum + 128*area) / (257 * area))
	}

	// Measure overlaps on an integer grid shared by the source and destination pixels.
	for y := range dh {
		top, bottom := y*sh, (y+1)*sh
		for x := range dw {
			left, right := x*sw, (x+1)*sw
			var red, green, blue, alpha uint64
			for sy := top / dh; sy*dh < bottom; sy++ {
				overlapY := min(bottom, (sy+1)*dh) - max(top, sy*dh)
				for sx := left / dw; sx*dw < right; sx++ {
					overlapX := min(right, (sx+1)*dw) - max(left, sx*dw)
					weight := uint64(overlapX) * uint64(overlapY)
					r, g, b, a := src.At(bounds.Min.X+int(sx), bounds.Min.Y+int(sy)).RGBA()
					red += uint64(r) * weight
					green += uint64(g) * weight
					blue += uint64(b) * weight
					alpha += uint64(a) * weight
				}
			}
			dst.SetRGBA(int(x), int(y), color.RGBA{
				R: channel(red), G: channel(green), B: channel(blue), A: channel(alpha),
			})
		}
	}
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

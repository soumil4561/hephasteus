package transforms

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
)

type TransformSpec struct {
	Filter *FilterSpec      `json:"filter"`
	Format *FormatSpec      `json:"format"`
	Crop   *CropImageSpec   `json:"crop"`
	Resize *ResizeImageSpec `json:"resize"`
	Flip   *FlipSpec        `json:"flip"`
}

func TransformImage(
	img image.Image,
	spec *TransformSpec,
	w io.Writer,
) error {

	if spec.Flip != nil && spec.Flip.AngleofAxis != -1 {
		img = ProcessImageOrientation(img, spec.Flip)
	}

	if spec.Crop != nil {
		img = ProcessImageCrop(img, spec.Crop)
	}

	if spec.Resize != nil {
		img = ProcessImageResize(img, spec.Resize)
	}

	if spec.Filter != nil {
		img = FilterConversionHandler(img, spec.Filter)
	}

	return FormatConversionHandler(spec.Format, w, img)
}

func OpenImage(path string) (image.Image, error) {
	imageFile, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer imageFile.Close()

	image, _, err := image.Decode(imageFile)
	if err != nil {
		return nil, err
	}
	return image, nil
}

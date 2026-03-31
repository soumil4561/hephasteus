package transforms

import (
	"fmt"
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
		fmt.Println("Flipping image")
		img = ProcessImageOrientation(img, spec.Flip)
	}

	if spec.Crop != nil {
		fmt.Println("Cropping image")
		img = ProcessImageCrop(img, spec.Crop)
	}

	if spec.Resize != nil {
		fmt.Println("Resizing image")
		img = ProcessImageResize(img, spec.Resize)
	}

	if spec.Filter != nil {
		fmt.Println("Filtering image")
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

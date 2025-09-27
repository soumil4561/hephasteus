package transforms

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"os"
)

type TransformSpec struct {
	Filter ColorFilterSpec `json:"filter"`
	Format FormatSpec      `json:"format"`
	Crop   CropImageSpec   `json:"crop"`
	Resize ResizeImageSpec `json:"resize`
	Flip   FlipSpec        `json:"flip"`
}

func TransformImage(imageId int, transformDesc TransformSpec, w io.Writer) error {
	//1. process image
	image, err := OpenImage("girl.jpg")
	if err != nil {
		return err
	}
	// image = ProcessImageOrientation(image, transformDesc.Flip)
	// image = ProcessImageCrop(image, transformDesc.Crop)
	image = ProcessImageResize(image, transformDesc.Resize)
	image = FilterConversionHandler(image, transformDesc.Filter)
	return FormatConversionHandler(transformDesc.Format.Format, w, image)
	//2. do the transforms
	//3.result
}

func OpenImage(path string) (image.Image, error) {
	imageFile, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer imageFile.Close()

	image, format, err := image.Decode(imageFile)
	if err != nil {
		return nil, err
	}

	log.Println(format)
	log.Printf("Max: (%d, %d), Min: (%d, %d)", image.Bounds().Max.X, image.Bounds().Max.X, image.Bounds().Min.X, image.Bounds().Min.Y)

	return image, nil
}

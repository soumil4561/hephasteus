package main

import (
	"image-processor/internal/transforms"
	"log"
	"os"
	"sync"
)

func main() {
	log.Println("Worker starting jobs")
	file, err := os.Create("out.jpeg")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var wg sync.WaitGroup
	wg.Add(1)

	spec := transforms.TransformSpec{
		Filter: transforms.ColorFilterSpec{
			// Grayscale: true,
			// Sepia: true,
			// Invert: true,
		},
		Format: transforms.FormatSpec{
			Format: "jpeg",
		},
		Crop: transforms.CropImageSpec{
			Width:  500,
			Height: 500,
			X:      200,
			Y:      200,
		},
		Resize: transforms.ResizeImageSpec{
			Width:  2000,
			Height: 1414,
		},
		Flip: transforms.FlipSpec{
			AngleofAxis: 0,
		},
	}

	go func() {
		defer wg.Done()
		if err := transforms.TransformImage(1, spec, file); err != nil {
			log.Println("convert error:", err)
		}
	}()

	wg.Wait()
	log.Println("All jobs finished")

}

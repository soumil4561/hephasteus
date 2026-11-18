package transforms

import (
	"bytes"
	"fmt"
	"hephaestus/internal/utils"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/labstack/echo/v5"

	_ "golang.org/x/image/webp"
)

type TransformSpec struct {
	Filter *FilterSpec      `json:"filter"`
	Format *FormatSpec      `json:"format"`
	Crop   *CropImageSpec   `json:"crop"`
	Resize *ResizeImageSpec `json:"resize"`
	Flip   *FlipSpec        `json:"flip"`
}

type Transformer struct {
	logger *slog.Logger
}

func NewTransformer(logger *slog.Logger) *Transformer {
	return &Transformer{
		logger: logger,
	}
}

//1. generate a hash for a given transform spec
//2. parse an echo context for all the passed transform params
//3. create a transform pipeline (sort of)

func (t *Transformer) Start(img image.Image, spec *TransformSpec) (image.Image, error) {
	if spec.Flip != nil && spec.Flip.AngleofAxis != -1 {
		t.logger.Debug("Flipping image")
		img = ProcessImageOrientation(img, spec.Flip)
	}
	if spec.Crop != nil {
		t.logger.Debug("Cropping image")
		img = ProcessImageCrop(img, spec.Crop)
	}

	if spec.Resize != nil {
		t.logger.Debug("Resizing image")
		img = ProcessImageResize(img, spec.Resize)
	}

	if spec.Filter != nil {
		t.logger.Debug("Filtering image")
		img = FilterConversionHandler(img, spec.Filter)
	}

	return img, nil
}

func (t *Transformer) GenerateSpecFromEchoContext(c *echo.Context) *TransformSpec {
	spec := &TransformSpec{}

	if f := c.QueryParam("filter"); f != "" {
		spec.Filter = &FilterSpec{
			Filter: f,
		}
	}

	if flipStr := c.QueryParam("flip"); flipStr != "" {
		angle := utils.GetIntQueryParam(c, "flip", -1)
		if angle != -1 {
			spec.Flip = &FlipSpec{
				AngleofAxis: angle,
			}
		}
	}

	if resizeStr := c.QueryParam("resize"); resizeStr != "" {
		// assuming format: resize=800x600
		var width, height int
		_, err := fmt.Sscanf(resizeStr, "%dx%d", &width, &height)
		if err == nil {
			spec.Resize = &ResizeImageSpec{
				Width:  width,
				Height: height,
			}
		}
	}

	if format := c.QueryParam("format"); format != "" {
		quality := utils.GetIntQueryParam(c, "quality", 75)

		spec.Format = &FormatSpec{
			Format:  format,
			Quality: quality,
		}
	}

	if cropStr := c.QueryParam("crop"); cropStr != "" {
		// assumes crop=widthxheight,x,y
		var w, h, x, y int
		_, err := fmt.Sscanf(cropStr, "%dx%d,%d,%d", &w, &h, &x, &y)
		if err == nil {
			spec.Crop = &CropImageSpec{
				Width:  w,
				Height: h,
				X:      x,
				Y:      y,
			}
		}
	}

	return spec
}

func (t *Transformer) ConvertToReader(img image.Image, fmt *FormatSpec) io.Reader {
	buf := new(bytes.Buffer)

	err := FormatConversionHandler(fmt, buf, img)
	if err != nil {
		return nil
	}
	return bytes.NewReader(buf.Bytes())

}

func (t *TransformSpec) String() string {
	parts := []string{}

	if t.Filter != nil {
		parts = append(parts, fmt.Sprintf("filter=%s", t.Filter.Filter))
	}

	if t.Flip != nil {
		parts = append(parts, fmt.Sprintf("flip=%d", t.Flip.AngleofAxis))
	}

	if t.Resize != nil {
		parts = append(parts, fmt.Sprintf("resize=%dx%d", t.Resize.Width, t.Resize.Height))
	}

	if t.Crop != nil {
		parts = append(parts, fmt.Sprintf("crop=%dx%d,%d,%d", t.Crop.Width, t.Crop.Height, t.Crop.X, t.Crop.Y))
	}

	if t.Format != nil {
		parts = append(parts, fmt.Sprintf("format=%s", t.Format.Format))
	}

	return strings.Join(parts, "-")
}

func (t *TransformSpec) Empty() bool {
	if t.Crop == nil && t.Filter == nil && t.Flip == nil && t.Resize == nil && t.Format == nil {
		return true
	}
	return false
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

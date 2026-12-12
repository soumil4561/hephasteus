package transforms

import (
	"bytes"
	"context"
	"fmt"
	"hephaestus/internal/utils"
	"image"
	"image/color"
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
	Rotate *RotateSpec      `json:"rotate,omitempty"`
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

func (t *Transformer) Transform(img image.Image, spec *TransformSpec) (image.Image, error) {
	if spec.Flip != nil && spec.Flip.AngleofAxis != -1 {
		img = ProcessImageOrientation(img, spec.Flip)
	}
	if spec.Rotate != nil {
		img = ProcessImageRotation(img, spec.Rotate)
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

	if t.Rotate != nil {
		parts = append(parts, fmt.Sprintf("rotate=%d", t.Rotate.AngleOfRotation))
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
	if t.Crop == nil && t.Filter == nil && t.Flip == nil && t.Rotate == nil && t.Resize == nil && t.Format == nil {
		return true
	}
	return false
}

type TransformResult struct {
	Width        int
	Height       int
	BytesWritten int64
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (cw *countingWriter) Write(p []byte) (int, error) {
	n, err := cw.w.Write(p)
	cw.n += int64(n)
	return n, err
}

// WriteTransformed applies the transformation pipeline in spec to img, writes
// the encoded output to w, and returns the final dimensions and byte count.
func (t *Transformer) WriteTransformed(
	ctx context.Context,
	img image.Image,
	spec *TransformSpec,
	w io.Writer,
) (*TransformResult, error) {
	t.logger.DebugContext(ctx, "Starting image transformation", "spec", spec)
	transformed, err := t.Transform(img, spec)
	if err != nil {
		return nil, err
	}

	cw := &countingWriter{w: w}
	if err := FormatConversionHandler(spec.Format, cw, transformed); err != nil {
		return nil, err
	}

	bounds := transformed.Bounds()
	return &TransformResult{
		Width:        bounds.Dx(),
		Height:       bounds.Dy(),
		BytesWritten: cw.n,
	}, nil
}

const (
	maxImageDimension = 16_384
	maxImagePixels    = 40_000_000
	maxImageHeader    = 16 << 20
)

func ValidateImageDimensions(width, height int) error {
	if width < 1 || height < 1 {
		return fmt.Errorf("image dimensions %dx%d must be positive", width, height)
	}
	if width > maxImageDimension || height > maxImageDimension || width > maxImagePixels/height {
		return fmt.Errorf("image dimensions %dx%d exceed limits (%d pixels per side and %d pixels total)",
			width, height, maxImageDimension, maxImagePixels)
	}
	return nil
}

// OpenImageFromReader checks dimensions before decoding, replaying the header for streams.
func OpenImageFromReader(r io.Reader) (image.Image, error) {
	var header bytes.Buffer
	config, _, err := image.DecodeConfig(io.TeeReader(io.LimitReader(r, maxImageHeader), &header))
	if err != nil {
		if header.Len() == maxImageHeader {
			return nil, fmt.Errorf("image dimensions could not be read from the first %d bytes: %w", maxImageHeader, err)
		}
		return nil, err
	}
	if err := ValidateImageDimensions(config.Width, config.Height); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(io.MultiReader(&header, r))
	if err != nil {
		return nil, err
	}
	return img, nil
}

// OpenImage opens an image from path, or from os.Stdin when path is "-".
func OpenImage(path string) (image.Image, error) {
	if path == "-" {
		return OpenImageFromReader(os.Stdin)
	}

	imageFile, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer imageFile.Close()

	return OpenImageFromReader(imageFile)
}

type ImageInfo struct {
	Path          string `json:"path,omitempty"`
	FileSizeBytes int64  `json:"file_size_bytes"`
	HasAlpha      bool   `json:"has_alpha,omitempty"`
	BitDepth      int    `json:"bit_depth,omitempty"`
	Width         int    `json:"width"`
	Height        int    `json:"height"`
	Format        string `json:"format"`
	ColorModel    string `json:"color_model"`
}

func (t *Transformer) GetImageInfo(ctx context.Context, r io.Reader) (ImageInfo, error) {
	if err := ctx.Err(); err != nil {
		return ImageInfo{}, err
	}
	config, format, err := image.DecodeConfig(r)
	if err != nil {
		return ImageInfo{}, err
	}

	return ImageInfo{
		Width:      config.Width,
		Height:     config.Height,
		Format:     format,
		ColorModel: colorModelName(config.ColorModel),
	}, nil
}

func colorModelName(m color.Model) string {
	switch m {
	case color.RGBAModel:
		return "RGBA"
	case color.RGBA64Model:
		return "RGBA64"
	case color.NRGBAModel:
		return "NRGBA"
	case color.NRGBA64Model:
		return "NRGBA64"
	case color.AlphaModel:
		return "Alpha"
	case color.Alpha16Model:
		return "Alpha16"
	case color.GrayModel:
		return "Gray"
	case color.Gray16Model:
		return "Gray16"
	case color.CMYKModel:
		return "CMYK"
	case color.YCbCrModel:
		return "YCbCr"
	case color.NYCbCrAModel:
		return "NYCbCrA"
	default:
		if _, ok := m.(color.Palette); ok {
			return "Paletted"
		}
		return fmt.Sprintf("%T", m)
	}
}

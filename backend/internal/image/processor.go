package image

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/minisource/storage/config"
	"github.com/minisource/storage/internal/models"
)

// Processor handles image processing operations
type Processor struct {
	config config.ImageConfig
}

// NewProcessor creates a new image processor
func NewProcessor(cfg config.ImageConfig) *Processor {
	return &Processor{config: cfg}
}

// Process processes an image with the given transformation parameters
func (p *Processor) Process(ctx context.Context, reader io.Reader, params models.ImageTransformRequest) ([]byte, string, error) {
	// Decode image
	img, format, err := image.Decode(reader)
	if err != nil {
		return nil, "", fmt.Errorf("failed to decode image: %w", err)
	}

	// Determine output format
	outputFormat := p.determineOutputFormat(format, params.Format)

	// Apply transformations
	img = p.applyTransformations(img, params)

	// Encode image
	var buf bytes.Buffer
	quality := params.Quality
	if quality == 0 {
		quality = p.config.DefaultQuality
	}

	if err := p.encode(&buf, img, outputFormat, quality); err != nil {
		return nil, "", fmt.Errorf("failed to encode image: %w", err)
	}

	return buf.Bytes(), p.getMimeType(outputFormat), nil
}

// GenerateThumbnail generates a thumbnail of the specified size
func (p *Processor) GenerateThumbnail(ctx context.Context, reader io.Reader, width, height int, format string) ([]byte, error) {
	img, srcFormat, err := image.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// Resize to thumbnail
	thumb := imaging.Thumbnail(img, width, height, imaging.Lanczos)

	// Determine output format
	outputFormat := format
	if outputFormat == "" {
		outputFormat = srcFormat
	}

	// Encode
	var buf bytes.Buffer
	if err := p.encode(&buf, thumb, outputFormat, p.config.DefaultQuality); err != nil {
		return nil, fmt.Errorf("failed to encode thumbnail: %w", err)
	}

	return buf.Bytes(), nil
}

// GenerateAllThumbnails generates thumbnails for all configured sizes
func (p *Processor) GenerateAllThumbnails(ctx context.Context, reader io.Reader, format string) (map[int][]byte, error) {
	img, srcFormat, err := image.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	outputFormat := format
	if outputFormat == "" {
		outputFormat = srcFormat
	}

	thumbnails := make(map[int][]byte)
	for _, size := range p.config.ThumbnailSizes {
		thumb := imaging.Thumbnail(img, size, size, imaging.Lanczos)

		var buf bytes.Buffer
		if err := p.encode(&buf, thumb, outputFormat, p.config.DefaultQuality); err != nil {
			continue
		}

		thumbnails[size] = buf.Bytes()
	}

	return thumbnails, nil
}

// GetDimensions returns the dimensions of an image
func (p *Processor) GetDimensions(reader io.Reader) (int, int, error) {
	cfg, _, err := image.DecodeConfig(reader)
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

func (p *Processor) applyTransformations(img image.Image, params models.ImageTransformRequest) image.Image {
	// Apply rotation first
	if params.Rotate != 0 {
		switch params.Rotate {
		case 90:
			img = imaging.Rotate90(img)
		case 180:
			img = imaging.Rotate180(img)
		case 270:
			img = imaging.Rotate270(img)
		}
	}

	// Apply flip/flop
	if params.Flip {
		img = imaging.FlipV(img)
	}
	if params.Flop {
		img = imaging.FlipH(img)
	}

	// Apply resize
	if params.Width > 0 || params.Height > 0 {
		img = p.resize(img, params)
	}

	// Apply blur
	if params.Blur > 0 {
		sigma := float64(params.Blur) / 10.0
		if sigma < 0.1 {
			sigma = 0.1
		}
		if sigma > 10 {
			sigma = 10
		}
		img = imaging.Blur(img, sigma)
	}

	// Apply sharpen
	if params.Sharpen {
		img = imaging.Sharpen(img, 1.0)
	}

	// Apply grayscale
	if params.Grayscale {
		img = imaging.Grayscale(img)
	}

	return img
}

func (p *Processor) resize(img image.Image, params models.ImageTransformRequest) image.Image {
	width := params.Width
	height := params.Height

	// Enforce max dimensions
	if width > p.config.MaxWidth {
		width = p.config.MaxWidth
	}
	if height > p.config.MaxHeight {
		height = p.config.MaxHeight
	}

	// Determine resize mode
	switch params.Fit {
	case "contain":
		// Resize to fit within bounds while preserving aspect ratio
		if width > 0 && height > 0 {
			return imaging.Fit(img, width, height, imaging.Lanczos)
		}
	case "cover":
		// Resize to fill bounds and crop excess
		if width > 0 && height > 0 {
			return imaging.Fill(img, width, height, imaging.Center, imaging.Lanczos)
		}
	case "fill":
		// Resize to exact dimensions (may distort)
		if width > 0 && height > 0 {
			return imaging.Resize(img, width, height, imaging.Lanczos)
		}
	case "inside":
		// Resize to fit inside, don't enlarge
		bounds := img.Bounds()
		origW := bounds.Dx()
		origH := bounds.Dy()
		if (width == 0 || origW <= width) && (height == 0 || origH <= height) {
			return img
		}
		return imaging.Fit(img, width, height, imaging.Lanczos)
	case "outside":
		// Resize to cover, don't shrink
		bounds := img.Bounds()
		origW := bounds.Dx()
		origH := bounds.Dy()
		if (width > 0 && origW >= width) && (height > 0 && origH >= height) {
			return img
		}
		if width > 0 && height > 0 {
			return imaging.Fill(img, width, height, imaging.Center, imaging.Lanczos)
		}
	default:
		// Default: resize preserving aspect ratio
		if width > 0 && height == 0 {
			return imaging.Resize(img, width, 0, imaging.Lanczos)
		}
		if height > 0 && width == 0 {
			return imaging.Resize(img, 0, height, imaging.Lanczos)
		}
		if width > 0 && height > 0 {
			return imaging.Fit(img, width, height, imaging.Lanczos)
		}
	}

	return img
}

func (p *Processor) determineOutputFormat(srcFormat, requestedFormat string) string {
	if requestedFormat != "" {
		format := strings.ToLower(requestedFormat)
		switch format {
		case "jpeg", "jpg":
			return "jpeg"
		case "png":
			return "png"
		case "gif":
			return "gif"
		case "webp":
			if p.config.EnableWebP {
				return "webp"
			}
			return "jpeg"
		case "avif":
			if p.config.EnableAVIF {
				return "avif"
			}
			return "jpeg"
		}
	}

	// Use source format if supported
	switch strings.ToLower(srcFormat) {
	case "jpeg", "jpg":
		return "jpeg"
	case "png":
		return "png"
	case "gif":
		return "gif"
	default:
		return "jpeg"
	}
}

func (p *Processor) encode(w io.Writer, img image.Image, format string, quality int) error {
	switch format {
	case "jpeg", "jpg":
		return jpeg.Encode(w, img, &jpeg.Options{Quality: quality})
	case "png":
		return png.Encode(w, img)
	case "gif":
		return gif.Encode(w, img, nil)
	default:
		return jpeg.Encode(w, img, &jpeg.Options{Quality: quality})
	}
}

func (p *Processor) getMimeType(format string) string {
	switch format {
	case "jpeg", "jpg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	case "avif":
		return "image/avif"
	default:
		return "image/jpeg"
	}
}

// IsSupported checks if a mime type is a supported image format
func (p *Processor) IsSupported(mimeType string) bool {
	supportedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": p.config.EnableWebP,
		"image/avif": p.config.EnableAVIF,
	}
	return supportedTypes[mimeType]
}

// GetThumbnailSizes returns configured thumbnail sizes
func (p *Processor) GetThumbnailSizes() []int {
	return p.config.ThumbnailSizes
}

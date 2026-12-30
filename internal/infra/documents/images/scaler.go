// Package images makes the small copies of the covers.
package images

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"runtime"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"lum/internal/domain/documents"
)

// mostPixels keeps a small file that declares an enormous image from filling
// the memory, as a decompression bomb does.
const mostPixels = 50_000_000

const quality = 80

// Scaler draws as many images at once as there are processors, since each one
// is held whole in memory while a screen asks for twenty.
type Scaler struct {
	drawing chan struct{}
}

func NewScaler() *Scaler {
	return &Scaler{drawing: make(chan struct{}, runtime.NumCPU())}
}

func (s *Scaler) Scale(original []byte, width int) (*documents.Content, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(original))
	if err != nil || config.Width <= width || config.Height == 0 || config.Width > mostPixels/config.Height {
		return nil, documents.ErrNotScalable
	}
	s.drawing <- struct{}{}
	defer func() { <-s.drawing }()

	source, _, err := image.Decode(bytes.NewReader(original))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", documents.ErrNotScalable, err)
	}
	height := max(1, config.Height*width/config.Width)
	small := image.NewRGBA(image.Rect(0, 0, width, height))
	// JPEG has no transparency: what shows through a cover is paper.
	draw.Draw(small, small.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.BiLinear.Scale(small, small.Bounds(), source, source.Bounds(), draw.Over, nil)

	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, small, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return &documents.Content{MediaType: documents.SmallCoverMediaType, Body: encoded.Bytes()}, nil
}

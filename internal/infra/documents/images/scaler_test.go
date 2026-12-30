package images

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"

	"lum/internal/domain/documents"
)

func drawn(t *testing.T, width, height int, fill color.Color, encode func(*bytes.Buffer, image.Image) error) []byte {
	t.Helper()
	canvas := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(fill), image.Point{}, draw.Src)
	var encoded bytes.Buffer
	if err := encode(&encoded, canvas); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func asJPEG(b *bytes.Buffer, m image.Image) error { return jpeg.Encode(b, m, nil) }
func asPNG(b *bytes.Buffer, m image.Image) error  { return png.Encode(b, m) }

func TestAnImageIsMadeNarrowerKeepingItsProportions(t *testing.T) {
	red := color.NRGBA{R: 200, A: 255}
	tests := []struct {
		name     string
		original []byte
		height   int
		color    color.NRGBA
	}{
		{"a JPEG", drawn(t, 1600, 2400, red, asJPEG), 480, red},
		{"a PNG", drawn(t, 640, 640, red, asPNG), 320, red},
		{"a transparent PNG, on paper", drawn(t, 640, 960, color.Transparent, asPNG), 480, color.NRGBA{255, 255, 255, 255}},
		{"a strip no pixel high once narrower", drawn(t, 1000, 1, red, asPNG), 1, red},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			small, err := NewScaler().Scale(tt.original, 320)
			if err != nil {
				t.Fatal(err)
			}
			if small.MediaType != documents.SmallCoverMediaType {
				t.Errorf("media type = %q", small.MediaType)
			}
			got, err := jpeg.Decode(bytes.NewReader(small.Body))
			if err != nil {
				t.Fatal(err)
			}
			if size := got.Bounds().Size(); size != image.Pt(320, tt.height) {
				t.Errorf("size = %v, want 320×%d", size, tt.height)
			}
			r, g, b, _ := got.At(160, tt.height/2).RGBA()
			for i, pair := range [][2]int{{int(r >> 8), int(tt.color.R)}, {int(g >> 8), int(tt.color.G)}, {int(b >> 8), int(tt.color.B)}} {
				if diff := pair[0] - pair[1]; diff > 6 || diff < -6 {
					t.Errorf("channel %d = %d, want about %d", i, pair[0], pair[1])
				}
			}
		})
	}
}

func TestAnImageWithNoSmallerCopyIsLeftAlone(t *testing.T) {
	whole := drawn(t, 640, 960, color.Black, asPNG)
	tests := map[string][]byte{
		"already narrow": drawn(t, 320, 480, color.Black, asJPEG),
		"not an image":   []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"),
		"cut short":      whole[:len(whole)/2],
		"enormous":       append([]byte("GIF89a"), 0xff, 0xff, 0xff, 0xff, 0, 0, 0),
	}
	for name, original := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := NewScaler().Scale(original, 320); !errors.Is(err, documents.ErrNotScalable) {
				t.Errorf("Scale() = %v, want ErrNotScalable", err)
			}
		})
	}
}

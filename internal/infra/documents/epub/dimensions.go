package epub

import (
	"bytes"
	"encoding/xml"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strconv"
	"strings"

	_ "golang.org/x/image/webp"
)

// size reads an image's size in pixels from its header, without decoding it,
// and answers zero for anything it cannot tell.
func (b *book) size(it *item) (int, int) {
	if size, found := b.sizes[it.id]; found {
		return size[0], size[1]
	}
	var width, height int
	if strings.HasPrefix(it.mediaType, "image/") {
		if raw, err := b.read(it); err == nil {
			width, height = imageSize(it.mediaType, raw)
		}
	}
	b.sizes[it.id] = [2]int{width, height}
	return width, height
}

func imageSize(mediaType string, raw []byte) (int, int) {
	if mediaType == "image/svg+xml" {
		return svgSize(raw)
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return 0, 0
	}
	return config.Width, config.Height
}

// svgSize reads the width and height of an SVG's root element, in pixels or
// unitless, falling back on its viewBox.
func svgSize(raw []byte) (int, int) {
	d := newDecoder(raw)
	for {
		token, err := d.Token()
		if err != nil {
			return 0, 0
		}
		root, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		var width, height, viewBox string
		for _, a := range root.Attr {
			switch a.Name.Local {
			case "width":
				width = a.Value
			case "height":
				height = a.Value
			case "viewBox":
				viewBox = a.Value
			}
		}
		w, wOk := pixels(width)
		h, hOk := pixels(height)
		if wOk && hOk {
			return w, h
		}
		box := strings.FieldsFunc(viewBox, func(r rune) bool { return r == ' ' || r == ',' })
		if len(box) == 4 {
			w, wOk = pixels(box[2])
			h, hOk = pixels(box[3])
			if wOk && hOk {
				return w, h
			}
		}
		return 0, 0
	}
}

func pixels(length string) (int, bool) {
	value, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(length), "px"), 64)
	if err != nil || value <= 0 || math.IsInf(value, 0) {
		return 0, false
	}
	return int(math.Round(value)), true
}

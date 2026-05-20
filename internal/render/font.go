package render

import (
	_ "embed"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
)

//go:embed font/Go-Mono.ttf
var goMonoTTF []byte

func loadFont(size float64) (font.Face, error) {
	f, err := truetype.Parse(goMonoTTF)
	if err != nil {
		return nil, err
	}
	face := truetype.NewFace(f, &truetype.Options{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	return face, nil
}

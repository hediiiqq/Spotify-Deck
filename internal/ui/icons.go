package ui

import (
	"bytes"
	"embed"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed icons/*.png
var icons embed.FS

func decodePNG(data []byte, makeWhite bool) (*ebiten.Image, error) {

	reader := bytes.NewReader(data)

	img, _, err := image.Decode(reader)

	if err != nil {
		return nil, err
	}

	if makeWhite {
		img = toWhite(img)
	}

	return ebiten.NewImageFromImage(img), nil
}

func loadIcons() (map[string]*ebiten.Image, error) {

	files := map[string]string{
		"Computer":   "icons/laptop-minimal.png",
		"Smartphone": "icons/smartphone.png",
		"Tablet":     "icons/tablet.png",
		"TV":         "icons/tv-minimal.png",
		"Speaker":    "icons/speaker.png",
		"Spotify":    "icons/Spotify.png",
		"Smartwatch": "icons/watch.png",
		"Volume1":    "icons/volume-x.png",
		"Volume2":    "icons/volume.png",
		"Volume3":    "icons/volume-1.png",
		"Volume4":    "icons/volume-2.png",
		"DJX":        "icons/djx.png",
		"Shuffle":    "icons/shuffle.png",
		"Repeat":     "icons/repeat.png",
		"Repeat1":    "icons/repeat-1.png",
		"Queue":      "icons/list-music.png",
	}

	res := make(map[string]*ebiten.Image)

	for k, v := range files {

		imgBytes, err := icons.ReadFile(v)
		if err != nil {
			return nil, err
		}

		if k == "DJX" {
			png, err := decodePNG(imgBytes, false)
			if err != nil {
				return nil, err
			}
			res[k] = png
			continue
		}

		png, err := decodePNG(imgBytes, true)
		if err != nil {
			return nil, err
		}
		res[k] = png

	}
	return res, nil

}

func drawIcon(dst *ebiten.Image, img *ebiten.Image, x, y, size float64, clr color.Color) {

	if img == nil {
		return
	}

	dx := img.Bounds().Dx()
	dy := img.Bounds().Dy()

	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(size/float64(dx), size/float64(dy))
	op.GeoM.Translate(x, y)

	if clr != nil {
		op.ColorScale.ScaleWithColor(clr)
	}
	dst.DrawImage(img, op)

}

func toWhite(img image.Image) image.Image {

	out := image.NewNRGBA(img.Bounds())

	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {

			_, _, _, a := img.At(x, y).RGBA()
			a8 := uint8(a >> 8)

			if a8 > 0 {
				out.SetNRGBA(x, y, color.NRGBA{255, 255, 255, a8})
			}
		}
	}

	return out

}

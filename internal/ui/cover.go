package ui

import (
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"

	_ "golang.org/x/image/webp"

	"github.com/hajimehoshi/ebiten/v2"
)

type coverResult struct {
	url string
	img image.Image
	c1  color.RGBA
	c2  color.RGBA
}

type colorKey struct {
	r uint8
	g uint8
	b uint8
}

type rgbF struct {
	r, g, b float64
}

func downloadCover(url string) (image.Image, error) {

	reps, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {

		}
	}(reps.Body)

	if reps.StatusCode != 200 {
		return nil, fmt.Errorf("status code %d", reps.StatusCode)
	}

	img, _, err := image.Decode(reps.Body)

	if err != nil {
		return nil, err
	}

	return img, nil

}

func extractColors(img image.Image) (color.RGBA, color.RGBA) {

	colors := make(map[colorKey]int)

	bounds := img.Bounds()

	for y := bounds.Min.Y; y < bounds.Max.Y; y += 8 {
		for x := bounds.Min.X; x < bounds.Max.X; x += 8 {
			r, g, b, _ := img.At(x, y).RGBA()

			r8 := uint8(r >> 8)
			g8 := uint8(g >> 8)
			b8 := uint8(b >> 8)

			maxC := max(r8, g8, b8)
			minC := min(r8, g8, b8)

			if maxC < 40 || minC > 220 {
				continue
			}

			clr := colorKey{
				r: r8/32*32 + 16,
				g: g8/32*32 + 16,
				b: b8/32*32 + 16,
			}

			colors[clr] += 1 + int(maxC-minC)/16

		}

	}

	if len(colors) == 0 {
		return color.RGBA{65, 65, 72, 255}, color.RGBA{40, 40, 46, 255}
	}

	var firstKey colorKey
	var bestCount int = 0

	for k, v := range colors {
		if v > bestCount {
			bestCount = v
			firstKey = k
		}
	}

	var secondKey colorKey
	var secondBest int = 0

	for k, v := range colors {
		r := absDiff(k.r, firstKey.r)
		g := absDiff(k.g, firstKey.g)
		b := absDiff(k.b, firstKey.b)
		diff := r + g + b

		if diff > 100 && v > secondBest {
			secondBest = v
			secondKey = k
		}
	}

	if secondBest == 0 {
		return dimColor(firstKey, 0.8), dimColor(firstKey, 0.45)
	}

	return dimColor(firstKey, 0.8), dimColor(secondKey, 0.8)

}

func makeGradient(img *ebiten.Image, c1, c2 color.RGBA) *ebiten.Image {

	dark := color.RGBA{18, 18, 18, 255}

	img.Set(0, 0, c1)
	img.Set(1, 0, c2)
	img.Set(0, 1, dark)
	img.Set(1, 1, dark)

	return img
}

func absDiff(a, b uint8) int {

	if a > b {
		return int(a - b)
	} else {
		return int(b - a)
	}

}

func dimColor(k colorKey, factor float64) color.RGBA {

	r := float64(k.r) * factor
	g := float64(k.g) * factor
	b := float64(k.b) * factor

	return color.RGBA{uint8(r), uint8(g), uint8(b), 255}

}

func roundCover(src *ebiten.Image, size int, radius float32) *ebiten.Image {

	out := ebiten.NewImage(size, size)

	fillRoundedRect(out, 0, 0, float32(size), float32(size), radius, color.White)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.Blend = ebiten.BlendSourceIn
	op.GeoM.Scale(float64(size)/float64(src.Bounds().Dx()), float64(size)/float64(src.Bounds().Dy()))
	out.DrawImage(src, op)
	return out

}

func toRGBF(c color.RGBA) rgbF {

	r := float64(c.R)
	g := float64(c.G)
	b := float64(c.B)
	return rgbF{r, g, b}
}

func toRGBA(f rgbF) color.RGBA {

	r := uint8(f.r)
	g := uint8(f.g)
	b := uint8(f.b)

	return color.RGBA{r, g, b, 255}

}

func lerpRGB(cur, target rgbF, t float64) rgbF {

	r := cur.r + (target.r-cur.r)*t
	g := cur.g + (target.g-cur.g)*t
	b := cur.b + (target.b-cur.b)*t
	return rgbF{r, g, b}
}

func targetAlpha(visible bool) float64 {

	if visible {
		return 1.0
	} else {
		return 0.0
	}

}

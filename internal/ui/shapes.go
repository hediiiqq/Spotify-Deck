package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type uiRect struct {
	x float32
	y float32
	w float32
	h float32
}

func (u uiRect) contains(px, py int) bool {

	if float32(px) >= u.x && float32(px) <= u.x+u.w && float32(py) >= u.y && float32(py) <= u.y+u.h {
		return true
	}
	return false

}

func roundedRectPath(x, y, w, h, r float32) vector.Path {

	if r > w/2 {
		r = w / 2
	}

	if r > h/2 {
		r = h / 2
	}

	var p vector.Path

	p.MoveTo(x+r, y)

	p.LineTo(x+w-r, y)
	p.ArcTo(x+w, y, x+w, y+r, r)

	p.LineTo(x+w, y+h-r)
	p.ArcTo(x+w, y+h, x+w-r, y+h, r)

	p.LineTo(x+r, y+h)
	p.ArcTo(x, y+h, x, y+h-r, r)

	p.LineTo(x, y+r)
	p.ArcTo(x, y, x+r, y, r)

	p.Close()

	return p
}

func fillRoundedRect(dst *ebiten.Image, x, y, w, h, r float32, clr color.Color) {

	path := roundedRectPath(x, y, w, h, r)

	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)

	vector.FillPath(dst, &path, nil, op)

}

func strokeRoundedRect(dst *ebiten.Image, x, y, w, h, r, lineWidth float32, clr color.Color) {

	path := roundedRectPath(x, y, w, h, r)

	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)

	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: lineWidth}, op)

}

func fillTriangle(dst *ebiten.Image, x1, y1, x2, y2, x3, y3 float32, clr color.Color) {

	var p vector.Path

	p.MoveTo(x1, y1)
	p.LineTo(x2, y2)
	p.LineTo(x3, y3)
	p.Close()
	op := &vector.DrawPathOptions{}
	op.AntiAlias = true
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(dst, &p, nil, op)

}

func lerp(cur, target, t float64) float64 {

	res := cur + (target-cur)*t

	if math.Abs(target-res) < 0.005 {
		return target
	}

	return res

}

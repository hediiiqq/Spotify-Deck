package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Marquee struct {
	buf         *ebiten.Image
	width       float64
	gap         float64
	speed       float64
	pauseFrames int
	lastText    string
	textWidth   float64
	offset      float64
	wait        int
}

func NewMarquee(width, height int) *Marquee {

	buf := ebiten.NewImage(width, height)

	return &Marquee{
		buf:         buf,
		gap:         60,
		speed:       0.8,
		pauseFrames: 120,
		width:       float64(width),
	}

}

func (m *Marquee) Update(str string, face text.Face) {

	if str != m.lastText {
		m.lastText = str
		m.offset = 0
		m.wait = m.pauseFrames
		w, _ := text.Measure(str, face, 0)
		m.textWidth = w
	}

	if m.textWidth <= m.width {
		return
	}

	if m.wait > 0 {
		m.wait--
		return
	}

	m.offset += m.speed

	period := m.textWidth + m.gap

	if m.offset >= period {
		m.offset = 0
		m.wait = m.pauseFrames
	}

}

func (m *Marquee) Draw(screen *ebiten.Image, x, y float64, face text.Face, clr color.Color) {

	m.buf.Clear()

	if m.textWidth <= m.width {
		op := &text.DrawOptions{}
		op.ColorScale.ScaleWithColor(clr)
		text.Draw(m.buf, m.lastText, face, op)
	} else {
		op1 := &text.DrawOptions{}
		op1.GeoM.Translate(-m.offset, 0)
		op1.ColorScale.ScaleWithColor(clr)
		op2 := &text.DrawOptions{}
		op2.GeoM.Translate(-m.offset+m.textWidth+m.gap, 0)
		op1.ColorScale.ScaleWithColor(clr)
		text.Draw(m.buf, m.lastText, face, op1)
		text.Draw(m.buf, m.lastText, face, op2)
	}

	screenOp := &ebiten.DrawImageOptions{}
	screenOp.GeoM.Translate(x, y)

	screen.DrawImage(m.buf, screenOp)

}

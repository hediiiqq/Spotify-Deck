package ui

import (
	"fmt"
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	queueViewX     = 42
	queueViewY     = 84
	queueViewW     = 716
	queueViewH     = 382
	queueRowH      = 64.0
	queueRowGap    = 6.0
	queueRowStride = 70.0
)

var rectQueueClose = uiRect{722, 20, 36, 36}

func (a *App) queueMaxScroll() float64 {
	if len(a.queue) == 0 {
		return 0
	}
	total := float64(len(a.queue))*queueRowStride - queueRowGap
	maxScroll := total - float64(queueViewH)
	if maxScroll < 0 {
		return 0
	}
	return maxScroll
}

func (a *App) clampQueueScroll() {
	if a.queueScroll < 0 {
		a.queueScroll = 0
	}
	maxScroll := a.queueMaxScroll()
	if a.queueScroll > maxScroll {
		a.queueScroll = maxScroll
	}
}

func (a *App) queueTrackIndexAt(mx, my int) int {
	if mx < queueViewX || mx > queueViewX+queueViewW || my < queueViewY || my > queueViewY+queueViewH {
		return -1
	}
	relY := float64(my-queueViewY) + a.queueScroll
	if relY < 0 {
		return -1
	}
	idx := int(relY / queueRowStride)
	if idx < 0 || idx >= len(a.queue) {
		return -1
	}
	if relY-float64(idx)*queueRowStride > queueRowH {
		return -1
	}
	return idx
}

func (a *App) drawQueueModal(screen *ebiten.Image) {
	vector.FillRect(screen, 0, 0, 800, 480, color.NRGBA{14, 14, 18, 232}, false)

	titleOp := &text.DrawOptions{}
	titleOp.ColorScale.ScaleWithColor(color.White)
	titleOp.GeoM.Translate(42, 20)
	text.Draw(screen, "Next in Queue", a.fonts.Artist, titleOp)

	if len(a.queue) > 0 {
		subOp := &text.DrawOptions{}
		subOp.ColorScale.ScaleWithColor(color.NRGBA{255, 255, 255, 130})
		subOp.GeoM.Translate(42, 49)
		text.Draw(screen, fmt.Sprintf("%d tracks", len(a.queue)), a.fonts.Small, subOp)
	}

	fillRoundedRect(screen, rectQueueClose.x, rectQueueClose.y, rectQueueClose.w, rectQueueClose.h, 18, color.NRGBA{255, 255, 255, 24})
	strokeRoundedRect(screen, rectQueueClose.x, rectQueueClose.y, rectQueueClose.w, rectQueueClose.h, 18, 1, color.NRGBA{255, 255, 255, 45})
	vector.StrokeLine(screen, 734, 32, 746, 44, 2.0, color.NRGBA{255, 255, 255, 220}, true)
	vector.StrokeLine(screen, 746, 32, 734, 44, 2.0, color.NRGBA{255, 255, 255, 220}, true)

	vector.FillRect(screen, 42, 74, 716, 1, color.NRGBA{255, 255, 255, 22}, false)

	if len(a.queue) == 0 {
		emptyOp := &text.DrawOptions{}
		emptyOp.ColorScale.ScaleWithColor(color.NRGBA{255, 255, 255, 140})
		emptyOp.GeoM.Translate(400, 250)
		emptyOp.PrimaryAlign = text.AlignCenter
		text.Draw(screen, "Queue is empty", a.fonts.Artist, emptyOp)
		return
	}

	maxScroll := a.queueMaxScroll()
	rowW := float32(queueViewW)
	if maxScroll > 0 {
		rowW = float32(queueViewW - 14)
	}

	a.queueBuf.Clear()
	for i, track := range a.queue {
		y := float64(i)*queueRowStride - a.queueScroll
		if y+queueRowH < 0 || y > float64(queueViewH) {
			continue
		}

		fillRoundedRect(a.queueBuf, 0, float32(y), rowW, float32(queueRowH), 14, color.NRGBA{255, 255, 255, 16})
		strokeRoundedRect(a.queueBuf, 0, float32(y), rowW, float32(queueRowH), 14, 1, color.NRGBA{255, 255, 255, 24})

		idxOp := &text.DrawOptions{}
		idxOp.ColorScale.ScaleWithColor(color.NRGBA{255, 255, 255, 120})
		idxOp.PrimaryAlign = text.AlignCenter
		idxOp.GeoM.Translate(24, y+22)
		text.Draw(a.queueBuf, strconv.Itoa(i+1), a.fonts.Small, idxOp)

		if cover, ok := a.queueCovers[track.Image]; ok && cover != nil {
			covOp := &ebiten.DrawImageOptions{}
			covOp.GeoM.Translate(48, y+8)
			a.queueBuf.DrawImage(cover, covOp)
		} else {
			fillRoundedRect(a.queueBuf, 48, float32(y+8), 48, 48, 8, color.NRGBA{255, 255, 255, 24})
		}

		nameOp := &text.DrawOptions{}
		nameOp.ColorScale.ScaleWithColor(color.White)
		nameOp.GeoM.Translate(110, y+11)
		text.Draw(a.queueBuf, truncateRunes(track.Name, 36), a.fonts.Medium, nameOp)

		artOp := &text.DrawOptions{}
		artOp.ColorScale.ScaleWithColor(color.NRGBA{255, 255, 255, 145})
		artOp.GeoM.Translate(110, y+35)
		text.Draw(a.queueBuf, truncateRunes(track.Artist, 42), a.fonts.Small, artOp)

		durOp := &text.DrawOptions{}
		durOp.ColorScale.ScaleWithColor(color.NRGBA{255, 255, 255, 155})
		durOp.PrimaryAlign = text.AlignEnd
		durOp.GeoM.Translate(float64(rowW)-18, y+22)
		text.Draw(a.queueBuf, formatDuration(track.Duration), a.fonts.Small, durOp)
	}

	bufOp := &ebiten.DrawImageOptions{}
	bufOp.GeoM.Translate(queueViewX, queueViewY)
	screen.DrawImage(a.queueBuf, bufOp)

	if maxScroll > 0 {
		barX := float32(queueViewX + queueViewW - 5)
		barY := float32(queueViewY + 4)
		barH := float32(queueViewH - 8)
		barW := float32(4)

		fillRoundedRect(screen, barX, barY, barW, barH, 2, color.NRGBA{255, 255, 255, 25})

		totalH := float64(len(a.queue))*queueRowStride - queueRowGap
		thumbH := float32(float64(barH) * (float64(queueViewH) / totalH))
		if thumbH < 28 {
			thumbH = 28
		}
		thumbY := barY + float32((a.queueScroll/maxScroll)*float64(barH-thumbH))
		fillRoundedRect(screen, barX, thumbY, barW, thumbH, 2, color.NRGBA{255, 255, 255, 165})
	}
}

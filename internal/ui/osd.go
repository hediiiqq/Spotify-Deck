package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var rectSeek uiRect = uiRect{385, 265, 373, 44}
var rectPrev uiRect = uiRect{288, 392, 52, 46}
var rectPlay uiRect = uiRect{360, 392, 80, 46}
var rectNext uiRect = uiRect{460, 392, 52, 46}
var rectLike uiRect = uiRect{64, 392, 52, 46}
var rectDevice uiRect = uiRect{548, 26, 210, 42}
var rectCover uiRect = uiRect{42, 44, 310, 310}
var rectShuffle uiRect = uiRect{216, 392, 52, 46}
var rectRepeat uiRect = uiRect{532, 392, 52, 46}
var rectQueue uiRect = uiRect{684, 392, 52, 46}

func (a *App) drawVolumeOSD(screen *ebiten.Image) {

	fillRoundedRect(screen, 210, 18, 380, 56, 46, color.NRGBA{20, 20, 24, 215})
	strokeRoundedRect(screen, 210, 18, 380, 56, 46, 1.5, color.NRGBA{255, 255, 255, 55})

	fillRoundedRect(screen, 268, 43, 235, 6, 3, color.NRGBA{255, 255, 255, 60})

	fillW := 240 * float32(a.state.Volume) / 100

	if fillW > 0 {
		fillRoundedRect(screen, 268, 43, fillW, 6, 3, color.NRGBA{30, 215, 96, 255})
		vector.FillCircle(screen, 268+fillW, 46, 8, color.NRGBA{30, 215, 96, 255}, true)
	}

	volOp := &text.DrawOptions{}
	volOp.GeoM.Translate(560, 32)
	volOp.PrimaryAlign = text.AlignEnd
	text.Draw(screen, fmt.Sprintf("%d%%", a.state.Volume), a.fonts.Artist, volOp)

	switch {
	case a.state.Volume == 0:
		drawIcon(screen, a.icons["Volume1"], 232, 34, 24, color.White)
	case a.state.Volume > 0 && a.state.Volume <= 33:
		drawIcon(screen, a.icons["Volume2"], 232, 34, 24, color.White)
	case a.state.Volume > 33 && a.state.Volume <= 67:
		drawIcon(screen, a.icons["Volume3"], 232, 34, 24, color.White)
	case a.state.Volume > 67:
		drawIcon(screen, a.icons["Volume4"], 232, 34, 24, color.White)

	}

}

func (a *App) drawControlsOSD(screen *ebiten.Image) {

	// капсула звука

	fillRoundedRect(screen, rectSeek.x, rectSeek.y, rectSeek.w, rectSeek.h, 22, color.NRGBA{255, 255, 255, 26})
	strokeRoundedRect(screen, rectSeek.x, rectSeek.y, rectSeek.w, rectSeek.h, 22, 1.5, color.NRGBA{255, 255, 255, 65})

	// полоса звука

	barX := rectSeek.x + 18
	barW := rectSeek.w - 36
	barY := rectSeek.y + 19

	fillRoundedRect(screen, barX, barY, barW, 6, 3, color.NRGBA{255, 255, 255, 65})

	if a.state.Duration > 0 {
		fillW := barW * float32(a.state.Progress) / float32(a.state.Duration)

		fillRoundedRect(screen, barX, barY, fillW, 6, 3, color.White)
		vector.FillCircle(screen, barX+fillW, rectSeek.y+22, 8, color.White, true)
	}

	// таймеры

	durationOp := &text.DrawOptions{} // таймер сколько прослушанно
	durationOp.GeoM.Translate(385, 318)
	durationOp.ColorScale.ScaleWithColor(color.NRGBA{R: 255, G: 255, B: 255, A: 170})
	text.Draw(screen, formatDuration(a.state.Progress), a.fonts.Small, durationOp)

	allDurOp := &text.DrawOptions{} // таймер всей длительности трека
	allDurOp.GeoM.Translate(758, 318)
	allDurOp.ColorScale.ScaleWithColor(color.NRGBA{R: 255, G: 255, B: 255, A: 170})
	allDurOp.PrimaryAlign = text.AlignEnd
	text.Draw(screen, formatDuration(a.state.Duration), a.fonts.Small, allDurOp)

	// панель для кнопок

	fillRoundedRect(screen, 42, 378, 716, 74, 37, color.NRGBA{255, 255, 255, 20})
	strokeRoundedRect(screen, 42, 378, 716, 74, 37, 1.5, color.NRGBA{255, 255, 255, 65})

	// кнопки play pause

	fillRoundedRect(screen, rectPlay.x, rectPlay.y, rectPlay.w, rectPlay.h, 23, color.NRGBA{255, 255, 255, 55})
	strokeRoundedRect(screen, rectPlay.x, rectPlay.y, rectPlay.w, rectPlay.h, 23, 1, color.NRGBA{255, 255, 255, 70})

	if a.state.Playing {
		fillRoundedRect(screen, 392, 405, 5, 20, 2, color.White)
		fillRoundedRect(screen, 403, 405, 5, 20, 2, color.White)
	} else {
		fillTriangle(screen, 394, 404, 394, 426, 412, 415, color.White)
	}

	// кнопки prev next Like

	// prev

	fillRoundedRect(screen, 304, 406, 3.5, 18, 1.5, color.White)
	fillTriangle(screen, 323, 406, 323, 424, 308, 415, color.White)

	// next

	fillTriangle(screen, 477, 406, 477, 424, 492, 415, color.White)
	fillRoundedRect(screen, 493, 406, 3.5, 18, 1.5, color.White)

	// like

	var colorL color.NRGBA

	if a.state.Liked {
		colorL = color.NRGBA{30, 215, 96, 255}
	} else {
		colorL = color.NRGBA{165, 165, 175, 255}
	}

	vector.FillCircle(screen, 85, 412, 6, colorL, true)
	vector.FillCircle(screen, 95, 412, 6, colorL, true)
	fillTriangle(screen, 79.5, 414, 100.5, 414, 90, 426, colorL)

	// device

	fillRoundedRect(screen, rectDevice.x, rectDevice.y, rectDevice.w, rectDevice.h, 21, color.NRGBA{255, 255, 255, 25})
	strokeRoundedRect(screen, rectDevice.x, rectDevice.y, rectDevice.w, rectDevice.h, 21, 1, color.NRGBA{255, 255, 255, 65})

	deviceName := a.state.Device

	if deviceName == "" {
		deviceName = "Devices"
	}

	devOp := &text.DrawOptions{}
	devOp.GeoM.Translate(665, 39)
	devOp.PrimaryAlign = text.AlignCenter
	text.Draw(screen, truncateRunes(deviceName, 16), a.fonts.Small, devOp)

	icon := a.icons[a.state.DeviceType]

	if icon == nil {
		icon = a.icons["Speaker"]
	}

	drawIcon(screen, icon, float64(rectDevice.x+14), float64(rectDevice.y+11), 20, color.White)

	// shuffle

	if a.state.Shuffle {
		drawIcon(screen, a.icons["Shuffle"], 231, 404, 22, color.RGBA{30, 215, 96, 255})
		vector.FillCircle(screen, 242, 432, 2.5, color.RGBA{30, 215, 96, 255}, true)
	} else {
		drawIcon(screen, a.icons["Shuffle"], 231, 404, 22, color.NRGBA{255, 255, 255, 140})
	}

	// repeat

	switch a.state.Repeat {
	case "context":
		{
			drawIcon(screen, a.icons["Repeat"], 547, 404, 22, color.RGBA{30, 215, 96, 255})
			vector.FillCircle(screen, 558, 432, 2.5, color.RGBA{30, 215, 96, 255}, true)
		}
	case "track":
		{
			drawIcon(screen, a.icons["Repeat1"], 547, 404, 22, color.RGBA{30, 215, 96, 255})
			vector.FillCircle(screen, 558, 432, 2.5, color.RGBA{30, 215, 96, 255}, true)
		}
	default:
		{
			drawIcon(screen, a.icons["Repeat"], 547, 404, 22, color.NRGBA{255, 255, 255, 140})
		}

	}

	// queue
	drawIcon(screen, a.icons["Queue"], 699, 404, 22, color.NRGBA{255, 255, 255, 190})

}

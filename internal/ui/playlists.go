package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func playlistToggleRect(i int) uiRect {

	col := i % 2
	row := i / 2

	x := float32(42 + col*366)
	y := float32(82 + row*90)

	return uiRect{
		x: x,
		y: y,
		w: 350,
		h: 76,
	}
}

func truncateRunes(s string, maxLen int) string {

	runes := []rune(s)

	if len(runes) > maxLen {
		return string(runes[:maxLen]) + "..."
	}

	return s
}

func (a *App) drawPlaylistDrawer(screen *ebiten.Image) {

	vector.FillRect(screen, 0, 0, 800, 480, color.NRGBA{14, 14, 18, 215}, false)

	// title
	titleOp := &text.DrawOptions{}
	titleOp.GeoM.Translate(42, 26)
	text.Draw(screen, fmt.Sprint("Playlists"), a.fonts.Artist, titleOp)

	// полоска - ручка

	fillRoundedRect(screen, 360, 456, 80, 5, 2.5, color.NRGBA{255, 255, 255, 110})

	if len(a.playlist) == 0 {
		loadOp := &text.DrawOptions{}
		loadOp.GeoM.Translate(400, 240)
		loadOp.PrimaryAlign = text.AlignCenter
		text.Draw(screen, fmt.Sprint("Loading ..."), a.fonts.Small, loadOp)
	} else {
		for i, p := range a.playlist {
			if i >= 8 {
				break
			}
			title := playlistToggleRect(i)
			fillRoundedRect(screen, title.x, title.y, title.w, title.h, 10, color.NRGBA{255, 255, 255, 24})

			if img := a.playlistCovers[p.ID]; img != nil {
				plCovOp := &ebiten.DrawImageOptions{}
				plCovOp.GeoM.Translate(float64(title.x), float64(title.y))
				screen.DrawImage(img, plCovOp)
			} else {
				fillRoundedRect(screen, title.x, title.y, 76, 76, 8, color.NRGBA{255, 255, 255, 35})
			}
			name := truncateRunes(p.Name, 22)
			nameOp := &text.DrawOptions{}
			nameOp.GeoM.Translate(float64(title.x+92), float64(title.y+27))
			text.Draw(screen, name, a.fonts.Medium, nameOp)
		}
	}

}

package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var rectModal uiRect = uiRect{170, 65, 460, 350}
var rectModalClose uiRect = uiRect{584, 80, 32, 32}

func deviceRowRect(i int) uiRect {
	return uiRect{
		x: 186,
		y: float32(142 + i*62),
		w: 428,
		h: 54,
	}
}

func (a *App) drawDevicesModal(screen *ebiten.Image) {
	// затемнение экрана
	vector.FillRect(screen, 0, 0, 800, 480, color.NRGBA{0, 0, 0, 145}, false)

	// карточка

	fillRoundedRect(screen, rectModal.x, rectModal.y, rectModal.w, rectModal.h, 22, color.NRGBA{26, 26, 30, 235})
	strokeRoundedRect(screen, rectModal.x, rectModal.y, rectModal.w, rectModal.h, 22, 1.5, color.NRGBA{255, 255, 255, 65})

	// заголовок

	deviceTitleOp := &text.DrawOptions{}
	deviceTitleOp.ColorScale.ScaleWithColor(color.White)
	deviceTitleOp.GeoM.Translate(196, 86)
	text.Draw(screen, fmt.Sprint("Connect to a device"), a.fonts.Artist, deviceTitleOp)
	// кнопка закрытия

	vector.StrokeLine(screen, 593, 91, 607, 105, 2.0, color.NRGBA{255, 255, 255, 190}, true)
	vector.StrokeLine(screen, 607, 91, 593, 105, 2.0, color.NRGBA{255, 255, 255, 190}, true)

	// поиск устройств

	if len(a.devices) == 0 {
		searchDeviceOp := &text.DrawOptions{}
		searchDeviceOp.ColorScale.ScaleWithColor(color.NRGBA{56, 56, 56, 175})
		searchDeviceOp.GeoM.Translate(400, 230)
		searchDeviceOp.PrimaryAlign = text.AlignCenter
		text.Draw(screen, fmt.Sprint("Searching devices ... "), a.fonts.Small, searchDeviceOp)
	} else {

		for i, dev := range a.devices {

			if i >= 4 {
				break
			}

			row := deviceRowRect(i)

			ic, ok := a.icons[dev.Type]
			if !ok {
				ic = a.icons["Speaker"]
			}

			if dev.Active {
				// подложка
				fillRoundedRect(screen, row.x, row.y, row.w, row.h, 12, color.NRGBA{255, 255, 255, 25})
				// отоюражение активного устройства
				devNameOp := &text.DrawOptions{}
				devNameOp.ColorScale.ScaleWithColor(color.NRGBA{30, 215, 96, 255})
				devNameOp.GeoM.Translate(float64(row.x+56), float64(row.y+8))
				text.Draw(screen, dev.Name, a.fonts.Small, devNameOp)
				// надписть что эо устройство сейчас используется
				devNameOp1 := &text.DrawOptions{}
				devNameOp1.ColorScale.ScaleWithColor(color.NRGBA{30, 215, 96, 190})
				devNameOp1.GeoM.Translate(float64(row.x+56), float64(row.y+30))
				text.Draw(screen, fmt.Sprint("Current device"), a.fonts.Small, devNameOp1)
				// icon

				drawIcon(screen, ic, float64(row.x+18), float64(row.y+15), 24, color.NRGBA{30, 215, 96, 255})
			} else {
				// отображение других устройств
				devNameOp := &text.DrawOptions{}
				devNameOp.ColorScale.ScaleWithColor(color.White)
				devNameOp.GeoM.Translate(float64(row.x+56), float64(row.y+8))
				text.Draw(screen, dev.Name, a.fonts.Small, devNameOp)
				// отобажение типа устройства
				devNameOp1 := &text.DrawOptions{}
				devNameOp1.ColorScale.ScaleWithColor(color.NRGBA{255, 255, 255, 140})
				devNameOp1.GeoM.Translate(float64(row.x+56), float64(row.y+30))
				text.Draw(screen, dev.Type, a.fonts.Small, devNameOp1)

				drawIcon(screen, ic, float64(row.x+18), float64(row.y+15), 24, color.White)
			}
		}

	}

}

package ui

import (
	"context"
	"image/color"
	"log"
	"time"

	"spotify-deck/internal/spotify"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const outsideWidth = 800
const outsideHeight = 480

type App struct {
	ctx           context.Context
	service       *spotify.Service
	state         spotify.State
	coverUrl      string
	coverImg      *ebiten.Image
	bgImg         *ebiten.Image
	coverCh       chan coverResult
	fonts         *Fonts
	titleMarquee  *Marquee
	artistMarquee *Marquee
	volShowUntil  time.Time
	osdShowUntil  time.Time
	devices       []spotify.Device
	devicesOpen   bool
	devicesCh     chan []spotify.Device
	icons         map[string]*ebiten.Image
}

func (a *App) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {

	return 800, 480
}

func NewApp(ctx context.Context, service *spotify.Service) *App {

	titleMarquee := NewMarquee(373, 55)
	artistMarquee := NewMarquee(373, 35)

	iconS, err := loadIcons()
	if err != nil {
		log.Fatal(err)
	}

	devicesCh := make(chan []spotify.Device, 1)

	coverCh := make(chan coverResult, 1)
	fonts, err := loadFonts()
	if err != nil {
		log.Fatal(err)
	}
	return &App{ctx: ctx, service: service, coverCh: coverCh, fonts: fonts, titleMarquee: titleMarquee, artistMarquee: artistMarquee, devicesCh: devicesCh, icons: iconS}
}

func (a *App) Update() error {

	a.state = a.service.ReadState()

	var url string

	if a.state.Image != "" && a.state.Image != a.coverUrl {
		a.coverUrl = a.state.Image
		url = a.state.Image
		go func() {
			img, err := downloadCover(url)
			if err != nil {
				log.Println(err)
				return
			}
			c1, c2 := extractColors(img)
			a.coverCh <- coverResult{url: url, img: img, c1: c1, c2: c2}
		}()

	}

	select {
	case res := <-a.coverCh:
		if res.url == a.coverUrl {
			raw := ebiten.NewImageFromImage(res.img)
			a.coverImg = roundCover(raw, 310, 16)
			a.bgImg = makeGradient(res.c1, res.c2)
		}
	default:

	}

	select {
	case list := <-a.devicesCh:
		{
			a.devices = list
		}
	default:
	}

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		go func() {
			err := a.service.TogglePlayPause(a.ctx)
			if err != nil {
				log.Println(err)
				return
			}
		}()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		go func() {
			err := a.service.Next(a.ctx)
			if err != nil {
				log.Println(err)
				return
			}
		}()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
		go func() {
			err := a.service.Previous(a.ctx)
			if err != nil {
				log.Println(err)
				return
			}
		}()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		go func() {
			err := a.service.ToggleLike(a.ctx)
			if err != nil {
				log.Println(err)
				return
			}

		}()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		a.service.AdjustVolume(a.ctx, 5)
		a.volShowUntil = time.Now().Add(2 * time.Second)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		a.service.AdjustVolume(a.ctx, -5)
		a.volShowUntil = time.Now().Add(2 * time.Second)
	}

	_, wheelY := ebiten.Wheel()

	if wheelY > 0 {
		a.service.AdjustVolume(a.ctx, 5)
		a.volShowUntil = time.Now().Add(2 * time.Second)
	}

	if wheelY < 0 {
		a.service.AdjustVolume(a.ctx, -5)
		a.volShowUntil = time.Now().Add(2 * time.Second)
	}

	a.titleMarquee.Update(a.state.Name, a.fonts.Title)
	a.artistMarquee.Update(a.state.Artist, a.fonts.Artist)

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {

		mx, my := ebiten.CursorPosition()

		if a.devicesOpen {
			if rectModalClose.contains(mx, my) || !rectModal.contains(mx, my) {
				a.devicesOpen = false
			} else {
				for i, dev := range a.devices {

					if i >= 4 {
						break
					}

					if deviceRowRect(i).contains(mx, my) {
						devID := dev.ID
						go func() {
							err := a.service.TransferPlayback(a.ctx, devID)
							if err != nil {
								log.Println(err)
								return
							}

						}()
						a.devicesOpen = false
						break
					}

				}
			}
		} else if !a.osdVisible() {
			a.osdShowUntil = time.Now().Add(4 * time.Second)
		} else {
			switch {
			case rectPrev.contains(mx, my):
				go func() {
					err := a.service.Previous(a.ctx)
					if err != nil {
						log.Println(err)
						return
					}
				}()
				a.osdShowUntil = time.Now().Add(4 * time.Second)
			case rectPlay.contains(mx, my):
				go func() {
					err := a.service.TogglePlayPause(a.ctx)
					if err != nil {
						log.Println(err)
						return
					}
				}()
				a.osdShowUntil = time.Now().Add(4 * time.Second)
			case rectNext.contains(mx, my):
				go func() {
					err := a.service.Next(a.ctx)
					if err != nil {
						log.Println(err)
						return
					}
				}()
				a.osdShowUntil = time.Now().Add(4 * time.Second)
			case rectLike.contains(mx, my):
				go func() {
					err := a.service.ToggleLike(a.ctx)
					if err != nil {
						log.Println(err)
						return
					}
				}()
				a.osdShowUntil = time.Now().Add(4 * time.Second)
			case rectSeek.contains(mx, my):
				if a.state.Duration > 0 {
					ratio := (float64(mx) - float64(rectSeek.x+18)) / float64(rectSeek.w-36)
					if ratio > 1 {
						ratio = 1
					}
					if ratio < 0 {
						ratio = 0
					}
					ratio *= float64(a.state.Duration)
					dur := time.Duration(ratio)
					go func() {
						err := a.service.Seek(a.ctx, dur)
						if err != nil {
							log.Println(err)
							return
						}
					}()
				}
				a.osdShowUntil = time.Now().Add(4 * time.Second)
			case rectDevice.contains(mx, my):
				a.devicesOpen = true
				a.osdShowUntil = time.Time{}
				go func() {
					devices, err := a.service.Devices(a.ctx)
					if err != nil {
						log.Println(err)
						return
					}
					a.devicesCh <- devices
				}()

			default:
				a.osdShowUntil = time.Time{}
			}
		}

	}

	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{18, 18, 18, 255})

	if a.bgImg != nil { //задний фон
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(800, 480)
		op.GeoM.Translate(-400, -240)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(a.bgImg, op)
	}

	if a.coverImg != nil { // облолжка
		Dy := a.coverImg.Bounds().Dy()
		Dx := a.coverImg.Bounds().Dx()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(310/float64(Dx), 310/float64(Dy))
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(42, 44)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(a.coverImg, op)
	}

	a.titleMarquee.Draw(screen, 385, 160, a.fonts.Title, color.White)                       // название трека
	a.artistMarquee.Draw(screen, 385, 212, a.fonts.Artist, color.NRGBA{255, 255, 255, 180}) // артист

	if a.osdVisible() { // если недавно нахали на экран
		a.drawControlsOSD(screen)
	} else { // спокойное состояние
		fillRoundedRect(screen, 42, 415, 716, 5, 2.5, color.NRGBA{255, 255, 255, 65}) // полоса прогресса

		if a.state.Duration > 0 {
			part := float32(a.state.Progress) / float32(a.state.Duration)

			part = part * 716

			fillRoundedRect(screen, 42, 415, part, 5, 2.5, color.RGBA{30, 215, 95, 255})

		}

		durationOp := &text.DrawOptions{} // таймер сколько прослушанно
		durationOp.GeoM.Translate(42, 430)
		durationOp.ColorScale.ScaleWithColor(color.NRGBA{R: 255, G: 255, B: 255, A: 170})
		text.Draw(screen, formatDuration(a.state.Progress), a.fonts.Small, durationOp)

		allDurOp := &text.DrawOptions{} // таймер всей длительности трека
		allDurOp.GeoM.Translate(758, 430)
		allDurOp.ColorScale.ScaleWithColor(color.NRGBA{R: 255, G: 255, B: 255, A: 170})
		allDurOp.PrimaryAlign = text.AlignEnd
		text.Draw(screen, formatDuration(a.state.Duration), a.fonts.Small, allDurOp)

	}
	if a.devicesOpen {
		a.drawDevicesModal(screen)
	}
	if time.Now().Before(a.volShowUntil) {
		a.drawVolumeOSD(screen)
	}
}

func (a *App) osdVisible() bool {
	return time.Now().Before(a.osdShowUntil)
}

package ui

import (
	"context"
	"image/color"
	"log"
	"math"
	"time"

	"spotify-deck/internal/spotify"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const outsideWidth = 800
const outsideHeight = 480

type App struct {
	ctx                            context.Context
	service                        *spotify.Service
	state                          spotify.State
	coverUrl                       string
	coverImg                       *ebiten.Image
	bgImg                          *ebiten.Image
	coverCh                        chan coverResult
	fonts                          *Fonts
	titleMarquee                   *Marquee
	artistMarquee                  *Marquee
	volShowUntil                   time.Time
	osdShowUntil                   time.Time
	devices                        []spotify.Device
	devicesOpen                    bool
	devicesCh                      chan []spotify.Device
	icons                          map[string]*ebiten.Image
	curC1, curC2                   rgbF
	targetC1, targetC2             rgbF
	layer                          *ebiten.Image
	volAlpha, osdAlpha, modalAlpha float64
	dragActive, dragOnCover        bool
	dragStartX, dragStartY         int
	coverOffsetX                   float64
	swipeActive                    bool
	swipeStartX, swipeLastX        float64
	swipeCooldown                  time.Time
	prevCoverImg                   *ebiten.Image
	coverAlpha                     float64
}

func (a *App) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {

	return 800, 480
}

func NewApp(ctx context.Context, service *spotify.Service) *App {

	titleMarquee := NewMarquee(373, 55)
	artistMarquee := NewMarquee(373, 35)

	layer := ebiten.NewImage(800, 480)

	volAlpha, osdAlpha, modalAlpha := 0.0, 0.0, 0.0

	bgImg := ebiten.NewImage(2, 2)
	curC1 := rgbF{18, 18, 18}
	curC2 := rgbF{18, 18, 18}
	targetC1 := rgbF{18, 18, 18}
	targetC2 := rgbF{18, 18, 18}

	coverAlpha := 1.0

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
	return &App{
		ctx:           ctx,
		service:       service,
		coverCh:       coverCh,
		fonts:         fonts,
		titleMarquee:  titleMarquee,
		artistMarquee: artistMarquee,
		devicesCh:     devicesCh,
		icons:         iconS,
		bgImg:         bgImg,
		curC1:         curC1,
		curC2:         curC2,
		targetC1:      targetC1,
		targetC2:      targetC2,
		layer:         layer,
		volAlpha:      volAlpha,
		osdAlpha:      osdAlpha,
		modalAlpha:    modalAlpha,
		coverAlpha:    coverAlpha,
	}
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
			a.prevCoverImg = a.coverImg
			a.coverImg = roundCover(raw, 310, 16)
			a.targetC1 = toRGBF(res.c1)
			a.targetC2 = toRGBF(res.c2)
			a.coverAlpha = 0.0

		}

	default:

	}

	if a.state.IsDj && a.coverUrl != "DJX" {
		a.coverUrl = "DJX"

		a.prevCoverImg = a.coverImg
		a.coverImg = roundCover(a.icons["DJX"], 310, 16)
		a.coverAlpha = 0.0
		a.targetC1 = toRGBF(color.RGBA{30, 90, 210, 255})
		a.targetC2 = toRGBF(color.RGBA{20, 160, 80, 255})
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

	a.curC1 = lerpRGB(a.curC1, a.targetC1, 0.07)
	a.curC2 = lerpRGB(a.curC2, a.targetC2, 0.07)

	makeGradient(a.bgImg, toRGBA(a.curC1), toRGBA(a.curC2))

	a.volAlpha = lerp(a.volAlpha, targetAlpha(time.Now().Before(a.volShowUntil)), 0.18)
	a.osdAlpha = lerp(a.osdAlpha, targetAlpha(a.osdVisible()), 0.18)
	a.modalAlpha = lerp(a.modalAlpha, targetAlpha(a.devicesOpen), 0.18)

	a.coverAlpha = lerp(a.coverAlpha, 1.0, 0.12)

	if a.coverAlpha == 1.0 {
		a.prevCoverImg = nil
	}

	mx, my := ebiten.CursorPosition()

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !a.swipeActive && time.Now().After(a.swipeCooldown) {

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
		} else {
			a.dragActive = true
			a.dragStartX = mx
			a.dragStartY = my
			a.dragOnCover = rectCover.contains(mx, my)
		}

	}

	if a.dragActive && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		if a.dragOnCover {
			dx := float64(mx-a.dragStartX) * 0.5
			if dx < -80 {
				dx = -80
			}
			if dx > 80 {
				dx = 80
			}

			a.coverOffsetX = dx
		}
	}

	if a.dragActive && inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {

		a.dragActive = false

		dx := float64(mx - a.dragStartX)
		dy := float64(my - a.dragStartY)

		if a.dragOnCover && math.Abs(dx) > 60 && math.Abs(dx) > math.Abs(dy) {

			if dx < 0 {
				go func() {
					err := a.service.Next(a.ctx)
					if err != nil {
						return
					}
				}()
			} else {
				go func() {
					err := a.service.Previous(a.ctx)
					if err != nil {
						return
					}
				}()
			}

		} else {
			a.handleTap(mx, my)
		}
	}

	twoFingers := false
	curX := 0.0

	touches := ebiten.AppendTouchIDs(nil)

	if len(touches) == 2 {
		x1, _ := ebiten.TouchPosition(touches[0])
		x2, _ := ebiten.TouchPosition(touches[1])
		twoFingers = true
		a.dragActive = false
		curX = float64(x1+x2) / 2.0
	} else {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
			twoFingers = true
			a.dragActive = false
			curX = float64(mx)
		}
	}

	if twoFingers {

		if !a.swipeActive {
			a.swipeActive = true
			a.swipeStartX = curX
			a.swipeLastX = curX
		} else {
			a.swipeLastX = curX
			a.coverOffsetX = (curX - a.swipeStartX) * 0.5
			if a.coverOffsetX < -80 {
				a.coverOffsetX = -80
			}
			if a.coverOffsetX > 80 {
				a.coverOffsetX = 80
			}
		}
	} else if a.swipeActive {
		a.swipeActive = false
		a.swipeCooldown = time.Now().Add(250 * time.Millisecond)

		dx := a.swipeLastX - a.swipeStartX

		if dx < -60 {
			go func() {
				err := a.service.Next(a.ctx)
				if err != nil {
					return
				}
			}()
		}
		if dx > 60 {
			go func() {
				err := a.service.Previous(a.ctx)
				if err != nil {
					return
				}
			}()
		}
	}

	if !a.dragActive && !a.swipeActive {
		a.coverOffsetX = lerp(a.coverOffsetX, 0, 0.2)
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

	if a.prevCoverImg != nil {
		Dy := a.prevCoverImg.Bounds().Dy()
		Dx := a.prevCoverImg.Bounds().Dx()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(310/float64(Dx), 310/float64(Dy))
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(42+a.coverOffsetX, 44)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(a.prevCoverImg, op)
	}

	if a.coverImg != nil { // облолжка
		Dy := a.coverImg.Bounds().Dy()
		Dx := a.coverImg.Bounds().Dx()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(310/float64(Dx), 310/float64(Dy))
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(42+a.coverOffsetX, 44)
		op.Filter = ebiten.FilterLinear
		op.ColorScale.ScaleAlpha(float32(a.coverAlpha))
		screen.DrawImage(a.coverImg, op)
	}

	a.titleMarquee.Draw(screen, 385+a.coverOffsetX, 160, a.fonts.Title, color.White)                       // название трека
	a.artistMarquee.Draw(screen, 385+a.coverOffsetX, 212, a.fonts.Artist, color.NRGBA{255, 255, 255, 180}) // артист

	a.drawFadeLayer(screen, 1.0-a.osdAlpha, 0, a.drawIdleBar)
	a.drawFadeLayer(screen, a.osdAlpha, 24, a.drawControlsOSD)
	a.drawFadeLayer(screen, a.modalAlpha, 18, a.drawDevicesModal)
	a.drawFadeLayer(screen, a.volAlpha, -20, a.drawVolumeOSD)

}

func (a *App) osdVisible() bool {
	return time.Now().Before(a.osdShowUntil)
}

func (a *App) drawFadeLayer(screen *ebiten.Image, alpha float64, slideY float64, drawFn func(*ebiten.Image)) {

	if alpha <= 0.01 {
		return
	}
	a.layer.Clear()
	drawFn(a.layer)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, (1-alpha)*slideY)
	op.ColorScale.ScaleAlpha(float32(alpha))

	screen.DrawImage(a.layer, op)

}

func (a *App) drawIdleBar(screen *ebiten.Image) {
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

func (a *App) handleTap(mx, my int) {

	if !a.osdVisible() {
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
			{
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
			}
		case rectShuffle.contains(mx, my):
			{
				go func() {
					err := a.service.ToggleShuffle(a.ctx)
					if err != nil {
						log.Println(err)
					}
				}()
				a.osdShowUntil = time.Now().Add(4 * time.Second)
			}
		case rectRepeat.contains(mx, my):
			{
				go func() {
					err := a.service.ToggleRepeat(a.ctx)
					if err != nil {
						log.Println(err)
					}
				}()
				a.osdShowUntil = time.Now().Add(4 * time.Second)
			}
		default:
			a.osdShowUntil = time.Time{}
		}
	}

}

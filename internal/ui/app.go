package ui

import (
	"context"
	"image/color"
	"log"

	"spotify-deck/internal/spotify"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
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
}

func (a *App) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {

	return 800, 480
}

func NewApp(ctx context.Context, service *spotify.Service) *App {

	titleMarquee := NewMarquee(373, 55)
	artistMarquee := NewMarquee(373, 35)

	coverCh := make(chan coverResult, 1)
	fonts, err := loadFonts()
	if err != nil {
		log.Fatal(err)
	}
	return &App{ctx: ctx, service: service, coverCh: coverCh, fonts: fonts, titleMarquee: titleMarquee, artistMarquee: artistMarquee}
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
			a.coverImg = ebiten.NewImageFromImage(res.img)
			a.bgImg = makeGradient(res.c1, res.c2)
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
		a.service.AdjustVolume(a.ctx, 1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		a.service.AdjustVolume(a.ctx, -1)
	}

	a.titleMarquee.Update(a.state.Name, a.fonts.Title)
	a.artistMarquee.Update(a.state.Artist, a.fonts.Artist)
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{18, 18, 18, 255})

	if a.bgImg != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(800, 480)
		op.GeoM.Translate(-400, -240)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(a.bgImg, op)
	}

	if a.coverImg != nil {
		Dy := a.coverImg.Bounds().Dy()
		Dx := a.coverImg.Bounds().Dx()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(310/float64(Dx), 310/float64(Dy))
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(42, 44)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(a.coverImg, op)
	}

	vector.FillRect(screen, 42, 415, 716, 5, color.NRGBA{255, 255, 255, 65}, false)
	if a.state.Duration > 0 {
		part := float32(a.state.Progress) / float32(a.state.Duration)

		part = part * 716

		vector.FillRect(screen, 42, 415, part, 5, color.RGBA{30, 215, 95, 255}, false)

	}

	a.titleMarquee.Draw(screen, 385, 145, a.fonts.Title, color.White)
	a.artistMarquee.Draw(screen, 385, 200, a.fonts.Artist, color.NRGBA{255, 255, 255, 180})

	durationOp := &text.DrawOptions{}
	durationOp.GeoM.Translate(42, 430)
	durationOp.ColorScale.ScaleWithColor(color.NRGBA{R: 255, G: 255, B: 255, A: 170})
	text.Draw(screen, formatDuration(a.state.Progress), a.fonts.Small, durationOp)

	allDurOp := &text.DrawOptions{}
	allDurOp.GeoM.Translate(758, 430)
	allDurOp.ColorScale.ScaleWithColor(color.NRGBA{R: 255, G: 255, B: 255, A: 170})
	allDurOp.PrimaryAlign = text.AlignEnd
	text.Draw(screen, formatDuration(a.state.Duration), a.fonts.Small, allDurOp)
}

package ui

import (
	"bytes"
	_ "embed"
	"fmt"
	"time"

	text "github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed fonts/Inter_18pt-Bold.ttf
var bold []byte

//go:embed fonts/Inter_18pt-Regular.ttf
var regular []byte

type Fonts struct {
	Title  *text.GoTextFace
	Artist *text.GoTextFace
	Small  *text.GoTextFace
	Medium *text.GoTextFace
}

func loadFonts() (*Fonts, error) {
	bolds, err := text.NewGoTextFaceSource(bytes.NewReader(bold))
	if err != nil {
		return nil, err
	}
	regulars, err := text.NewGoTextFaceSource(bytes.NewReader(regular))
	if err != nil {
		return nil, err
	}

	return &Fonts{
		Title: &text.GoTextFace{
			Source: bolds,
			Size:   38,
		},
		Artist: &text.GoTextFace{
			Source: regulars,
			Size:   24,
		},
		Small: &text.GoTextFace{
			Source: regulars,
			Size:   16,
		},
		Medium: &text.GoTextFace{
			Source: bolds,
			Size:   17,
		},
	}, nil
}

func formatDuration(d time.Duration) string {
	dur := int(d.Seconds())
	if dur < 0 {
		dur = 0
	}
	minutes := dur / 60
	seconds := dur % 60

	return fmt.Sprintf("%d:%02d", minutes, seconds)
}

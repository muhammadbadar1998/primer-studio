// Package assets embeds the font files shipped with Primer Studio.
package assets

import (
	"bytes"
	_ "embed"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed fonts/NotoSans-Regular.ttf
var sansRegular []byte

//go:embed fonts/NotoSans-Bold.ttf
var sansBold []byte

//go:embed fonts/NotoSansMono-Regular.ttf
var monoRegular []byte

//go:embed fonts/NotoSansMono-Bold.ttf
var monoBold []byte

// Fonts holds parsed font sources for the UI and renderer.
type Fonts struct {
	Sans     *text.GoTextFaceSource
	SansBold *text.GoTextFaceSource
	Mono     *text.GoTextFaceSource
	MonoBold *text.GoTextFaceSource
}

// Load parses the embedded fonts. It may be called once per process.
func Load() (*Fonts, error) {
	sans, err := text.NewGoTextFaceSource(bytes.NewReader(sansRegular))
	if err != nil {
		return nil, err
	}
	bold, err := text.NewGoTextFaceSource(bytes.NewReader(sansBold))
	if err != nil {
		return nil, err
	}
	mono, err := text.NewGoTextFaceSource(bytes.NewReader(monoRegular))
	if err != nil {
		return nil, err
	}
	monoBoldSource, err := text.NewGoTextFaceSource(bytes.NewReader(monoBold))
	if err != nil {
		return nil, err
	}
	return &Fonts{Sans: sans, SansBold: bold, Mono: mono, MonoBold: monoBoldSource}, nil
}

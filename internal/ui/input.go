package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Input is an immutable per-tick snapshot shared by all immediate-mode widgets.
type Input struct {
	MX, MY    float64
	Down      bool
	JustDown  bool
	JustUp    bool
	WheelX    float64
	WheelY    float64
	Chars     []rune
	JustKeys  map[ebiten.Key]bool
	ShiftHeld bool
}

var watchedKeys = []ebiten.Key{
	ebiten.KeySpace, ebiten.KeyPeriod, ebiten.KeyD, ebiten.KeyR, ebiten.KeyF, ebiten.KeyC,
	ebiten.KeyI, ebiten.KeyT, ebiten.KeyM, ebiten.KeyH, ebiten.KeyF3, ebiten.KeyEscape, ebiten.KeyEnter, ebiten.KeyBackspace,
	ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5,
	ebiten.KeyLeft, ebiten.KeyRight, ebiten.KeyUp, ebiten.KeyDown, ebiten.KeyTab,
	ebiten.KeyDelete,
}

func readInput() Input {
	x, y := ebiten.CursorPositionF()
	in := Input{
		MX:        x,
		MY:        y,
		Down:      ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		JustDown:  inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		JustUp:    inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft),
		ShiftHeld: ebiten.IsKeyPressed(ebiten.KeyShift),
		JustKeys:  make(map[ebiten.Key]bool, len(watchedKeys)),
	}
	in.WheelX, in.WheelY = ebiten.Wheel()
	in.Chars = ebiten.AppendInputChars(nil)
	for _, k := range watchedKeys {
		if inpututil.IsKeyJustPressed(k) {
			in.JustKeys[k] = true
		}
	}
	return in
}

func (in Input) Just(k ebiten.Key) bool { return in.JustKeys[k] }

// mergeInput accumulates events between Draw calls so a quick click cannot be
// lost when Update runs more than once per rendered frame.
func mergeInput(dst *Input, src Input) {
	dst.MX, dst.MY = src.MX, src.MY
	dst.Down = src.Down
	dst.ShiftHeld = src.ShiftHeld
	dst.JustDown = dst.JustDown || src.JustDown
	dst.JustUp = dst.JustUp || src.JustUp
	dst.WheelX += src.WheelX
	dst.WheelY += src.WheelY
	dst.Chars = append(dst.Chars, src.Chars...)
	if dst.JustKeys == nil {
		dst.JustKeys = make(map[ebiten.Key]bool, len(src.JustKeys))
	}
	for k := range src.JustKeys {
		dst.JustKeys[k] = true
	}
}

func (in *Input) clearEvents() {
	in.JustDown = false
	in.JustUp = false
	in.WheelX = 0
	in.WheelY = 0
	in.Chars = nil
	in.JustKeys = nil
}

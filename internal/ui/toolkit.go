package ui

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

// toolkit is a small immediate-mode widget set with explicit hit rectangles.
type toolkit struct {
	th    *render.Theme
	txt   *render.Text
	in    Input
	frame int

	clip         image.Rectangle
	active       string
	focus        string
	focusRect    image.Rectangle
	consumed     bool
	menuHitBlock bool

	menuID     string
	menuAnchor image.Rectangle
	menuRect   image.Rectangle
	menuOpened int
	pending    *pendingMenu

	hoverTooltip string
	scrolls      map[string]float64
	screenW      float64
	screenH      float64
}

func newToolkit(txt *render.Text) *toolkit {
	return &toolkit{txt: txt, scrolls: map[string]float64{}}
}

func (t *toolkit) begin(th *render.Theme, in Input, frame int, w, h float64) {
	t.th = th
	t.in = in
	t.frame = frame
	t.clip = image.Rect(0, 0, int(w), int(h))
	t.consumed = false
	t.pending = nil
	t.hoverTooltip = ""
	t.screenW = w
	t.screenH = h

	if t.active != "" && !in.Down && !in.JustUp {
		t.active = ""
	}
	if in.JustDown && t.focus != "" && !rectContains(t.focusRect, in.MX, in.MY) {
		t.focus = ""
		t.focusRect = image.Rectangle{}
	}
	if in.JustDown && t.menuID != "" && !rectContains(t.menuAnchor, in.MX, in.MY) && !rectContains(t.menuRect, in.MX, in.MY) {
		t.menuID = ""
		t.menuRect = image.Rectangle{}
	}
	t.menuHitBlock = t.menuID != "" && rectContains(t.menuRect, in.MX, in.MY)
}

func (t *toolkit) setClip(r image.Rectangle) image.Rectangle {
	prev := t.clip
	t.clip = r
	return prev
}

func (t *toolkit) consumeClick() {
	t.consumed = true
	t.in.JustDown = false
	t.in.JustUp = false
}

func (t *toolkit) inputBlocked() bool { return t.consumed || t.menuHitBlock }

func (t *toolkit) focusID() string { return t.focus }

func (t *toolkit) menuBlocking() bool { return t.menuID != "" }

func (t *toolkit) hoverRaw(r image.Rectangle) bool {
	return rectContains(r, t.in.MX, t.in.MY)
}

func (t *toolkit) hover(r image.Rectangle) bool {
	return !t.menuHitBlock && rectContains(t.clip, t.in.MX, t.in.MY) && rectContains(r, t.in.MX, t.in.MY)
}

func (t *toolkit) noteTooltip(text string) {
	if text != "" && t.hoverTooltip == "" {
		t.hoverTooltip = text
	}
}

func (t *toolkit) shouldDrawTooltip() bool {
	return t.hoverTooltip != "" && t.menuID == "" && !t.in.JustDown && !t.in.Down
}

func (t *toolkit) drawTooltip(dst *ebiten.Image) {
	if !t.shouldDrawTooltip() {
		return
	}
	const size = 12.0
	lines := wrapText(t.txt, t.hoverTooltip, size, false, 260)
	width := 0.0
	for _, line := range lines {
		w, _ := t.txt.Measure(line, size, false, false)
		if w > width {
			width = w
		}
	}
	height := float64(len(lines))*15 + 12
	x := t.in.MX + 14
	y := t.in.MY + 16
	if x+width+20 > t.screenW {
		x = t.in.MX - width - 34
	}
	if y+height > t.screenH {
		y = t.in.MY - height - 12
	}
	render.FillRoundRect(dst, float32(x), float32(y), float32(width+20), float32(height), 7, render.WithAlpha(t.th.Panel, 0xF2))
	render.StrokeRoundRect(dst, float32(x), float32(y), float32(width+20), float32(height), 7, 1, render.WithAlpha(t.th.Border, 0xFF))
	for i, line := range lines {
		t.txt.Draw(dst, line, x+10, y+6+float64(i)*15, size, t.th.Text, false, false)
	}
}

type buttonStyle int

const (
	buttonNormal buttonStyle = iota
	buttonAccent
	buttonGhost
	buttonDanger
)

func (t *toolkit) button(dst *ebiten.Image, id string, r image.Rectangle, label string, style buttonStyle) bool {
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return false
	}
	inside := t.hover(r)
	if t.in.JustDown && inside {
		t.active = id
	}
	clicked := false
	if t.active == id && t.in.JustUp {
		if inside {
			clicked = true
			t.consumeClick()
		}
		t.active = ""
	}
	pressed := t.active == id && inside && t.in.Down
	t.drawButton(dst, r, label, style, inside, pressed)
	return clicked
}

func (t *toolkit) drawButton(dst *ebiten.Image, r image.Rectangle, label string, style buttonStyle, hovered, pressed bool) {
	t.drawButtonWithRightPad(dst, r, label, style, hovered, pressed, 0)
}

func (t *toolkit) drawButtonWithRightPad(dst *ebiten.Image, r image.Rectangle, label string, style buttonStyle, hovered, pressed bool, rightPad float64) {
	x0, y0 := float32(r.Min.X), float32(r.Min.Y)
	w, h := float32(r.Dx()), float32(r.Dy())
	fill := t.th.PanelAlt
	text := t.th.Text
	border := t.th.Border
	switch style {
	case buttonAccent:
		fill = t.th.Accent
		text = t.th.Panel
		border = render.WithAlpha(t.th.Accent, 0xFF)
	case buttonGhost:
		fill = render.WithAlpha(t.th.Panel, 0x00)
		border = render.WithAlpha(t.th.Border, 0x00)
	case buttonDanger:
		fill = render.WithAlpha(t.th.Role(3), 0x22)
		text = t.th.Role(3)
		border = render.WithAlpha(t.th.Role(3), 0x66)
	}
	if hovered && !pressed {
		fill = render.LerpColor(fill, t.th.Accent, 0.10)
	}
	if pressed {
		fill = render.LerpColor(fill, t.th.Text, 0.10)
	}
	render.FillRoundRect(dst, x0, y0, w, h, 6, fill)
	if style != buttonGhost {
		render.StrokeRoundRect(dst, x0, y0, w, h, 6, 1, border)
	}
	availW := float64(w) - 12 - rightPad
	if availW < 4 {
		availW = 4
	}
	label = t.txt.Truncate(label, availW, 12, style == buttonAccent, false)
	tw, th := t.txt.Measure(label, 12, style == buttonAccent, false)
	textAreaW := float64(r.Dx()) - rightPad
	t.txt.Draw(dst, label, float64(r.Min.X)+(textAreaW-tw)/2, float64(r.Min.Y)+(float64(r.Dy())-th)/2, 12, text, style == buttonAccent, false)
}

func (t *toolkit) checkbox(dst *ebiten.Image, id string, r image.Rectangle, label string, value bool) (bool, bool) {
	box := image.Rect(r.Min.X, r.Min.Y+(r.Dy()-16)/2, r.Min.X+16, r.Min.Y+(r.Dy()-16)/2+16)
	clicked := false
	inside := t.hover(r)
	if t.in.JustDown && inside {
		t.active = id
	}
	if t.active == id && t.in.JustUp {
		if inside {
			clicked = true
			value = !value
			t.consumeClick()
		}
		t.active = ""
	}
	fill := t.th.Panel
	border := t.th.Border
	if value {
		fill = t.th.Accent
		border = t.th.Accent
	}
	if inside {
		border = t.th.Accent
	}
	render.FillRoundRect(dst, float32(box.Min.X), float32(box.Min.Y), 16, 16, 4, fill)
	render.StrokeRoundRect(dst, float32(box.Min.X), float32(box.Min.Y), 16, 16, 4, 1.4, border)
	if value {
		bx := float32(box.Min.X)
		by := float32(box.Min.Y)
		vector.StrokeLine(dst, bx+3.5, by+8.2, bx+6.8, by+11.5, 1.8, t.th.Panel, true)
		vector.StrokeLine(dst, bx+6.8, by+11.5, bx+12.5, by+4.8, 1.8, t.th.Panel, true)
	}
	t.txt.Draw(dst, t.txt.Truncate(label, float64(r.Dx())-26, 12, false, false), float64(box.Max.X)+6, float64(r.Min.Y)+(float64(r.Dy())-16)/2, 12, t.th.Text, false, false)
	return value, clicked
}

func sliderValue(mx float64, r image.Rectangle, min, max, step float64) float64 {
	trackX := float64(r.Min.X) + 8
	trackW := float64(r.Dx()) - 16
	t0 := chartRatio(mx-trackX, trackW)
	v := min + t0*(max-min)
	if step > 0 {
		v = math.Round(v/step) * step
	}
	if v < min {
		v = min
	}
	if v > max {
		v = max
	}
	return v
}

// slider returns the (possibly new) value, whether it changed, whether a drag
// is in progress, and whether it was released this frame.
func (t *toolkit) slider(dst *ebiten.Image, id string, r image.Rectangle, value, min, max, step float64, tooltip string) (float64, bool, bool, bool) {
	inside := t.hover(r)
	if inside {
		t.noteTooltip(tooltip)
	}
	if t.in.JustDown && inside {
		t.active = id
	}
	changed := false
	dragging := t.active == id && (t.in.Down || t.in.JustDown)
	if dragging {
		newValue := sliderValue(t.in.MX, r, min, max, step)
		if math.Abs(newValue-value) > 1e-12 {
			value = newValue
			changed = true
		}
	}
	released := false
	if t.active == id && t.in.JustUp {
		t.active = ""
		released = true
		t.consumeClick()
	}
	const trackH = 4.0
	trackY := float64(r.Min.Y) + float64(r.Dy())/2 - trackH/2
	trackW := float64(r.Dx()) - 16
	if trackW < 1 {
		trackW = 1
	}
	render.FillRoundRect(dst, float32(r.Min.X)+8, float32(trackY), float32(trackW), float32(trackH), 2, t.th.PanelAlt)
	t0 := chartRatio(value-min, max-min)
	render.FillRoundRect(dst, float32(r.Min.X)+8, float32(trackY), float32(trackW*t0), float32(trackH), 2, t.th.Accent)
	knobX := float64(r.Min.X) + 8 + trackW*t0
	knobY := float32(trackY + trackH/2)
	if inside || dragging {
		vector.FillCircle(dst, float32(knobX), knobY, 8.5, render.WithAlpha(t.th.Accent, 0x33), true)
	}
	vector.FillCircle(dst, float32(knobX), knobY, 5.5, t.th.Accent, true)
	vector.StrokeCircle(dst, float32(knobX), knobY, 5.5, 1, render.WithAlpha(t.th.Panel, 0xFF), true)
	return value, changed, dragging, released
}

// dropdown draws a select control and its popup list.
func (t *toolkit) dropdown(dst *ebiten.Image, id string, r image.Rectangle, options []string, current int) (int, bool) {
	if len(options) == 0 {
		return current, false
	}
	if current < 0 || current >= len(options) {
		current = 0
	}
	inside := t.hover(r)
	if t.in.JustDown && inside {
		if t.menuID == id {
			t.menuID = ""
			t.menuRect = image.Rectangle{}
			t.pending = nil
		} else {
			t.menuID = id
			t.menuAnchor = r
			t.menuOpened = t.frame
			t.menuRect = t.menuBounds(r, len(options))
		}
		t.consumeClick()
	}
	t.drawButtonWithRightPad(dst, r, options[current], buttonNormal, inside, false, 14)
	cx := float32(r.Max.X) - 11
	cy := float32(r.Min.Y) + float32(r.Dy())/2 - 1.5
	vector.StrokeLine(dst, cx-3.5, cy, cx, cy+3.5, 1.4, t.th.Muted, true)
	vector.StrokeLine(dst, cx, cy+3.5, cx+3.5, cy, 1.4, t.th.Muted, true)

	changed := false
	if t.menuID == id && t.frame > t.menuOpened {
		menu := t.menuBounds(r, len(options))
		t.menuRect = menu
		itemH := 26
		for i := range options {
			ir := image.Rect(menu.Min.X+2, menu.Min.Y+i*itemH+2, menu.Max.X-2, menu.Min.Y+(i+1)*itemH-2)
			if ir.Max.Y > menu.Max.Y {
				break
			}
			if t.in.JustDown && t.hoverRaw(ir) {
				current = i
				changed = true
				t.menuID = ""
				t.menuRect = image.Rectangle{}
				t.pending = nil
				t.consumeClick()
				break
			}
		}
		if t.menuID == id {
			t.pending = &pendingMenu{rect: menu, options: options, current: current}
		}
	}
	return current, changed
}

type pendingMenu struct {
	rect    image.Rectangle
	options []string
	current int
}

func (t *toolkit) menuBounds(anchor image.Rectangle, count int) image.Rectangle {
	const itemH = 26
	maxH := int(t.screenH) - 16
	if maxH < itemH {
		maxH = itemH
	}
	menuH := itemH * count
	if menuH > maxH {
		menuH = (maxH / itemH) * itemH
	}
	py := anchor.Max.Y + 2
	if py+menuH > int(t.screenH)-8 {
		above := anchor.Min.Y - menuH - 2
		if above >= 8 {
			py = above
		} else {
			py = int(t.screenH) - 8 - menuH
		}
	}
	if py < 8 {
		py = 8
	}
	return image.Rect(anchor.Min.X, py, anchor.Max.X, py+menuH)
}

// drawPendingMenus paints the open dropdown on top of every panel.
func (t *toolkit) drawPendingMenus(dst *ebiten.Image) {
	m := t.pending
	if m == nil {
		return
	}
	render.FillRoundRect(dst, float32(m.rect.Min.X), float32(m.rect.Min.Y), float32(m.rect.Dx()), float32(m.rect.Dy()), 6, t.th.Panel)
	render.StrokeRoundRect(dst, float32(m.rect.Min.X), float32(m.rect.Min.Y), float32(m.rect.Dx()), float32(m.rect.Dy()), 6, 1, t.th.Border)
	itemH := 26
	for i, opt := range m.options {
		ir := image.Rect(m.rect.Min.X+2, m.rect.Min.Y+i*itemH+2, m.rect.Max.X-2, m.rect.Min.Y+(i+1)*itemH-2)
		if ir.Max.Y > m.rect.Max.Y {
			break
		}
		if t.hoverRaw(ir) {
			render.FillRoundRect(dst, float32(ir.Min.X), float32(ir.Min.Y), float32(ir.Dx()), float32(ir.Dy()), 4, t.th.PanelAlt)
		}
		if i == m.current {
			render.FillRoundRect(dst, float32(ir.Min.X), float32(ir.Max.Y-3), float32(ir.Dx()), 2, 1, t.th.Accent)
		}
		t.txt.Draw(dst, t.txt.Truncate(opt, float64(ir.Dx())-12, 12, false, false), float64(ir.Min.X)+6, float64(ir.Min.Y)+4, 12, t.th.Text, false, false)
	}
}

func (t *toolkit) segmented(dst *ebiten.Image, id string, r image.Rectangle, options []string, current int) int {
	if len(options) == 0 || r.Dx() <= 0 || r.Dy() <= 0 {
		return current
	}
	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 6, t.th.Panel)
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 6, 1, t.th.Border)
	w := float64(r.Dx()) / float64(len(options))
	for i, opt := range options {
		ir := image.Rect(r.Min.X+int(float64(i)*w)+1, r.Min.Y+1, r.Min.X+int(float64(i+1)*w)-1, r.Max.Y-1)
		style := buttonGhost
		if i == current {
			style = buttonAccent
		}
		if t.button(dst, fmt.Sprintf("%s/%d", id, i), ir, opt, style) {
			current = i
		}
	}
	return current
}

func (t *toolkit) tabs(dst *ebiten.Image, id string, r image.Rectangle, options []string, current int) int {
	x := r.Min.X
	for i, opt := range options {
		if x >= r.Max.X || r.Max.X-x < 24 {
			break
		}
		tw, _ := t.txt.Measure(opt, 12, i == current, false)
		tabMax := x + int(tw) + 18
		if tabMax > r.Max.X {
			tabMax = r.Max.X
		}
		ir := image.Rect(x, r.Min.Y, tabMax, r.Max.Y)
		if t.button(dst, fmt.Sprintf("%s/%d", id, i), ir, opt, buttonGhost) {
			current = i
		}
		if i == current {
			render.FillRoundRect(dst, float32(ir.Min.X)+6, float32(ir.Max.Y)-2, float32(ir.Dx())-12, 2, 1, t.th.Accent)
		}
		x = ir.Max.X + 2
	}
	return current
}

func tailSliceRunes(s string, fits func(string) bool) string {
	if fits(s) {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 {
		runes = runes[1:]
		cand := string(runes)
		if fits(cand) {
			return cand
		}
	}
	return ""
}

func (t *toolkit) textField(dst *ebiten.Image, id string, r image.Rectangle, value string, maxLen int) (string, bool, bool) {
	inside := t.hover(r)
	if t.in.JustDown && inside {
		t.focus = id
		t.focusRect = r
		t.active = id
		t.consumeClick()
	}
	changed := false
	submitted := false
	if t.focus == id {
		t.focusRect = r
		for _, ch := range t.in.Chars {
			if ch >= 32 && utf8.RuneCountInString(value) < maxLen {
				value += string(ch)
				changed = true
			}
		}
		if t.in.Just(ebiten.KeyBackspace) && value != "" {
			_, size := utf8.DecodeLastRuneInString(value)
			value = value[:len(value)-size]
			changed = true
		}
		if t.in.Just(ebiten.KeyEnter) {
			submitted = true
			t.focus = ""
			t.focusRect = image.Rectangle{}
		}
		if t.in.Just(ebiten.KeyEscape) {
			t.focus = ""
			t.focusRect = image.Rectangle{}
		}
	}
	fill := t.th.Panel
	border := t.th.Border
	if t.focus == id {
		border = t.th.Accent
	}
	if inside {
		fill = render.LerpColor(fill, t.th.Accent, 0.05)
	}
	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 5, fill)
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 5, 1.2, border)
	availW := float64(r.Dx()) - 14
	if availW < 4 {
		availW = 4
	}
	shown := ""
	if t.focus == id {
		shown = tailSliceRunes(value, func(s string) bool {
			w, _ := t.txt.Measure(s, 12, false, true)
			return w <= availW
		})
	} else {
		shown = t.txt.Truncate(value, availW, 12, false, true)
	}
	tw, th := t.txt.Measure(shown, 12, false, true)
	t.txt.Draw(dst, shown, float64(r.Min.X)+7, float64(r.Min.Y)+(float64(r.Dy())-th)/2, 12, t.th.Text, false, true)
	if t.focus == id && (t.frame/30)%2 == 0 {
		cx := float64(r.Min.X) + 7 + tw
		if cx > float64(r.Max.X)-7 {
			cx = float64(r.Max.X) - 7
		}
		vector.StrokeLine(dst, float32(cx), float32(r.Min.Y)+5, float32(cx), float32(r.Max.Y)-5, 1, t.th.Text, true)
	}
	return value, changed, submitted
}

func (t *toolkit) scrollClamp(id string, contentHeight, viewHeight float64) float64 {
	maxOff := contentHeight - viewHeight
	if maxOff < 0 {
		maxOff = 0
	}
	off := chartClamp(t.scrolls[id], 0, maxOff)
	t.scrolls[id] = off
	return off
}

func (t *toolkit) scroll(id string, r image.Rectangle, contentHeight float64) float64 {
	off := t.scrollClamp(id, contentHeight, float64(r.Dy()))
	if t.hover(r) && t.in.WheelY != 0 {
		off -= t.in.WheelY * 38
		t.scrolls[id] = off
		off = t.scrollClamp(id, contentHeight, float64(r.Dy()))
	}
	return off
}

func (t *toolkit) clickRegion(id string, r image.Rectangle) bool {
	inside := t.hover(r)
	if t.in.JustDown && inside {
		t.active = id
	}
	clicked := false
	if t.active == id && t.in.JustUp {
		if inside {
			clicked = true
			t.consumeClick()
		}
		t.active = ""
	}
	return clicked
}

func (t *toolkit) drawSectionLabel(dst *ebiten.Image, x, y float64, label string) {
	t.txt.Draw(dst, strings.ToUpper(label), x, y, 11, t.th.Muted, true, false)
}

func chartRatio(v, span float64) float64 {
	if span <= 0 {
		return 0
	}
	return chartClamp(v/span, 0, 1)
}

func chartClamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func formatFloat(v float64) string {
	abs := math.Abs(v)
	switch {
	case abs >= 1000:
		return strconv.FormatFloat(v, 'f', 0, 64)
	case abs >= 100:
		return strconv.FormatFloat(v, 'f', 1, 64)
	case abs >= 10:
		return strconv.FormatFloat(v, 'f', 2, 64)
	case abs >= 1:
		return strconv.FormatFloat(v, 'f', 2, 64)
	default:
		return strconv.FormatFloat(v, 'f', 3, 64)
	}
}

func wrapText(txt *render.Text, s string, size float64, bold bool, maxWidth float64) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	lines := make([]string, 0, 2)
	current := words[0]
	for _, word := range words[1:] {
		candidate := current + " " + word
		if w, _ := txt.Measure(candidate, size, bold, false); w <= maxWidth {
			current = candidate
			continue
		}
		lines = append(lines, current)
		current = word
	}
	lines = append(lines, current)
	return lines
}

func rectContains(r image.Rectangle, x, y float64) bool {
	return x >= float64(r.Min.X) && x < float64(r.Max.X) && y >= float64(r.Min.Y) && y < float64(r.Max.Y)
}

package ui

import (
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

func (a *App) drawModals(dst *ebiten.Image) {
	if a.modal == modalNone {
		return
	}
	lay := a.lastLayout
	render.FillRoundRect(dst, 0, 0, float32(lay.W), float32(lay.H), 0, render.WithAlpha(a.th.Background, 0xB0))

	cardW, cardH := 460.0, 180.0
	if a.modal == modalImportError {
		cardH = 150
	}
	x := (lay.W - cardW) / 2
	y := (lay.H - cardH) / 2
	cardRect := image.Rect(int(x), int(y), int(x+cardW), int(y+cardH))
	if a.tk.in.JustDown && !rectContains(cardRect, a.tk.in.MX, a.tk.in.MY) {
		a.modal = modalNone
		a.tk.consumeClick()
		return
	}
	render.FillRoundRect(dst, float32(x), float32(y), float32(cardW), float32(cardH), 10, a.th.Panel)
	render.StrokeRoundRect(dst, float32(x), float32(y), float32(cardW), float32(cardH), 10, 1, a.th.Border)

	title := "Confirm"
	body := ""
	if a.modal == modalBranch {
		title = "Branch From Here"
		body = "Future history after the selected day will be discarded. The new branch starts paused from that day's snapshot."
	} else {
		title = "Import Failed"
		body = a.modalMsg
	}
	a.tk.txt.Draw(dst, title, x+20, y+16, 16, a.th.Text, true, false)
	lines := wrapText(a.tk.txt, body, 12, false, cardW-40)
	for i, line := range lines {
		if i >= 4 {
			break
		}
		a.tk.txt.Draw(dst, line, x+20, y+46+float64(i)*18, 12, a.th.Muted, false, false)
	}

	if a.modal == modalBranch {
		dayText := "Day " + strconv.Itoa(a.branchDay)
		a.tk.txt.Draw(dst, dayText, x+20, y+cardH-35, 12, a.th.Role(2), true, false)
		cancel := image.Rect(int(x+cardW)-210, int(y+cardH)-38, int(x+cardW)-130, int(y+cardH)-14)
		if a.tk.button(dst, "modal-cancel", cancel, "Cancel", buttonNormal) {
			a.modal = modalNone
		}
		confirm := image.Rect(int(x+cardW)-120, int(y+cardH)-38, int(x+cardW)-20, int(y+cardH)-14)
		if a.tk.button(dst, "modal-confirm", confirm, "Branch", buttonAccent) || a.tk.in.Just(ebiten.KeyEnter) {
			a.branchAt(a.branchDay)
		}
	} else {
		closeRect := image.Rect(int(x+cardW)-110, int(y+cardH)-38, int(x+cardW)-20, int(y+cardH)-14)
		if a.tk.button(dst, "modal-close", closeRect, "Close", buttonNormal) || a.tk.in.Just(ebiten.KeyEnter) {
			a.modal = modalNone
		}
	}
}

func toastWidth(textW, screenW float64) float64 {
	w := textW + 24
	if w < 180 {
		w = 180
	}
	maxW := math.Min(520, screenW-32)
	if maxW < 180 {
		maxW = 180
	}
	if w > maxW {
		w = maxW
	}
	return w
}

func toastBaseY(lay layout) float64 {
	if !lay.Timeline.Empty() {
		return float64(lay.Timeline.Min.Y) - 40
	}
	return lay.H - 44
}

func (a *App) drawToasts(dst *ebiten.Image) {
	lay := a.lastLayout
	y := toastBaseY(lay)
	for i := len(a.toasts) - 1; i >= 0; i-- {
		t := a.toasts[i]
		tw, _ := a.tk.txt.Measure(t.text, 10, false, false)
		w := toastWidth(tw, lay.W)
		x := lay.W - w - 16
		clr := a.th.Text
		border := a.th.Border
		if t.err {
			clr = a.th.Role(3)
			border = render.WithAlpha(clr, 0x80)
		}
		render.FillRoundRect(dst, float32(x), float32(y), float32(w), 32, 8, render.WithAlpha(a.th.Panel, 0xF4))
		render.StrokeRoundRect(dst, float32(x), float32(y), float32(w), 32, 8, 1, border)
		a.tk.txt.Draw(dst, a.tk.txt.Truncate(t.text, w-20, 10, false, false), x+10, y+9, 10, clr, false, false)
		y -= 38
	}
}

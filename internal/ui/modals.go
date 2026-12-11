package ui

import (
	"fmt"
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
	"github.com/muhammadbadar1998/primer-studio/internal/storage"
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
	} else if a.modal == modalSummary {
		cardH = 246
	}
	x := (lay.W - cardW) / 2
	y := (lay.H - cardH) / 2
	cardRect := image.Rect(int(x), int(y), int(x+cardW), int(y+cardH))
	if a.tk.in.JustDown && !rectContains(cardRect, a.tk.in.MX, a.tk.in.MY) {
		a.modal = modalNone
		a.tk.consumeClick()
		return
	}
	border := a.th.Border
	if a.modal == modalSummary {
		if a.runSummary.Won {
			border = a.th.Role(engine.RoleTertiary)
		} else {
			border = a.th.Role(engine.RoleAlert)
		}
	}
	render.FillRoundRect(dst, float32(x), float32(y), float32(cardW), float32(cardH), 10, a.th.Panel)
	render.StrokeRoundRect(dst, float32(x), float32(y), float32(cardW), float32(cardH), 10, 1.4, border)

	if a.modal == modalSummary {
		sum := a.runSummary
		titleClr := a.th.Role(engine.RoleAlert)
		if sum.Won {
			titleClr = a.th.Role(engine.RoleTertiary)
		}
		a.tk.txt.Draw(dst, sum.Title, x+20, y+16, 17, titleClr, true, false)
		meta := fmt.Sprintf("Day %d  ·  Pop %d", sum.Day, sum.Population)
		mw, _ := a.tk.txt.Measure(meta, 11, false, true)
		a.tk.txt.Draw(dst, meta, x+cardW-20-mw, y+20, 11, a.th.Muted, false, true)

		lines := wrapText(a.tk.txt, sum.Subtitle, 12, false, cardW-40)
		for i, line := range lines {
			if i >= 2 {
				break
			}
			a.tk.txt.Draw(dst, line, x+20, y+48+float64(i)*18, 12, a.th.Text, false, false)
		}
		if sum.BetNote != "" {
			a.tk.txt.Draw(dst, a.tk.txt.Truncate(sum.BetNote, cardW-40, 11, true, false), x+20, y+88, 11, a.th.Accent, true, false)
		} else if sum.Medal != storage.MedalNone {
			medalClr := medalColor(a.th, sum.Medal)
			a.tk.txt.Draw(dst, fmt.Sprintf("%s Medal Earned!", sum.Medal.String()), x+20, y+88, 11, medalClr, true, false)
		}

		mvpRect := image.Rect(int(x)+20, int(y)+114, int(x+cardW)-20, int(y+cardH)-54)
		render.FillRoundRect(dst, float32(mvpRect.Min.X), float32(mvpRect.Min.Y), float32(mvpRect.Dx()), float32(mvpRect.Dy()), 8, a.th.PanelAlt)
		render.StrokeRoundRect(dst, float32(mvpRect.Min.X), float32(mvpRect.Min.Y), float32(mvpRect.Dx()), float32(mvpRect.Dy()), 8, 1, a.th.Border)
		a.tk.txt.Draw(dst, "STANDOUT BLOB (MVP)", float64(mvpRect.Min.X)+12, float64(mvpRect.Min.Y)+10, 10, a.th.Role(engine.RoleYellow), true, false)
		if sum.MVP.Found {
			mvpLine := fmt.Sprintf("Blob #%d  ·  Age %dd  ·  %d offspring  ·  Speed %.2f  ·  Size %.2f",
				sum.MVP.ID, sum.MVP.AgeDays, sum.MVP.Offspring, sum.MVP.Speed, sum.MVP.Size)
			a.tk.txt.Draw(dst, a.tk.txt.Truncate(mvpLine, float64(mvpRect.Dx())-24, 11, false, true), float64(mvpRect.Min.X)+12, float64(mvpRect.Min.Y)+32, 11, a.th.Text, false, true)
		} else {
			a.tk.txt.Draw(dst, "No surviving blobs remain on the board.", float64(mvpRect.Min.X)+12, float64(mvpRect.Min.Y)+32, 11, a.th.Muted, false, false)
		}

		rewindRect := image.Rect(int(x)+20, int(y+cardH)-40, int(x)+126, int(y+cardH)-14)
		if a.tk.button(dst, "sum-rewind", rewindRect, "Rewind 2d", buttonNormal) {
			a.rewindDays(2)
		}
		if a.tk.hover(rewindRect) {
			a.tk.noteTooltip("Branch back 2 days and try a different intervention.")
		}
		cont := image.Rect(int(x+cardW)-220, int(y+cardH)-40, int(x+cardW)-124, int(y+cardH)-14)
		if a.tk.button(dst, "sum-continue", cont, "Continue", buttonNormal) {
			a.modal = modalNone
		}
		again := image.Rect(int(x+cardW)-114, int(y+cardH)-40, int(x+cardW)-20, int(y+cardH)-14)
		if a.tk.button(dst, "sum-again", again, "Play Again", buttonAccent) || a.tk.in.Just(ebiten.KeyEnter) {
			a.modal = modalNone
			a.resetActive()
		}
		return
	}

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

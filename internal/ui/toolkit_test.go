package ui

import (
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/assets"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

func TestToolkitBeginFocusMenuAndClip(t *testing.T) {
	tk := newToolkit(nil)
	th := render.DarkTheme()

	// Stale active ID clears when mouse is neither down nor just released.
	tk.active = "old-btn"
	tk.begin(th, Input{MX: 10, MY: 10}, 1, 1440, 900)
	if tk.active != "" {
		t.Fatalf("stale active not cleared: %q", tk.active)
	}

	// Focus clears on click outside focusRect.
	tk.focus = "seed"
	tk.focusRect = image.Rect(100, 10, 180, 40)
	tk.begin(th, Input{MX: 120, MY: 20, JustDown: true, Down: true}, 2, 1440, 900)
	if tk.focus != "seed" {
		t.Fatalf("focus cleared on inside click: %q", tk.focus)
	}
	tk.begin(th, Input{MX: 300, MY: 200, JustDown: true, Down: true}, 3, 1440, 900)
	if tk.focus != "" || !tk.focusRect.Empty() {
		t.Fatalf("focus not cleared on outside click: %q %v", tk.focus, tk.focusRect)
	}

	// Open menu blocks background hover inside menuRect and closes on outside click.
	tk.menuID = "module"
	tk.menuAnchor = image.Rect(100, 10, 260, 40)
	tk.menuRect = image.Rect(100, 42, 260, 220)
	tk.begin(th, Input{MX: 150, MY: 100}, 4, 1440, 900)
	if !tk.menuHitBlock || !tk.inputBlocked() {
		t.Fatal("expected menuHitBlock inside open dropdown")
	}
	if tk.hover(image.Rect(0, 0, 500, 500)) {
		t.Fatal("hover must be blocked while cursor is over an open menu")
	}
	if !tk.hoverRaw(image.Rect(100, 80, 260, 120)) {
		t.Fatal("hoverRaw must allow menu item hit-testing")
	}

	tk.begin(th, Input{MX: 400, MY: 400, JustDown: true}, 5, 1440, 900)
	if tk.menuID != "" || tk.menuHitBlock {
		t.Fatalf("menu not closed on outside click: id=%q block=%v", tk.menuID, tk.menuHitBlock)
	}

	// Clipping confines hover to the active clip rectangle.
	tk.begin(th, Input{MX: 50, MY: 25}, 6, 1440, 900)
	prev := tk.setClip(image.Rect(10, 40, 300, 400))
	if tk.hover(image.Rect(0, 0, 300, 100)) {
		t.Fatal("hover leaked outside clip rect")
	}
	tk.setClip(prev)
	if !tk.hover(image.Rect(0, 0, 300, 100)) {
		t.Fatal("hover did not restore after setClip")
	}

	// consumeClick marks frame input blocked and clears mouse edges.
	tk.begin(th, Input{MX: 50, MY: 50, JustDown: true, JustUp: true}, 7, 1440, 900)
	tk.consumeClick()
	if !tk.inputBlocked() || tk.in.JustDown || tk.in.JustUp {
		t.Fatalf("consumeClick did not block/clear edges: blocked=%v in=%+v", tk.inputBlocked(), tk.in)
	}
}

func TestToolkitSliderValueAndMenuBounds(t *testing.T) {
	r := image.Rect(100, 10, 216, 34) // track: x=108..208 (width 100)
	if got := sliderValue(158, r, 0, 1, 0.05); math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("sliderValue midpoint = %v, want 0.5", got)
	}
	if got := sliderValue(50, r, 10, 50, 1); got != 10 {
		t.Fatalf("sliderValue below min = %v, want 10", got)
	}
	if got := sliderValue(300, r, 10, 50, 1); got != 50 {
		t.Fatalf("sliderValue above max = %v, want 50", got)
	}

	tk := newToolkit(nil)
	tk.screenW = 1100
	tk.screenH = 700
	// Anchor near bottom flips menu upward.
	anchor := image.Rect(200, 640, 320, 668)
	mb := tk.menuBounds(anchor, 4)
	if mb.Max.Y > anchor.Min.Y {
		t.Fatalf("menuBounds did not flip above bottom anchor: %v vs %v", mb, anchor)
	}
	if mb.Min.Y < 8 || mb.Max.Y > int(tk.screenH)-8 {
		t.Fatalf("menuBounds out of screen vertical limits: %v", mb)
	}
}

func TestTailSliceRunesAndScrollClamp(t *testing.T) {
	got := tailSliceRunes("1234567890", func(s string) bool { return len(s) <= 4 })
	if got != "7890" {
		t.Fatalf("tailSliceRunes = %q, want 7890", got)
	}

	tk := newToolkit(nil)
	tk.scrolls["sidebar"] = 450
	if clamped := tk.scrollClamp("sidebar", 300, 200); clamped != 100 {
		t.Fatalf("scrollClamp = %v, want 100", clamped)
	}
	if clamped := tk.scrollClamp("sidebar", 150, 200); clamped != 0 {
		t.Fatalf("scrollClamp short content = %v, want 0", clamped)
	}
}

func TestHandleShortcutsModalAndTheme(t *testing.T) {
	a := &App{
		th:            render.DarkTheme(),
		tk:            newToolkit(nil),
		playing:       true,
		inspectorOpen: true,
		modal:         modalBranch,
	}
	a.sides[0] = &side{eng: testEngine(t, engine.ModuleNatural, 1), label: "A", scrubbed: -1}

	// Space must not toggle play while modal is open.
	a.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeySpace: true}})
	if !a.playing || a.modal != modalBranch {
		t.Fatalf("modal did not block space shortcut: playing=%v modal=%v", a.playing, a.modal)
	}

	// Escape dismisses modal first, leaving inspector open until next Escape.
	a.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyEscape: true}})
	if a.modal != modalNone || !a.inspectorOpen {
		t.Fatalf("escape should only close modal first: modal=%v inspector=%v", a.modal, a.inspectorOpen)
	}

	// KeyT toggles theme.
	a.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyT: true}})
	if a.th.Dark {
		t.Fatal("KeyT did not toggle theme to light")
	}

	// Escape closes inspector when no modal or menu is open.
	a.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyEscape: true}})
	if a.inspectorOpen {
		t.Fatal("Escape did not close inspector")
	}
}

func TestSpeedPillsAndABToastFitWithoutTruncation(t *testing.T) {
	fonts, err := assets.Load()
	if err != nil {
		t.Fatalf("assets.Load: %v", err)
	}
	txt := render.NewText(fonts)

	speeds := []string{"½x", "1x", "2x", "5x", "20x"}
	segW := float64(speedSegmentWidth) / float64(len(speeds))
	availSegW := (segW - 2) - 12
	for _, s := range speeds {
		if got := txt.Truncate(s, availSegW, 12, true, false); got != s {
			t.Fatalf("speed pill %q truncated to %q in availW=%.2f (segmentWidth=%d)", s, got, availSegW, speedSegmentWidth)
		}
	}

	const splitToast = "A/B split restarted both sides from day 0 with the shared seed"
	tw, _ := txt.Measure(splitToast, 10, false, false)
	w := toastWidth(tw, 1100)
	if got := txt.Truncate(splitToast, w-20, 10, false, false); got != splitToast {
		t.Fatalf("A/B split toast truncated to %q in width %.2f", got, w)
	}
}

func TestKeyLTogglesLegend(t *testing.T) {
	a := &App{
		th:         render.DarkTheme(),
		tk:         newToolkit(nil),
		legendOpen: true,
	}
	a.sides[0] = &side{eng: testEngine(t, engine.ModuleNatural, 1), label: "A", scrubbed: -1}

	a.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyL: true}})
	if a.legendOpen {
		t.Fatal("KeyL did not close legend")
	}
	a.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyL: true}})
	if !a.legendOpen {
		t.Fatal("KeyL did not reopen legend")
	}
}

func TestKeyETogglesFX(t *testing.T) {
	a := &App{
		th:     render.DarkTheme(),
		tk:     newToolkit(nil),
		showFX: true,
	}
	a.sides[0] = &side{eng: testEngine(t, engine.ModuleNatural, 1), label: "A", scrubbed: -1}

	a.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyE: true}})
	if a.showFX {
		t.Fatal("KeyE did not disable FX")
	}
	a.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyE: true}})
	if !a.showFX {
		t.Fatal("KeyE did not re-enable FX")
	}
}

func TestGroupColorMatchesStageRoles(t *testing.T) {
	th := render.DarkTheme()
	checks := []struct {
		key  string
		role engine.Role
	}{
		{"hawk", engine.RoleAlert},
		{"dove", engine.RoleSky},
		{"rock", engine.RoleSecondary},
		{"paper", engine.RoleSky},
		{"scissors", engine.RoleTertiary},
		{"i", engine.RoleAlert},
		{"ac", engine.RoleTertiary},
		{"ad", engine.RoleAlert},
		{"grudger", engine.RolePurple},
	}
	for _, tc := range checks {
		if got, want := groupColor(th, tc.key, 0), th.Role(tc.role); got != want {
			t.Fatalf("groupColor(%q) = %v, want %v (%s)", tc.key, got, want, tc.role)
		}
	}

	var d0, d1 engine.Telemetry
	d0.AddGroup("ac", "Always Cooperate", 10)
	d0.AddGroup("random", "Random", 0)
	d1.AddGroup("ac", "Always Cooperate", 12)
	d1.AddGroup("random", "Random", 0)
	series := groupSeries([]engine.Telemetry{d0, d1}, th)
	if len(series) != 1 || series[0].Label != "Always Cooperate" {
		t.Fatalf("groupSeries did not filter permanently zero group: %+v", series)
	}
}

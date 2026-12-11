package ui

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/presets"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
	"github.com/muhammadbadar1998/primer-studio/internal/storage"
)

type sidebarItem struct {
	height float64
	draw   func(dst *ebiten.Image, y float64)
}

var sidebarTabs = []string{"Presets", "World", "Rules", "Genes", "Policy"}
var sidebarGroups = []string{"", "Environment", "Rules", "Mutations", "Interventions"}

func (a *App) drawSidebar(dst *ebiten.Image) {
	lay := a.lastLayout
	r := lay.Sidebar
	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 10, a.th.Panel)
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 10, 1, a.th.Border)

	if a.sidebarCollapsed {
		expand := image.Rect(r.Min.X+6, r.Min.Y+8, r.Max.X-6, r.Min.Y+34)
		if a.tk.button(dst, "sb-expand", expand, "»", buttonGhost) {
			a.setLabMode(true)
		}
		if a.tk.hover(expand) {
			a.tk.noteTooltip("Expand Lab sidebar (Presets, Parameters, Challenges)")
		}
		for i, label := range sidebarTabs {
			rect := image.Rect(r.Min.X+6, r.Min.Y+44+i*32, r.Max.X-6, r.Min.Y+70+i*32)
			style := buttonGhost
			if i == a.sidebarTab {
				style = buttonAccent
			}
			if a.tk.button(dst, fmt.Sprintf("rail-%d", i), rect, string(label[0]), style) {
				if a.sidebarTab != i {
					a.tk.scrolls["sidebar"] = 0
				}
				a.sidebarTab = i
				a.setLabMode(true)
			}
			if a.tk.hover(rect) {
				a.tk.noteTooltip("Open Lab: " + label)
			}
		}
		if progressLinkAvailable() {
			rect := image.Rect(r.Min.X+6, r.Max.Y-34, r.Max.X-6, r.Max.Y-8)
			if a.tk.button(dst, "sb-progress-rail", rect, "P", buttonGhost) {
				openProgressPage()
			}
			if a.tk.hover(rect) {
				a.tk.noteTooltip("Engineering progress")
			}
		}
		return
	}

	collapse := image.Rect(r.Max.X-28, r.Min.Y+8, r.Max.X-8, r.Min.Y+30)
	if a.tk.button(dst, "sb-collapse", collapse, "«", buttonGhost) {
		a.setLabMode(false)
	}
	tabAreaW := float64(r.Dx()) - 40
	tabW := tabAreaW / float64(len(sidebarTabs))
	for i, label := range sidebarTabs {
		rect := image.Rect(r.Min.X+8+int(float64(i)*tabW), r.Min.Y+8, r.Min.X+8+int(float64(i+1)*tabW)-2, r.Min.Y+30)
		style := buttonGhost
		if i == a.sidebarTab {
			style = buttonAccent
		}
		if a.tk.button(dst, fmt.Sprintf("sbtab-%d", i), rect, label, style) {
			if a.sidebarTab != i {
				a.tk.scrolls["sidebar"] = 0
			}
			a.sidebarTab = i
		}
	}

	content := image.Rect(r.Min.X+8, r.Min.Y+38, r.Max.X-8, r.Max.Y-30)
	if content.Dy() < 40 {
		return
	}
	width := float64(content.Dx())
	items := a.sidebarItems(a.activeSide(), float64(content.Min.X), width)
	total := 16.0
	for _, item := range items {
		total += item.height
	}
	offset := a.tk.scroll("sidebar", content, total)
	clip := dst.SubImage(content).(*ebiten.Image)
	prevClip := a.tk.setClip(content)
	y := float64(content.Min.Y) - offset
	for _, item := range items {
		if y+item.height < float64(content.Min.Y)-2 {
			y += item.height
			continue
		}
		if y > float64(content.Max.Y)+2 {
			break
		}
		if item.draw != nil {
			item.draw(clip, y)
		}
		y += item.height
	}
	a.tk.setClip(prevClip)

	if total > float64(content.Dy())+1 {
		trackX := float32(content.Max.X) + 2
		render.FillRoundRect(dst, trackX, float32(content.Min.Y), 3, float32(content.Dy()), 1.5, render.WithAlpha(a.th.Border, 0xA0))
		thumbH := float64(content.Dy()) * float64(content.Dy()) / total
		if thumbH < 20 {
			thumbH = 20
		}
		maxScroll := total - float64(content.Dy())
		thumbY := float64(content.Min.Y)
		if maxScroll > 0 {
			thumbY += offset / maxScroll * (float64(content.Dy()) - thumbH)
		}
		render.FillRoundRect(dst, trackX, float32(thumbY), 3, float32(thumbH), 1.5, render.WithAlpha(a.th.Muted, 0xC0))
	}
	render.FillRoundRect(dst, float32(r.Min.X)+1, float32(r.Max.Y)-26, float32(r.Dx())-2, 25, 0, render.WithAlpha(a.th.Panel, 0xE0))
	statusW := float64(r.Dx()) - 20
	if progressLinkAvailable() {
		progRect := image.Rect(int(r.Max.X)-86, int(r.Max.Y)-26, int(r.Max.X)-8, int(r.Max.Y)-4)
		if a.tk.button(dst, "sb-progress", progRect, "Progress", buttonGhost) {
			openProgressPage()
		}
		if a.tk.hover(progRect) {
			a.tk.noteTooltip("Open the engineering progress page.")
		}
		statusW = float64(progRect.Min.X-r.Min.X) - 10
	}
	if statusW < 20 {
		statusW = 20
	}
	status := a.configSummary()
	a.tk.txt.Draw(dst, a.tk.txt.Truncate(status, statusW, 9, false, false), float64(r.Min.X)+10, float64(r.Max.Y)-19, 9, a.th.Muted, false, false)
}

func (a *App) sidebarItems(s *side, x, width float64) []sidebarItem {
	items := make([]sidebarItem, 0, 24)
	params := s.eng.Params()
	specs := s.specs

	addSection := func(label string) {
		items = append(items, sidebarItem{height: 18, draw: func(dst *ebiten.Image, y float64) {
			a.tk.drawSectionLabel(dst, x, y+4, label)
		}})
	}
	addSpec := func(spec engine.ParamSpec) {
		items = append(items, sidebarItem{height: specRowHeight(spec), draw: func(dst *ebiten.Image, y float64) {
			a.drawSpecControl(dst, s, spec, params, x, y, width)
		}})
	}
	if a.sidebarTab == 0 {
		addSection("Challenges")
		for _, ch := range BuiltinChallenges() {
			c := ch
			medal := a.medals[c.ID]
			items = append(items, sidebarItem{height: 27, draw: func(dst *ebiten.Image, y float64) {
				rowRight := int(x + width)
				if medal != storage.MedalNone {
					tagW := 48
					tagRect := image.Rect(rowRight-tagW, int(y)+4, rowRight, int(y)+24)
					mClr := medalColor(a.th, medal)
					render.FillRoundRect(dst, float32(tagRect.Min.X), float32(tagRect.Min.Y), float32(tagRect.Dx()), float32(tagRect.Dy()), 5, render.WithAlpha(mClr, 0x26))
					render.StrokeRoundRect(dst, float32(tagRect.Min.X), float32(tagRect.Min.Y), float32(tagRect.Dx()), float32(tagRect.Dy()), 5, 1, render.WithAlpha(mClr, 0xC8))
					a.tk.txt.DrawCentered(dst, medal.String(), float64(tagRect.Min.X)+float64(tagRect.Dx())/2, float64(tagRect.Min.Y)+4, 9.5, mClr, true, false)
					rowRight -= tagW + 4
				}
				rect := image.Rect(int(x), int(y)+2, rowRight, int(y)+26)
				style := buttonNormal
				if s.challenge.Active && s.challenge.Rule.ID == c.ID {
					style = buttonAccent
				}
				if a.tk.button(dst, "challenge/"+c.ID, rect, c.Name, style) {
					a.loadChallenge(c)
				}
				if a.tk.hover(rect) {
					a.tk.noteTooltip(c.Description)
				}
			}})
		}
		if s.challenge.Active {
			items = append(items, sidebarItem{height: 6, draw: func(*ebiten.Image, float64) {}})
			addSection("Challenge Rules")
			addChallengeSlider := func(id, label, valFmt string, val, minV, maxV, step float64, tip string, apply func(float64)) {
				items = append(items, sidebarItem{height: 44, draw: func(dst *ebiten.Image, y float64) {
					a.drawControlLabel(dst, label, x, y, width, false)
					vt := fmt.Sprintf(valFmt, val)
					vw, _ := a.tk.txt.Measure(vt, 10, false, true)
					a.tk.txt.Draw(dst, vt, x+width-vw, y+1, 10, a.th.Muted, false, true)
					rect := image.Rect(int(x), int(y)+18, int(x+width), int(y)+40)
					if nv, changed, _, _ := a.tk.slider(dst, id, rect, val, minV, maxV, step, tip); changed {
						apply(nv)
					}
				}})
			}
			addChallengeSlider("ch-days", "Target day", "%.0f", float64(s.challenge.Rule.TargetDay), 5, 50, 1, "Day by which the challenge goal resolves.", func(v float64) {
				s.challenge.Rule.TargetDay = int(math.Round(v))
			})
			switch s.challenge.Rule.GoalKind {
			case "speed_record":
				addChallengeSlider("ch-thresh", "Target speed", "%.2f", s.challenge.Rule.Threshold, 1.5, 3.0, 0.05, "Speed threshold needed to win.", func(v float64) {
					s.challenge.Rule.Threshold = v
				})
			case "keep_infected_below":
				addChallengeSlider("ch-thresh", "Max infected %", "%.0f%%", s.challenge.Rule.Threshold*100, 10, 80, 5, "Maximum infected percentage allowed.", func(v float64) {
					s.challenge.Rule.Threshold = v / 100.0
				})
			case "faction_majority":
				addChallengeSlider("ch-thresh", "Target share %", "%.0f%%", s.challenge.Rule.Threshold*100, 35, 90, 5, "Minimum faction share on Target day.", func(v float64) {
					s.challenge.Rule.Threshold = v / 100.0
				})
			}
			atStart := s.eng.Day() == 0 && s.eng.Tick() == 0
			addChallengeSlider("ch-food", "Food budget (-1 unlim)", "%.0f", float64(s.challenge.Rule.FoodBudget), -1, 30, 1, "Food brush drops allowed (-1 = unlimited).", func(v float64) {
				n := int(math.Round(v))
				s.challenge.Rule.FoodBudget = n
				if atStart {
					s.challenge.FoodLeft = n
				}
			})
			addChallengeSlider("ch-spawn", "Spawn budget (-1 unlim)", "%.0f", float64(s.challenge.Rule.SpawnBudget), -1, 15, 1, "Entity spawns allowed (-1 = unlimited).", func(v float64) {
				n := int(math.Round(v))
				s.challenge.Rule.SpawnBudget = n
				if atStart {
					s.challenge.SpawnLeft = n
				}
			})
			addChallengeSlider("ch-zap", "Zap budget (-1 unlim)", "%.0f", float64(s.challenge.Rule.ZapBudget), -1, 15, 1, "Zap strikes allowed (-1 = unlimited).", func(v float64) {
				n := int(math.Round(v))
				s.challenge.Rule.ZapBudget = n
				if atStart {
					s.challenge.ZapLeft = n
				}
			})
			items = append(items, sidebarItem{height: 28, draw: func(dst *ebiten.Image, y float64) {
				rect := image.Rect(int(x), int(y)+2, int(x+width), int(y)+25)
				if a.tk.button(dst, "ch-clear", rect, "Clear challenge", buttonGhost) {
					s.challenge.Clear()
				}
			}})
		}
		items = append(items, sidebarItem{height: 8, draw: func(*ebiten.Image, float64) {}})
		addSection("Scenarios")
		all := presets.All()
		for i := range all {
			p := all[i]
			items = append(items, sidebarItem{height: 27, draw: func(dst *ebiten.Image, y float64) {
				rect := image.Rect(int(x), int(y)+2, int(x+width), int(y)+26)
				if a.tk.button(dst, "preset/"+p.ID, rect, p.Name, buttonNormal) {
					a.loadPreset(p)
				}
				if a.tk.hover(rect) {
					a.tk.noteTooltip(p.Description)
				}
			}})
		}
		items = append(items, sidebarItem{height: 8, draw: func(*ebiten.Image, float64) {}})
		hasRunParams := false
		for _, spec := range specs {
			if spec.Group == "Presets" && paramVisible(spec, params) {
				hasRunParams = true
				break
			}
		}
		if hasRunParams {
			addSection("Run parameters")
			section := ""
			for _, spec := range specs {
				if spec.Group != "Presets" {
					continue
				}
				if !paramVisible(spec, params) {
					continue
				}
				if spec.Section != section {
					section = spec.Section
					if section != "" {
						addSection(section)
					}
				}
				addSpec(spec)
			}
			items = append(items, sidebarItem{height: 8, draw: func(*ebiten.Image, float64) {}})
		}
		addSection("Data")
		items = append(items, sidebarItem{height: 28, draw: func(dst *ebiten.Image, y float64) {
			rect := image.Rect(int(x), int(y)+3, int(x+width), int(y)+25)
			value, _, submitted := a.tk.textField(dst, "cfgname", rect, a.configName, 40)
			a.configName = value
			_ = submitted
		}})
		items = append(items, sidebarItem{height: 94, draw: func(dst *ebiten.Image, y float64) {
			a.drawDataButtons(dst, x, y, width)
		}})
		if a.providerErr != "" || a.configErr != "" {
			msg := a.providerErr
			if a.configErr != "" {
				msg = a.configErr
			}
			items = append(items, sidebarItem{height: 28, draw: func(dst *ebiten.Image, y float64) {
				a.tk.txt.Draw(dst, a.tk.txt.Truncate(msg, width, 9, false, false), x, y+2, 9, a.th.Role(engine.RoleAlert), false, false)
			}})
		}
		addSection("Saved configs")
		if len(a.configs) == 0 {
			items = append(items, sidebarItem{height: 22, draw: func(dst *ebiten.Image, y float64) {
				a.tk.txt.Draw(dst, "No saved configs yet", x, y+4, 10, a.th.Muted, false, false)
			}})
		}
		for _, entry := range a.configs {
			name := entry.Name
			items = append(items, sidebarItem{height: 27, draw: func(dst *ebiten.Image, y float64) {
				loadRect := image.Rect(int(x), int(y)+2, int(x+width)-28, int(y)+26)
				if a.tk.button(dst, "cfg-load/"+name, loadRect, name, buttonNormal) {
					a.loadNamedConfig(name)
				}
				delRect := image.Rect(int(x+width)-24, int(y)+2, int(x+width), int(y)+26)
				if a.tk.button(dst, "cfg-del/"+name, delRect, "x", buttonDanger) {
					a.deleteNamedConfig(name)
				}
			}})
		}
		items = append(items, sidebarItem{height: 8, draw: func(*ebiten.Image, float64) {}})
		return items
	}

	group := sidebarGroups[a.sidebarTab]
	section := ""
	for _, spec := range specs {
		if spec.Group != group {
			continue
		}
		if !paramVisible(spec, params) {
			continue
		}
		if spec.Section != section {
			section = spec.Section
			if section != "" {
				addSection(section)
			}
		}
		addSpec(spec)
	}
	if a.sidebarTab == 4 && s.eng.Config().ModuleID == engine.ModuleMarket {
		addSection("Actions")
		items = append(items, sidebarItem{height: 32, draw: func(dst *ebiten.Image, y float64) {
			rect := image.Rect(int(x), int(y)+2, int(x+width), int(y)+28)
			if a.tk.button(dst, "action-supply-shock", rect, "Trigger Supply Shock", buttonDanger) {
				a.triggerSupplyShock()
			}
			if a.tk.hover(rect) {
				a.tk.noteTooltip("Multiply every seller's marginal cost by the shock multiplier on the next step.")
			}
		}})
	}
	if len(items) == 0 {
		items = append(items, sidebarItem{height: 30, draw: func(dst *ebiten.Image, y float64) {
			a.tk.txt.Draw(dst, "No parameters in this group for the active module.", x, y+4, 10, a.th.Muted, false, false)
		}})
	}
	return items
}

func (a *App) drawDataButtons(dst *ebiten.Image, x, y, width float64) {
	colW := (width - 6) / 2
	rows := [][2]struct {
		label string
		act   func()
	}{
		{{"Save config", a.saveNamedConfig}, {"Export config", a.exportConfigFile}},
		{{"Export CSV", a.exportTelemetryCSV}, {"Export JSON", a.exportTelemetryJSON}},
		{{"Import", a.importConfigFile}, {"Refresh", a.refreshConfigs}},
	}
	clr := [3][2]buttonStyle{
		{buttonNormal, buttonNormal},
		{buttonNormal, buttonNormal},
		{buttonNormal, buttonGhost},
	}
	for row, pair := range rows {
		for col := 0; col < 2; col++ {
			rect := image.Rect(
				int(x)+int(float64(col)*(colW+6)), int(y)+row*30,
				int(x)+int(float64(col)*(colW+6)+colW), int(y)+row*30+24,
			)
			item := pair[col]
			if a.tk.button(dst, fmt.Sprintf("data-%d-%d", row, col), rect, item.label, clr[row][col]) {
				item.act()
			}
		}
	}
}

func (a *App) drawSpecControl(dst *ebiten.Image, s *side, spec engine.ParamSpec, params engine.Params, x, y, width float64) {
	restart := spec.Apply == engine.ApplyRestart
	tooltip := spec.Tooltip
	if tooltip == "" {
		tooltip = spec.Label
	}
	switch spec.Kind {
	case engine.ParamBool:
		value := engine.Bool(params, spec.Key, false)
		label := spec.Label
		if restart {
			label += " (restart)"
		}
		rect := image.Rect(int(x), int(y)+2, int(x+width), int(y)+28)
		newValue, changed := a.tk.checkbox(dst, "param/"+spec.Key, rect, label, value)
		if changed {
			a.applyParamValue(spec, newValue)
		}
		if a.tk.hover(rect) {
			a.tk.noteTooltip(tooltip)
		}
	case engine.ParamEnum:
		a.drawControlLabel(dst, spec.Label, x, y, width, restart)
		options := spec.Options
		if len(options) == 0 {
			options = []string{engine.Enum(params, spec.Key, "")}
		}
		current := 0
		cur := engine.Enum(params, spec.Key, options[0])
		for i, opt := range options {
			if opt == cur {
				current = i
			}
		}
		rect := image.Rect(int(x), int(y)+17, int(x+width), int(y)+41)
		newIdx, changed := a.tk.dropdown(dst, "param/"+spec.Key, rect, options, current)
		if changed {
			a.applyParamValue(spec, options[newIdx])
		}
		if a.tk.hover(rect) {
			a.tk.noteTooltip(tooltip)
		}
	default:
		value := engine.Float(params, spec.Key, 0)
		a.drawControlLabel(dst, spec.Label, x, y, width, restart)
		valueText := fmt.Sprintf(sliderFormat(spec), value)
		vw, _ := a.tk.txt.Measure(valueText, 10, false, true)
		a.tk.txt.Draw(dst, valueText, x+width-vw, y+1, 10, a.th.Muted, false, true)
		rect := image.Rect(int(x), int(y)+18, int(x+width), int(y)+40)
		newValue, changed, dragging, released := a.tk.slider(dst, "param/"+spec.Key, rect, value, spec.Min, spec.Max, spec.Step, tooltip)
		if changed && (spec.Apply != engine.ApplyRestart || !dragging) {
			a.applyParamValue(spec, newValue)
		} else if released && spec.Apply == engine.ApplyRestart {
			a.applyParamValue(spec, newValue)
		}
		if a.tk.hover(rect) {
			a.tk.noteTooltip(tooltip)
		}
	}
}

func (a *App) drawControlLabel(dst *ebiten.Image, label string, x, y, width float64, restart bool) {
	maxLabel := width - 46
	if restart {
		maxLabel = width - 116
	}
	text := a.tk.txt.Truncate(label, maxLabel, 12, false, false)
	a.tk.txt.Draw(dst, text, x, y+1, 12, a.th.Text, false, false)
	if restart {
		tag := "restart"
		lw, _ := a.tk.txt.Measure(text, 12, false, false)
		a.tk.txt.Draw(dst, tag, x+lw+6, y+2, 10, a.th.Role(engine.RoleSecondary), false, false)
	}
}

func specRowHeight(spec engine.ParamSpec) float64 {
	switch spec.Kind {
	case engine.ParamBool:
		return 30
	case engine.ParamEnum:
		return 48
	default:
		return 46
	}
}

func sliderFormat(spec engine.ParamSpec) string {
	step := spec.Step
	switch {
	case step >= 1:
		return "%.0f"
	case step >= 0.1:
		return "%.1f"
	case step >= 0.01:
		return "%.2f"
	case step >= 0.001:
		return "%.3f"
	default:
		return "%.4f"
	}
}

func paramVisible(spec engine.ParamSpec, params engine.Params) bool {
	if spec.VisibleWhen == nil {
		return true
	}
	current, ok := params[spec.VisibleWhen.Key]
	if !ok {
		current = spec.Default
	}
	return fmt.Sprint(current) == fmt.Sprint(spec.VisibleWhen.Equals)
}

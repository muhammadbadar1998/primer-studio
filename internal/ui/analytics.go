package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/chartmath"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

const (
	tabPopulation = "population"
	tabTraits     = "traits"
	tabScatter    = "scatter"
	tabFormulas   = "formulas"
	tabSimplex    = "simplex"
	tabMarket     = "market"
	tabEpidemic   = "epidemic"
	tabAltruism   = "altruism"
	tabHawkDove   = "hawk_dove"
	tabSociety    = "society"
)

type analyticsTab struct {
	key   string
	label string
}

var scatterTraits = []struct {
	key   string
	label string
}{
	{"speed", "Speed"},
	{"size", "Size"},
	{"sense", "Sense"},
	{"energy", "Energy"},
	{"age", "Age"},
	{"food", "Food eaten"},
	{"wealth", "Wealth"},
	{"wtp", "WTP"},
	{"mc", "MC"},
}

func (a *App) drawAnalytics(dst *ebiten.Image) {
	lay := a.lastLayout
	if !a.analyticsOpen {
		if a.tk.button(dst, "an-open", lay.ChartsButton, "Charts", buttonNormal) {
			a.analyticsOpen = true
		}
		return
	}
	r := lay.Analytics
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 10, a.th.Panel)
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 10, 1, a.th.Border)

	s := a.activeSide()
	charts, formulas := a.moduleMeta(s)
	tabs := buildAnalyticsTabs(charts)
	current := 0
	for i, tab := range tabs {
		if tab.key == a.analyticsTab {
			current = i
		}
	}
	labels := make([]string, len(tabs))
	for i, tab := range tabs {
		labels[i] = tab.label
	}
	right := r.Max.X - 10
	closeRect := image.Rect(right-24, r.Min.Y+5, right, r.Min.Y+27)
	if a.tk.button(dst, "an-close", closeRect, "x", buttonGhost) {
		a.analyticsOpen = false
	}
	right -= 30
	sizeRect := image.Rect(right-48, r.Min.Y+5, right, r.Min.Y+27)
	sizeLabel := "Tall"
	if a.analyticsExpanded {
		sizeLabel = "Slim"
	}
	if a.tk.button(dst, "an-size", sizeRect, sizeLabel, buttonNormal) {
		a.analyticsExpanded = !a.analyticsExpanded
	}
	right -= 56
	newIdx := a.tk.tabs(dst, "an-tabs", image.Rect(r.Min.X+10, r.Min.Y+5, right, r.Min.Y+28), labels, current)
	if newIdx != current && newIdx >= 0 && newIdx < len(tabs) {
		a.analyticsTab = tabs[newIdx].key
		current = newIdx
	}
	if current < 0 || current >= len(tabs) {
		a.analyticsTab = tabPopulation
		current = 0
	}

	content := image.Rect(r.Min.X+12, r.Min.Y+36, r.Max.X-12, r.Max.Y-10)
	if content.Dy() < 80 {
		a.drawEmpty(dst, content, "Expand the analytics drawer to see charts.")
		return
	}
	tabKey := tabs[current].key
	if tabKey == tabScatter {
		a.chartScatter(dst, content, s)
		return
	}
	key := a.buildChartCacheKey(tabKey, content)
	needRedraw := key != a.chartKey
	if a.chartBuf == nil || a.chartBuf.Bounds().Dx() != content.Dx() || a.chartBuf.Bounds().Dy() != content.Dy() {
		if a.chartBuf != nil {
			a.chartBuf.Deallocate()
		}
		a.chartBuf = ebiten.NewImage(content.Dx(), content.Dy())
		needRedraw = true
	}
	if needRedraw {
		a.chartBuf.Clear()
		local := image.Rect(0, 0, content.Dx(), content.Dy())
		switch tabKey {
		case tabPopulation:
			a.chartPopulation(a.chartBuf, local, s)
		case tabTraits:
			a.chartTraits(a.chartBuf, local, s)
		case tabFormulas:
			a.chartFormulas(a.chartBuf, local, formulas)
		case tabSimplex:
			a.chartSimplex(a.chartBuf, local, s)
		case tabMarket:
			a.chartMarket(a.chartBuf, local, s)
		case tabEpidemic:
			a.chartEpidemic(a.chartBuf, local, s)
		case tabAltruism:
			a.chartAltruism(a.chartBuf, local, s)
		case tabHawkDove:
			a.chartHawkDove(a.chartBuf, local, s)
		case tabSociety:
			a.chartSociety(a.chartBuf, local, s)
		default:
			a.drawEmpty(a.chartBuf, local, "No chart for this tab.")
		}
		a.chartKey = key
	}
	a.chartOp.GeoM.Reset()
	a.chartOp.ColorScale.Reset()
	a.chartOp.GeoM.Translate(float64(content.Min.X), float64(content.Min.Y))
	dst.DrawImage(a.chartBuf, &a.chartOp)
}

func (a *App) buildChartCacheKey(tab string, content image.Rectangle) chartCacheKey {
	key := chartCacheKey{
		tab:      tab,
		active:   a.active,
		split:    a.split,
		dark:     a.th != nil && a.th.Dark,
		w:        content.Dx(),
		h:        content.Dy(),
		paramRev: a.paramRev,
	}
	if s0 := a.sides[0]; s0 != nil && s0.eng != nil {
		key.engA = s0.eng
		key.scrubA = s0.scrubbed
		s0.eng.ViewAll(func(w *engine.World, _ engine.Module, h *engine.History) {
			key.dayA = w.Day
			key.lenA = len(h.Telemetry)
			if tab == tabTraits && key.lenA == 0 {
				key.tickA = w.Tick
			}
		})
	}
	if a.split && a.sides[1] != nil && a.sides[1].eng != nil {
		s1 := a.sides[1]
		key.engB = s1.eng
		key.scrubB = s1.scrubbed
		s1.eng.ViewAll(func(w *engine.World, _ engine.Module, h *engine.History) {
			key.dayB = w.Day
			key.lenB = len(h.Telemetry)
		})
	}
	return key
}

func buildAnalyticsTabs(charts []engine.ChartSpec) []analyticsTab {
	tabs := []analyticsTab{
		{tabPopulation, "Population"},
		{tabTraits, "Traits"},
		{tabScatter, "Scatter"},
		{tabFormulas, "Formulas"},
	}
	seen := map[string]bool{tabPopulation: true, tabTraits: true, tabScatter: true, tabFormulas: true}
	for _, spec := range charts {
		key := chartKey(spec.Kind)
		if key == "" || seen[key] {
			continue
		}
		label := spec.Title
		if label == "" {
			label = strings.ToUpper(key[:1]) + key[1:]
		}
		tabs = append(tabs, analyticsTab{key, label})
		seen[key] = true
	}
	return tabs
}

func chartKey(kind engine.ChartKind) string {
	switch kind {
	case engine.ChartPopulation:
		return tabPopulation
	case engine.ChartSimplex:
		return tabSimplex
	case engine.ChartMarket:
		return tabMarket
	case engine.ChartEpidemic:
		return tabEpidemic
	case engine.ChartAltruism:
		return tabAltruism
	case engine.ChartHawkDove:
		return tabHawkDove
	case engine.ChartSociety:
		return tabSociety
	default:
		return ""
	}
}

func (a *App) moduleMeta(s *side) ([]engine.ChartSpec, []engine.FormulaLine) {
	var charts []engine.ChartSpec
	var formulas []engine.FormulaLine
	a.viewWorld(s, func(_ *engine.World, m engine.Module, _ *engine.History) {
		charts = m.Charts()
		formulas = m.Formulas()
	})
	return charts, formulas
}

func (a *App) cutoff(s *side) int {
	if s.scrubbed >= 0 {
		return s.scrubbed
	}
	return -1
}

func chartPlot(content image.Rectangle) render.Plot {
	return render.Plot{
		X: float64(content.Min.X) + 46,
		Y: float64(content.Min.Y) + render.ChartTopPad,
		W: float64(content.Dx()) - 62,
		H: float64(content.Dy()) - render.ChartTopPad - render.ChartBottomPad,
	}
}

func plotClip(dst *ebiten.Image, p render.Plot) *ebiten.Image {
	r := image.Rect(int(p.X), int(p.Y), int(p.X+p.W)+1, int(p.Y+p.H)+1)
	return dst.SubImage(r).(*ebiten.Image)
}

func (a *App) drawEmpty(dst *ebiten.Image, content image.Rectangle, msg string) {
	a.tk.txt.DrawCentered(dst, msg, float64(content.Min.X)+float64(content.Dx())/2, float64(content.Min.Y)+float64(content.Dy())/2-8, 11, a.th.Muted, false, false)
}

func (a *App) chartHeader(dst *ebiten.Image, content image.Rectangle, title string, legend []render.Series) {
	a.tk.txt.Draw(dst, title, float64(content.Min.X)+8, float64(content.Min.Y)+2, 13, a.th.Text, true, false)
	if len(legend) > 0 {
		tw, _ := a.tk.txt.Measure(title, 13, true, false)
		render.DrawLegend(dst, a.th, a.tk.txt, float64(content.Min.X)+tw+24, float64(content.Min.Y)+3, float64(content.Dx())-tw-32, legend)
	}
}

func (a *App) telemetryDays(s *side) []engine.Telemetry {
	return a.telemetryCopy(s, a.cutoff(s))
}

func (a *App) chartPopulation(dst *ebiten.Image, content image.Rectangle, s *side) {
	days := a.telemetryDays(s)
	if len(days) < 2 {
		a.drawEmpty(dst, content, "Run a day to collect population telemetry.")
		return
	}
	p := chartPlot(content)
	buckets := max(80, int(p.W)/2)
	idx := chartmath.DownsampleMinMaxFunc(len(days), buckets, func(i int) float64 {
		return float64(days[i].Population)
	})
	ds := pickDays(days, idx)
	series := groupSeries(ds, a.th)
	xs := dayNumbers(ds)
	maxY := stackedMax(series)

	var bds []engine.Telemetry
	var btotals []float64
	var bxs []int
	if a.split && a.sides[1] != nil {
		bDays := a.telemetryDays(a.sides[1])
		if len(bDays) > 1 {
			bIdx := chartmath.DownsampleMinMaxFunc(len(bDays), buckets, func(i int) float64 {
				return float64(bDays[i].Population)
			})
			bds = pickDays(bDays, bIdx)
			btotals = totalSeries(bds)
			bxs = dayNumbers(bds)
			maxY = math.Max(maxY, maxValues(btotals))
		}
	}
	maxY *= 1.08

	a.chartHeader(dst, content, "Population by group", series)
	render.DrawFrame(dst, a.th, a.tk.txt, p, "", "Day", "", float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY)
	clip := plotClip(dst, p)
	render.DrawStackedAreas(clip, a.th, a.tk.txt, p, xs, series, float64(xs[len(xs)-1]))
	if len(bds) > 1 {
		render.DrawSeries(clip, p, zipPoints(bxs, btotals), float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY, a.th.Role(engine.RoleSecondary), 1.6, true)
		a.tk.txt.Draw(dst, a.sides[1].label, float64(p.X)+p.W-60, p.Y-14, 9, a.th.Role(engine.RoleSecondary), true, false)
	}
	a.drawScheduleMarkers(clip, p, s, float64(xs[0]), float64(xs[len(xs)-1]), true)
}

func (a *App) chartTraits(dst *ebiten.Image, content image.Rectangle, s *side) {
	tel, ok := a.latestTelemetryFor(s)
	if !ok || len(tel.Histograms) == 0 {
		a.drawEmpty(dst, content, "No trait histograms for the viewed state.")
		return
	}
	histograms := tel.Histograms
	if len(histograms) > 4 {
		histograms = histograms[:4]
	}
	cols := 2
	if len(histograms) <= 3 && content.Dx() >= 680 {
		cols = len(histograms)
	} else if len(histograms) == 1 || content.Dx() < 520 {
		cols = 1
	}
	if cols < 1 {
		cols = 1
	}
	rows := (len(histograms) + cols - 1) / cols
	if rows < 1 {
		rows = 1
	}
	cellW := (float64(content.Dx()) - float64(cols-1)*10) / float64(cols)
	cellH := (float64(content.Dy()) - float64(rows-1)*8) / float64(rows)
	a.tk.txt.Draw(dst, fmt.Sprintf("Trait distributions · day %d", tel.Day), float64(content.Min.X)+8, float64(content.Min.Y)+2, 13, a.th.Text, true, false)
	for i, h := range histograms {
		col := i % cols
		row := i / cols
		cell := image.Rect(
			int(float64(content.Min.X)+float64(col)*(cellW+10)),
			int(float64(content.Min.Y)+float64(row)*(cellH+8)+22),
			int(float64(content.Min.X)+float64(col)*(cellW+10)+cellW),
			int(float64(content.Min.Y)+float64(row)*(cellH+8)+22+cellH-6),
		)
		if cell.Dy() < 30 {
			continue
		}
		p := render.Plot{X: float64(cell.Min.X) + 8, Y: float64(cell.Min.Y) + 18, W: float64(cell.Dx()) - 16, H: float64(cell.Dy()) - 24}
		clr := chartColor(a.th, i)
		render.DrawHistogram(dst, a.th, a.tk.txt, p, h.Label, h.Bins, h.Min, h.Max, clr)
	}
}

func (a *App) chartScatter(dst *ebiten.Image, content image.Rectangle, s *side) {
	xLabels := make([]string, len(scatterTraits))
	yLabels := make([]string, len(scatterTraits))
	xIdx, yIdx := 0, 1
	for i, trait := range scatterTraits {
		xLabels[i] = trait.label
		yLabels[i] = trait.label
		if trait.key == a.scatterX {
			xIdx = i
		}
		if trait.key == a.scatterY {
			yIdx = i
		}
	}
	dropW := 96
	yRect := image.Rect(content.Max.X-dropW, content.Min.Y+2, content.Max.X, content.Min.Y+24)
	xRect := image.Rect(content.Max.X-dropW*2-24, content.Min.Y+2, content.Max.X-dropW-24, content.Min.Y+24)
	if idx, changed := a.tk.dropdown(dst, "scatter-x", xRect, xLabels, xIdx); changed {
		a.scatterX = scatterTraits[idx].key
	}
	if idx, changed := a.tk.dropdown(dst, "scatter-y", yRect, yLabels, yIdx); changed {
		a.scatterY = scatterTraits[idx].key
	}
	a.tk.txt.Draw(dst, "Y", float64(yRect.Min.X)-12, float64(yRect.Min.Y)+6, 10, a.th.Muted, false, false)
	a.tk.txt.Draw(dst, "X", float64(xRect.Min.X)-12, float64(xRect.Min.Y)+6, 10, a.th.Muted, false, false)

	type point struct {
		x, y float64
		clr  color.RGBA
	}
	points := make([]point, 0, 256)
	a.viewWorld(s, func(w *engine.World, m engine.Module, _ *engine.History) {
		for i := range w.Agents {
			agent := &w.Agents[i]
			if !agent.Alive {
				continue
			}
			if len(points) >= 1600 {
				break
			}
			vis := m.Visual(w, agent)
			points = append(points, point{
				x:   scatterValue(agent, a.scatterX),
				y:   scatterValue(agent, a.scatterY),
				clr: render.WithAlpha(a.th.Role(vis.Role), 0xB0),
			})
		}
	})
	if len(points) == 0 {
		a.drawEmpty(dst, content, "No living agents in the viewed state.")
		return
	}
	minX, maxX, minY, maxY := points[0].x, points[0].x, points[0].y, points[0].y
	for _, pt := range points[1:] {
		minX = math.Min(minX, pt.x)
		maxX = math.Max(maxX, pt.x)
		minY = math.Min(minY, pt.y)
		maxY = math.Max(maxY, pt.y)
	}
	minX, maxX = chartmath.FitRange(minX, maxX)
	minY, maxY = chartmath.FitRange(minY, maxY)
	p := chartPlot(content)
	p.Y += 12
	p.H -= 12
	a.tk.txt.Draw(dst, fmt.Sprintf("Scatter · %d agents", len(points)), float64(content.Min.X)+8, float64(content.Min.Y)+2, 13, a.th.Text, true, false)
	render.DrawFrame(dst, a.th, a.tk.txt, p, "", "", "", minX, maxX, minY, maxY)
	clip := plotClip(dst, p)
	pts := make([]render.Pt, len(points))
	clrs := make([]color.RGBA, len(points))
	for i, pt := range points {
		pts[i] = render.Pt{X: pt.x, Y: pt.y}
		clrs[i] = pt.clr
	}
	render.DrawScatter(clip, p, pts, clrs, minX, maxX, minY, maxY)
}

func (a *App) chartFormulas(dst *ebiten.Image, content image.Rectangle, formulas []engine.FormulaLine) {
	if len(formulas) == 0 {
		a.drawEmpty(dst, content, "No formulas are registered for this module.")
		return
	}
	y := float64(content.Min.Y) + 2
	maxWidth := float64(content.Dx()) - 16
	for _, f := range formulas {
		if y > float64(content.Max.Y)-24 {
			break
		}
		a.tk.txt.Draw(dst, f.Label, float64(content.Min.X)+8, y, 11, a.th.Accent, true, false)
		y += 15
		lines := wrapText(a.tk.txt, f.Expression, 11, false, maxWidth)
		for _, line := range lines {
			if y > float64(content.Max.Y)-14 {
				break
			}
			a.tk.txt.Draw(dst, line, float64(content.Min.X)+8, y, 11, a.th.Text, false, false)
			y += 15
		}
		y += 9
	}
}

func (a *App) chartSimplex(dst *ebiten.Image, content image.Rectangle, s *side) {
	days := a.telemetryDays(s)
	if len(days) < 1 {
		a.drawEmpty(dst, content, "Run a day to collect cyclic-dominance telemetry.")
		return
	}
	idx := chartmath.Downsample(len(days), 500)
	ds := pickDays(days, idx)
	p := chartPlot(content)
	radius := math.Min(p.W/2, p.H/1.5) * 0.78
	cx := p.X + p.W/2
	cy := p.Y + p.H*0.56
	topX, topY := chartmath.SimplexPoint(1, 0, 0, cx, cy, radius)
	rightX, rightY := chartmath.SimplexPoint(0, 1, 0, cx, cy, radius)
	leftX, leftY := chartmath.SimplexPoint(0, 0, 1, cx, cy, radius)
	tri := []render.Pt{{X: topX, Y: topY}, {X: rightX, Y: rightY}, {X: leftX, Y: leftY}}
	render.FillPolygon(dst, tri, render.WithAlpha(a.th.PanelAlt, 0x90))
	render.StrokePolyline(dst, append(tri, tri[0]), a.th.Border, 1.4, false)
	a.chartHeader(dst, content, "Rock-paper-scissors simplex", nil)
	a.tk.txt.Draw(dst, "R", topX-3, topY-18, 11, a.th.Role(engine.RoleSecondary), true, false)
	a.tk.txt.Draw(dst, "P", rightX+6, rightY-4, 11, a.th.Role(engine.RoleSky), true, false)
	a.tk.txt.Draw(dst, "S", leftX-14, leftY-4, 11, a.th.Role(engine.RoleTertiary), true, false)

	traj := make([]render.Pt, 0, len(ds))
	for _, t := range ds {
		r := float64(t.Group("rock"))
		pp := float64(t.Group("paper"))
		sc := float64(t.Group("scissors"))
		total := r + pp + sc
		if total <= 0 {
			continue
		}
		x, y := chartmath.SimplexPoint(r/total, pp/total, sc/total, cx, cy, radius)
		traj = append(traj, render.Pt{X: x, Y: y})
	}
	if len(traj) > 0 {
		render.StrokePolyline(dst, traj, render.WithAlpha(a.th.Accent, 0xD0), 1.5, false)
		last := traj[len(traj)-1]
		render.Dot(dst, last.X, last.Y, 4.5, a.th.Accent)
	}
	if a.split && a.sides[1] != nil {
		bDays := a.telemetryDays(a.sides[1])
		if len(bDays) > 0 {
			last := bDays[len(bDays)-1]
			r := float64(last.Group("rock"))
			pp := float64(last.Group("paper"))
			sc := float64(last.Group("scissors"))
			if total := r + pp + sc; total > 0 {
				x, y := chartmath.SimplexPoint(r/total, pp/total, sc/total, cx, cy, radius)
				render.Dot(dst, x, y, 4.5, a.th.Role(engine.RoleSecondary))
				a.tk.txt.Draw(dst, a.sides[1].label, x+7, y-6, 9, a.th.Role(engine.RoleSecondary), true, false)
			}
		}
	}
	latest := days[len(days)-1]
	r := float64(latest.Group("rock"))
	pp := float64(latest.Group("paper"))
	sc := float64(latest.Group("scissors"))
	total := r + pp + sc
	if total > 0 {
		a.tk.txt.Draw(dst, fmt.Sprintf("R %.0f%%  P %.0f%%  S %.0f%%", r/total*100, pp/total*100, sc/total*100), float64(content.Min.X)+8, float64(content.Max.Y)-16, 10, a.th.Muted, false, true)
	}
}

func (a *App) chartMarket(dst *ebiten.Image, content image.Rectangle, s *side) {
	days := a.telemetryDays(s)
	latest, ok := a.latestTelemetryFor(s)
	if len(days) < 2 {
		a.drawEmpty(dst, content, "Run a day to collect market telemetry.")
		return
	}
	leftW := float64(content.Dx()) * 0.54
	pricePlot := render.Plot{
		X: float64(content.Min.X) + 46,
		Y: float64(content.Min.Y) + render.ChartTopPad,
		W: leftW - 62,
		H: float64(content.Dy()) - render.ChartTopPad - render.ChartBottomPad,
	}
	buckets := max(80, int(pricePlot.W)/2)
	idx := chartmath.DownsampleMinMaxFunc(len(days), buckets, func(i int) float64 {
		v, _ := days[i].Value("price")
		return v
	})
	ds := pickDays(days, idx)
	price := metricSeries(ds, "price")
	eq := metricSeries(ds, "eq_price")
	xs := dayNumbers(ds)

	maxY := 1.0
	for i := range price {
		maxY = math.Max(maxY, math.Max(price[i], eq[i]))
	}
	params := s.eng.Params()
	ceiling := engine.Float(params, "price_ceiling", 0)
	floor := engine.Float(params, "price_floor", 0)
	maxY = math.Max(maxY, math.Max(ceiling, floor))

	var bPrice []float64
	var bxs []int
	if a.split && a.sides[1] != nil {
		bDays := a.telemetryDays(a.sides[1])
		if len(bDays) > 1 {
			bIdx := chartmath.DownsampleMinMaxFunc(len(bDays), buckets, func(i int) float64 {
				v, _ := bDays[i].Value("price")
				return v
			})
			bds := pickDays(bDays, bIdx)
			bPrice = metricSeries(bds, "price")
			bxs = dayNumbers(bds)
			maxY = math.Max(maxY, maxValues(bPrice))
		}
	}
	maxY *= 1.1

	a.tk.txt.Draw(dst, "Price convergence", float64(content.Min.X)+8, float64(content.Min.Y)+2, 13, a.th.Text, true, false)
	render.DrawFrame(dst, a.th, a.tk.txt, pricePlot, "", "Day", "", float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY)
	clip := plotClip(dst, pricePlot)
	render.DrawSeries(clip, pricePlot, zipPoints(xs, price), float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY, a.th.Accent, 1.8, false)
	render.DrawSeries(clip, pricePlot, zipPoints(xs, eq), float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY, a.th.Muted, 1.2, true)
	if ceiling > 0 {
		render.DrawReferenceLine(dst, a.th, a.tk.txt, pricePlot, ceiling, 0, maxY, a.th.Role(engine.RoleAlert), "ceiling")
	}
	if floor > 0 {
		render.DrawReferenceLine(dst, a.th, a.tk.txt, pricePlot, floor, 0, maxY, a.th.Role(engine.RoleTertiary), "floor")
	}
	if len(bPrice) > 1 {
		render.DrawSeries(clip, pricePlot, zipPoints(bxs, bPrice), float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY, a.th.Role(engine.RoleSecondary), 1.4, true)
	}
	a.drawScheduleMarkers(clip, pricePlot, s, float64(xs[0]), float64(xs[len(xs)-1]), true)

	rightX := float64(content.Min.X) + leftW + 18
	rightW := float64(content.Max.X) - rightX
	a.tk.txt.Draw(dst, "Surplus at end of day", rightX, float64(content.Min.Y)+2, 13, a.th.Text, true, false)
	if !ok || latest.Market == nil {
		a.tk.txt.Draw(dst, "No trade outcomes yet.", rightX, float64(content.Min.Y)+30, 10, a.th.Muted, false, false)
		return
	}
	m := latest.Market
	parts := []struct {
		label string
		value float64
		clr   color.RGBA
	}{
		{"Consumer", m.ConsumerSurplus, a.th.Role(engine.RolePrimary)},
		{"Producer", m.ProducerSurplus, a.th.Role(engine.RoleTertiary)},
		{"Tax", m.TaxRevenue, a.th.Role(engine.RoleYellow)},
		{"DWL", m.DeadweightLoss, a.th.Role(engine.RoleAlert)},
	}
	total := 0.0
	for _, part := range parts {
		total += math.Max(0, part.value)
	}
	if total <= 0 {
		total = 1
	}
	showCurves := content.Dy() >= 200 && rightW >= 240
	barW := rightW
	if showCurves {
		barW = math.Min(155, rightW*0.42)
	}
	barY := float64(content.Min.Y) + 32
	barH := 18.0
	x := rightX
	for _, part := range parts {
		w := math.Max(0, part.value) / total * barW
		if w > 0 {
			render.FillRoundRect(dst, float32(x), float32(barY), float32(w), float32(barH), 2, render.WithAlpha(part.clr, 0xD0))
		}
		x += w
	}
	y := barY + 26
	for _, part := range parts {
		render.Dot(dst, rightX+4, y+5, 3.5, part.clr)
		a.tk.txt.Draw(dst, fmt.Sprintf("%s  %s", part.label, formatFloat(part.value)), rightX+13, y, 10, a.th.Muted, false, false)
		y += 16
	}
	a.tk.txt.Draw(dst, fmt.Sprintf("Vol %.0f / %.0f", m.Volume, m.EquilibriumQuantity), rightX, y+4, 10, a.th.Text, false, true)
	a.tk.txt.Draw(dst, fmt.Sprintf("Eq P %s", formatFloat(m.EquilibriumPrice)), rightX, y+20, 10, a.th.Muted, false, true)
	a.tk.txt.Draw(dst, fmt.Sprintf("Rev %s", formatFloat(m.Revenue)), rightX, y+36, 10, a.th.Muted, false, true)

	if showCurves {
		a.drawMarketCurves(dst, s, rightX+barW+36, float64(content.Min.Y)+render.ChartTopPad, float64(content.Max.X)-(rightX+barW+36)-10, float64(content.Dy())-render.ChartTopPad-render.ChartBottomPad, m, ceiling, floor)
	}
}

func (a *App) drawMarketCurves(dst *ebiten.Image, s *side, x, y, w, h float64, m *engine.MarketTelemetry, ceiling, floor float64) {
	if w < 60 || h < 60 {
		return
	}
	var wtp, mc []float64
	a.viewWorld(s, func(world *engine.World, _ engine.Module, _ *engine.History) {
		for i := range world.Agents {
			ag := &world.Agents[i]
			if !ag.Alive {
				continue
			}
			if ag.Kind == 0 {
				wtp = append(wtp, ag.WTP)
			} else {
				mc = append(mc, ag.MC)
			}
		}
	})
	if len(wtp) == 0 || len(mc) == 0 {
		return
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(wtp)))
	sort.Float64s(mc)
	maxQ := float64(max(len(wtp), len(mc)))
	maxP := math.Max(wtp[0], mc[len(mc)-1])
	maxP = math.Max(maxP, math.Max(ceiling, floor)) * 1.08
	if maxP <= 0 {
		maxP = 1
	}
	plot := render.Plot{X: x, Y: y, W: w, H: h}
	a.tk.txt.Draw(dst, "Supply & demand", x, y-22, 11, a.th.Text, true, false)
	render.DrawFrame(dst, a.th, a.tk.txt, plot, "", "Q", "", 0, maxQ, 0, maxP)
	dPts := make([]render.Pt, len(wtp))
	for i, v := range wtp {
		dPts[i] = render.Pt{X: float64(i + 1), Y: v}
	}
	sPts := make([]render.Pt, len(mc))
	for i, v := range mc {
		sPts[i] = render.Pt{X: float64(i + 1), Y: v}
	}
	clip := plotClip(dst, plot)
	render.DrawSeries(clip, plot, dPts, 0, maxQ, 0, maxP, a.th.Role(engine.RolePrimary), 1.6, false)
	render.DrawSeries(clip, plot, sPts, 0, maxQ, 0, maxP, a.th.Role(engine.RoleTertiary), 1.6, false)
	if ceiling > 0 {
		render.DrawReferenceLine(dst, a.th, a.tk.txt, plot, ceiling, 0, maxP, a.th.Role(engine.RoleAlert), "")
	}
	if floor > 0 {
		render.DrawReferenceLine(dst, a.th, a.tk.txt, plot, floor, 0, maxP, a.th.Role(engine.RoleYellow), "")
	}
	if m.EquilibriumQuantity > 0 {
		render.Dot(clip, plot.XOf(m.EquilibriumQuantity, 0, maxQ), plot.YOf(m.EquilibriumPrice, 0, maxP), 4, a.th.Accent)
	}
}

func (a *App) chartEpidemic(dst *ebiten.Image, content image.Rectangle, s *side) {
	days := a.telemetryDays(s)
	if len(days) < 2 {
		a.drawEmpty(dst, content, "Run a day to collect epidemic telemetry.")
		return
	}
	upperH := float64(content.Dy()) * 0.52
	top := render.Plot{X: float64(content.Min.X) + 46, Y: float64(content.Min.Y) + render.ChartTopPad, W: float64(content.Dx()) - 62, H: upperH - render.ChartTopPad - 18}
	buckets := max(80, int(top.W)/2)
	topIdx := chartmath.DownsampleMinMaxFunc(len(days), buckets, func(i int) float64 {
		return float64(days[i].Group("i"))
	})
	topDs := pickDays(days, topIdx)
	series := fixedGroupSeries(topDs, []fixedGroup{
		{"s", "Susceptible", engine.RolePrimary},
		{"e", "Exposed", engine.RoleYellow},
		{"i", "Infectious", engine.RoleAlert},
		{"r", "Recovered", engine.RoleTertiary},
		{"d", "Dead", engine.RoleNeutral},
	}, a.th)
	if len(series) == 0 {
		a.drawEmpty(dst, content, "No compartment groups in this module.")
		return
	}
	maxY := stackedMax(series) * 1.08
	xsTop := dayNumbers(topDs)
	a.chartHeader(dst, content, "Compartments", series)
	render.DrawFrame(dst, a.th, a.tk.txt, top, "", "", "", float64(xsTop[0]), float64(xsTop[len(xsTop)-1]), 0, maxY)
	topClip := plotClip(dst, top)
	render.DrawStackedAreas(topClip, a.th, a.tk.txt, top, xsTop, series, float64(xsTop[len(xsTop)-1]))
	a.drawScheduleMarkers(topClip, top, s, float64(xsTop[0]), float64(xsTop[len(xsTop)-1]), true)

	bottom := render.Plot{X: float64(content.Min.X) + 46, Y: float64(content.Min.Y) + upperH + 12, W: float64(content.Dx()) - 62, H: float64(content.Dy()) - upperH - 12 - render.ChartBottomPad}
	if bottom.H > 30 {
		rtIdx := chartmath.DownsampleMinMaxFunc(len(days), buckets, func(i int) float64 {
			v, _ := days[i].Value("rt")
			return v
		})
		rtDs := pickDays(days, rtIdx)
		rt := metricSeries(rtDs, "rt")
		xsRt := dayNumbers(rtDs)
		maxRt := 1.2
		for _, v := range rt {
			maxRt = math.Max(maxRt, v*1.1)
		}
		var bRt []float64
		var bxs []int
		if a.split && a.sides[1] != nil {
			bDays := a.telemetryDays(a.sides[1])
			if len(bDays) > 1 {
				bIdx := chartmath.DownsampleMinMaxFunc(len(bDays), buckets, func(i int) float64 {
					v, _ := bDays[i].Value("rt")
					return v
				})
				bds := pickDays(bDays, bIdx)
				bRt = metricSeries(bds, "rt")
				bxs = dayNumbers(bds)
				for _, v := range bRt {
					maxRt = math.Max(maxRt, v*1.1)
				}
			}
		}
		render.DrawFrame(dst, a.th, a.tk.txt, bottom, "", "Day", "Rt", float64(xsRt[0]), float64(xsRt[len(xsRt)-1]), 0, maxRt)
		clip := plotClip(dst, bottom)
		render.DrawSeries(clip, bottom, zipPoints(xsRt, rt), float64(xsRt[0]), float64(xsRt[len(xsRt)-1]), 0, maxRt, a.th.Role(engine.RoleSecondary), 1.6, false)
		render.DrawReferenceLine(dst, a.th, a.tk.txt, bottom, 1, 0, maxRt, a.th.Role(engine.RoleAlert), "threshold")
		if len(bRt) > 1 {
			render.DrawSeries(clip, bottom, zipPoints(bxs, bRt), float64(xsRt[0]), float64(xsRt[len(xsRt)-1]), 0, maxRt, a.th.Role(engine.RoleSecondary), 1.2, true)
		}
		a.drawScheduleMarkers(clip, bottom, s, float64(xsRt[0]), float64(xsRt[len(xsRt)-1]), false)
	}
}

func (a *App) chartAltruism(dst *ebiten.Image, content image.Rectangle, s *side) {
	days := a.telemetryDays(s)
	if len(days) < 2 {
		a.drawEmpty(dst, content, "Run a day to collect altruism telemetry.")
		return
	}
	upperH := float64(content.Dy()) * 0.52
	top := render.Plot{X: float64(content.Min.X) + 46, Y: float64(content.Min.Y) + render.ChartTopPad, W: float64(content.Dx()) - 62, H: upperH - render.ChartTopPad - 18}
	buckets := max(80, int(top.W)/2)
	topIdx := chartmath.DownsampleMinMaxFunc(len(days), buckets, func(i int) float64 {
		return float64(days[i].Group("altruist"))
	})
	topDs := pickDays(days, topIdx)
	series := fixedGroupSeries(topDs, []fixedGroup{
		{"altruist", "Altruists", engine.RoleTertiary},
		{"selfish", "Selfish", engine.RoleNeutral},
		{"beards", "Beards", engine.RoleYellow},
		{"fake", "Fake beards", engine.RoleAlert},
	}, a.th)
	if len(series) == 0 {
		a.drawEmpty(dst, content, "No altruism groups in this module.")
		return
	}
	maxY := stackedMax(series) * 1.08
	xsTop := dayNumbers(topDs)
	a.chartHeader(dst, content, "Altruists and signal bearers", series)
	render.DrawFrame(dst, a.th, a.tk.txt, top, "", "", "", float64(xsTop[0]), float64(xsTop[len(xsTop)-1]), 0, maxY)
	topClip := plotClip(dst, top)
	render.DrawStackedAreas(topClip, a.th, a.tk.txt, top, xsTop, series, float64(xsTop[len(xsTop)-1]))
	a.drawScheduleMarkers(topClip, top, s, float64(xsTop[0]), float64(xsTop[len(xsTop)-1]), true)

	bottom := render.Plot{X: float64(content.Min.X) + 46, Y: float64(content.Min.Y) + upperH + 12, W: float64(content.Dx()) - 62, H: float64(content.Dy()) - upperH - 12 - render.ChartBottomPad}
	if bottom.H > 30 {
		hamIdx := chartmath.DownsampleMinMaxFunc(len(days), buckets, func(i int) float64 {
			v, _ := days[i].Value("hamilton")
			return v
		})
		hamDs := pickDays(days, hamIdx)
		ham := metricSeries(hamDs, "hamilton")
		xsHam := dayNumbers(hamDs)
		lo, hi := chartmath.FitRange(minValues(ham), maxValues(ham))
		render.DrawFrame(dst, a.th, a.tk.txt, bottom, "", "Day", "rB − C", float64(xsHam[0]), float64(xsHam[len(xsHam)-1]), lo, hi)
		clip := plotClip(dst, bottom)
		render.DrawSeries(clip, bottom, zipPoints(xsHam, ham), float64(xsHam[0]), float64(xsHam[len(xsHam)-1]), lo, hi, a.th.Role(engine.RolePrimary), 1.6, false)
		render.DrawReferenceLine(dst, a.th, a.tk.txt, bottom, 0, lo, hi, a.th.Muted, "zero")
		a.drawScheduleMarkers(clip, bottom, s, float64(xsHam[0]), float64(xsHam[len(xsHam)-1]), false)
	}
}

func (a *App) chartHawkDove(dst *ebiten.Image, content image.Rectangle, s *side) {
	days := a.telemetryDays(s)
	if len(days) < 2 {
		a.drawEmpty(dst, content, "Run a day to collect Hawk-Dove telemetry.")
		return
	}
	p := chartPlot(content)
	buckets := max(80, int(p.W)/2)
	idx := chartmath.DownsampleMinMaxFunc(len(days), buckets, func(i int) float64 {
		v, _ := days[i].Value("hawk_share")
		return v
	})
	ds := pickDays(days, idx)
	hawkShare := metricSeries(ds, "hawk_share")
	ess := metricSeries(ds, "ess")
	vc := metricSeries(ds, "vc")
	xs := dayNumbers(ds)

	legend := []render.Series{
		{Label: "Hawk share", Color: a.th.Role(engine.RoleAlert)},
		{Label: "Matrix ESS", Color: a.th.Accent},
		{Label: "V/C ref", Color: a.th.Role(engine.RoleYellow)},
	}
	var bShare []float64
	var bxs []int
	if a.split && a.sides[1] != nil {
		bDays := a.telemetryDays(a.sides[1])
		if len(bDays) > 1 {
			bIdx := chartmath.DownsampleMinMaxFunc(len(bDays), buckets, func(i int) float64 {
				v, _ := bDays[i].Value("hawk_share")
				return v
			})
			bds := pickDays(bDays, bIdx)
			bShare = metricSeries(bds, "hawk_share")
			bxs = dayNumbers(bds)
			legend = append(legend, render.Series{Label: a.sides[1].label, Color: a.th.Role(engine.RoleSecondary)})
		}
	}

	a.chartHeader(dst, content, "Hawk-Dove equilibrium", legend)
	render.DrawFrame(dst, a.th, a.tk.txt, p, "", "Day", "", float64(xs[0]), float64(xs[len(xs)-1]), 0, 1)
	clip := plotClip(dst, p)
	render.DrawSeries(clip, p, zipPoints(xs, vc), float64(xs[0]), float64(xs[len(xs)-1]), 0, 1, a.th.Role(engine.RoleYellow), 1.2, true)
	render.DrawSeries(clip, p, zipPoints(xs, ess), float64(xs[0]), float64(xs[len(xs)-1]), 0, 1, a.th.Accent, 1.4, true)
	render.DrawSeries(clip, p, zipPoints(xs, hawkShare), float64(xs[0]), float64(xs[len(xs)-1]), 0, 1, a.th.Role(engine.RoleAlert), 1.8, false)
	if len(bShare) > 1 {
		render.DrawSeries(clip, p, zipPoints(bxs, bShare), float64(xs[0]), float64(xs[len(xs)-1]), 0, 1, a.th.Role(engine.RoleSecondary), 1.5, true)
	}
	a.drawScheduleMarkers(clip, p, s, float64(xs[0]), float64(xs[len(xs)-1]), true)
}

func (a *App) chartSociety(dst *ebiten.Image, content image.Rectangle, s *side) {
	days := a.telemetryDays(s)
	if len(days) < 2 {
		a.drawEmpty(dst, content, "Run a day to collect society & resource telemetry.")
		return
	}
	p := chartPlot(content)
	buckets := max(80, int(p.W)/2)
	idx := chartmath.DownsampleMinMaxFunc(len(days), buckets, func(i int) float64 {
		v, _ := days[i].Value("food_stock")
		return v
	})
	ds := pickDays(days, idx)
	xs := dayNumbers(ds)
	food := metricSeries(ds, "food_stock")
	granary := metricSeries(ds, "granary_food")
	treasury := metricSeries(ds, "treasury")
	maxY := math.Max(10, math.Max(maxValues(food), math.Max(maxValues(granary), maxValues(treasury)))*1.12)

	legend := []render.Series{
		{Label: "Grove food", Color: a.th.Role(engine.RoleTertiary)},
		{Label: "Granary food", Color: a.th.Role(engine.RoleYellow)},
		{Label: "Treasury", Color: a.th.Role(engine.RolePrimary)},
	}
	title := "Commons & Reserves"
	if latest, ok := a.latestTelemetryFor(s); ok && latest.Society != nil {
		st := latest.Society
		title = fmt.Sprintf("Commons · Shelters %d · Granaries %d · Gini %.2f · Drought %.0f%%",
			st.Shelters, st.Granaries, st.Gini, st.Drought*100)
	}
	a.chartHeader(dst, content, title, legend)
	render.DrawFrame(dst, a.th, a.tk.txt, p, "", "Day", "Units", float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY)
	clip := plotClip(dst, p)
	render.DrawSeries(clip, p, zipPoints(xs, food), float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY, a.th.Role(engine.RoleTertiary), 1.8, false)
	render.DrawSeries(clip, p, zipPoints(xs, granary), float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY, a.th.Role(engine.RoleYellow), 1.6, false)
	render.DrawSeries(clip, p, zipPoints(xs, treasury), float64(xs[0]), float64(xs[len(xs)-1]), 0, maxY, a.th.Role(engine.RolePrimary), 1.4, true)
	a.drawScheduleMarkers(clip, p, s, float64(xs[0]), float64(xs[len(xs)-1]), true)
}

func (a *App) latestTelemetryFor(s *side) (engine.Telemetry, bool) {
	days := a.telemetryDays(s)
	if len(days) > 0 {
		return days[len(days)-1], true
	}
	return a.liveTelemetry(s)
}

func scatterLabel(key string) string {
	for _, trait := range scatterTraits {
		if trait.key == key {
			return trait.label
		}
	}
	return key
}

func scatterValue(agent *engine.Agent, key string) float64 {
	switch key {
	case "speed":
		return agent.Speed
	case "size":
		return agent.Size
	case "sense":
		return agent.Sense
	case "energy":
		return agent.Energy
	case "age":
		return float64(agent.AgeDays)
	case "food":
		return agent.FoodEatenToday
	case "wealth":
		return agent.Wealth
	case "wtp":
		return agent.WTP
	case "mc":
		return agent.MC
	default:
		return 0
	}
}

type fixedGroup struct {
	key   string
	label string
	role  engine.Role
}

func fixedGroupSeries(days []engine.Telemetry, groups []fixedGroup, th *render.Theme) []render.Series {
	out := make([]render.Series, 0, len(groups))
	for _, g := range groups {
		values := make([]float64, len(days))
		present := false
		for i, t := range days {
			v := t.Group(g.key)
			values[i] = float64(v)
			if v > 0 {
				present = true
			}
		}
		if !present {
			continue
		}
		out = append(out, render.Series{Label: g.label, Values: values, Color: th.Role(g.role)})
	}
	return out
}

func (a *App) drawScheduleMarkers(dst *ebiten.Image, p render.Plot, s *side, minX, maxX float64, showLabel bool) {
	if s == nil || s.eng == nil {
		return
	}
	for _, c := range s.eng.Schedule() {
		label := ""
		if showLabel {
			label = c.Label
			if label == "" {
				label = fmt.Sprintf("Day %d", c.Day)
			}
		}
		render.DrawVerticalMarker(dst, a.th, a.tk.txt, p, float64(c.Day), minX, maxX, a.th.Role(engine.RoleSecondary), label)
	}
}

func groupColor(th *render.Theme, key string, fallbackIdx int) color.RGBA {
	switch key {
	case "alive", "tft", "buyer", "s", "builder":
		return th.Role(engine.RolePrimary)
	case "hawk", "fake", "ad", "i", "raider":
		return th.Role(engine.RoleAlert)
	case "dove", "gtft", "paper":
		return th.Role(engine.RoleSky)
	case "altruist", "ac", "scissors", "r", "forager":
		return th.Role(engine.RoleTertiary)
	case "selfish", "random", "d":
		return th.Role(engine.RoleNeutral)
	case "beards", "pavlov", "e", "trader":
		return th.Role(engine.RoleYellow)
	case "grudger":
		return th.Role(engine.RolePurple)
	case "rock", "seller":
		return th.Role(engine.RoleSecondary)
	default:
		return chartColor(th, fallbackIdx)
	}
}

func groupSeries(days []engine.Telemetry, th *render.Theme) []render.Series {
	type meta struct {
		key, label string
	}
	var groups []meta
	seen := map[string]bool{}
	for _, t := range days {
		for _, g := range t.Groups {
			if !seen[g.Key] {
				seen[g.Key] = true
				groups = append(groups, meta{g.Key, g.Label})
			}
		}
	}
	out := make([]render.Series, 0, len(groups))
	nonZero := make([]render.Series, 0, len(groups))
	for i, g := range groups {
		values := make([]float64, len(days))
		hasPositive := false
		for j, t := range days {
			v := float64(t.Group(g.key))
			values[j] = v
			if v > 0 {
				hasPositive = true
			}
		}
		s := render.Series{Label: g.label, Values: values, Color: groupColor(th, g.key, i)}
		out = append(out, s)
		if hasPositive {
			nonZero = append(nonZero, s)
		}
	}
	if len(nonZero) > 0 {
		return nonZero
	}
	return out
}

func chartColor(th *render.Theme, i int) color.RGBA {
	roles := []engine.Role{
		engine.RolePrimary, engine.RoleSecondary, engine.RoleTertiary, engine.RoleAlert,
		engine.RoleSky, engine.RolePurple, engine.RoleYellow, engine.RoleNeutral, engine.RoleCharcoal,
	}
	return th.Role(roles[i%len(roles)])
}

func pickDays(days []engine.Telemetry, idx []int) []engine.Telemetry {
	out := make([]engine.Telemetry, len(idx))
	for i, j := range idx {
		out[i] = days[j]
	}
	return out
}

func dayNumbers(days []engine.Telemetry) []int {
	out := make([]int, len(days))
	for i, t := range days {
		out[i] = t.Day
	}
	return out
}

func totalSeries(days []engine.Telemetry) []float64 {
	out := make([]float64, len(days))
	for i, t := range days {
		out[i] = float64(t.Population)
	}
	return out
}

func metricSeries(days []engine.Telemetry, key string) []float64 {
	out := make([]float64, len(days))
	for i, t := range days {
		if v, ok := t.Value(key); ok {
			out[i] = v
		}
	}
	return out
}

func stackedMax(series []render.Series) float64 {
	max := 0.0
	if len(series) == 0 {
		return 1
	}
	n := len(series[0].Values)
	for i := 0; i < n; i++ {
		sum := 0.0
		for _, s := range series {
			if i < len(s.Values) {
				sum += s.Values[i]
			}
		}
		if sum > max {
			max = sum
		}
	}
	if max <= 0 {
		return 1
	}
	return max
}

func zipPoints(xs []int, ys []float64) []render.Pt {
	n := len(xs)
	if len(ys) < n {
		n = len(ys)
	}
	out := make([]render.Pt, n)
	for i := 0; i < n; i++ {
		out[i] = render.Pt{X: float64(xs[i]), Y: ys[i]}
	}
	return out
}

func minValues(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	min := values[0]
	for _, v := range values[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

func maxValues(values []float64) float64 {
	if len(values) == 0 {
		return 1
	}
	max := values[0]
	for _, v := range values[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

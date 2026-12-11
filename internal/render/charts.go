package render

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Pt is a chart point in data coordinates.
type Pt struct {
	X float64
	Y float64
}

// Series is one labelled line or stacked area.
type Series struct {
	Label  string
	Values []float64
	Color  color.RGBA
}

// Plot is a chart plotting rectangle in screen pixels.
type Plot struct {
	X, Y, W, H float64
}

const (
	ChartTopPad    = 26.0
	ChartBottomPad = 32.0 // ticks at +3..+16, xLabel at +18..+31
)

func chartXTickY(p Plot) float64  { return p.Y + p.H + 3 }
func chartXLabelY(p Plot) float64 { return p.Y + p.H + 18 }

func (p Plot) XOf(x, minX, maxX float64) float64 {
	if maxX <= minX {
		return p.X + p.W/2
	}
	return p.X + (x-minX)/(maxX-minX)*p.W
}

func (p Plot) YOf(y, minY, maxY float64) float64 {
	if maxY <= minY {
		return p.Y + p.H/2
	}
	return p.Y + p.H - (y-minY)/(maxY-minY)*p.H
}

// DrawFrame draws a chart title, axes, and tick labels, and returns nothing.
func DrawFrame(dst *ebiten.Image, th *Theme, txt *Text, p Plot, title, xLabel, yLabel string, minX, maxX, minY, maxY float64) {
	txt.Draw(dst, title, p.X, p.Y-24, 13, th.Text, true, false)
	if xLabel != "" {
		lw, _ := txt.Measure(xLabel, 10, false, false)
		txt.Draw(dst, xLabel, p.X+(p.W-lw)/2, chartXLabelY(p), 10, th.Muted, false, false)
	}
	if yLabel != "" {
		txt.Draw(dst, yLabel, p.X+6, p.Y-16, 10, th.Muted, false, false)
	}
	grid := WithAlpha(th.Grid, 0xC0)
	vector.StrokeLine(dst, float32(p.X), float32(p.Y+p.H), float32(p.X+p.W), float32(p.Y+p.H), 1, th.Border, true)
	vector.StrokeLine(dst, float32(p.X), float32(p.Y), float32(p.X), float32(p.Y+p.H), 1, th.Border, true)
	spanX, spanY := maxX-minX, maxY-minY
	xTarget := 5
	yTarget := int(p.H / 30)
	if yTarget < 3 {
		yTarget = 3
	}
	if yTarget > 6 {
		yTarget = 6
	}
	var gridPath vector.Path
	xTicks := axisTicks(minX, maxX, xTarget)
	if xLabel == "Day" {
		xTicks = axisTicksInt(minX, maxX, xTarget)
	}
	for _, xv := range xTicks {
		x := p.XOf(xv, minX, maxX)
		gridPath.MoveTo(float32(x), float32(p.Y))
		gridPath.LineTo(float32(x), float32(p.Y+p.H))
		label := axisLabel(xv, spanX)
		w, _ := txt.Measure(label, 10, false, false)
		tx := x - w/2
		if p.W >= w {
			if tx < p.X {
				tx = p.X
			}
			if tx+w > p.X+p.W {
				tx = p.X + p.W - w
			}
		}
		txt.Draw(dst, label, tx, chartXTickY(p), 10, th.Muted, false, false)
	}
	for _, yv := range axisTicks(minY, maxY, yTarget) {
		y := p.YOf(yv, minY, maxY)
		gridPath.MoveTo(float32(p.X), float32(y))
		gridPath.LineTo(float32(p.X+p.W), float32(y))
		label := axisLabel(yv, spanY)
		w, _ := txt.Measure(label, 10, false, false)
		txt.Draw(dst, label, p.X-w-4, y-7, 10, th.Muted, false, false)
	}
	vector.StrokePath(dst, &gridPath, &vector.StrokeOptions{Width: 1}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(grid)})
}

func axisTicks(minV, maxV float64, target int) []float64 {
	if maxV <= minV {
		return []float64{minV}
	}
	span := maxV - minV
	if target < 2 {
		target = 2
	}
	raw := span / float64(target)
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	norm := raw / mag
	step := mag
	switch {
	case norm <= 1.5:
		step = mag
	case norm <= 3:
		step = 2 * mag
	case norm <= 7:
		step = 5 * mag
	default:
		step = 10 * mag
	}
	start := math.Ceil(minV/step) * step
	ticks := make([]float64, 0, 8)
	for v := start; v <= maxV+step*1e-9; v += step {
		if v >= minV-1e-9 {
			ticks = append(ticks, v)
		}
	}
	if len(ticks) < 2 {
		ticks = []float64{minV, maxV}
	}
	return ticks
}

func axisTicksInt(minV, maxV float64, target int) []float64 {
	start := math.Ceil(minV - 1e-9)
	end := math.Floor(maxV + 1e-9)
	if end <= start {
		return []float64{start}
	}
	if target < 2 {
		target = 2
	}
	span := end - start
	step := math.Max(1, math.Ceil(span/float64(target)))
	// Snap integer steps >= 2 to nice round integers when span is larger.
	if step > 1 {
		mag := math.Pow(10, math.Floor(math.Log10(step)))
		norm := step / mag
		switch {
		case norm <= 1.5:
			step = math.Max(1, mag)
		case norm <= 2:
			step = 2 * mag
		case norm <= 5:
			step = 5 * mag
		default:
			step = 10 * mag
		}
	}
	first := math.Ceil(start/step) * step
	ticks := make([]float64, 0, 8)
	for v := first; v <= end+1e-9; v += step {
		ticks = append(ticks, v)
	}
	if len(ticks) == 0 {
		ticks = []float64{start, end}
	}
	return ticks
}

func axisLabel(v, span float64) string {
	if math.Abs(v-math.Round(v)) < 1e-6 || span >= 4 {
		return itoa(int64(math.Round(v)))
	}
	return fmtFloat(v)
}

func fmtFloat(v float64) string {
	abs := math.Abs(v)
	switch {
	case abs >= 1000:
		return itoa(int64(math.Round(v)))
	case abs >= 10:
		return floatString(v, 1)
	case abs >= 1:
		return floatString(v, 2)
	default:
		return floatString(v, 3)
	}
}

// StrokePolyline draws a polyline through pixel-space points in a single batched path.
func StrokePolyline(dst *ebiten.Image, pts []Pt, clr color.RGBA, width float32, dashed bool) {
	if len(pts) < 2 {
		return
	}
	var p vector.Path
	if !dashed {
		p.MoveTo(float32(pts[0].X), float32(pts[0].Y))
		for i := 1; i < len(pts); i++ {
			p.LineTo(float32(pts[i].X), float32(pts[i].Y))
		}
	} else {
		for i := 1; i < len(pts); i++ {
			appendDashedSegment(&p, pts[i-1], pts[i])
		}
	}
	vector.StrokePath(dst, &p, &vector.StrokeOptions{
		Width:    width,
		LineJoin: vector.LineJoinRound,
		LineCap:  vector.LineCapRound,
	}, &vector.DrawPathOptions{
		AntiAlias:  true,
		ColorScale: colorScale(clr),
	})
}

func appendDashedSegment(p *vector.Path, a, b Pt) {
	dx := b.X - a.X
	dy := b.Y - a.Y
	length := math.Hypot(dx, dy)
	if length < 0.001 {
		return
	}
	const dash = 6.0
	const gap = 4.0
	step := dash + gap
	ux, uy := dx/length, dy/length
	for t := 0.0; t < length; t += step {
		end := math.Min(t+dash, length)
		p.MoveTo(float32(a.X+ux*t), float32(a.Y+uy*t))
		p.LineTo(float32(a.X+ux*end), float32(a.Y+uy*end))
	}
}

// FillPolygon fills a pixel-space polygon.
func FillPolygon(dst *ebiten.Image, pts []Pt, clr color.RGBA) {
	if len(pts) < 3 {
		return
	}
	var p vector.Path
	p.MoveTo(float32(pts[0].X), float32(pts[0].Y))
	for _, pt := range pts[1:] {
		p.LineTo(float32(pt.X), float32(pt.Y))
	}
	p.Close()
	vector.FillPath(dst, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(clr)})
}

// Dot draws a filled circle.
func Dot(dst *ebiten.Image, x, y, r float64, clr color.RGBA) {
	vector.FillCircle(dst, float32(x), float32(y), float32(r), clr, true)
}

// DrawSeries plots data points with axis mapping applied.
func DrawSeries(dst *ebiten.Image, p Plot, pts []Pt, minX, maxX, minY, maxY float64, clr color.RGBA, width float32, dashed bool) {
	mapped := make([]Pt, len(pts))
	for i, pt := range pts {
		mapped[i] = Pt{X: p.XOf(pt.X, minX, maxX), Y: p.YOf(pt.Y, minY, maxY)}
	}
	StrokePolyline(dst, mapped, clr, width, dashed)
}

// DrawFilledArea fills between a series and the baseline.
func DrawFilledArea(dst *ebiten.Image, p Plot, pts []Pt, minX, maxX, minY, maxY float64, clr color.RGBA) {
	if len(pts) < 2 {
		return
	}
	poly := make([]Pt, 0, len(pts)+2)
	base := p.YOf(minY, minY, maxY)
	for _, pt := range pts {
		poly = append(poly, Pt{X: p.XOf(pt.X, minX, maxX), Y: p.YOf(pt.Y, minY, maxY)})
	}
	poly = append(poly, Pt{X: p.XOf(pts[len(pts)-1].X, minX, maxX), Y: base})
	poly = append(poly, Pt{X: p.XOf(pts[0].X, minX, maxX), Y: base})
	FillPolygon(dst, poly, clr)
}

// DrawStackedAreas renders translucent stacked group areas plus a total line.
func DrawStackedAreas(dst *ebiten.Image, th *Theme, txt *Text, p Plot, days []int, series []Series, maxX float64) {
	if len(days) < 2 || len(series) == 0 {
		return
	}
	maxY := 1.0
	cumulative := make([]float64, len(days))
	for _, s := range series {
		for i, v := range s.Values {
			if i < len(cumulative) {
				cumulative[i] += v
				if cumulative[i] > maxY {
					maxY = cumulative[i]
				}
			}
		}
	}
	minX := float64(days[0])
	lower := make([]float64, len(days))
	for si, s := range series {
		poly := make([]Pt, 0, len(days)*2)
		for i, day := range days {
			v := 0.0
			if i < len(s.Values) {
				v = s.Values[i]
			}
			poly = append(poly, Pt{X: p.XOf(float64(day), minX, maxX), Y: p.YOf(lower[i], 0, maxY)})
			_ = v
		}
		for i := len(days) - 1; i >= 0; i-- {
			v := 0.0
			if i < len(s.Values) {
				v = s.Values[i]
			}
			lower[i] += v
			poly = append(poly, Pt{X: p.XOf(float64(days[i]), minX, maxX), Y: p.YOf(lower[i], 0, maxY)})
		}
		clr := WithAlpha(s.Color, 0x70)
		if si == len(series)-1 {
			clr = WithAlpha(s.Color, 0x90)
		}
		FillPolygon(dst, poly, clr)
	}
	totals := make([]Pt, len(days))
	for i, day := range days {
		totals[i] = Pt{X: float64(day), Y: cumulative[i]}
	}
	DrawSeries(dst, p, totals, minX, maxX, 0, maxY, th.Text, 1.5, false)
}

// DrawReferenceLine draws a horizontal reference line inside the visible range.
func DrawReferenceLine(dst *ebiten.Image, th *Theme, txt *Text, p Plot, y, minY, maxY float64, clr color.RGBA, label string) {
	if y < minY || y > maxY {
		return
	}
	py := p.YOf(y, minY, maxY)
	StrokePolyline(dst, []Pt{{X: p.X, Y: py}, {X: p.X + p.W, Y: py}}, clr, 1.2, true)
	if label != "" {
		lw, _ := txt.Measure(label, 10, true, false)
		lx := p.X + p.W - lw - 4
		if lx < p.X+4 {
			lx = p.X + 4
		}
		ly := py - 14
		if ly < p.Y {
			ly = py + 2
		}
		txt.Draw(dst, label, lx, ly, 10, clr, true, false)
	}
}

func verticalMarkerLabelX(px, lw, pX, pW float64) float64 {
	lx := px + 4
	if lx+lw+6 > pX+pW {
		lx = px - lw - 10
	}
	maxX := math.Max(pX+2, pX+pW-lw-6)
	if lx < pX+2 {
		lx = pX + 2
	}
	if lx > maxX {
		lx = maxX
	}
	return lx
}

// DrawVerticalMarker draws a dashed vertical line at data coordinate x with an
// optional compact pill label inside the plot bounds.
func DrawVerticalMarker(dst *ebiten.Image, th *Theme, txt *Text, p Plot, x, minX, maxX float64, clr color.RGBA, label string) {
	if maxX <= minX || x < minX || x > maxX {
		return
	}
	px := p.XOf(x, minX, maxX)
	StrokePolyline(dst, []Pt{{X: px, Y: p.Y}, {X: px, Y: p.Y + p.H}}, WithAlpha(clr, 0xD0), 1.2, true)
	if label != "" {
		lw, _ := txt.Measure(label, 9, true, false)
		lx := verticalMarkerLabelX(px, lw, p.X, p.W)
		FillRoundRect(dst, float32(lx), float32(p.Y+3), float32(lw+6), 14, 4, WithAlpha(th.Panel, 0xDD))
		StrokeRoundRect(dst, float32(lx), float32(p.Y+3), float32(lw+6), 14, 4, 1, WithAlpha(clr, 0x90))
		txt.Draw(dst, label, lx+3, p.Y+4, 9, clr, true, false)
	}
}

// DrawLegend lays out a compact horizontal legend and returns its height.
func DrawLegend(dst *ebiten.Image, th *Theme, txt *Text, x, y, width float64, items []Series) float64 {
	cx := x
	line := y + 7
	for _, item := range items {
		txt.Draw(dst, item.Label, cx+14, y, 10, th.Muted, false, false)
		w, _ := txt.Measure(item.Label, 10, false, false)
		vector.StrokeLine(dst, float32(cx), float32(line), float32(cx+10), float32(line), 3, item.Color, true)
		cx += w + 26
		if cx > x+width {
			break
		}
	}
	return 16
}

// DrawHistogram renders a normalized histogram as bars.
func DrawHistogram(dst *ebiten.Image, th *Theme, txt *Text, p Plot, title string, bins []float64, min, max float64, clr color.RGBA) {
	txt.Draw(dst, title, p.X, p.Y-18, 11, th.Text, true, false)
	if len(bins) == 0 {
		return
	}
	maxBin := 0.0
	for _, v := range bins {
		if v > maxBin {
			maxBin = v
		}
	}
	if maxBin <= 0 {
		maxBin = 1
	}
	bw := p.W / float64(len(bins))
	for i, v := range bins {
		h := v / maxBin * p.H
		x := p.X + float64(i)*bw
		FillRoundRect(dst, float32(x+1), float32(p.Y+p.H-h), float32(bw-2), float32(h), 2, WithAlpha(clr, 0xB8))
	}
	vector.StrokeLine(dst, float32(p.X), float32(p.Y+p.H), float32(p.X+p.W), float32(p.Y+p.H), 1, th.Border, true)
	txt.Draw(dst, fmtFloat(min), p.X, p.Y+p.H+3, 9, th.Muted, false, false)
	label, _ := txt.Measure(fmtFloat(max), 9, false, false)
	txt.Draw(dst, fmtFloat(max), p.X+p.W-label, p.Y+p.H+3, 9, th.Muted, false, false)
}

// DrawScatter renders points batched by color.
func DrawScatter(dst *ebiten.Image, p Plot, points []Pt, colors []color.RGBA, minX, maxX, minY, maxY float64) {
	clip := dst.SubImage(image.Rect(int(p.X), int(p.Y), int(p.X+p.W)+1, int(p.Y+p.H)+1)).(*ebiten.Image)
	type batch struct {
		clr  color.RGBA
		path vector.Path
	}
	var batches []batch
	index := make(map[color.RGBA]int, 9)
	defaultClr := color.RGBA{0x00, 0x72, 0xB2, 0xA0}
	for i, pt := range points {
		if pt.X < minX || pt.X > maxX || pt.Y < minY || pt.Y > maxY {
			continue
		}
		clr := defaultClr
		if i < len(colors) {
			clr = colors[i]
		}
		bi, ok := index[clr]
		if !ok {
			bi = len(batches)
			index[clr] = bi
			batches = append(batches, batch{clr: clr})
		}
		appendCircle(&batches[bi].path, float32(p.XOf(pt.X, minX, maxX)), float32(p.YOf(pt.Y, minY, maxY)), 1.8)
	}
	for i := range batches {
		vector.FillPath(clip, &batches[i].path, nil, &vector.DrawPathOptions{
			AntiAlias:  true,
			ColorScale: colorScale(batches[i].clr),
		})
	}
}

package ui

import "image"

const (
	topBarHeight   = 54
	panelGap       = 10
	sidebarWidth   = 340
	sidebarRail    = 46
	timelineHeight = 64
	analyticsOpenH = 288
	analyticsMaxH  = 460
	inspectorW     = 312
)

type layout struct {
	W, H         float64
	Top          image.Rectangle
	Sidebar      image.Rectangle
	Stage        image.Rectangle
	Timeline     image.Rectangle
	Analytics    image.Rectangle
	Inspector    image.Rectangle
	ChartsButton image.Rectangle

	Stages     [2]image.Rectangle
	StageCount int
}

func computeLayout(w, h int, sidebarCollapsed, analyticsOpen, analyticsExpanded, inspectorOpen, split bool) layout {
	W := float64(w)
	H := float64(h)
	lay := layout{W: W, H: H}
	lay.Top = image.Rect(0, 0, w, topBarHeight)

	sideW := sidebarWidth
	if sidebarCollapsed {
		sideW = sidebarRail
	}
	lay.Sidebar = image.Rect(panelGap, topBarHeight+panelGap, panelGap+sideW, int(H)-panelGap)

	centerLeft := lay.Sidebar.Max.X + panelGap
	centerRight := int(W) - panelGap
	if centerRight < centerLeft+120 {
		centerRight = centerLeft + 120
	}
	analyticsH := 0
	if analyticsOpen {
		analyticsH = analyticsOpenH
		if analyticsExpanded {
			analyticsH = analyticsMaxH
		}
		maxH := int(H) - topBarHeight - panelGap*3 - 160
		if analyticsH > maxH {
			analyticsH = maxH
		}
		if analyticsH < 120 {
			analyticsH = 120
		}
	}
	analyticsBottom := int(H) - panelGap
	analyticsTop := analyticsBottom
	if analyticsOpen {
		analyticsTop = analyticsBottom - analyticsH
	}
	timelineBottom := analyticsTop - panelGap
	timelineTop := timelineBottom - timelineHeight
	lay.Timeline = image.Rect(centerLeft, timelineTop, centerRight, timelineBottom)
	stageBottom := timelineTop - panelGap
	if stageBottom < topBarHeight+panelGap+120 {
		stageBottom = topBarHeight + panelGap + 120
	}
	lay.Stage = image.Rect(centerLeft, topBarHeight+panelGap, centerRight, stageBottom)
	if analyticsOpen {
		lay.Analytics = image.Rect(centerLeft, analyticsTop, centerRight, analyticsBottom)
	} else {
		lay.ChartsButton = image.Rect(lay.Stage.Max.X-96, lay.Stage.Max.Y-30, lay.Stage.Max.X-10, lay.Stage.Max.Y-8)
	}

	lay.StageCount = 1
	lay.Stages[0] = lay.Stage
	if split {
		lay.StageCount = 2
		mid := lay.Stage.Min.X + lay.Stage.Dx()/2
		lay.Stages[0] = image.Rect(lay.Stage.Min.X, lay.Stage.Min.Y, mid-4, lay.Stage.Max.Y)
		lay.Stages[1] = image.Rect(mid+4, lay.Stage.Min.Y, lay.Stage.Max.X, lay.Stage.Max.Y)
	}

	if inspectorOpen {
		wIn := inspectorW
		if lay.Stage.Dx() < 720 {
			wIn = 270
		}
		hIn := 430
		maxH := lay.Stage.Dy() - 68
		if hIn > maxH {
			hIn = maxH
		}
		if hIn < 120 {
			hIn = 120
		}
		top := lay.Stage.Min.Y + 30
		lay.Inspector = image.Rect(lay.Stage.Max.X-wIn-12, top, lay.Stage.Max.X-12, top+hIn)
	}
	return lay
}

func computeLayoutCinema(w, h int, split bool) layout {
	lay := layout{
		W:   float64(w),
		H:   float64(h),
		Top: image.Rect(0, 0, w, topBarHeight),
	}
	stageRight := max(panelGap+120, w-panelGap)
	stageBottom := max(topBarHeight+panelGap+120, h-panelGap)
	lay.Stage = image.Rect(panelGap, topBarHeight+panelGap, stageRight, stageBottom)
	lay.StageCount = 1
	lay.Stages[0] = lay.Stage
	if split {
		lay.StageCount = 2
		mid := lay.Stage.Min.X + lay.Stage.Dx()/2
		lay.Stages[0] = image.Rect(lay.Stage.Min.X, lay.Stage.Min.Y, mid-4, lay.Stage.Max.Y)
		lay.Stages[1] = image.Rect(mid+4, lay.Stage.Min.Y, lay.Stage.Max.X, lay.Stage.Max.Y)
	}
	return lay
}

func (l layout) overUI(x, y float64) bool {
	if rectContains(l.Top, x, y) || rectContains(l.Sidebar, x, y) || rectContains(l.Timeline, x, y) || rectContains(l.Analytics, x, y) {
		return true
	}
	if l.ChartsButton.Dx() > 0 && rectContains(l.ChartsButton, x, y) {
		return true
	}
	if l.Inspector.Dx() > 0 && rectContains(l.Inspector, x, y) {
		return true
	}
	return false
}

func insetRect(r image.Rectangle, n int) image.Rectangle {
	return image.Rect(r.Min.X+n, r.Min.Y+n, r.Max.X-n, r.Max.Y-n)
}

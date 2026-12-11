package render

import (
	"math"
	"testing"
)

func TestAxisTicksAreNiceAndBounded(t *testing.T) {
	cases := []struct{ min, max float64 }{
		{0, 9},
		{0, 203},
		{0.33, 1.87},
		{0, 1.2},
		{3, 3},
	}
	for _, tc := range cases {
		ticks := axisTicks(tc.min, tc.max, 5)
		if len(ticks) == 0 {
			t.Fatalf("axisTicks(%v, %v) returned no ticks", tc.min, tc.max)
		}
		for i, v := range ticks {
			if v < tc.min-1e-9 || v > tc.max+1e-9 {
				t.Fatalf("axisTicks(%v, %v) tick %v out of range", tc.min, tc.max, v)
			}
			if i > 0 && ticks[i-1] >= v {
				t.Fatalf("axisTicks(%v, %v) not increasing: %v", tc.min, tc.max, ticks)
			}
		}
	}
	ticks := axisTicks(0, 9, 5)
	if len(ticks) < 4 || len(ticks) > 7 {
		t.Fatalf("axisTicks(0, 9) = %v, want 4-7 nice ticks", ticks)
	}
	for _, v := range ticks {
		if math.Abs(v-math.Round(v)) > 1e-9 {
			t.Fatalf("day axis tick %v is not integral", v)
		}
	}
}

func TestAxisTicksIntWholeNumbersOnEarlyDays(t *testing.T) {
	for _, maxDay := range []float64{1, 2, 3, 25} {
		ticks := axisTicksInt(0, maxDay, 5)
		if len(ticks) < 2 {
			t.Fatalf("axisTicksInt(0, %v) returned %v, want >=2 ticks", maxDay, ticks)
		}
		for _, v := range ticks {
			if math.Abs(v-math.Round(v)) > 1e-9 {
				t.Fatalf("axisTicksInt(0, %v) produced fractional tick %v: %v", maxDay, v, ticks)
			}
		}
	}
}

func TestAxisLabelRoundsWideRanges(t *testing.T) {
	if got := axisLabel(2.25, 9); got != "2" {
		t.Fatalf("axisLabel(2.25, 9) = %q, want 2", got)
	}
	if got := axisLabel(0.5, 1.2); got != "0.500" {
		t.Fatalf("axisLabel(0.5, 1.2) = %q, want 0.500", got)
	}
}

func TestDrawFrameXLabelAndTicksDoNotOverlapAndStayInBounds(t *testing.T) {
	p := Plot{X: 46, Y: 26, W: 600, H: 180}
	tickY := chartXTickY(p)
	labelY := chartXLabelY(p)
	if tickY+13 > labelY {
		t.Fatalf("x ticks (%v) overlap x label (%v)", tickY, labelY)
	}
	if labelY+13 > p.Y+p.H+ChartBottomPad {
		t.Fatalf("x label bottom (%v) exceeds ChartBottomPad (%v)", labelY+13, p.Y+p.H+ChartBottomPad)
	}
}

func TestVerticalMarkerLabelXClampsInsidePlot(t *testing.T) {
	const pX, pW, lw = 46.0, 300.0, 72.0
	left := verticalMarkerLabelX(pX, lw, pX, pW)
	if left < pX+2 {
		t.Fatalf("left-edge marker label x=%v escaped left plot edge %v", left, pX+2)
	}
	right := verticalMarkerLabelX(pX+pW-4, lw, pX, pW)
	if right+lw+6 > pX+pW {
		t.Fatalf("right-edge marker label [%v, %v] escaped right plot edge %v", right, right+lw+6, pX+pW)
	}
}

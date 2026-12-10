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

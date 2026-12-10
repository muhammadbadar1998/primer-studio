package chartmath_test

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/chartmath"
)

func TestDownsampleBounds(t *testing.T) {
	cases := []struct{ n, max int }{
		{n: 0, max: 10},
		{n: 1, max: 10},
		{n: 5, max: 10},
		{n: 10, max: 10},
		{n: 100, max: 10},
		{n: 1000, max: 64},
		{n: 10000, max: 800},
		{n: 7, max: 2},
	}
	for _, tc := range cases {
		got := chartmath.Downsample(tc.n, tc.max)
		if tc.n == 0 {
			if len(got) != 0 {
				t.Fatalf("Downsample(0, %d) = %v, want empty", tc.max, got)
			}
			continue
		}
		if len(got) == 0 {
			t.Fatalf("Downsample(%d, %d) returned no indices", tc.n, tc.max)
		}
		if got[0] != 0 {
			t.Fatalf("Downsample(%d, %d) first index = %d, want 0", tc.n, tc.max, got[0])
		}
		if got[len(got)-1] != tc.n-1 {
			t.Fatalf("Downsample(%d, %d) last index = %d, want %d", tc.n, tc.max, got[len(got)-1], tc.n-1)
		}
		limit := tc.max
		if limit < 2 {
			limit = 2
		}
		if len(got) > limit {
			t.Fatalf("Downsample(%d, %d) returned %d indices, want at most %d", tc.n, tc.max, len(got), limit)
		}
		for i := 1; i < len(got); i++ {
			if got[i] <= got[i-1] {
				t.Fatalf("Downsample(%d, %d) is not strictly increasing: %v", tc.n, tc.max, got)
			}
		}
	}
}

func TestSimplexGeometry(t *testing.T) {
	const cx, cy, r = 100.0, 200.0, 50.0
	const cos30 = 0.8660254037844386
	checks := []struct {
		rock, paper, scissors float64
		wantX, wantY          float64
	}{
		{1, 0, 0, cx, cy - r},
		{0, 1, 0, cx + r*cos30, cy + r*0.5},
		{0, 0, 1, cx - r*cos30, cy + r*0.5},
		{1.0 / 3, 1.0 / 3, 1.0 / 3, cx, cy},
	}
	for _, tc := range checks {
		x, y := chartmath.SimplexPoint(tc.rock, tc.paper, tc.scissors, cx, cy, r)
		if math.Abs(x-tc.wantX) > 1e-9 || math.Abs(y-tc.wantY) > 1e-9 {
			t.Fatalf("SimplexPoint(%v, %v, %v) = (%.9f, %.9f), want (%.9f, %.9f)",
				tc.rock, tc.paper, tc.scissors, x, y, tc.wantX, tc.wantY)
		}
	}
	for _, shares := range [][3]float64{{0.5, 0.25, 0.25}, {0.9, 0.05, 0.05}, {0.05, 0.9, 0.05}} {
		x, y := chartmath.SimplexPoint(shares[0], shares[1], shares[2], cx, cy, r)
		if x < cx-r*cos30-1e-9 || x > cx+r*cos30+1e-9 || y < cy-r-1e-9 || y > cy+r*0.5+1e-9 {
			t.Fatalf("SimplexPoint(%v) = (%.6f, %.6f) outside the simplex", shares, x, y)
		}
	}
}

func TestTimelineMapping(t *testing.T) {
	const left, width = 40.0, 600.0
	minDay, maxDay := 3.0, 83.0
	for _, day := range []float64{3, 4, 23.5, 50, 82.9, 83} {
		x := chartmath.TimelineX(day, minDay, maxDay, left, width)
		if x < left-1e-9 || x > left+width+1e-9 {
			t.Fatalf("TimelineX(%v) = %v outside track", day, x)
		}
		gotDay, ok := chartmath.TimelineDay(x, minDay, maxDay, left, width)
		if !ok {
			t.Fatalf("TimelineDay(%v) reported outside track", x)
		}
		if math.Abs(float64(gotDay)-day) > 0.71 {
			t.Fatalf("TimelineDay(TimelineX(%v)) = %d, want within rounding distance", day, gotDay)
		}
	}
	if x := chartmath.TimelineX(minDay, minDay, maxDay, left, width); math.Abs(x-left) > 1e-9 {
		t.Fatalf("TimelineX(min) = %v, want %v", x, left)
	}
	if x := chartmath.TimelineX(maxDay, minDay, maxDay, left, width); math.Abs(x-(left+width)) > 1e-9 {
		t.Fatalf("TimelineX(max) = %v, want %v", x, left+width)
	}
	if x := chartmath.TimelineX(1000, minDay, maxDay, left, width); math.Abs(x-(left+width)) > 1e-9 {
		t.Fatalf("TimelineX(clamped high) = %v, want %v", x, left+width)
	}
	if _, ok := chartmath.TimelineDay(left-1, minDay, maxDay, left, width); ok {
		t.Fatal("TimelineDay outside left reported on track")
	}
	if _, ok := chartmath.TimelineDay(left+width+1, minDay, maxDay, left, width); ok {
		t.Fatal("TimelineDay outside right reported on track")
	}
	if x := chartmath.TimelineX(10, 10, 10, left, width); math.Abs(x-(left+width/2)) > 1e-9 {
		t.Fatalf("TimelineX degenerate = %v, want center %v", x, left+width/2)
	}
}

func TestFitRangeAndClamp(t *testing.T) {
	lo, hi := chartmath.FitRange(5, 1)
	if !(lo < 1 && hi > 5) {
		t.Fatalf("FitRange(5, 1) = (%v, %v), want a range covering 1..5", lo, hi)
	}
	lo, hi = chartmath.FitRange(2, 2)
	if !(lo < 2 && hi > 2) {
		t.Fatalf("FitRange(2, 2) = (%v, %v), want a padded range", lo, hi)
	}
	for _, tc := range []struct{ v, lo, hi, want float64 }{
		{-1, 0, 10, 0},
		{5, 0, 10, 5},
		{11, 0, 10, 10},
	} {
		if got := chartmath.Clamp(tc.v, tc.lo, tc.hi); got != tc.want {
			t.Fatalf("Clamp(%v, %v, %v) = %v, want %v", tc.v, tc.lo, tc.hi, got, tc.want)
		}
	}
}

func TestDownsampleMinMaxPreservesSpikesAndCrashes(t *testing.T) {
	const n = 5000
	vals := make([]float64, n)
	for i := range vals {
		vals[i] = math.Sin(float64(i)*0.02) * 10
	}
	const spikeIdx = 1234
	const crashIdx = 3456
	vals[spikeIdx] = 1000
	vals[crashIdx] = -500

	got := chartmath.DownsampleMinMax(vals, 150)
	if len(got) == 0 || got[0] != 0 || got[len(got)-1] != n-1 {
		t.Fatalf("endpoints missing: len=%d", len(got))
	}
	if len(got) > 150*2+2 {
		t.Fatalf("len(got) = %d, want <= %d", len(got), 150*2+2)
	}
	hasSpike, hasCrash := false, false
	for i, idx := range got {
		if i > 0 && idx <= got[i-1] {
			t.Fatalf("non-increasing index at %d: %d <= %d", i, idx, got[i-1])
		}
		if idx == spikeIdx {
			hasSpike = true
		}
		if idx == crashIdx {
			hasCrash = true
		}
	}
	if !hasSpike || !hasCrash {
		t.Fatalf("min-max downsampling lost extrema: spike=%v crash=%v", hasSpike, hasCrash)
	}
}

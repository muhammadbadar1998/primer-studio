// Package chartmath holds deterministic, Ebitengine-free math used by charts and
// the timeline so it can be tested headlessly.
package chartmath

import "math"

// Downsample returns evenly spaced indices covering n items with at most max
// entries, always including the first and last.
func Downsample(n, max int) []int {
	if n <= 0 {
		return nil
	}
	if max < 2 {
		max = 2
	}
	if n <= max {
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out
	}
	out := make([]int, 0, max)
	step := float64(n-1) / float64(max-1)
	for i := 0; i < max; i++ {
		idx := int(math.Round(float64(i) * step))
		if idx >= n {
			idx = n - 1
		}
		if len(out) > 0 && idx <= out[len(out)-1] {
			idx = out[len(out)-1] + 1
		}
		if idx >= n {
			break
		}
		out = append(out, idx)
	}
	if out[len(out)-1] != n-1 {
		if len(out) == max {
			out[max-1] = n - 1
		} else {
			out = append(out, n-1)
		}
	}
	return out
}

// DownsampleMinMaxFunc selects indices preserving the first, last, and the
// min/max value inside each bucket so sharp spikes and crashes remain visible.
func DownsampleMinMaxFunc(n, buckets int, valueAt func(int) float64) []int {
	if n <= 0 {
		return nil
	}
	if buckets < 1 {
		buckets = 1
	}
	if n <= buckets*2+2 {
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out
	}
	out := make([]int, 0, buckets*2+2)
	out = append(out, 0)
	interior := n - 2
	for b := 0; b < buckets; b++ {
		start := 1 + b*interior/buckets
		end := 1 + (b+1)*interior/buckets
		if start >= end {
			continue
		}
		minIdx, maxIdx := start, start
		minVal, maxVal := valueAt(start), valueAt(start)
		for i := start + 1; i < end; i++ {
			v := valueAt(i)
			if v < minVal {
				minVal = v
				minIdx = i
			}
			if v > maxVal {
				maxVal = v
				maxIdx = i
			}
		}
		loIdx, hiIdx := minIdx, maxIdx
		if hiIdx < loIdx {
			loIdx, hiIdx = hiIdx, loIdx
		}
		if loIdx > out[len(out)-1] {
			out = append(out, loIdx)
		}
		if hiIdx > out[len(out)-1] {
			out = append(out, hiIdx)
		}
	}
	if out[len(out)-1] != n-1 {
		out = append(out, n-1)
	}
	return out
}

// DownsampleMinMax preserves min and max extrema across buckets of values.
func DownsampleMinMax(values []float64, buckets int) []int {
	return DownsampleMinMaxFunc(len(values), buckets, func(i int) float64 { return values[i] })
}

// SimplexPoint maps barycentric shares of rock, paper, and scissors into an
// equilateral triangle centered at (cx, cy) with circumradius r.
func SimplexPoint(rock, paper, scissors, cx, cy, r float64) (float64, float64) {
	const cos30 = 0.8660254037844386
	topX, topY := cx, cy-r
	rightX, rightY := cx+r*cos30, cy+r*0.5
	leftX, leftY := cx-r*cos30, cy+r*0.5
	x := rock*topX + paper*rightX + scissors*leftX
	y := rock*topY + paper*rightY + scissors*leftY
	return x, y
}

// TimelineX maps a day into a pixel range.
func TimelineX(day, minDay, maxDay, left, width float64) float64 {
	if maxDay <= minDay {
		return left + width/2
	}
	t := (day - minDay) / (maxDay - minDay)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return left + t*width
}

// TimelineDay maps a pixel position back to a day and reports whether the pixel
// lies on the track.
func TimelineDay(x, minDay, maxDay, left, width float64) (int, bool) {
	if width <= 0 || x < left || x > left+width || maxDay < minDay {
		return int(minDay), false
	}
	t := (x - left) / width
	day := int(math.Round(minDay + t*(maxDay-minDay)))
	if day < int(minDay) {
		day = int(minDay)
	}
	if day > int(maxDay) {
		day = int(maxDay)
	}
	return day, true
}

// FitRange pads a data range and keeps it non-degenerate.
func FitRange(lo, hi float64) (float64, float64) {
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi-lo < 1e-9 {
		pad := math.Abs(lo)*0.1 + 1
		return lo - pad, hi + pad
	}
	pad := (hi - lo) * 0.08
	return lo - pad, hi + pad
}

// Clamp limits v to [lo, hi].
func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

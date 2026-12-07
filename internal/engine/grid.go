package engine

import "math"

// Grid is a reusable uniform spatial hash. Buckets preserve insertion order and
// queries scan cells in a fixed order, so results are deterministic.
type Grid struct {
	bounds float64
	cell   float64
	cols   int
	rows   int
	items  [][]int
}

// NewGrid builds a grid covering [0,bounds] with the given cell size.
func NewGrid(bounds, cell float64) *Grid {
	g := &Grid{}
	g.Reset(bounds, cell)
	return g
}

func (g *Grid) Reset(bounds, cell float64) {
	if cell <= 0 {
		cell = 64
	}
	if bounds <= 0 {
		bounds = 800
	}
	g.bounds = bounds
	g.cell = cell
	g.cols = int(math.Ceil(bounds / cell))
	g.rows = g.cols
	if cap(g.items) < g.cols*g.rows {
		g.items = make([][]int, g.cols*g.rows)
	} else {
		g.items = g.items[:g.cols*g.rows]
		for i := range g.items {
			g.items[i] = g.items[i][:0]
		}
	}
}

func (g *Grid) index(x, y float64) int {
	cx := int(x / g.cell)
	cy := int(y / g.cell)
	if cx < 0 {
		cx = 0
	}
	if cy < 0 {
		cy = 0
	}
	if cx >= g.cols {
		cx = g.cols - 1
	}
	if cy >= g.rows {
		cy = g.rows - 1
	}
	return cy*g.cols + cx
}

// Insert adds an ID at a position.
func (g *Grid) Insert(id int, x, y float64) {
	i := g.index(x, y)
	g.items[i] = append(g.items[i], id)
}

// QueryCircle appends candidates in cells overlapping the circle to out.
// Callers still filter by exact distance. The result order is deterministic.
func (g *Grid) QueryCircle(x, y, radius float64, out []int) []int {
	if radius < 0 {
		radius = 0
	}
	minCX := int((x - radius) / g.cell)
	maxCX := int((x + radius) / g.cell)
	minCY := int((y - radius) / g.cell)
	maxCY := int((y + radius) / g.cell)
	if minCX < 0 {
		minCX = 0
	}
	if minCY < 0 {
		minCY = 0
	}
	if maxCX >= g.cols {
		maxCX = g.cols - 1
	}
	if maxCY >= g.rows {
		maxCY = g.rows - 1
	}
	for cy := minCY; cy <= maxCY; cy++ {
		row := cy * g.cols
		for cx := minCX; cx <= maxCX; cx++ {
			out = append(out, g.items[row+cx]...)
		}
	}
	return out
}

// QueryNearest returns the nearest candidate for which valid returns true,
// breaking exact distance ties by the smaller ID. pos supplies the candidate
// position for an ID.
func (g *Grid) QueryNearest(x, y, radius float64, pos func(id int) (float64, float64), valid func(id int) bool) (int, bool) {
	if radius < 0 {
		radius = 0
	}
	minCX := int((x - radius) / g.cell)
	maxCX := int((x + radius) / g.cell)
	minCY := int((y - radius) / g.cell)
	maxCY := int((y + radius) / g.cell)
	if minCX < 0 {
		minCX = 0
	}
	if minCY < 0 {
		minCY = 0
	}
	if maxCX >= g.cols {
		maxCX = g.cols - 1
	}
	if maxCY >= g.rows {
		maxCY = g.rows - 1
	}
	best := -1
	bestD := math.Inf(1)
	r2 := radius * radius
	for cy := minCY; cy <= maxCY; cy++ {
		row := cy * g.cols
		for cx := minCX; cx <= maxCX; cx++ {
			for _, id := range g.items[row+cx] {
				if valid != nil && !valid(id) {
					continue
				}
				px, py := pos(id)
				dx := px - x
				dy := py - y
				d2 := dx*dx + dy*dy
				if d2 > r2 {
					continue
				}
				if d2 < bestD || (d2 == bestD && (best < 0 || id < best)) {
					best = id
					bestD = d2
				}
			}
		}
	}
	return best, best >= 0
}

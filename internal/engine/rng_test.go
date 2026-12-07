package engine

import (
	"math"
	"testing"
)

func TestRNGDeterministicAndRestore(t *testing.T) {
	a := NewRNG(99)
	b := NewRNG(99)
	for i := 0; i < 100; i++ {
		if a.Float64() != b.Float64() {
			t.Fatal("same seed diverged")
		}
	}
	state := a.Bytes()
	next := a.Float64()
	c := NewRNG(1)
	if err := c.Restore(state); err != nil {
		t.Fatal(err)
	}
	if got := c.Float64(); got != next {
		t.Fatalf("restored stream mismatch: %v vs %v", got, next)
	}
	d := NewRNG(100)
	differs := false
	for i := 0; i < 20; i++ {
		if d.Float64() != NewRNG(99).Float64() {
			differs = true
			break
		}
	}
	if !differs {
		t.Fatal("different seeds produced identical streams")
	}
}

func TestRNGStateRoundTripInsideSnapshot(t *testing.T) {
	e := newTestEngine(t, 123)
	var bytes []byte
	e.View(func(w *World, _ Module) {
		bytes = w.RNG.Bytes()
		w.RNG.Float64()
		w.RNG.Intn(100)
	})
	var want []float64
	e.View(func(w *World, _ Module) {
		for i := 0; i < 5; i++ {
			want = append(want, w.RNG.Float64())
		}
	})
	other := newTestEngine(t, 999)
	other.View(func(w *World, _ Module) {
		if err := w.RNG.Restore(bytes); err != nil {
			t.Fatal(err)
		}
		w.RNG.Float64()
		w.RNG.Intn(100)
	})
	var got []float64
	other.View(func(w *World, _ Module) {
		for i := 0; i < 5; i++ {
			got = append(got, w.RNG.Float64())
		}
	})
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("restored stream diverged at %d: %v vs %v", i, got[i], want[i])
		}
	}
}

func TestGridMatchesBruteForce(t *testing.T) {
	type point struct {
		id   int
		x, y float64
	}
	pts := []point{
		{5, 10, 10}, {2, 10, 10}, {9, 10.5, 10}, {1, 55, 70},
		{8, 200, 200}, {3, 0, 0}, {4, 100, 100},
	}
	g := NewGrid(256, 32)
	for _, p := range pts {
		g.Insert(p.id, p.x, p.y)
	}
	pos := func(id int) (float64, float64) {
		for _, p := range pts {
			if p.id == id {
				return p.x, p.y
			}
		}
		return 0, 0
	}
	for _, q := range []struct{ x, y, r float64 }{
		{10, 10, 40}, {100, 100, 90}, {220, 220, 30}, {0, 0, 200},
	} {
		got, ok := g.QueryNearest(q.x, q.y, q.r, pos, nil)
		best := -1
		bestD := math.Inf(1)
		for _, p := range pts {
			dx := p.x - q.x
			dy := p.y - q.y
			d := dx*dx + dy*dy
			if d <= q.r*q.r && (d < bestD || (d == bestD && p.id < best)) {
				best = p.id
				bestD = d
			}
		}
		if ok != (best >= 0) || got != best {
			t.Fatalf("query %+v got %d/%v want %d", q, got, ok, best)
		}
	}
}

func TestGridTieBreaksByID(t *testing.T) {
	g := NewGrid(100, 100)
	g.Insert(7, 50, 50)
	g.Insert(3, 50, 50)
	pos := func(id int) (float64, float64) { return 50, 50 }
	got, ok := g.QueryNearest(50, 50, 10, pos, nil)
	if !ok || got != 3 {
		t.Fatalf("nearest tie returned %d, want 3", got)
	}
}

func TestGridQueryCircleCandidates(t *testing.T) {
	g := NewGrid(128, 32)
	g.Insert(1, 10, 10)
	g.Insert(2, 100, 100)
	out := g.QueryCircle(10, 10, 5, nil)
	found1, found2 := false, false
	for _, id := range out {
		if id == 1 {
			found1 = true
		}
		if id == 2 {
			found2 = true
		}
	}
	if !found1 {
		t.Fatal("near point not returned")
	}
	if found2 {
		t.Fatal("far point returned")
	}
}

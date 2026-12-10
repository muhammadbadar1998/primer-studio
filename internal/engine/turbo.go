package engine

import (
	"context"
	"sync"
	"time"
)

// Turbo runs whole days in a background goroutine in short slices so the UI can
// redraw between days. It holds no Ebitengine references.
type Turbo struct {
	engine  *Engine
	cancel  context.CancelFunc
	done    chan struct{}
	target  int
	onDay   func(int)
	mu      sync.Mutex
	day     int
	stopped bool
}

// StartTurbo begins fast-forwarding until targetDay (exclusive) or cancellation.
func (e *Engine) StartTurbo(targetDay int, onDay func(int)) *Turbo {
	ctx, cancel := context.WithCancel(context.Background())
	t := &Turbo{
		engine: e,
		cancel: cancel,
		done:   make(chan struct{}),
		target: targetDay,
		onDay:  onDay,
	}
	go t.run(ctx)
	return t
}

func (t *Turbo) run(ctx context.Context) {
	defer close(t.done)
	defer t.cancel()
	for {
		if ctx.Err() != nil {
			return
		}
		if t.engine.Day() >= t.target {
			return
		}
		sliceStart := time.Now()
		for time.Since(sliceStart) < 8*time.Millisecond {
			if ctx.Err() != nil || t.engine.Day() >= t.target {
				return
			}
			t.engine.StepDay()
			day := t.engine.Day()
			t.mu.Lock()
			t.day = day
			onDay := t.onDay
			t.mu.Unlock()
			if onDay != nil {
				onDay(day)
			}
		}
		if ctx.Err() == nil && t.engine.Day() < t.target {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Millisecond):
			}
		}
	}
}

func (t *Turbo) Cancel() { t.cancel() }

func (t *Turbo) Wait() { <-t.done }

func (t *Turbo) Day() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.day
}

func (t *Turbo) Target() int { return t.target }

func (t *Turbo) Running() bool {
	select {
	case <-t.done:
		return false
	default:
		return true
	}
}

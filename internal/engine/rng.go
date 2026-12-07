package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
)

// RNG is the single source of simulation randomness. It wraps a ChaCha8
// generator so its complete state can be captured in snapshots.
type RNG struct {
	c *rand.ChaCha8
	r *rand.Rand
}

func seedKey(seed int64) [32]byte {
	var raw [8]byte
	binary.LittleEndian.PutUint64(raw[:], uint64(seed))
	h := sha256.New()
	h.Write([]byte("primer-studio:"))
	h.Write(raw[:])
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key
}

// NewRNG creates a generator from a seed. Seed 0 is a valid seed.
func NewRNG(seed int64) *RNG {
	c := rand.NewChaCha8(seedKey(seed))
	return &RNG{c: c, r: rand.New(c)}
}

func (r *RNG) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return r.r.IntN(n)
}

func (r *RNG) Int63() int64 { return r.r.Int64() }

func (r *RNG) Float64() float64 { return r.r.Float64() }

func (r *RNG) Range(min, max float64) float64 {
	if max <= min {
		return min
	}
	return min + r.r.Float64()*(max-min)
}

func (r *RNG) NormFloat64() float64 { return r.r.NormFloat64() }

func (r *RNG) Chance(p float64) bool {
	if p <= 0 {
		return false
	}
	if p >= 1 {
		return true
	}
	return r.r.Float64() < p
}

func (r *RNG) Shuffle(n int, swap func(i, j int)) {
	r.r.Shuffle(n, swap)
}

// Bytes returns the marshaled ChaCha8 state.
func (r *RNG) Bytes() []byte {
	b, err := r.c.MarshalBinary()
	if err != nil {
		return nil
	}
	return b
}

// Restore replaces the generator state from Bytes.
func (r *RNG) Restore(data []byte) error {
	var c rand.ChaCha8
	if err := c.UnmarshalBinary(data); err != nil {
		return err
	}
	r.c = &c
	r.r = rand.New(&c)
	return nil
}

func (r *RNG) Clone() *RNG {
	out := NewRNG(0)
	if data := r.Bytes(); data != nil {
		_ = out.Restore(data)
	}
	return out
}

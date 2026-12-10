package audio

import (
	"encoding/binary"
	"math"
	"time"
)

const ambientNoteCount = 8

var ambientScaleHz = [ambientNoteCount]float64{
	261.63, // C4
	293.66, // D4
	329.63, // E4
	392.00, // G4
	440.00, // A4
	523.25, // C5
	587.33, // D5
	659.25, // E5
}

var ambientPattern = [...]int{0, 2, 4, 5, 4, 3, 2, 1, 0, 4, 6, 7, 5, 4, 2, 3}

// SynthesizeAmbientNote renders a soft woody kalimba-like pentatonic pluck at
// sampleRate Hz as deterministic 16-bit signed little-endian stereo PCM.
func SynthesizeAmbientNote(idx, sampleRate int) []byte {
	if sampleRate <= 0 || idx < 0 || idx >= ambientNoteCount {
		return nil
	}
	const durSec = 0.28
	frames := int(math.Round(durSec * float64(sampleRate)))
	pcm := make([]byte, frames*4)
	dt := 1.0 / float64(sampleRate)
	f0 := ambientScaleHz[idx]
	var ph1, ph2, ph3 float64
	for i := 0; i < frames; i++ {
		t := float64(i) * dt
		ph1 += 2 * math.Pi * f0 * dt
		ph2 += 2 * math.Pi * (f0 * 2.0) * dt
		ph3 += 2 * math.Pi * (f0 * 3.0) * dt
		env := attackDecay(t, 0.008, 0.26) * 0.24
		overtone := math.Exp(-t * 18.0)
		s := (math.Sin(ph1)*0.76 + math.Sin(ph2)*0.18*overtone + math.Sin(ph3)*0.06*overtone) * env
		edge := 1.0
		if t < 0.003 {
			edge = t / 0.003
		} else if rem := durSec - t; rem < 0.015 {
			edge = math.Max(0, rem/0.015)
		}
		s *= edge
		v := uint16(int16(math.Round(s * 32767.0)))
		off := i * 4
		binary.LittleEndian.PutUint16(pcm[off:], v)
		binary.LittleEndian.PutUint16(pcm[off+2:], v)
	}
	return pcm
}

// AmbientScheduler paces gentle pentatonic tabletop notes to population activity.
type AmbientScheduler struct {
	enabled  bool
	lastNote time.Time
	step     int
}

func NewAmbientScheduler(enabled bool) AmbientScheduler {
	return AmbientScheduler{enabled: enabled}
}

func (a *AmbientScheduler) Enabled() bool     { return a.enabled }
func (a *AmbientScheduler) SetEnabled(v bool) { a.enabled = v }

// Interval returns the note spacing in [550ms, 950ms], faster when population is bustling.
func (a *AmbientScheduler) Interval(population int) time.Duration {
	if population <= 0 {
		return 950 * time.Millisecond
	}
	t := float64(population) / 140.0
	if t > 1 {
		t = 1
	}
	ms := 950.0 - 400.0*t
	return time.Duration(math.Round(ms)) * time.Millisecond
}

// NextNote returns the next scale note index when the ambient pulse is due.
func (a *AmbientScheduler) NextNote(now time.Time, playing bool, speed float64, turboActive bool, scrubbed int, population int) (int, bool) {
	if !a.enabled || !playing || !AudioAllowed(speed, turboActive, scrubbed) || population <= 0 {
		return 0, false
	}
	if !a.lastNote.IsZero() && now.Sub(a.lastNote) < a.Interval(population) {
		return 0, false
	}
	a.lastNote = now
	idx := ambientPattern[a.step%len(ambientPattern)]
	a.step++
	return idx, true
}

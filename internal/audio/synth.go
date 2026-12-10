// Package audio provides a zero-asset procedural PCM synthesizer and
// rate-limited sound effects mixer for Primer Studio.
package audio

import (
	"encoding/binary"
	"math"
	"time"
)

// SampleRate is the PCM output sample rate used for procedural synthesis.
const SampleRate = 44100

// Kind identifies a synthesized UI or simulation sound effect.
type Kind uint8

const (
	SoundEat Kind = iota
	SoundSplit
	SoundClash
	SoundTrade
	SoundAlarm
	SoundDayEnd
	SoundMilestone
	SoundDramatic
	SoundCount
)

// Duration returns the nominal length of sound k.
func Duration(k Kind) time.Duration {
	switch k {
	case SoundEat:
		return 65 * time.Millisecond
	case SoundSplit:
		return 85 * time.Millisecond
	case SoundClash:
		return 90 * time.Millisecond
	case SoundTrade:
		return 140 * time.Millisecond
	case SoundAlarm:
		return 130 * time.Millisecond
	case SoundDayEnd:
		return 320 * time.Millisecond
	case SoundMilestone:
		return 420 * time.Millisecond
	case SoundDramatic:
		return 440 * time.Millisecond
	default:
		return 0
	}
}

// Synthesize renders sound k into deterministic 16-bit signed little-endian
// stereo PCM at sampleRate Hz.
func Synthesize(k Kind, sampleRate int) []byte {
	if sampleRate <= 0 || k >= SoundCount {
		return nil
	}
	dur := Duration(k)
	frames := int(math.Round(dur.Seconds() * float64(sampleRate)))
	if frames <= 0 {
		return nil
	}
	pcm := make([]byte, frames*4)
	dt := 1.0 / float64(sampleRate)
	totalSec := float64(frames) * dt

	var ph1, ph2, ph3, ph4 float64
	for i := 0; i < frames; i++ {
		t := float64(i) * dt
		u := t / totalSec
		var s float64

		switch k {
		case SoundEat:
			// Soft rising bloop (340 -> 540 Hz).
			freq := 340.0 + 200.0*smoothstep(u)
			ph1 += 2 * math.Pi * freq * dt
			env := attackDecay(t, 0.005, 0.060) * 0.42
			s = math.Sin(ph1) * env

		case SoundSplit:
			// Bubble pop: rapid pitch-up glide with light 2nd harmonic.
			freq := 420.0 + 460.0*math.Pow(u, 0.7)
			ph1 += 2 * math.Pi * freq * dt
			ph2 += 2 * math.Pi * (freq * 2.0) * dt
			env := attackDecay(t, 0.004, 0.081) * 0.38
			s = (math.Sin(ph1)*0.82 + math.Sin(ph2)*0.18) * env

		case SoundClash:
			// Wooden thud/clack: dropping body tone + short deterministic click transient.
			freq := 185.0 - 93.0*math.Pow(u, 0.65)
			ph1 += 2 * math.Pi * freq * dt
			ph2 += 2 * math.Pi * (freq * 2.4) * dt
			body := (math.Sin(ph1)*0.78 + math.Sin(ph2)*0.22) * math.Exp(-t*34.0)
			click := hashNoise(i) * math.Exp(-t*180.0) * 0.35
			env := attackDecay(t, 0.002, totalSec-0.002) * 0.56
			s = (body + click) * env

		case SoundTrade:
			// Crisp two-note coin chime (B5 -> E6).
			if u < 0.42 {
				ph1 += 2 * math.Pi * 987.77 * dt
				ph2 += 2 * math.Pi * 1975.53 * dt
				env := attackDecay(t, 0.003, 0.055) * 0.36
				s = (math.Sin(ph1)*0.80 + math.Sin(ph2)*0.20) * env
			} else {
				t2 := t - 0.42*totalSec
				ph3 += 2 * math.Pi * 1318.51 * dt
				ph4 += 2 * math.Pi * 2637.02 * dt
				env := attackDecay(t2, 0.003, 0.078) * 0.40
				s = (math.Sin(ph3)*0.80 + math.Sin(ph4)*0.20) * env
			}

		case SoundAlarm:
			// Twin short rising warning chirps (720 -> 1080 Hz).
			half := totalSec * 0.5
			local := t
			if t >= half {
				local = t - half
			}
			lu := local / half
			if lu < 0.72 {
				freq := 720.0 + 360.0*(lu/0.72)
				ph1 += 2 * math.Pi * freq * dt
				env := attackDecay(local, 0.003, half*0.68) * 0.36
				s = math.Sin(ph1) * env
			}

		case SoundDayEnd:
			// Gentle resonant bell (C5 + C6 + soft G6).
			ph1 += 2 * math.Pi * 523.25 * dt
			ph2 += 2 * math.Pi * 1046.50 * dt
			ph3 += 2 * math.Pi * 1567.98 * dt
			env1 := attackDecay(t, 0.006, 0.314)
			env2 := math.Exp(-t * 14.0)
			s = (math.Sin(ph1)*0.68 + math.Sin(ph2)*0.24*env2 + math.Sin(ph3)*0.08*env2) * env1 * 0.42

		case SoundMilestone:
			// Celebratory warm major triad (C5, E5, G5) with soft stagger.
			ph1 += 2 * math.Pi * 523.25 * dt
			ph2 += 2 * math.Pi * 659.25 * dt
			ph3 += 2 * math.Pi * 783.99 * dt
			ph4 += 2 * math.Pi * 1046.50 * dt
			n1 := math.Sin(ph1) * attackDecay(t, 0.008, totalSec-0.008) * 0.35
			n2 := 0.0
			if t >= 0.035 {
				n2 = math.Sin(ph2) * attackDecay(t-0.035, 0.008, totalSec-0.043) * 0.30
			}
			n3 := 0.0
			if t >= 0.070 {
				n3 = (math.Sin(ph3)*0.75 + math.Sin(ph4)*0.25) * attackDecay(t-0.070, 0.008, totalSec-0.078) * 0.32
			}
			s = (n1 + n2 + n3) * 0.62

		case SoundDramatic:
			// Dramatic minor/low chord (A3, C4, E4, A4).
			ph1 += 2 * math.Pi * 220.00 * dt
			ph2 += 2 * math.Pi * 261.63 * dt
			ph3 += 2 * math.Pi * 329.63 * dt
			ph4 += 2 * math.Pi * 440.00 * dt
			env := attackDecay(t, 0.012, totalSec-0.012) * 0.48
			s = (math.Sin(ph1)*0.40 + math.Sin(ph2)*0.26 + math.Sin(ph3)*0.22 + math.Sin(ph4)*0.12) * env
		}

		// Smooth start/end edge window so no buffer begins or ends with a step click.
		edge := 1.0
		const edgeIn = 0.002
		const edgeOut = 0.010
		if t < edgeIn {
			edge = t / edgeIn
		} else if rem := totalSec - t; rem < edgeOut {
			edge = math.Max(0, rem/edgeOut)
		}
		s *= edge
		if s > 0.95 {
			s = 0.95
		} else if s < -0.95 {
			s = -0.95
		}
		v := uint16(int16(math.Round(s * 32767.0)))
		off := i * 4
		binary.LittleEndian.PutUint16(pcm[off:], v)
		binary.LittleEndian.PutUint16(pcm[off+2:], v)
	}
	return pcm
}

// PeakAmplitude returns the normalized peak amplitude in [0, 1] for 16-bit PCM.
func PeakAmplitude(pcm []byte) float64 {
	peak := 0.0
	for i := 0; i+1 < len(pcm); i += 2 {
		v := int16(binary.LittleEndian.Uint16(pcm[i:]))
		a := math.Abs(float64(v)) / 32768.0
		if a > peak {
			peak = a
		}
	}
	return peak
}

func smoothstep(u float64) float64 {
	if u <= 0 {
		return 0
	}
	if u >= 1 {
		return 1
	}
	return u * u * (3 - 2*u)
}

func attackDecay(t, attack, decay float64) float64 {
	if t < 0 || decay <= 0 {
		return 0
	}
	if t < attack && attack > 0 {
		return t / attack
	}
	dt := t - attack
	return math.Exp(-dt * 4.5 / decay)
}

func hashNoise(i int) float64 {
	x := uint32(i)*0x9E3779B1 + 0x85EBCA6B
	x ^= x >> 13
	x *= 0xC2B2AE35
	x ^= x >> 16
	return float64(int32(x)) / float64(math.MaxInt32)
}

package audio

import (
	"time"

	ebiaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// Mixer owns pre-synthesized procedural PCM buffers and plays rate-limited SFX
// once unlocked by a user interaction (safe for WASM autoplay policies and
// headless unit tests).
type Mixer struct {
	ctx        *ebiaudio.Context
	unlocked   bool
	pcm        [SoundCount][]byte
	durations  [SoundCount]time.Duration
	ambientPCM [ambientNoteCount][]byte
	ambient    AmbientScheduler
	limiter    Limiter
	volume     float64
}

// New creates a Mixer with pre-synthesized PCM buffers without opening an audio
// device context yet.
func New() *Mixer {
	m := &Mixer{
		limiter: NewLimiter(8),
		ambient: NewAmbientScheduler(true),
		volume:  0.45,
	}
	for k := Kind(0); k < SoundCount; k++ {
		m.pcm[k] = Synthesize(k, SampleRate)
		m.durations[k] = Duration(k)
	}
	for i := 0; i < ambientNoteCount; i++ {
		m.ambientPCM[i] = SynthesizeAmbientNote(i, SampleRate)
	}
	return m
}

// Unlock lazily creates or attaches the Ebitengine audio context on first user
// gesture so browser/WASM autoplay policies are satisfied.
func (m *Mixer) Unlock() {
	if m == nil || m.unlocked {
		return
	}
	ctx := ebiaudio.CurrentContext()
	if ctx == nil {
		ctx = ebiaudio.NewContext(SampleRate)
	}
	m.ctx = ctx
	m.unlocked = true
}

func (m *Mixer) Unlocked() bool      { return m != nil && m.unlocked }
func (m *Mixer) Muted() bool         { return m != nil && m.limiter.Muted() }
func (m *Mixer) SetMuted(muted bool) { m.limiter.SetMuted(muted) }
func (m *Mixer) ToggleMute() bool    { return m.limiter.ToggleMute() }
func (m *Mixer) AmbientEnabled() bool {
	return m != nil && m.ambient.Enabled()
}
func (m *Mixer) SetAmbientEnabled(v bool) {
	if m != nil {
		m.ambient.SetEnabled(v)
	}
}

// PlayAmbient triggers a soft kalimba pulse when unlocked, unmuted, and due.
func (m *Mixer) PlayAmbient(playing bool, speed float64, turboActive bool, scrubbed int, population int) bool {
	if m == nil || !m.unlocked || m.ctx == nil || m.limiter.Muted() {
		return false
	}
	idx, ok := m.ambient.NextNote(time.Now(), playing, speed, turboActive, scrubbed, population)
	if !ok || idx < 0 || idx >= ambientNoteCount {
		return false
	}
	p := m.ctx.NewPlayerFromBytes(m.ambientPCM[idx])
	p.SetVolume(m.volume * 0.32)
	p.Play()
	return true
}

// Play plays kind if the mixer is unlocked, unmuted, allowed at the current
// simulation speed, and within cooldown and polyphony limits.
func (m *Mixer) Play(kind Kind, speed float64, turboActive bool, scrubbed int) bool {
	if m == nil || !m.unlocked || m.ctx == nil {
		return false
	}
	if !m.limiter.Allow(kind, time.Now(), m.durations[kind], speed, turboActive, scrubbed) {
		return false
	}
	p := m.ctx.NewPlayerFromBytes(m.pcm[kind])
	p.SetVolume(m.volume)
	p.Play()
	return true
}

// EventSound maps a world event to its procedural SFX kind, if any.
func EventSound(ev engine.Event) (Kind, bool) {
	switch ev.Outcome {
	case engine.OutcomeFight, engine.OutcomeSteal, engine.OutcomePredation,
		engine.OutcomeDominated, engine.OutcomeCoopBetrayed, engine.OutcomeDefectMutual:
		return SoundClash, true
	case engine.OutcomeTradeDeal:
		return SoundTrade, true
	case engine.OutcomeAlarmCall:
		return SoundAlarm, true
	}
	switch ev.Kind {
	case engine.EventFood:
		return SoundEat, true
	case engine.EventReproduced, engine.EventMutated:
		return SoundSplit, true
	case engine.EventCall:
		return SoundAlarm, true
	default:
		return 0, false
	}
}

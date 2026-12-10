package audio

import "time"

// AudioAllowed reports whether simulation SFX should play for the current
// playback speed, turbo state, and snapshot scrub state.
func AudioAllowed(speed float64, turboActive bool, scrubbed int) bool {
	return !turboActive && scrubbed < 0 && speed < 5.0
}

// Limiter enforces mute, speed gating, per-kind cooldowns, and a polyphony cap.
type Limiter struct {
	muted      bool
	maxVoices  int
	cooldowns  [SoundCount]time.Duration
	lastPlayed [SoundCount]time.Time
	voiceEnds  []time.Time
}

// NewLimiter constructs a Limiter with default per-kind cooldowns and cap maxVoices.
func NewLimiter(maxVoices int) Limiter {
	if maxVoices <= 0 {
		maxVoices = 8
	}
	return Limiter{
		maxVoices: maxVoices,
		cooldowns: [SoundCount]time.Duration{
			SoundEat:       75 * time.Millisecond,
			SoundSplit:     90 * time.Millisecond,
			SoundClash:     85 * time.Millisecond,
			SoundTrade:     100 * time.Millisecond,
			SoundAlarm:     180 * time.Millisecond,
			SoundDayEnd:    350 * time.Millisecond,
			SoundMilestone: 400 * time.Millisecond,
			SoundDramatic:  400 * time.Millisecond,
		},
	}
}

func (l *Limiter) Muted() bool      { return l.muted }
func (l *Limiter) SetMuted(m bool)  { l.muted = m }
func (l *Limiter) ToggleMute() bool { l.muted = !l.muted; return l.muted }
func (l *Limiter) MaxVoices() int   { return l.maxVoices }

func (l *Limiter) prune(now time.Time) {
	kept := l.voiceEnds[:0]
	for _, end := range l.voiceEnds {
		if end.After(now) {
			kept = append(kept, end)
		}
	}
	l.voiceEnds = kept
}

// ActiveVoices returns the number of voices still playing at now.
func (l *Limiter) ActiveVoices(now time.Time) int {
	l.prune(now)
	return len(l.voiceEnds)
}

// Allow checks whether sound kind can play at now with duration dur and records
// it if allowed.
func (l *Limiter) Allow(kind Kind, now time.Time, dur time.Duration, speed float64, turboActive bool, scrubbed int) bool {
	if kind >= SoundCount || l.muted || !AudioAllowed(speed, turboActive, scrubbed) {
		return false
	}
	if last := l.lastPlayed[kind]; !last.IsZero() && now.Sub(last) < l.cooldowns[kind] {
		return false
	}
	l.prune(now)
	if len(l.voiceEnds) >= l.maxVoices {
		return false
	}
	l.lastPlayed[kind] = now
	l.voiceEnds = append(l.voiceEnds, now.Add(dur))
	return true
}

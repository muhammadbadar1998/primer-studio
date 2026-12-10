package audio

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestSynthesizeAllKindsValidPCM(t *testing.T) {
	if got := Synthesize(SoundCount, SampleRate); got != nil {
		t.Fatalf("Synthesize(SoundCount) = %d bytes, want nil", len(got))
	}
	if got := Synthesize(SoundEat, 0); got != nil {
		t.Fatalf("Synthesize(sampleRate=0) = %d bytes, want nil", len(got))
	}

	for k := Kind(0); k < SoundCount; k++ {
		pcm := Synthesize(k, SampleRate)
		wantFrames := int(math.Round(Duration(k).Seconds() * float64(SampleRate)))
		if len(pcm) == 0 || len(pcm)%4 != 0 {
			t.Fatalf("kind %d invalid PCM byte len %d", k, len(pcm))
		}
		if len(pcm) != wantFrames*4 {
			t.Fatalf("kind %d PCM len = %d, want %d", k, len(pcm), wantFrames*4)
		}
		pcm2 := Synthesize(k, SampleRate)
		if !bytes.Equal(pcm, pcm2) {
			t.Fatalf("kind %d synthesis is non-deterministic", k)
		}
		peak := PeakAmplitude(pcm)
		if peak <= 0.08 || peak > 0.85 {
			t.Fatalf("kind %d peak amplitude = %.3f, want in (0.08, 0.85]", k, peak)
		}
		first := int16(binary.LittleEndian.Uint16(pcm[:2]))
		last := int16(binary.LittleEndian.Uint16(pcm[len(pcm)-4 : len(pcm)-2]))
		if math.Abs(float64(first)) > 16 || math.Abs(float64(last)) > 16 {
			t.Fatalf("kind %d boundary samples (%d, %d) not faded near zero", k, first, last)
		}
	}
}

func TestAudioAllowedSpeedTurboScrub(t *testing.T) {
	for _, spd := range []float64{0.5, 1.0, 2.0} {
		if !AudioAllowed(spd, false, -1) {
			t.Fatalf("AudioAllowed(%v, false, -1) = false, want true", spd)
		}
	}
	for _, tc := range []struct {
		speed  float64
		turbo  bool
		scrub  int
		reason string
	}{
		{5.0, false, -1, "5x speed"},
		{20.0, false, -1, "20x speed"},
		{1.0, true, -1, "turbo active"},
		{1.0, false, 0, "scrubbed day 0"},
		{1.0, false, 5, "scrubbed day 5"},
	} {
		if AudioAllowed(tc.speed, tc.turbo, tc.scrub) {
			t.Fatalf("AudioAllowed unexpectedly true for %s", tc.reason)
		}
	}
}

func TestLimiterCooldownMuteAndPolyphony(t *testing.T) {
	l := NewLimiter(3)
	t0 := time.Unix(1000, 0)
	dur := 100 * time.Millisecond

	if !l.Allow(SoundEat, t0, dur, 1.0, false, -1) {
		t.Fatal("initial SoundEat should be allowed")
	}
	// Rapid repeat within 75ms cooldown must be rejected.
	if l.Allow(SoundEat, t0.Add(30*time.Millisecond), dur, 1.0, false, -1) {
		t.Fatal("SoundEat within cooldown should be rejected")
	}
	// After cooldown elapses, SoundEat is allowed again.
	if !l.Allow(SoundEat, t0.Add(80*time.Millisecond), dur, 1.0, false, -1) {
		t.Fatal("SoundEat after cooldown should be allowed")
	}

	// Third distinct voice reaches maxVoices=3; fourth overlapping voice is rejected.
	if !l.Allow(SoundClash, t0.Add(85*time.Millisecond), dur, 1.0, false, -1) {
		t.Fatal("third voice SoundClash should be allowed")
	}
	if l.ActiveVoices(t0.Add(85*time.Millisecond)) != 3 {
		t.Fatalf("ActiveVoices = %d, want 3", l.ActiveVoices(t0.Add(85*time.Millisecond)))
	}
	if l.Allow(SoundTrade, t0.Add(90*time.Millisecond), dur, 1.0, false, -1) {
		t.Fatal("fourth concurrent voice should exceed polyphony cap 3")
	}

	// Once earlier voices expire, new sound is allowed again.
	if !l.Allow(SoundTrade, t0.Add(150*time.Millisecond), dur, 1.0, false, -1) {
		t.Fatal("SoundTrade should be allowed after initial voice expired")
	}

	// Muting blocks all playback; unmuting restores.
	if !l.ToggleMute() || !l.Muted() {
		t.Fatal("ToggleMute should enable mute")
	}
	if l.Allow(SoundDayEnd, t0.Add(1*time.Second), dur, 1.0, false, -1) {
		t.Fatal("muted limiter should reject playback")
	}
	if l.ToggleMute() || l.Muted() {
		t.Fatal("second ToggleMute should disable mute")
	}
	if !l.Allow(SoundDayEnd, t0.Add(1*time.Second), dur, 1.0, false, -1) {
		t.Fatal("unmuted limiter should allow playback")
	}
}

func TestEventSoundMapping(t *testing.T) {
	cases := []struct {
		ev   engine.Event
		want Kind
		ok   bool
	}{
		{engine.Event{Kind: engine.EventFood}, SoundEat, true},
		{engine.Event{Kind: engine.EventReproduced}, SoundSplit, true},
		{engine.Event{Kind: engine.EventMutated}, SoundSplit, true},
		{engine.Event{Kind: engine.EventContest, Outcome: engine.OutcomeFight}, SoundClash, true},
		{engine.Event{Kind: engine.EventContest, Outcome: engine.OutcomeSteal}, SoundClash, true},
		{engine.Event{Kind: engine.EventContest, Outcome: engine.OutcomePredation}, SoundClash, true},
		{engine.Event{Kind: engine.EventTrade, Outcome: engine.OutcomeTradeDeal}, SoundTrade, true},
		{engine.Event{Kind: engine.EventCall}, SoundAlarm, true},
		{engine.Event{Kind: engine.EventWarned, Outcome: engine.OutcomeAlarmCall}, SoundAlarm, true},
		{engine.Event{Kind: engine.EventDied}, 0, false},
	}
	for _, tc := range cases {
		got, ok := EventSound(tc.ev)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("EventSound(%+v) = (%v, %v), want (%v, %v)", tc.ev, got, ok, tc.want, tc.ok)
		}
	}
}

func TestMixerLazyUnlockHeadlessSafe(t *testing.T) {
	m := New()
	if m.Unlocked() {
		t.Fatal("New() mixer must not unlock audio context eagerly")
	}
	if m.Play(SoundEat, 1.0, false, -1) {
		t.Fatal("Play before Unlock must return false")
	}
	// Playing before unlock must not consume cooldown or voice slots.
	if m.limiter.ActiveVoices(time.Now()) != 0 {
		t.Fatal("Play before Unlock consumed limiter voice slot")
	}
}

func TestAmbientNoteSynthesisAndScheduler(t *testing.T) {
	if got := SynthesizeAmbientNote(-1, SampleRate); got != nil {
		t.Fatalf("SynthesizeAmbientNote(-1) = %d, want nil", len(got))
	}
	for i := 0; i < ambientNoteCount; i++ {
		pcm := SynthesizeAmbientNote(i, SampleRate)
		if len(pcm) == 0 || len(pcm)%4 != 0 {
			t.Fatalf("ambient note %d invalid PCM len %d", i, len(pcm))
		}
		if !bytes.Equal(pcm, SynthesizeAmbientNote(i, SampleRate)) {
			t.Fatalf("ambient note %d non-deterministic", i)
		}
		peak := PeakAmplitude(pcm)
		if peak <= 0.05 || peak > 0.40 {
			t.Fatalf("ambient note %d peak = %.3f, want in (0.05, 0.40]", i, peak)
		}
	}

	s := NewAmbientScheduler(true)
	t0 := time.Unix(2000, 0)
	if _, ok := s.NextNote(t0, false, 1.0, false, -1, 50); ok {
		t.Fatal("ambient scheduler should not play while paused")
	}
	if _, ok := s.NextNote(t0, true, 5.0, false, -1, 50); ok {
		t.Fatal("ambient scheduler should not play at 5x speed")
	}
	if _, ok := s.NextNote(t0, true, 1.0, false, -1, 0); ok {
		t.Fatal("ambient scheduler should not play when population == 0")
	}

	if s.Interval(10) <= s.Interval(140) {
		t.Fatalf("expected faster interval at high population: pop10=%v pop140=%v", s.Interval(10), s.Interval(140))
	}
	if idx, ok := s.NextNote(t0, true, 1.0, false, -1, 140); !ok || idx < 0 || idx >= ambientNoteCount {
		t.Fatalf("first valid NextNote = (%d, %v)", idx, ok)
	}
	if _, ok := s.NextNote(t0.Add(200*time.Millisecond), true, 1.0, false, -1, 140); ok {
		t.Fatal("NextNote fired before interval elapsed")
	}
	if _, ok := s.NextNote(t0.Add(600*time.Millisecond), true, 1.0, false, -1, 140); !ok {
		t.Fatal("NextNote did not fire after bustling interval elapsed")
	}

	s.SetEnabled(false)
	if _, ok := s.NextNote(t0.Add(2*time.Second), true, 1.0, false, -1, 140); ok {
		t.Fatal("disabled ambient scheduler should not play")
	}
}

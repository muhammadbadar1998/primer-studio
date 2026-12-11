package storage

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// MedalTier classifies mastery on a built-in challenge.
type MedalTier uint8

const (
	MedalNone MedalTier = iota
	MedalBronze
	MedalSilver
	MedalGold
)

func (m MedalTier) String() string {
	switch m {
	case MedalBronze:
		return "Bronze"
	case MedalSilver:
		return "Silver"
	case MedalGold:
		return "Gold"
	default:
		return ""
	}
}

// MarshalMedals serializes a challenge-ID to MedalTier map as JSON.
func MarshalMedals(m map[string]MedalTier) ([]byte, error) {
	if m == nil {
		m = map[string]MedalTier{}
	}
	return json.Marshal(m)
}

// UnmarshalMedals decodes saved challenge medals, tolerating corrupt or empty data.
func UnmarshalMedals(data []byte) map[string]MedalTier {
	out := make(map[string]MedalTier)
	if len(data) == 0 {
		return out
	}
	var raw map[string]MedalTier
	if err := json.Unmarshal(data, &raw); err != nil {
		return out
	}
	for k, v := range raw {
		if k != "" && v >= MedalBronze && v <= MedalGold {
			out[k] = v
		}
	}
	return out
}

// SharePayload is the compact JSON payload encoded into URL hash share links (#s=...).
type SharePayload struct {
	Module engine.ModuleID `json:"m"`
	Seed   int64           `json:"s"`
	Params engine.Params   `json:"p,omitempty"`
}

// EncodeShareToken encodes module, seed, and any non-default params into a URL-safe token.
func EncodeShareToken(modID engine.ModuleID, seed int64, params, defaults engine.Params) (string, error) {
	if modID == "" {
		return "", errors.New("share: empty module")
	}
	if seed == 0 {
		seed = 1
	}
	diff := make(engine.Params)
	for k, v := range params {
		if def, ok := defaults[k]; ok && paramEqual(v, def) {
			continue
		}
		diff[k] = v
	}
	payload := SharePayload{
		Module: modID,
		Seed:   seed,
	}
	if len(diff) > 0 {
		payload.Params = diff
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func paramEqual(a, b any) bool {
	if af, okA := asFloat(a); okA {
		if bf, okB := asFloat(b); okB {
			return af == bf
		}
		return false
	}
	return fmt.Sprint(a) == fmt.Sprint(b)
}

func asFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	default:
		return 0, false
	}
}

// DecodeShareToken decodes a raw token or `#s=<token>` hash string into a SharePayload.
func DecodeShareToken(token string) (SharePayload, error) {
	s := strings.TrimSpace(token)
	s = strings.TrimPrefix(s, "#")
	s = strings.TrimPrefix(s, "s=")
	if s == "" {
		return SharePayload{}, errors.New("share: empty token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return SharePayload{}, fmt.Errorf("share: invalid token: %w", err)
	}
	var p SharePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return SharePayload{}, fmt.Errorf("share: corrupt payload: %w", err)
	}
	if p.Module == "" {
		return SharePayload{}, errors.New("share: missing module")
	}
	if p.Seed == 0 {
		return SharePayload{}, errors.New("share: seed must be nonzero")
	}
	return p, nil
}

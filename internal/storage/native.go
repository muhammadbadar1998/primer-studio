//go:build !js

package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// NativeProvider stores configs under os.UserConfigDir and exports to Downloads.
type NativeProvider struct {
	ConfigDir    string
	DownloadsDir string
}

// NewNativeProvider resolves the documented native directories.
func NewNativeProvider() (*NativeProvider, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	cfg := filepath.Join(base, "PrimerStudio", "configs")
	downloads := ""
	if home, err := os.UserHomeDir(); err == nil {
		candidate := filepath.Join(home, "Downloads")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			downloads = filepath.Join(candidate, "PrimerStudio")
		}
	}
	return &NativeProvider{ConfigDir: cfg, DownloadsDir: downloads}, nil
}

// NewNativeProviderAt is the hermetic constructor used by tests.
func NewNativeProviderAt(configDir, downloadsDir string) *NativeProvider {
	return &NativeProvider{ConfigDir: configDir, DownloadsDir: downloadsDir}
}

func sanitizeName(name string) string {
	base := filepath.Base(name)
	var b strings.Builder
	for _, r := range base {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" || out == "." || out == ".." {
		out = "scenario"
	}
	if !strings.HasSuffix(strings.ToLower(out), ".json") {
		out += ".json"
	}
	return out
}

func (p *NativeProvider) ensureConfigDir() error {
	return os.MkdirAll(p.ConfigDir, 0o755)
}

func (p *NativeProvider) writeAtomic(dir, name string, data []byte) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	tmp, err := os.CreateTemp(dir, ".primer-*.tmp")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return "", err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return "", err
	}
	return path, nil
}

func (p *NativeProvider) ListConfigs() ([]Entry, error) {
	if err := p.ensureConfigDir(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(p.ConfigDir)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, Entry{Name: e.Name(), Modified: info.ModTime(), Size: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (p *NativeProvider) SaveConfig(name string, data []byte) error {
	if err := p.ensureConfigDir(); err != nil {
		return err
	}
	_, err := p.writeAtomic(p.ConfigDir, sanitizeName(name), data)
	return err
}

func (p *NativeProvider) LoadConfig(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(p.ConfigDir, sanitizeName(name)))
}

func (p *NativeProvider) DeleteConfig(name string) error {
	path := filepath.Join(p.ConfigDir, sanitizeName(name))
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (p *NativeProvider) Export(name string, data []byte, mime string) (string, error) {
	dir := p.DownloadsDir
	if dir == "" {
		dir = p.ConfigDir
	}
	base := sanitizeName(name)
	if strings.HasSuffix(strings.ToLower(base), ".json") && !strings.Contains(strings.ToLower(mime), "json") {
		base = strings.TrimSuffix(base, filepath.Ext(base)) + ".csv"
	}
	path, err := p.writeAtomic(dir, base, data)
	if err != nil {
		return "", err
	}
	return path, nil
}

// ImportCandidates lists JSON files in both config and download directories,
// newest first, for the in-app import chooser.
func (p *NativeProvider) ImportCandidates() ([]Entry, error) {
	out := make([]Entry, 0)
	seen := map[string]bool{}
	for _, dir := range []string{p.ConfigDir, p.DownloadsDir} {
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") || seen[filepath.Join(dir, e.Name())] {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			path := filepath.Join(dir, e.Name())
			seen[path] = true
			out = append(out, Entry{Name: path, Modified: info.ModTime(), Size: info.Size()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Modified.After(out[j].Modified) })
	return out, nil
}

func (p *NativeProvider) ImportJSON() (string, []byte, error) {
	candidates, err := p.ImportCandidates()
	if err != nil {
		return "", nil, err
	}
	if len(candidates) == 0 {
		return "", nil, fmt.Errorf("no JSON configs in %s", p.ConfigDir)
	}
	chosen := candidates[0]
	data, err := os.ReadFile(chosen.Name)
	if err != nil {
		return "", nil, err
	}
	return filepath.Base(chosen.Name), data, nil
}

// ExportPathFor is a small helper for tests and UI messaging.
func (p *NativeProvider) ExportPathFor(name, mime string) string {
	dir := p.DownloadsDir
	if dir == "" {
		dir = p.ConfigDir
	}
	base := sanitizeName(name)
	if strings.HasSuffix(strings.ToLower(base), ".json") && !strings.Contains(strings.ToLower(mime), "json") {
		base = strings.TrimSuffix(base, filepath.Ext(base)) + ".csv"
	}
	return filepath.Join(dir, base)
}

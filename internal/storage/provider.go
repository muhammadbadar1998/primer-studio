package storage

import "time"

// Entry describes a stored configuration file.
type Entry struct {
	Name     string
	Modified time.Time
	Size     int64
}

// Provider abstracts named configs and file exports for desktop and browser.
type Provider interface {
	ListConfigs() ([]Entry, error)
	SaveConfig(name string, data []byte) error
	LoadConfig(name string) ([]byte, error)
	DeleteConfig(name string) error
	Export(name string, data []byte, mime string) (string, error)
	ImportJSON() (string, []byte, error)
}

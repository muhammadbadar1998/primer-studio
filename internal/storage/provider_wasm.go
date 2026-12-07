//go:build js && wasm

package storage

// NewProvider returns the browser localStorage provider.
func NewProvider() (Provider, error) {
	return NewWASMProvider(), nil
}

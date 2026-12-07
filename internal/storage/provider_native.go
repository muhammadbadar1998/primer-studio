//go:build !js

package storage

// NewProvider returns the native filesystem provider.
func NewProvider() (Provider, error) {
	return NewNativeProvider()
}

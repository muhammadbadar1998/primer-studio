//go:build js && wasm

package ui

import "syscall/js"

func initialShareToken() string {
	hash := js.Global().Get("location").Get("hash").String()
	if len(hash) > 3 && hash[:3] == "#s=" {
		return hash
	}
	return ""
}

func publishShareToken(token string) string {
	loc := js.Global().Get("location")
	loc.Set("hash", "s="+token)
	href := loc.Get("href").String()
	nav := js.Global().Get("navigator")
	if !nav.IsUndefined() && !nav.Get("clipboard").IsUndefined() {
		nav.Get("clipboard").Call("writeText", href)
	}
	return href
}

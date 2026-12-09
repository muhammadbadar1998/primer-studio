//go:build js && wasm

package ui

import "syscall/js"

func progressLinkAvailable() bool { return true }

func openProgressPage() {
	js.Global().Get("location").Set("href", "progress.html")
}

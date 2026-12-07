//go:build linux

package main

import "os"

// Ebitengine renders through X11 on Linux. When a Wayland session exports
// EGL_PLATFORM=wayland, Mesa and GLFW disagree about the display connection and
// EGL initialization can crash. Prefer the X11 platform unless the user chose
// one explicitly.
func init() {
	if forced := os.Getenv("PRIMER_EGL_PLATFORM"); forced != "" {
		_ = os.Setenv("EGL_PLATFORM", forced)
		return
	}
	// Ebitengine's Linux backend always drives X11 (including XWayland), so a
	// session-wide EGL_PLATFORM=wayland must not leak into its EGL display.
	_ = os.Setenv("EGL_PLATFORM", "x11")
}

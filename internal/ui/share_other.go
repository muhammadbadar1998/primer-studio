//go:build !js

package ui

func initialShareToken() string { return "" }

func publishShareToken(token string) string { return "#s=" + token }

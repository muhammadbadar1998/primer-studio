package ui

import (
	"math"
	"strings"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

// PickOverlayTooltip returns a plain-English hover tooltip when the cursor rests
// over a diorama structure, landmark, or zone (checking structures before zones).
func PickOverlayTooltip(overlays []engine.Overlay, cam render.Camera, sx, sy float64, modID engine.ModuleID) string {
	zoomScale := math.Max(0.7, cam.Zoom)

	// Pass 1: physical buildings and timber/food landmarks.
	for _, o := range overlays {
		ox, oy := cam.WorldToScreen(o.X, o.Y)
		switch o.Kind {
		case engine.OverlayShelter:
			if math.Hypot(sx-ox, sy-(oy-4*zoomScale)) <= 22*zoomScale {
				return "Shelter — Cuts energy burn by 45% and helps deter Raiders nearby."
			}
		case engine.OverlayGranary:
			if math.Hypot(sx-ox, sy-(oy-6*zoomScale)) <= 22*zoomScale {
				if o.Label != "" {
					return "Granary (" + o.Label + ") — Buffers surplus food to prevent starvation during drought."
				}
				return "Granary — Buffers surplus food to prevent starvation during drought."
			}
		case engine.OverlayTree:
			if math.Hypot(sx-ox, sy-(oy-8*zoomScale)) <= 18*zoomScale {
				if modID == engine.ModuleSociety {
					return "Timber Grove — Builders gather materials here to construct Shelters & Granaries."
				}
				return "Shelter Tree — Prey run to trees when warned of nearby predators."
			}
		}
	}

	// Pass 2: plaza, quarantine rect, and grove/community rings.
	for _, o := range overlays {
		switch o.Kind {
		case engine.OverlayPlaza:
			ox, oy := cam.WorldToScreen(o.X, o.Y)
			rx, ry := cam.WorldCircleRadii(o.Radius)
			if rx > 1 && ry > 1 {
				dx, dy := (sx-ox)/rx, (sy-oy)/ry
				if dx*dx+dy*dy <= 1.0 {
					return "Market Plaza — Central meeting hub for Traders, buyers, and sellers."
				}
			}
		case engine.OverlayQuarantine:
			wx, wy := cam.ScreenToWorld(sx, sy)
			minX, maxX := math.Min(o.X, o.X2), math.Max(o.X, o.X2)
			minY, maxY := math.Min(o.Y, o.Y2), math.Max(o.Y, o.Y2)
			if wx >= minX && wx <= maxX && wy >= minY && wy <= maxY {
				return "Quarantine Zone — Isolated infectious blobs stay here to slow outbreaks."
			}
		case engine.OverlayCircle:
			ox, oy := cam.WorldToScreen(o.X, o.Y)
			rx, ry := cam.WorldCircleRadii(o.Radius)
			if rx > 1 && ry > 1 {
				dx, dy := (sx-ox)/rx, (sy-oy)/ry
				if dx*dx+dy*dy <= 1.0 {
					if modID == engine.ModuleSociety {
						if strings.HasPrefix(o.Label, "Plot ") {
							return o.Label + " — Private family grove; owners conserve brood stock and defend raids."
						}
						return o.Label + " — Shared commons grove; open harvest can be over-exploited."
					}
					if o.Label != "" {
						return o.Label + " — Community zone."
					}
				}
			}
		}
	}
	return ""
}

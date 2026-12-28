package hud

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
)

func TestPortraitButtonAt(t *testing.T) {
	h := &HUD{}
	mx := ui.PortraitX + ui.MenuIconRelativeX + 5
	my := ui.PortraitY + ui.MenuIconRelativeY + 5
	if got := h.PortraitButtonAt(mx, my); got != "menu" {
		t.Errorf("bouton M attendu, eu %q", got)
	}
	fx, fy, _, _ := ui.FullscreenButtonBounds()
	if got := h.PortraitButtonAt(fx+5, fy+5); got != "fullscreen" {
		t.Errorf("bouton F/W attendu, eu %q", got)
	}
	if got := h.PortraitButtonAt(640, 360); got != "" {
		t.Errorf("aucun bouton attendu au centre, eu %q", got)
	}
}

func TestHUDIsModalOpen(t *testing.T) {
	h := &HUD{}
	if h.IsModalOpen() {
		t.Error("aucune modale ouverte au départ")
	}
	h.showHelp = true
	if !h.IsModalOpen() {
		t.Error("la fenêtre H doit être considérée comme modale")
	}
	h.showHelp = false
	h.showDetails = true
	if !h.IsModalOpen() {
		t.Error("la fenêtre I doit être considérée comme modale")
	}
}

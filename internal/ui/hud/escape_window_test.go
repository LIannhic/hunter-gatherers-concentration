package hud

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestEscapeWindowStateAndRendering(t *testing.T) {
	h := NewHUD(domain.NewWorld())
	if h.IsEndWindowVisible() || h.IsEscapeWindowVisible() {
		t.Fatal("aucune fenêtre de fin ne doit être visible au départ")
	}

	h.ShowEscape()
	if !h.IsEndWindowVisible() || !h.IsEscapeWindowVisible() {
		t.Fatal("ShowEscape doit activer la fenêtre orange de fuite")
	}

	screen := ebiten.NewImage(ui.ScreenWidth, ui.ScreenHeight)
	h.renderEscapeWindow(screen) // ne doit pas paniquer

	winW, winH := 600, 420
	x := (ui.ScreenWidth - winW) / 2
	y := (ui.ScreenHeight - winH) / 2
	if got := h.HandleVictoryClick(x+110, y+345); got != "replay" {
		t.Errorf("bouton REJOUER = %q, attendu replay", got)
	}
	if got := h.HandleVictoryClick(x+350, y+345); got != "menu" {
		t.Errorf("bouton MENU = %q, attendu menu", got)
	}

	h.ShowVictory()
	if h.IsEscapeWindowVisible() {
		t.Error("ShowVictory doit revenir à la fenêtre verte de victoire")
	}
	h.HideEndWindow()
	if h.IsEndWindowVisible() || h.IsEscapeWindowVisible() {
		t.Error("HideEndWindow doit fermer la fenêtre de fin")
	}
}

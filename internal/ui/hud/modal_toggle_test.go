package hud

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
)

func TestToggleModalCloseAndSwitch(t *testing.T) {
	w := system.NewWorld()
	h := NewHUD(w)

	// Ouvrir H puis basculer vers I : une seule fenêtre ouverte.
	h.ToggleModal("H")
	if !h.showHelp || h.IsModalOpen() != true {
		t.Fatal("H doit ouvrir la fenêtre d'aide")
	}
	h.ToggleModal("I")
	if !h.showDetails || h.showHelp {
		t.Error("I doit fermer H et ouvrir les détails")
	}
	// Même touche : ferme.
	h.ToggleModal("I")
	if h.IsModalOpen() {
		t.Error("I doit fermer la fenêtre des détails")
	}

	// Bascule vers F12 puis T, puis fermeture de T.
	h.ToggleModal("F12")
	if !w.Debug.Visible {
		t.Error("F12 doit ouvrir la console")
	}
	h.ToggleModal("T")
	if !h.showAssetsDetails || w.Debug.Visible {
		t.Error("T doit fermer F12 et ouvrir l'atlas")
	}
	h.ToggleModal("T")
	if h.IsModalOpen() || w.Debug.Visible {
		t.Error("T doit refermer l'atlas")
	}
}

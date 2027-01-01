package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/hud"
)

func TestModalPauseTurnTimer(t *testing.T) {
	w := system.NewWorld()
	w.TurnTimer = system.NewTurnTimer(10.0)
	w.TurnTimer.Reset()

	app := &Application{World: w}
	app.syncModalPause(true)
	if w.TurnTimer.Running {
		t.Error("le timer doit être arrêté sous modale")
	}
	if w.TurnTimer.Remaining != 10.0 {
		t.Errorf("le temps restant ne doit pas changer, eu %v", w.TurnTimer.Remaining)
	}
	app.syncModalPause(false)
	if !w.TurnTimer.Running {
		t.Error("le timer doit reprendre à la fermeture de la modale")
	}

	// Un timer arrêté avant l'ouverture ne doit pas être relancé.
	w.TurnTimer.Stop()
	app.syncModalPause(true)
	app.syncModalPause(false)
	if w.TurnTimer.Running {
		t.Error("un timer arrêté avant la modale ne doit pas redémarrer")
	}
}

func TestWelcomeModalPausesTurnTimer(t *testing.T) {
	w := system.NewWorld()
	w.TurnTimer = system.NewTurnTimer(10.0)
	w.TurnTimer.Reset()

	h := hud.NewHUD(w)
	app := &Application{World: w, HUD: h}

	// F8 / première partie : la fenêtre de bienvenue suspend le timer comme les autres modales.
	h.ToggleModal("WELCOME")
	if !h.IsModalOpen() {
		t.Fatal("la fenêtre F8 doit être comptée comme modale")
	}
	app.syncModalPause(h.IsModalOpen())
	if w.TurnTimer.Running {
		t.Error("le timer doit être arrêté tant que la fenêtre F8 est affichée")
	}

	h.CloseAllModals()
	app.syncModalPause(h.IsModalOpen())
	if !w.TurnTimer.Running {
		t.Error("le timer doit reprendre à la fermeture de la fenêtre F8")
	}
}

func TestModalPauseFreezesPreview(t *testing.T) {
	w := system.NewWorld()
	engine := system.NewEngine(w)
	app := &Application{World: w, Engine: engine}

	app.syncModalPause(true)
	if !engine.IsPreviewPaused() {
		t.Error("l'ouverture d'une fenêtre doit suspendre la prévisualisation")
	}
	app.syncModalPause(false)
	if engine.IsPreviewPaused() {
		t.Error("la fermeture d'une fenêtre doit reprendre la prévisualisation")
	}
}

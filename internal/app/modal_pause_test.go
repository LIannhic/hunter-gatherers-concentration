package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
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

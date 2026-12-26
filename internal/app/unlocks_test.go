package app

import (
	"os"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/persistence"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/usecase"
)

func TestVictoryCountPerSlotAndArcadeUnlocks(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "unlocks_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	pm := usecase.NewPersistenceManager(persistence.NewJsonRepository(tmpDir))
	if _, err := pm.CreateNewGame(1); err != nil {
		t.Fatal(err)
	}
	if _, err := pm.CreateNewGame(2); err != nil {
		t.Fatal(err)
	}

	w := system.NewWorld()
	app := &Application{World: w, Persistence: pm}

	pm.SetCurrentSlot(1)
	app.recordAdventureVictory()
	app.recordAdventureVictory()
	if w.WorldsCleared != 2 || app.loadActiveSlotVictories() != 2 {
		t.Fatalf("slot 1 : WorldsCleared=%d, sauvegarde=%d ; attendu 2/2", w.WorldsCleared, app.loadActiveSlotVictories())
	}
	if s1, err := pm.LoadGame(1); err != nil || s1.Meta.VictoryCount != 2 {
		t.Fatalf("slot 1 VictoryCount attendu 2, eu %v (err=%v)", s1, err)
	}

	// Changer de slot sans lancer de partie : le slot 2 reste à 0 victoire.
	pm.SetCurrentSlot(2)
	w.WorldsCleared = app.loadActiveSlotVictories()
	if w.WorldsCleared != 0 {
		t.Fatalf("slot 2 : 0 victoire attendue, eu %d", w.WorldsCleared)
	}
	if w.IsMergeUnlocked() || w.IsCreatureAllowed("specter") {
		t.Error("le slot 2 à 0 victoire ne doit rien débloquer")
	}

	// Le slot 1 conserve ses 2 victoires (specter et moss_monkey débloqués).
	pm.SetCurrentSlot(1)
	w.WorldsCleared = app.loadActiveSlotVictories()
	if !w.IsCreatureAllowed("specter") || !w.IsCreatureAllowed("moss_monkey") ||
		w.IsMergeUnlocked() || w.IsCreatureAllowed("shadowstalker") {
		t.Error("slot 1 à 2 victoires : specter + moss_monkey attendus, fusion et shadowstalker verrouillés")
	}

	app.recordAdventureVictory()
	app.recordAdventureVictory()
	w.WorldsCleared = app.loadActiveSlotVictories()
	if w.WorldsCleared != 4 || !w.IsMergeUnlocked() || !w.IsCreatureAllowed("shadowstalker") {
		t.Error("slot 1 à 4 victoires : fusion et shadowstalker doivent être débloqués")
	}
}

package input

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

func TestArcadeSpawnPreviewSurvivesTurnClosure(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.Difficulty = meta.GetSettings(meta.LevelArcade)
	w.CurrentGridID = "g"
	engine := domain.NewEngine(w)

	h := NewHandler(w, domain.NewAssocEngine())
	h.HidePreview = func() { engine.HidePreview(w.CurrentGridID) }
	turnEndCalls := 0
	h.OnTurnEnd = func() {
		turnEndCalls++
		engine.Update()
	}

	// Un preview déjà actif doit être fermé par la clôture du tour.
	if _, err := w.SpawnResource("g", "dreamberry", entity.Position{X: 0, Y: 0}); err != nil {
		t.Fatal(err)
	}
	if !engine.PreviewSpawnedTiles("g", []board.Position{{X: 0, Y: 0}}) {
		t.Fatal("preview initial attendu")
	}

	h.closeTurn(false)
	if engine.IsPreviewActive("g") {
		t.Error("l'ancien preview doit être fermé par endTurn")
	}
	if turnEndCalls != 0 {
		t.Errorf("closeTurn(false) ne doit pas notifier le moteur, got %d appels", turnEndCalls)
	}

	// Level-up Arcade : les nouvelles paires démarrent un preview qui doit
	// rester actif après la notification du moteur.
	w.MatchesSinceLastLevel = 0
	w.SpawnLevel = 2
	h.finishArcadeTurn("g")

	if !engine.IsPreviewActive("g") {
		t.Fatal("le preview des nouvelles paires doit être actif")
	}
	if got := engine.PreviewProgress("g"); got != 1.0 {
		t.Errorf("PreviewProgress = %v, want 1.0 (jauge pleine)", got)
	}
	if got := countRevealedTiles(w, "g"); got < 4 {
		t.Errorf("tuiles révélées = %d, want au moins 4", got)
	}

	h.OnTurnEnd()
	if turnEndCalls != 1 {
		t.Errorf("OnTurnEnd appelé %d fois, want 1", turnEndCalls)
	}
	if !engine.IsPreviewActive("g") {
		t.Error("Engine.Update ne doit pas annuler le preview des nouvelles tuiles")
	}
}

func countRevealedTiles(w *domain.World, gridID string) int {
	grid, ok := w.GetGrid(gridID)
	if !ok {
		return 0
	}
	count := 0
	for pos, plot := range grid.Plots {
		_ = pos
		if len(plot.EntitiesID) == 0 {
			continue
		}
		e, ok := w.Entities.Get(domain.ID(plot.EntitiesID[len(plot.EntitiesID)-1]))
		if ok && e.GetState()&domain.Revealed != 0 {
			count++
		}
	}
	return count
}

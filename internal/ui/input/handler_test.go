package input

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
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
	h.finishArcadeTurn("g", true)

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

func TestFinishArcadeTurn_TrapPairDoesNotSpawn(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "g"
	w.IsArcade = true
	w.SpawnLevel = 1
	w.MatchesSinceLastLevel = 0 // seuil atteint : un match normal déclencherait un spawn
	t1, err := w.SpawnTrap("g", entity.Position{X: 0, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.SpawnTrap("g", entity.Position{X: 1, Y: 0}); err != nil {
		t.Fatal(err)
	}
	t1.SetState(entity.Revealed)

	h := NewHandler(w, domain.NewAssocEngine())
	h.SetRenderer(renderer.NewBoardRenderer(assets.NewManager()))
	gameOver := false
	h.OnGameOver = func() { gameOver = true }

	// Paire de pièges : aucun spawn de nouvelles paires.
	h.finishArcadeTurn("g", false)
	if got := len(w.Entities.GetByType(entity.TypeTrap)); got != 2 {
		t.Errorf("aucune tuile ne doit être spawnée après une paire de pièges, pièges=%d", got)
	}
	if got := w.Entities.Count(); got != 2 {
		t.Errorf("entités attendues=2, eu %d", got)
	}
	if gameOver {
		t.Error("Game Over ne doit pas être déclenché (une paire de pièges reste valide)")
	}

	// Un match normal au même stade déclenche bien le spawn.
	h.finishArcadeTurn("g", true)
	if w.Entities.Count() <= 2 {
		t.Errorf("un match normal doit déclencher le spawn, entités=%d", w.Entities.Count())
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

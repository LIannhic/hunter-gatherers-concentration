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

	// Sécurité Arcade : aucune paire faisable -> les nouvelles paires démarrent
	// un preview qui doit rester actif après la notification du moteur.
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

func TestFinishArcadeTurn_TrapsExcludedFromFeasibility(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "g"
	w.IsArcade = true
	w.SpawnLevel = 1
	t1, err := w.SpawnTrap("g", entity.Position{X: 0, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.SpawnTrap("g", entity.Position{X: 1, Y: 0}); err != nil {
		t.Fatal(err)
	}
	t1.SetState(entity.Revealed)

	if w.HasValidPair("g") {
		t.Fatal("deux pièges ne constituent pas une paire faisable")
	}

	h := NewHandler(w, domain.NewAssocEngine())
	h.SetRenderer(renderer.NewBoardRenderer(assets.NewManager()))
	gameOver := false
	h.OnGameOver = func() { gameOver = true }

	// Aucune paire créature/ressource : le spawn de sécurité s'effectue.
	h.finishArcadeTurn("g")
	if !w.HasValidPair("g") {
		t.Fatal("le spawn de sécurité doit fournir une paire faisable")
	}
	if gameOver {
		t.Error("Game Over ne doit pas être déclenché après un spawn réussi")
	}
	if got := len(w.Entities.GetByType(entity.TypeTrap)); got != 2 {
		t.Errorf("les pièges existants doivent rester intacts, eu %d", got)
	}

	// Tant qu'une paire faisable existe, aucun nouveau spawn.
	count := w.Entities.Count()
	h.finishArcadeTurn("g")
	if got := w.Entities.Count(); got != count {
		t.Errorf("aucun spawn ne doit avoir lieu tant qu'une paire est faisable : %d -> %d", count, got)
	}
}

func TestFinishArcadeTurn_RandomSpawnAfterFirstMergeLevelUp(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "g"
	w.IsArcade = true
	w.SpawnLevel = 2 // après la 1ère fusion : objectif atteint, niveau 1 -> 2

	orphan, err := w.SpawnResource("g", "dreamberry", entity.Position{X: 0, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	orphan.SetCumulationLevel(1)
	orphan.AddTag("cumulated")
	if w.HasValidPair("g") {
		t.Fatal("un survivant Niv.1 isolé ne doit pas être considéré comme une paire faisable")
	}

	h := NewHandler(w, domain.NewAssocEngine())
	h.finishArcadeTurn("g")

	// Le level-up donne 2 paires aléatoires (4 tuiles), pas seulement les
	// 2 tuiles du type de l'orphelin.
	if got := w.Entities.Count(); got != 5 {
		t.Fatalf("5 entités attendues (1 orphelin + 2 paires), eu %d", got)
	}
	if !w.HasValidPair("g") {
		t.Error("le lot aléatoire doit contenir au moins une paire faisable")
	}

	// Tant qu'une paire faisable existe, aucun nouveau spawn.
	h.finishArcadeTurn("g")
	if got := w.Entities.Count(); got != 5 {
		t.Errorf("aucun spawn tant qu'une paire est jouable : 5 -> %d", got)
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

func TestFinishArcadeTurn_ManaZeroTriggersGameOver(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "g"
	w.IsArcade = true
	w.SpawnLevel = 1
	w.Player.Stats.Mana = 0

	h := NewHandler(w, domain.NewAssocEngine())
	gameOver := false
	h.OnGameOver = func() { gameOver = true }

	h.finishArcadeTurn("g")
	if !gameOver {
		t.Error("mana à zéro en Arcade doit déclencher Game Over")
	}
	if got := w.Entities.Count(); got != 0 {
		t.Errorf("aucune tuile ne doit apparaître après Game Over, eu %d", got)
	}
}

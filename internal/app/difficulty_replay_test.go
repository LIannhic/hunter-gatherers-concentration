package app

import (
	"os"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/gamejolt"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/persistence"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/hud"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/input"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/usecase"
)

func TestReplayFromVictoryKeepsChosenDifficulty(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "replay_difficulty_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	pm := usecase.NewPersistenceManager(persistence.NewJsonRepository(tmpDir))
	if _, err := pm.CreateNewGame(1); err != nil {
		t.Fatal(err)
	}
	pm.SetCurrentSlot(1)

	w := domain.NewWorld()
	app := &Application{
		World:       w,
		AssocEngine: domain.NewAssocEngine(),
		Engine:      system.NewEngine(w),
		Persistence: pm,
		SaveMenu:    renderer.NewSaveMenu(),
		HUD:         hud.NewHUD(w),
		Input:       input.NewHandler(w, domain.NewAssocEngine()),
		GameJolt:    gamejolt.NewClient("", ""),
	}

	// 1. Lancement en Easy via le sélecteur de difficulté.
	app.tempDifficulty = meta.LevelEasy
	app.StartGameWithSlot(1)
	if app.World.Difficulty.Level != meta.LevelEasy {
		t.Fatalf("difficulté au 1er run = %s, attendu Easy", app.World.Difficulty.Level)
	}
	save, err := pm.LoadGame(1)
	if err != nil {
		t.Fatal(err)
	}
	if save.Meta.Difficulty != string(meta.LevelEasy) {
		t.Fatalf("Meta.Difficulty après démarrage = %q, attendu Easy", save.Meta.Difficulty)
	}

	// 2. REJOUER depuis la fenêtre de victoire (sans ReturnToMenu).
	app.StartGameWithSlot(app.Persistence.GetCurrentSlot())
	if app.World.Difficulty.Level != meta.LevelEasy {
		t.Errorf("difficulté au replay = %s, attendu Easy", app.World.Difficulty.Level)
	}

	// 3. Changement explicite de difficulté puis replay.
	app.tempDifficulty = meta.LevelHard
	app.StartGameWithSlot(app.Persistence.GetCurrentSlot())
	if app.World.Difficulty.Level != meta.LevelHard {
		t.Fatalf("difficulté après changement = %s, attendu Hard", app.World.Difficulty.Level)
	}
	app.StartGameWithSlot(app.Persistence.GetCurrentSlot())
	if app.World.Difficulty.Level != meta.LevelHard {
		t.Errorf("difficulté au 2e replay = %s, attendu Hard", app.World.Difficulty.Level)
	}
	save, err = pm.LoadGame(1)
	if err != nil {
		t.Fatal(err)
	}
	if save.Meta.Difficulty != string(meta.LevelHard) {
		t.Errorf("Meta.Difficulty = %q, attendu Hard", save.Meta.Difficulty)
	}
}

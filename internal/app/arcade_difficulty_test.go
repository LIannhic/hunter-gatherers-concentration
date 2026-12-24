package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

func TestSaveableDifficultyIsEmptyInArcade(t *testing.T) {
	w := domain.NewWorld()
	w.Difficulty = meta.GetSettings(meta.LevelArcade)
	w.IsArcade = true
	app := &Application{World: w}
	if got := app.saveableDifficulty(); got != "" {
		t.Errorf("Arcade ne doit pas écrire de difficulté de profil, eu %q", got)
	}

	w.IsArcade = false
	w.Difficulty = meta.GetSettings(meta.LevelHard)
	if got := app.saveableDifficulty(); got != string(meta.LevelHard) {
		t.Errorf("difficulté Aventure attendue %q, eu %q", meta.LevelHard, got)
	}
}

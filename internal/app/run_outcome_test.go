package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/usecase"
)

func newOutcomeTestApp(runXP int) (*Application, *system.World) {
	w := system.NewWorld()
	w.Player.Stats.TotalExperience = 200
	w.Player.Stats.Level = 2
	app := &Application{World: w}
	app.captureRunStart()
	w.Player.GainExperience(runXP)
	return app, w
}

func resourceLoot(level int) *player.LootItem {
	item := &player.LootItem{Name: "dreamberry", SourceID: "dreamberry", OriginalType: entity.TypeResource}
	item.SetCumulationLevel(level)
	return item
}

func TestRunClosureRetainedXPAndFinalScoreByOutcome(t *testing.T) {
	cases := []struct {
		outcome      string
		wantRetained int
	}{
		{usecase.OutcomeVictory, 101},
		{usecase.OutcomeEscape, 50},
		{usecase.OutcomeAbandon, 0},
		{usecase.OutcomeDeath, 0},
	}

	for _, tc := range cases {
		t.Run(tc.outcome, func(t *testing.T) {
			app, w := newOutcomeTestApp(101)
			// Ajoute 1 butin niv.0 = 10 au score de fin (sans influer sur l'XP retenue).
			_ = w.AddLootItem(resourceLoot(0))

			// Chemin réel d'abandon / mort : discard avant la clôture.
			if tc.outcome == usecase.OutcomeAbandon || tc.outcome == usecase.OutcomeDeath {
				app.discardRunExperience()
			}
			// GameJolt inactif : la règle doit quand même s'appliquer.
			app.submitScoreAndCloseSession(tc.outcome)

			if got := w.Player.Stats.TotalExperience; got != 200+tc.wantRetained {
				t.Errorf("XP conservée : TotalExperience = %d, attendu %d", got, 200+tc.wantRetained)
			}
			if got := w.Player.Stats.RunExperience; got != 101 {
				t.Errorf("RunExperience = %d, attendu 101 (score intact)", got)
			}
			if got := app.calculateFinalScore(); got != 111 {
				t.Errorf("score de fin = %d, attendu 111 (101 XP + 10 butin)", got)
			}
		})
	}
}

func TestPortalEscapeCombinesRetainedXPAndLootTax(t *testing.T) {
	w := system.NewWorld()
	w.Player.Stats.TotalExperience = 200
	w.Player.Stats.Level = 2
	app := &Application{World: w}
	app.captureRunStart()
	w.Player.GainExperience(101) // RunExperience = 101 -> retenue = 50

	// Portail portable + 4 butins niv.0, déploiement forcé -> taxe butin 50%.
	gridID := "obstructed_zone"
	w.CreateGrid(gridID, 4, 4, board.BiomeForest)
	grid, _ := w.GetGrid(gridID)
	for _, plot := range grid.Plots {
		plot.Modifier.Obstructed = true
	}
	_ = w.AddLootItem(player.NewPortablePortalItem(0))
	for i := 0; i < 4; i++ {
		_ = w.AddLootItem(resourceLoot(0))
	}
	if _, err := w.DeployPortablePortal(gridID); err != nil {
		t.Fatalf("déploiement forcé échoué : %v", err)
	}
	if got := len(w.Player.Inventory.Items); got != 2 {
		t.Fatalf("taxe butin 50%% attendue : 2 butins restants, eu %d", got)
	}
	app.escapeUsed = true

	// Déclenchement via abandon après portail : résolu en "Fuite".
	app.discardRunExperience()
	app.submitScoreAndCloseSession(usecase.OutcomeAbandon)

	if got := w.Player.Stats.TotalExperience; got != 250 {
		t.Errorf("XP conservée = %d, attendu 250 (200 + floor(101/2))", got)
	}
	if got := w.Player.Stats.RunExperience; got != 101 {
		t.Errorf("RunExperience divisée à tort : %d, attendu 101", got)
	}
	if got := app.calculateFinalScore(); got != 121 {
		t.Errorf("score de fin = %d, attendu 121 (101 XP + 2 butins × 10)", got)
	}
	// Pas de seconde taxe butin ni de seconde division.
	if got := len(w.Player.Inventory.Items); got != 2 {
		t.Errorf("inventaire modifié à la clôture : %d butins", got)
	}
	app.applyRetainedExperienceOnce(usecase.OutcomeEscape)
	if got := w.Player.Stats.TotalExperience; got != 250 {
		t.Errorf("application non idempotente : TotalExperience = %d", got)
	}
}

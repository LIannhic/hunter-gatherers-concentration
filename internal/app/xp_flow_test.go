package app

import (
	"fmt"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/usecase"
)

func TestRunExperienceAndDiscardOnAbandonOrDeath(t *testing.T) {
	w := system.NewWorld()
	w.Player.Stats.Level = 3
	w.Player.Stats.MaxHealth = 120
	w.Player.Stats.MaxMana = 110
	w.Player.Stats.TotalExperience = 250

	app := &Application{World: w}
	app.captureRunStart()
	if w.Player.Stats.RunExperience != 0 || w.Player.Stats.Experience != 0 {
		t.Fatal("l'XP de partie doit démarrer à 0")
	}

	// Paliers cumulés sur TotalExperience : 250 + 350 = 600 >= 450 (palier du
	// niveau 3) -> Level 4 ; Experience = 600 - 450 = 150 XP dans le niveau 4.
	w.Player.GainExperience(350)
	if w.Player.Stats.RunExperience != 350 || w.Player.Stats.TotalExperience != 600 {
		t.Fatalf("RunExperience=%d TotalExperience=%d, attendu 350/600",
			w.Player.Stats.RunExperience, w.Player.Stats.TotalExperience)
	}
	if w.Player.Stats.Level != 4 || w.Player.Stats.Experience != 150 {
		t.Errorf("niveau/XP attendus 4/150, eu %d/%d", w.Player.Stats.Level, w.Player.Stats.Experience)
	}
	if got := app.calculateFinalScore(); got != 350 {
		t.Errorf("score de fin = %d, attendu 350 (RunExperience intacte)", got)
	}

	// Abandon / défaite : la progression persistée est annulée, mais
	// RunExperience reste intacte pour le score de fin.
	app.discardRunExperience()
	if w.Player.Stats.TotalExperience != 250 || w.Player.Stats.Level != 3 ||
		w.Player.Stats.Experience != 0 || w.Player.Stats.MaxHealth != 120 ||
		w.Player.Stats.MaxMana != 110 || w.Player.Stats.MaxSanity != 100 {
		t.Errorf("annulation incomplète : %+v", w.Player.Stats)
	}
	if w.Player.Stats.RunExperience != 350 {
		t.Errorf("RunExperience doit rester intacte, eu %d", w.Player.Stats.RunExperience)
	}
	if got := app.calculateFinalScore(); got != 350 {
		t.Errorf("score de fin après annulation = %d, attendu 350", got)
	}

	// Victoire / fuite : aucun appel à discardRunExperience, l'XP reste cumulée.
	w.Player.GainExperience(40)
	if w.Player.Stats.TotalExperience != 290 || w.Player.Stats.RunExperience != 390 {
		t.Errorf("victoire/fuite : TotalExperience=%d RunExperience=%d, attendu 290/390",
			w.Player.Stats.TotalExperience, w.Player.Stats.RunExperience)
	}
}

func TestApplyRetainedExperienceOnceByOutcome(t *testing.T) {
	cases := []struct {
		outcome       string
		runXP         int
		wantRetained  int
		wantFinalXP   int
	}{
		{usecase.OutcomeVictory, 101, 101, 101},
		{usecase.OutcomeEscape, 101, 50, 101},
		{usecase.OutcomeEscape, 1, 0, 1},
		{usecase.OutcomeAbandon, 101, 0, 101},
		{usecase.OutcomeDeath, 101, 0, 101},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s_xp%d", tc.outcome, tc.runXP), func(t *testing.T) {
			w := system.NewWorld()
			w.Player.Stats.TotalExperience = 250
			w.Player.Stats.Level = 3
			app := &Application{World: w}
			app.captureRunStart()

			w.Player.GainExperience(tc.runXP)
			app.applyRetainedExperienceOnce(tc.outcome)

			if got := w.Player.Stats.TotalExperience; got != 250+tc.wantRetained {
				t.Errorf("TotalExperience = %d, attendu %d", got, 250+tc.wantRetained)
			}
			if got := w.Player.Stats.RunExperience; got != tc.wantFinalXP {
				t.Errorf("RunExperience = %d, attendu %d (score intact)", got, tc.wantFinalXP)
			}
			if got := app.calculateFinalScore(); got != tc.wantFinalXP {
				t.Errorf("score de fin = %d, attendu %d", got, tc.wantFinalXP)
			}
			// Idempotence : un second appel ne doit rien ajouter.
			app.applyRetainedExperienceOnce(tc.outcome)
			if got := w.Player.Stats.TotalExperience; got != 250+tc.wantRetained {
				t.Errorf("application non idempotente : TotalExperience = %d", got)
			}
		})
	}
}

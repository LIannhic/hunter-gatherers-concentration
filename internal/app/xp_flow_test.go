package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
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

	// Gain d'XP en cours de partie : les deux compteurs et le niveau progressent.
	w.Player.GainExperience(350)
	if w.Player.Stats.RunExperience != 350 || w.Player.Stats.TotalExperience != 600 {
		t.Fatalf("RunExperience=%d TotalExperience=%d, attendu 350/600",
			w.Player.Stats.RunExperience, w.Player.Stats.TotalExperience)
	}
	if w.Player.Stats.Level != 4 || w.Player.Stats.Experience != 50 {
		t.Errorf("niveau/XP attendus 4/50, eu %d/%d", w.Player.Stats.Level, w.Player.Stats.Experience)
	}

	// Game Jolt transmet l'XP de la partie, pas l'XP totale.
	if got := app.calculateFinalScore(); got != 350 {
		t.Errorf("score Game Jolt = %d, attendu 350 (RunExperience)", got)
	}

	// Abandon / défaite : annulation du gain de la partie, total antérieur conservé.
	app.discardRunExperience()
	if w.Player.Stats.TotalExperience != 250 || w.Player.Stats.RunExperience != 0 ||
		w.Player.Stats.Level != 3 || w.Player.Stats.Experience != 0 ||
		w.Player.Stats.MaxHealth != 120 || w.Player.Stats.MaxMana != 110 {
		t.Errorf("annulation incomplète : %+v", w.Player.Stats)
	}

	// Victoire / fuite : aucun appel à discardRunExperience, l'XP reste cumulée.
	w.Player.GainExperience(40)
	if w.Player.Stats.TotalExperience != 290 || w.Player.Stats.RunExperience != 40 {
		t.Errorf("victoire/fuite : TotalExperience=%d RunExperience=%d, attendu 290/40",
			w.Player.Stats.TotalExperience, w.Player.Stats.RunExperience)
	}
}

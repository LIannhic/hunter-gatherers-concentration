package app

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/usecase"
)

func TestFormatGameJoltScore(t *testing.T) {
	cases := []struct {
		score      int
		difficulty string
		outcome    string
		cheated    bool
		want       string
	}{
		{1234, "Normal", "Victoire", false, "1234 XP | Normal | Victoire"},
		{0, "Hard", "Défaite", false, "0 XP | Hard | Défaite"},
		{500, "Insane", "Fuite", false, "500 XP | Insane | Fuite"},
		{10, "Arcade", "Abandon", false, "10 XP | Arcade | Abandon"},
		{999999, "Insane", "Abandon", true, "0 XP | Insane | Abandon (triche)"},
	}
	for _, tc := range cases {
		got := formatGameJoltScore(tc.score, tc.difficulty, tc.outcome, tc.cheated)
		if got != tc.want {
			t.Errorf("format = %q, attendu %q", got, tc.want)
		}
		if len(got) > maxGameJoltScoreLen {
			t.Errorf("chaîne trop longue (%d > %d) : %q", len(got), maxGameJoltScoreLen, got)
		}
	}
}

func TestResolveRunOutcome(t *testing.T) {
	cases := []struct {
		requested  string
		escapeUsed bool
		want       string
	}{
		{"Victoire", true, "Victoire"},
		{"Victoire", false, "Victoire"},
		{"Fuite", false, "Fuite"},
		{"Fuite", true, "Fuite"},
		{"Défaite", true, "Fuite"},
		{"Abandon", true, "Fuite"},
		{"Défaite", false, "Défaite"},
		{"Abandon", false, "Abandon"},
	}
	for _, tc := range cases {
		if got := resolveRunOutcome(tc.requested, tc.escapeUsed); got != tc.want {
			t.Errorf("resolveRunOutcome(%q,%v) = %q, attendu %q", tc.requested, tc.escapeUsed, got, tc.want)
		}
	}
}

func TestBeginSubmissionIsConcurrentSafe(t *testing.T) {
	app := &Application{}
	const workers = 20
	var winners atomic.Int32
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			first, done := app.beginSubmission()
			if first {
				winners.Add(1)
				close(done)
			} else if done != nil {
				<-done
			}
		}()
	}
	wg.Wait()
	if got := winners.Load(); got != 1 {
		t.Errorf("une seule soumission attendue, eu %d", got)
	}
	if !app.scoreSubmitted {
		t.Error("scoreSubmitted doit être positionné")
	}
}

func TestScoreFormatAllCombinationsWithinLimit(t *testing.T) {
	for _, diff := range []string{"Easy", "Normal", "Hard", "Insane", "Arcade"} {
		for _, outcome := range []string{"Victoire", "Défaite", "Fuite", "Abandon"} {
			for _, cheated := range []bool{false, true} {
				got := formatGameJoltScore(999999, diff, outcome, cheated)
				if len(got) > maxGameJoltScoreLen {
					t.Errorf("combinaison trop longue : %q (%d)", got, len(got))
				}
			}
		}
	}
}

func makeLootItem(origType entity.Type, cumulLevel int) *player.LootItem {
	item := &player.LootItem{
		Name:         "test",
		SourceID:     "test",
		OriginalType: origType,
	}
	item.SetCumulationLevel(cumulLevel)
	return item
}

func TestCalculateFinalScoreUsesSingleFormula(t *testing.T) {
	w := system.NewWorld()
	w.Player.Stats.RunExperience = 101
	w.Player.Inventory.Items = []*player.LootItem{
		makeLootItem(entity.TypeResource, 0),  // 100
		makeLootItem(entity.TypeCreature, 1),  // 250
		makeLootItem(entity.TypeArtefact, 0),  // exclu
		makeLootItem(entity.TypeResource, 2),  // 500
	}
	app := &Application{World: w}

	want := 101 + 10 + 25 + 50
	if got := app.calculateFinalScore(); got != want {
		t.Errorf("calculateFinalScore = %d, attendu %d", got, want)
	}
	if got := usecase.FinalScore(w.Player.Stats.RunExperience, w.Player.Inventory.Items); got != want {
		t.Errorf("usecase.FinalScore = %d, attendu %d", got, want)
	}
}

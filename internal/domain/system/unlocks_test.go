package system

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
)

func TestProgressiveUnlocksByVictories(t *testing.T) {
	cases := []struct {
		wins          int
		specter       bool
		mossMonkey    bool
		merge         bool
		shadowstalker bool
	}{
		{0, false, false, false, false},
		{1, true, false, false, false},
		{2, true, true, false, false},
		{3, true, true, true, false},
		{4, true, true, true, true},
	}
	for _, tc := range cases {
		for _, arcade := range []bool{false, true} {
			w := NewWorld()
			w.WorldsCleared = tc.wins
			w.IsArcade = arcade
			specter, mossMonkey, merge, shadowstalker := w.UnlockSummary()
			if specter != tc.specter || mossMonkey != tc.mossMonkey || merge != tc.merge || shadowstalker != tc.shadowstalker {
				t.Errorf("wins=%d arcade=%v : %v/%v/%v/%v, attendu %v/%v/%v/%v",
					tc.wins, arcade, specter, mossMonkey, merge, shadowstalker,
					tc.specter, tc.mossMonkey, tc.merge, tc.shadowstalker)
			}
		}
	}
}

func TestAllowedArcadePoolRespectsUnlocks(t *testing.T) {
	for _, tc := range []struct {
		wins int
		want int
	}{
		{0, 14}, {1, 15}, {2, 16}, {3, 16}, {4, 17},
	} {
		w := NewWorld()
		w.WorldsCleared = tc.wins
		pool := w.allowedArcadePool()
		if len(pool) != tc.want {
			t.Errorf("wins=%d : pool=%d, attendu %d", tc.wins, len(pool), tc.want)
		}
		for _, e := range pool {
			if !w.IsCreatureAllowed(e.name) {
				t.Errorf("créature verrouillée %s présente à %d victoires", e.name, tc.wins)
			}
		}
	}
}

func TestFillGridRandomlyExcludesLockedCreatures(t *testing.T) {
	w := NewWorld()
	w.WorldsCleared = 0
	w.CreateGrid("forest", 6, 6, board.BiomeForest)
	w.FillGridRandomly("forest")

	for _, e := range w.Entities.GetAllActive() {
		if e.GetType() != entity.TypeCreature {
			continue
		}
		if !w.IsCreatureAllowed(e.GetMatchID()) {
			t.Errorf("créature verrouillée apparue : %s", e.GetMatchID())
		}
	}
}

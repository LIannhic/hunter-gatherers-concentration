package actionbuttons

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
)

func newTakeOffTestManager(revealedCount int, singleTrap bool) *Manager {
	m := NewManager(
		func() int { return revealedCount },
		func() []string { return nil },
		func() *player.Player { return player.New("test") },
		func() float64 { return 0 },
		func() bool { return false },
		func() float64 { return 0 },
		func() bool { return false },
		func() bool { return false },
		func() bool { return false },
		func() bool { return false }, // isPreviewing
		func() float64 { return 0 },  // previewProgress
	)
	if singleTrap {
		m.SetSingleTrapChecker(func() bool { return true })
	}
	return m
}

func TestEstimateActionCost_TakeOff(t *testing.T) {
	mana, health, sanity := EstimateActionCost(BtnTakeOff, 1, 0, 2)
	if mana != 3 || health != 0 || sanity != 1 {
		t.Errorf("coût TAKE OFF = (%d,%d,%d), attendu (3,0,1)", mana, health, sanity)
	}
	if BtnTakeOff.Key() != "take_off" {
		t.Errorf("clé = %q, attendue take_off", BtnTakeOff.Key())
	}
}

func TestSingleRevealedTrap_TakeOffButtons(t *testing.T) {
	m := newTakeOffTestManager(1, true)
	states := m.ComputeStates()
	label := i18n.T("btn.take_off")

	for _, idx := range []ButtonID{BtnMatch, BtnMerge} {
		s := states[idx]
		if !s.Active {
			t.Errorf("bouton %v doit être actif pour un piège isolé", idx)
		}
		if s.Label != label {
			t.Errorf("libellé %v = %q, attendu %q", idx, s.Label, label)
		}
		if s.ID != idx || s.EffectiveID != BtnTakeOff {
			t.Errorf("bouton %v : ID=%v EffectiveID=%v, attendu %v/%v", idx, s.ID, s.EffectiveID, idx, BtnTakeOff)
		}
		got, ok := m.HitTest(int(s.CurrentX+10), int(s.CurrentY+10), states)
		if !ok || got != idx || int(got) >= len(states) {
			t.Errorf("HitTest sur %v = (%v,%v), attendu ID physique %v dans [0,%d)", idx, got, ok, idx, len(states))
		}
		if eff := m.EffectiveButtonID(got, states); eff != BtnTakeOff {
			t.Errorf("EffectiveButtonID(%v) = %v, attendu BtnTakeOff", got, eff)
		}
		got, ok = m.HitTestIncludingInactive(int(s.CurrentX+10), int(s.CurrentY+10), states)
		if !ok || got != idx {
			t.Errorf("HitTestIncludingInactive sur %v = (%v,%v), attendu ID physique %v", idx, got, ok, idx)
		}
		if eff := m.EffectiveButtonID(got, states); eff != BtnTakeOff {
			t.Errorf("EffectiveButtonID(%v) = %v, attendu BtnTakeOff", got, eff)
		}
	}

	if states[BtnSkip].Active {
		t.Error("SKIP doit rester inactif avec une seule tuile révélée")
	}
	if !states[BtnEndTurn].Active {
		t.Error("END TURN doit rester actif")
	}
}

func TestSingleRevealedTrapConditionIsStrict(t *testing.T) {
	// Sans piège isolé : MATCH et MERGE gardent leur libellé et leur identifiant.
	for _, tc := range []struct {
		name   string
		count  int
		checker bool
	}{
		{"pas de piège", 1, false},
		{"deux tuiles", 2, true},
		{"aucune tuile", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newTakeOffTestManager(tc.count, tc.checker)
			states := m.ComputeStates()
			if states[BtnMatch].Label != i18n.T("btn.match") || states[BtnMatch].EffectiveID != BtnMatch {
				t.Errorf("MATCH altéré : %+v", states[BtnMatch])
			}
			if states[BtnMerge].Label != i18n.T("btn.merge") || states[BtnMerge].EffectiveID != BtnMerge {
				t.Errorf("MERGE altéré : %+v", states[BtnMerge])
			}
		})
	}
}

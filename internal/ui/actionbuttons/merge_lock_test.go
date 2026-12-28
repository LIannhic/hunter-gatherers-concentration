package actionbuttons

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
)

func TestMergeButtonRespectsUnlockChecker(t *testing.T) {
	unlocked := false
	m := NewManager(
		func() int { return 2 },
		func() []string { return []string{"a", "b"} },
		func() *player.Player { return player.New("test") },
		func() float64 { return 0 },
		func() bool { return false },
		func() float64 { return 0 },
		func() bool { return false },
		func() bool { return false },
		func() bool { return false },
		func() bool { return false },
		func() float64 { return 1 },
	)
	m.SetMergeUnlockedChecker(func() bool { return unlocked })

	states := m.ComputeStates()
	if states[BtnMerge].Visible {
		t.Error("bouton MERGE doit être masqué avant le déblocage")
	}
	if states[BtnMerge].Active {
		t.Error("bouton MERGE doit être inactif avant le déblocage")
	}
	if !states[BtnMatch].Active || !states[BtnSkip].Active {
		t.Error("MATCH et SKIP doivent rester actifs")
	}

	unlocked = true
	states = m.ComputeStates()
	if !states[BtnMerge].Visible {
		t.Error("bouton MERGE doit être affiché après le déblocage")
	}
	if !states[BtnMerge].Active {
		t.Error("bouton MERGE doit être actif après le déblocage")
	}
}

package actionbuttons

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
)

func TestButtonHoverState(t *testing.T) {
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
	m.SetHoveredButton(BtnMatch)
	states := m.ComputeStates()
	if !states[BtnMatch].Hovered {
		t.Error("MATCH doit être marqué survolé")
	}
	for _, id := range []ButtonID{BtnSkip, BtnEndTurn, BtnMerge} {
		if states[id].Hovered {
			t.Errorf("bouton %v ne doit pas être survolé", id)
		}
	}
	m.SetHoveredButton(-1)
	if states := m.ComputeStates(); states[BtnMatch].Hovered {
		t.Error("survol doit être effacé")
	}
}

func TestInactiveButtonNeverHovered(t *testing.T) {
	revealed := 0
	m := NewManager(
		func() int { return revealed },
		func() []string { return nil },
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
	m.SetHoveredButton(BtnMerge)
	if states := m.ComputeStates(); states[BtnMerge].Active || states[BtnMerge].Hovered {
		t.Error("un bouton inactif ne doit jamais être marqué survolé")
	}
}

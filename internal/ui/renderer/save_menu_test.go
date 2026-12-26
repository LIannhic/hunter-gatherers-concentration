package renderer

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
)

func TestSaveMenuSelectSlotDoesNotLaunchGame(t *testing.T) {
	m := NewSaveMenu()
	data := persistence.NewSaveData(2)
	data.Meta.VictoryCount = 3
	m.UpdateMetas([]persistence.Metadata{data.Meta})
	m.SetVisible(true)
	m.SetActiveSlot(1)

	sel := m.selectRects[1] // slot 2
	action := m.HandleClick(sel.X+10, sel.Y+10)
	if action.Type != ActionSelectSlot || action.Slot != 2 {
		t.Fatalf("ActionSelectSlot(2) attendue, eu %+v", action)
	}
	m.SetActiveSlot(action.Slot)
	if m.GetActiveSlot() != 2 {
		t.Errorf("slot actif = %d, attendu 2", m.GetActiveSlot())
	}
	if m.IsVisible() != true {
		t.Error("le menu doit rester ouvert (aucune partie lancée)")
	}
}

func TestSaveMenuWholeSlotFrameActivatesProfile(t *testing.T) {
	m := NewSaveMenu()
	m.UpdateMetas([]persistence.Metadata{})
	m.SetVisible(true)

	frame := m.slotRects[0]
	action := m.HandleClick(frame.X+20, frame.Y+20)
	if action.Type != ActionSelectSlot || action.Slot != 1 {
		t.Fatalf("clic sur tout le cadre doit activer le slot 1, eu %+v", action)
	}
}

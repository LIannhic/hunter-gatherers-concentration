package renderer

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
)

func TestSaveMenuLaunchButtonLoadsSelectedSlot(t *testing.T) {
	m := NewSaveMenu()
	data := persistence.NewSaveData(2)
	data.Meta.VictoryCount = 3
	m.UpdateMetas([]persistence.Metadata{data.Meta})
	m.SetVisible(true)
	m.SetActiveSlot(1)

	sel := m.selectRects[1] // slot 2
	action := m.HandleClick(sel.X+10, sel.Y+10)
	if action.Type != ActionLoad || action.Slot != 2 {
		t.Fatalf("ActionLoad(2) attendue depuis le bouton LANCER, eu %+v", action)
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

func TestSaveMenuLaunchEmptySlotRequestsNewGame(t *testing.T) {
	m := NewSaveMenu()
	m.UpdateMetas([]persistence.Metadata{})
	m.SetVisible(true)

	action := m.HandleClick(m.selectRects[1].X+10, m.selectRects[1].Y+10)
	if action.Type != ActionNew || action.Slot != 2 {
		t.Fatalf("lancement d'un emplacement vide doit demander sa création/difficulté, eu %+v", action)
	}
}

func TestSaveMenuBackButtonMatchesTutorialPosition(t *testing.T) {
	m := NewSaveMenu()
	m.SetVisible(true)

	want := Rect{X: 30, Y: 30, W: 120, H: 56}
	if m.backRect != want {
		t.Fatalf("backRect = %+v, attendu %+v", m.backRect, want)
	}
	cx, cy := m.backRect.X+m.backRect.W/2, m.backRect.Y+m.backRect.H/2
	if action := m.HandleClick(cx, cy); action.Type != ActionBack {
		t.Errorf("clic au centre du bouton Retour doit renvoyer ActionBack, eu %+v", action)
	}
	if action := m.HandleClick(295, 90); action.Type == ActionBack {
		t.Error("l'ancienne position du bouton Retour ne doit plus déclencher ActionBack")
	}
}

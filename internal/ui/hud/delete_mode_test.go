package hud

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
)

func newDeleteModeTestHUD(itemCount int) (*HUD, *domain.World) {
	w := domain.NewWorld()
	for i := 0; i < itemCount; i++ {
		if err := w.AddLootItem(player.NewDreamberryItem(0)); err != nil {
			panic(err)
		}
	}
	return NewHUD(w), w
}

func deleteButtonCenter() (int, int) {
	r := ui.DeleteLootButtonRect()
	return r.X + r.W/2, r.Y + r.H/2
}

func lootSlotCenter(idx int) (int, int) {
	rowH := ui.LootSlotSize + ui.LootSlotPadding
	col := idx % ui.LootSlotsPerRow
	row := idx / ui.LootSlotsPerRow
	x := int(ui.InventoryX) + ui.LootSlotBaseX + int(float64(col)*rowH+20)
	y := int(ui.InventoryY) + ui.LootSlotBaseY + int(float64(row)*rowH+20)
	return x, y
}

func TestDeleteMode_ButtonIsolatedFromInventorySlots(t *testing.T) {
	// Avec 12+ objets, le X recouvre géométriquement le slot n°11.
	h, w := newDeleteModeTestHUD(15)
	x, y := deleteButtonCenter()

	if !ui.IsDeleteLootButtonAt(x, y) {
		t.Fatal("le centre du X doit être reconnu comme bouton de suppression")
	}

	if !h.HandleClick(x, y) {
		t.Fatal("le clic sur le X doit être consommé")
	}
	if !h.IsDeleteMode() {
		t.Error("le mode suppression doit être activé")
	}
	if h.GetSelectedLootIndex() != -1 {
		t.Errorf("le X ne doit pas sélectionner un objet d'usage, eu %d", h.GetSelectedLootIndex())
	}
	if len(w.Player.Inventory.Items) != 15 {
		t.Errorf("aucun objet ne doit être supprimé à l'activation : %d", len(w.Player.Inventory.Items))
	}
}

func TestDeleteMode_SelectThenConfirm(t *testing.T) {
	h, w := newDeleteModeTestHUD(5)
	dx, dy := deleteButtonCenter()

	// Active le mode suppression.
	h.HandleClick(dx, dy)
	if !h.IsDeleteMode() {
		t.Fatal("mode suppression attendu")
	}

	// Sélectionne les objets 0 et 3 (bordure rouge, jamais d'usage).
	s0x, s0y := lootSlotCenter(0)
	s3x, s3y := lootSlotCenter(3)
	if !h.HandleClick(s0x, s0y) || !h.HandleClick(s3x, s3y) {
		t.Fatal("les clics sur les slots en mode suppression doivent être consommés")
	}
	if h.GetSelectedLootIndex() != -1 {
		t.Errorf("aucune sélection d'usage en mode suppression, eu %d", h.GetSelectedLootIndex())
	}
	sel := h.GetSelectedLoots()
	if !sel[0] || !sel[3] || len(sel) != 2 {
		t.Fatalf("sélection attendue {0,3}, eu %v", sel)
	}
	if len(w.Player.Inventory.Items) != 5 {
		t.Fatal("rien ne doit être supprimé avant la confirmation")
	}

	// 2e clic sur X : supprime uniquement la sélection et quitte le mode.
	h.HandleClick(dx, dy)
	if h.IsDeleteMode() {
		t.Error("le mode suppression doit être quitté après confirmation")
	}
	if len(w.Player.Inventory.Items) != 3 {
		t.Errorf("2 objets auraient dû être supprimés, restants %d", len(w.Player.Inventory.Items))
	}
}

func TestDeleteMode_NoDeleteAllAndCancel(t *testing.T) {
	h, w := newDeleteModeTestHUD(4)
	dx, dy := deleteButtonCenter()

	// X puis X sans sélection = annulation, aucun objet supprimé.
	h.HandleClick(dx, dy)
	if !h.IsDeleteMode() {
		t.Fatal("mode suppression attendu")
	}
	h.HandleClick(dx, dy)
	if h.IsDeleteMode() {
		t.Error("le 2e X sans sélection doit annuler le mode")
	}
	if len(w.Player.Inventory.Items) != 4 {
		t.Errorf("« supprimer tout » ne doit plus exister : restants %d", len(w.Player.Inventory.Items))
	}
}

func TestDeleteMode_NonDeletableItemsPreserved(t *testing.T) {
	h, w := newDeleteModeTestHUD(2)
	portal := player.NewPortablePortalItem(0)
	if err := w.AddLootItem(portal); err != nil {
		t.Fatal(err)
	}
	dx, dy := deleteButtonCenter()
	h.HandleClick(dx, dy)

	// Portal à l'index 2 : non sélectionnable en mode suppression.
	px, py := lootSlotCenter(2)
	h.HandleClick(px, py)
	if h.GetSelectedLoots()[2] {
		t.Error("un objet non supprimable ne doit pas pouvoir être sélectionné")
	}

	// Sélection de l'index 0 puis confirmation.
	s0x, s0y := lootSlotCenter(0)
	h.HandleClick(s0x, s0y)
	h.HandleClick(dx, dy)
	if len(w.Player.Inventory.Items) != 2 {
		t.Errorf("1 objet supprimable aurait dû être retiré, restants %d", len(w.Player.Inventory.Items))
	}
	if w.Player.Inventory.Items[1].SourceID != player.PortablePortalItemSourceID {
		t.Error("le portail portable doit être préservé")
	}
}

func TestDeleteMode_OutsideClickCancelsMode(t *testing.T) {
	h, w := newDeleteModeTestHUD(3)
	dx, dy := deleteButtonCenter()
	h.HandleClick(dx, dy)

	// Clic hors inventaire : consomme l'annulation sans rien supprimer.
	if !h.HandleClick(600, 300) {
		t.Error("le clic d'annulation doit être consommé")
	}
	if h.IsDeleteMode() {
		t.Error("mode suppression attendu fermé")
	}
	if len(w.Player.Inventory.Items) != 3 {
		t.Error("aucun objet ne doit être supprimé à l'annulation")
	}
}

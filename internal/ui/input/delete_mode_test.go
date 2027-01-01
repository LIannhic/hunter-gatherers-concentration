package input

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
)

func deleteTestWorld() *domain.World {
	w := domain.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "g"
	for i := 0; i < 15; i++ {
		_ = w.AddLootItem(player.NewDreamberryItem(0))
	}
	return w
}

func deleteButtonPoint() (int, int) {
	r := ui.DeleteLootButtonRect()
	return r.X + r.W/2, r.Y + r.H/2
}

func firstLootSlotPoint() (int, int) {
	rowH := ui.LootSlotSize + ui.LootSlotPadding
	return int(ui.InventoryX) + ui.LootSlotBaseX + int(rowH/2), int(ui.InventoryY) + ui.LootSlotBaseY + int(rowH/2)
}

func TestScreenToGrid_IsolatesDeleteButtonFromInventory(t *testing.T) {
	w := deleteTestWorld()
	r := renderer.NewBoardRenderer(assets.NewManager())

	// Un slot d'inventaire classique reste résolu.
	sx, sy := firstLootSlotPoint()
	pos, gridID, ok := r.ScreenToGrid(sx, sy, w)
	if !ok || gridID != board.InventoryGridID || pos.X != 0 || pos.Y != 0 {
		t.Fatalf("slot d'inventaire attendu (0,0), eu %v / %s / %v", pos, gridID, ok)
	}

	// Le X recouvre le slot n°11 mais ne doit jamais être résolu comme une case.
	dx, dy := deleteButtonPoint()
	if _, _, ok := r.ScreenToGrid(dx, dy, w); ok {
		t.Error("le bouton X ne doit pas être résolu comme un slot d'inventaire")
	}
}

func TestHandleLongPress_UsageVsDeleteMode(t *testing.T) {
	w := deleteTestWorld()
	r := renderer.NewBoardRenderer(assets.NewManager())
	h := NewHandler(w, domain.NewAssocEngine())
	h.SetRenderer(r)

	deleteMode := false
	tooltipCalls, deleteCalls := 0, 0
	h.IsDeleteMode = func() bool { return deleteMode }
	h.OnLongPressTooltip = func(x, y int) { tooltipCalls++ }
	h.OnLongPress = func(pos board.Position, gridID string) { deleteCalls++ }

	sx, sy := firstLootSlotPoint()

	// Mode utilisation : infobulle uniquement, pas de suppression.
	h.handleLongPressAt(sx, sy)
	if tooltipCalls != 1 || deleteCalls != 0 {
		t.Errorf("mode utilisation : tooltip=%d delete=%d, attendus 1/0", tooltipCalls, deleteCalls)
	}

	// Mode suppression : suppression directe, sans infobulle.
	deleteMode = true
	h.handleLongPressAt(sx, sy)
	if tooltipCalls != 1 || deleteCalls != 1 {
		t.Errorf("mode suppression : tooltip=%d delete=%d, attendus 1/1", tooltipCalls, deleteCalls)
	}

	// Appui long sur le X : neutralisé dans les deux modes.
	dx, dy := deleteButtonPoint()
	h.handleLongPressAt(dx, dy)
	deleteMode = false
	h.handleLongPressAt(dx, dy)
	if tooltipCalls != 1 || deleteCalls != 1 {
		t.Errorf("appui long sur X neutralisé attendu : tooltip=%d delete=%d", tooltipCalls, deleteCalls)
	}
}

func TestDeleteButtonRect_HitTestBounds(t *testing.T) {
	r := ui.DeleteLootButtonRect()
	dx, dy := deleteButtonPoint()
	if !ui.IsDeleteLootButtonAt(dx, dy) {
		t.Error("le centre du X doit être détecté")
	}
	if !ui.IsDeleteLootButtonAt(r.X, r.Y) || !ui.IsDeleteLootButtonAt(r.X+r.W-1, r.Y+r.H-1) {
		t.Error("les bords du X doivent être détectés")
	}
	if ui.IsDeleteLootButtonAt(r.X-2, r.Y) || ui.IsDeleteLootButtonAt(r.X+r.W+2, r.Y) {
		t.Error("la zone du X ne doit pas déborder horizontalement")
	}
}

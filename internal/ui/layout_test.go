package ui

import "testing"

func TestInventoryScrollBottomPaddingMakesLastLootFullyVisible(t *testing.T) {
	if LootViewportHeight != 331-InventoryFrameThickness {
		t.Errorf("viewport réduit de l'épaisseur du cadre (%d) attendu, eu %d", InventoryFrameThickness, LootViewportHeight)
	}
	if LootScrollBottomPadding != 53-InventoryFrameThickness {
		t.Errorf("padding de fin de liste attendu, eu %d", LootScrollBottomPadding)
	}

	const itemCount = 15 // inventaire plein : 5 lignes
	contentHeight := LootContentHeight(itemCount)
	maxScroll := LootMaxScroll(itemCount)
	paddingTop := contentHeight - maxScroll

	// Le padding vide occupe exactement le bas du viewport, sans rien dessiner :
	// le cadre reste visible à travers le buffer transparent.
	if paddingTop+LootScrollBottomPadding != float64(LootViewportHeight) {
		t.Errorf("le padding (%v + %d) doit atteindre le bas du viewport (%d)",
			paddingTop, LootScrollBottomPadding, LootViewportHeight)
	}

	// Dernière ligne : entièrement visible au-dessus du compteur / bouton X.
	rowH := LootSlotSize + LootSlotPadding
	rows := (itemCount + LootSlotsPerRow - 1) / LootSlotsPerRow
	lastRowBottom := float64(InventoryY+LootSlotBaseY) + float64(rows)*rowH - maxScroll
	buttonTop := float64(InventoryY + LootCounterRelativeY)
	if lastRowBottom > buttonTop {
		t.Errorf("la dernière ligne (%v) doit être entièrement au-dessus du compteur (%v)",
			lastRowBottom, buttonTop)
	}

	// Au repos (scroll = 0), le padding est hors du viewport : affichage d'origine.
	if contentHeight <= float64(LootViewportHeight) {
		t.Error("le padding ne doit pas être visible au repos")
	}
}

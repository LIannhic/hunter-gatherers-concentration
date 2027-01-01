package ui

// TileActionState représente l'état d'action d'une tuile pour le cadre coloré
type TileActionState int

const (
	TileActionNone        TileActionState = iota // Pas de cadre
	TileActionInteractive                        // Vert : action possible
	TileActionImpossible                         // Rouge : action impossible
	TileActionUnavailable                        // Orange : temporairement indisponible
)

// Layout constants for 1280x720 screen
const (
	ScreenWidth  = 1280
	ScreenHeight = 720
)

// LayoutRect décrit un rectangle du layout dans le repère logique réel de la fenêtre.
type LayoutRect struct {
	X, Y, W, H int
}

// HUDProtectedRects retourne les holders HUD à préserver des infobulles.
// Les coordonnées proviennent uniquement des constantes de layout/UI.
func HUDProtectedRects(padding int) []LayoutRect {
	rects := []LayoutRect{
		{PortraitX, PortraitY, int(PortraitW), int(PortraitH)},
		{InventoryX, InventoryY, int(InventoryW), int(InventoryH)},
		{GaugesX, GaugesY, GaugesW, GaugesH},
		{MinimapX, MinimapY, MinimapW, MinimapH},
	}
	for i := range rects {
		rects[i].X -= padding
		rects[i].Y -= padding
		rects[i].W += 2 * padding
		rects[i].H += 2 * padding
	}
	return rects
}

// Portrait Holder
const (
	PortraitX = 10
	PortraitY = 10
	PortraitW = 270
	PortraitH = 270

	MenuIconRelativeX = 10
	MenuIconRelativeY = 10
	MenuIconSize      = 40.0

	FullscreenIconRelativeX = 53.75
	FullscreenIconRelativeY = 0
	FullscreenIconSize      = 40.0
)

// Inventory Panel
const (
	InventoryX = 10
	InventoryY = 340
	InventoryW = 270
	InventoryH = 370

	LootSlotSize    = 87.5
	LootSlotPadding = 1.875
	LootSlotsPerRow = 3

	// Décalage des emplacements des butins (pas du cadre de l'inventaire) pour
	// laisser apparaître quelques pixels de marge à gauche et en haut.
	LootGridOffsetX = -4
	LootGridOffsetY = 0
	LootSlotBaseX   = 5 + LootGridOffsetX
	LootSlotBaseY   = 40 + LootGridOffsetY
	// Épaisseur du cadre d'inventaire réservée en bas pour le rendre visible.
	InventoryFrameThickness = 2
	// Viewport des butins réduit de l'épaisseur du cadre ; le défilement gagne
	// un padding de fin de liste (aucune bande dessinée) pour rendre la dernière
	// ligne entièrement visible au-dessus du compteur / bouton X.
	LootViewportHeight      = 331 - InventoryFrameThickness
	LootScrollBottomPadding = 53 - InventoryFrameThickness

	LootCounterRelativeX = 5
	LootCounterRelativeY = 321
	LootCounterSize      = 43.75

	DeleteLootRelativeX = 221
	DeleteLootRelativeY = 321
	DeleteLootSize      = 43.75
)

// LootContentHeight retourne la hauteur des lignes d'emplacements d'inventaire.
func LootContentHeight(itemCount int) float64 {
	rows := (itemCount + LootSlotsPerRow - 1) / LootSlotsPerRow
	return float64(rows) * (LootSlotSize + LootSlotPadding)
}

// LootMaxScroll retourne le défilement maximal : le padding de fin de liste
// (sans bande dessinée) permet à la dernière ligne de remonter entièrement
// au-dessus du compteur / bouton X, en laissant l'épaisseur du cadre visible.
func LootMaxScroll(itemCount int) float64 {
	maxScroll := LootContentHeight(itemCount) + LootScrollBottomPadding - float64(LootViewportHeight)
	if maxScroll < 0 {
		return 0
	}
	return maxScroll
}

// DeleteLootButtonRect retourne la zone tactile du bouton X de suppression
// dans le repère logique de l'écran (1280x720).
func DeleteLootButtonRect() LayoutRect {
	return LayoutRect{
		X: InventoryX + DeleteLootRelativeX,
		Y: InventoryY + DeleteLootRelativeY,
		W: 44, // arrondi supérieur de DeleteLootSize (43.75)
		H: 44,
	}
}

// IsDeleteLootButtonAt indique si un point (clic ou appui tactile) touche le X.
// Cette zone recouvre géométriquement la grille des slots d'inventaire : elle
// doit donc être testée avant toute conversion en index de slot.
func IsDeleteLootButtonAt(x, y int) bool {
	r := DeleteLootButtonRect()
	fx, fy := float64(x), float64(y)
	return fx >= float64(r.X) && fx <= float64(r.X)+DeleteLootSize &&
		fy >= float64(r.Y) && fy <= float64(r.Y)+DeleteLootSize
}

// Playmat
const (
	PlaymatX = 290
	PlaymatY = 10
	PlaymatW = 700
	PlaymatH = 700

	// Quake effect : le snapshot est plus grand pour éviter les espaces vides lors de la rotation
	QuakePadding    = 145
	QuakeRightExtra = 145
	QuakeSnapW      = PlaymatW + QuakePadding + (QuakePadding + QuakeRightExtra) // 1135
	QuakeSnapH      = PlaymatH + QuakePadding*2                                  // 990

	ActionButtonW = 219.67
	ActionButtonH = 39.17

	// Action buttons relative positions
	ActionBtn1X = 10
	ActionBtn1Y = 10
	ActionBtn2X = 470
	ActionBtn2Y = 10
	ActionBtn3X = 10
	ActionBtn3Y = 651
	ActionBtn4X = 470
	ActionBtn4Y = 651

	ButtonTextRelativeX = 10
	ButtonTextRelativeY = 8.65
	ButtonTextW         = 165.5
	ButtonTextH         = 21.88

	ButtonIconRelativeX     = 180.5
	ButtonIconLeftRelativeX = 10
	ButtonIconRelativeY     = 5
	ButtonIconSize          = 29.17

	// Exits
	ExitNorthX = 262.5
	ExitNorthY = 0
	ExitNorthW = 175
	ExitNorthH = 87.5

	ExitEastX = 612.5
	ExitEastY = 262.5
	ExitEastW = 87.5
	ExitEastH = 175

	ExitSouthX = 262.5
	ExitSouthY = 612.5
	ExitSouthW = 175
	ExitSouthH = 87.5

	ExitWestX = 0
	ExitWestY = 262.5
	ExitWestW = 87.5
	ExitWestH = 175

	// Board
	BoardRelativeX = 87.5
	BoardRelativeY = 87.5
	BoardW         = 525
	BoardH         = 525

	TileSize = 87.5

	// Flip animation characteristics
	FaceSize      = 80.0
	FlipThickness = 4.0
)

// Combo Zone (above gauges)
const (
	ComboZoneX    = 1000
	ComboZoneY    = 10
	ComboZoneW    = 270
	ComboZoneH    = 40
	ComboTextOffY = 4 // décalage texte vers le bas dans la zone
)

// Gauges Holder
const (
	GaugesX = 1000
	GaugesY = 60
	GaugesW = 270
	GaugesH = 320

	GaugeW = 76.67
	GaugeH = 300

	HealthGaugeRelativeX = 10
	HealthGaugeRelativeY = 10

	ManaGaugeRelativeX = 97.65
	ManaGaugeRelativeY = 10

	SanityGaugeRelativeX = 183.32
	SanityGaugeRelativeY = 10
)

// Message Boxes
const (
	MessageBoxXLeft  = 10
	MessageBoxYLeft  = 290
	MessageBoxWLeft  = 270
	MessageBoxHLeft  = 40
	MessageBoxXRight = 1000
	MessageBoxYRight = 390
	MessageBoxWRight = 270
	MessageBoxHRight = 40
)

// Minimap
const (
	MinimapX = 1000
	MinimapY = 440
	MinimapW = 270
	MinimapH = 270
)

package input

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestResolveReleasePosition_JustReleasedTouch(t *testing.T) {
	h := &Handler{}
	pos := func(id ebiten.TouchID) (int, int) { return 400, 300 }

	// Sur simulation tactile, le curseur peut rester à (0,0) au relâchement :
	// la position du touch just-relâché doit primer.
	x, y := h.resolveReleasePosition(
		[]ebiten.TouchID{1}, nil, 0, 0,
		pos,
		func(ebiten.TouchID) (int, int) { return 0, 0 },
	)
	if x != 400 || y != 300 {
		t.Fatalf("position attendue (400,300), eu (%d,%d)", x, y)
	}
}

func TestResolveReleasePosition_FallbackToTrackedGesture(t *testing.T) {
	h := &Handler{
		hasPointerPosition: true,
		touchLastScreenX:   350,
		touchLastScreenY:   250,
	}
	invalid := func(ebiten.TouchID) (int, int) { return -1, -1 }

	for _, cursor := range []struct{ X, Y int }{{-1, -1}, {0, 0}} {
		x, y := h.resolveReleasePosition(nil, nil, cursor.X, cursor.Y, invalid, invalid)
		if x != 350 || y != 250 {
			t.Errorf("curseur %v : repli attendu (350,250), eu (%d,%d)", cursor, x, y)
		}
	}
}

func TestResolveReleasePosition_DesktopCursor(t *testing.T) {
	h := &Handler{}
	invalid := func(ebiten.TouchID) (int, int) { return -1, -1 }
	x, y := h.resolveReleasePosition(nil, nil, 500, 400, invalid, invalid)
	if x != 500 || y != 400 {
		t.Fatalf("curseur desktop attendu (500,400), eu (%d,%d)", x, y)
	}
}

func TestResolveReleasePosition_InvalidReleasedTouchFallsBack(t *testing.T) {
	h := &Handler{
		hasPointerPosition: true,
		touchLastScreenX:   210,
		touchLastScreenY:   180,
	}
	invalid := func(ebiten.TouchID) (int, int) { return -1, -1 }
	x, y := h.resolveReleasePosition([]ebiten.TouchID{1}, nil, 0, 0, invalid, invalid)
	if x != 210 || y != 180 {
		t.Fatalf("repli sur geste attendu (210,180), eu (%d,%d)", x, y)
	}
}

func TestExecutePrimaryActionAt_FlipsTileAtResolvedTouchPosition(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "g"
	pos := entity.Position{X: 2, Y: 2}
	if _, err := w.SpawnResource("g", "dreamberry", pos); err != nil {
		t.Fatal(err)
	}

	r := renderer.NewBoardRenderer(assets.NewManager())
	h := NewHandler(w, domain.NewAssocEngine())
	h.SetRenderer(r)

	grid, _ := w.GetGrid("g")
	cx, cy := r.GetTileCenter(pos, grid)
	if err := h.executePrimaryActionAt(int(cx), int(cy)); err != nil {
		t.Fatal(err)
	}
	if len(h.revealedEntities) != 1 {
		t.Fatalf("la tuile devait être révélée par le tap, révélées=%d", len(h.revealedEntities))
	}
}

func TestHandleRelease_NoTrackedGestureAtOriginDoesNothing(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "g"
	_, _ = w.SpawnResource("g", "dreamberry", entity.Position{X: 2, Y: 2})

	r := renderer.NewBoardRenderer(assets.NewManager())
	h := NewHandler(w, domain.NewAssocEngine())
	h.SetRenderer(r)
	h.hasPointerPosition = false
	h.touchLastScreenX, h.touchLastScreenY = 0, 0

	// Sans geste suivi et avec un curseur à (0,0), aucun tap fantôme ne doit partir.
	if err := h.handleRelease(); err != nil {
		t.Fatal(err)
	}
	if len(h.revealedEntities) != 0 {
		t.Errorf("action fantôme détectée : %d tuiles révélées", len(h.revealedEntities))
	}
}

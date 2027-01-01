package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/hud"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/input"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/tooltip"
)

func TestExitPlateTooltipResolvedInPlaying(t *testing.T) {
	w := domain.NewWorld()
	start := w.CreateGrid("start", 6, 6, board.BiomeDefault)
	other := w.CreateGrid("other", 4, 4, board.BiomeForest)
	plane := board.NewDreamPlane("plane")
	plane.AddZone(start)
	plane.AddZone(other)
	plane.Connect("start", "other", board.East)
	w.DreamPlane = plane
	w.CurrentGridID = "start"
	start.ObjectivePairTarget = 0

	app := &Application{
		World:           w,
		Renderer:        renderer.NewBoardRenderer(assets.NewManager()),
		HUD:             hud.NewHUD(w),
		SaveMenu:        renderer.NewSaveMenu(),
		Input:           input.NewHandler(w, domain.NewAssocEngine()),
		TooltipProvider: tooltip.NewProvider(),
		State:           domain.StatePlaying,
	}

	// Coordonnées entières à l'intérieur du plateau Est (px 620, py 270).
	x := ui.PlaymatX + 620
	y := ui.PlaymatY + 270
	target, content := app.resolveTooltip(x, y)
	if target.Kind != tooltip.KindExit || target.ID != "east" {
		t.Fatalf("cible plateau Est attendue, eu %+v", target)
	}
	if content.Empty || content.Title != i18n.T("tooltip.exit.title", i18n.T("tooltip.exit.east")) {
		t.Errorf("infobulle du plateau Est attendue : %+v", content)
	}
	if len(content.Lines) != 1 || content.Lines[0].Text != i18n.T("tooltip.exit.closed") {
		t.Errorf("état fermé attendu : %+v", content.Lines)
	}
}

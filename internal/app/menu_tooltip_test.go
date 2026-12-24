package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/hud"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/input"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/tooltip"
)

func TestMenuTooltipHiddenUntilTitleButtonsRevealed(t *testing.T) {
	w := domain.NewWorld()
	ts := renderer.NewTitleScreen()
	ts.SetAssetsManager(assets.NewManager())
	app := &Application{
		World:           w,
		State:           domain.StateMenu,
		TitleScreen:     ts,
		SaveMenu:        renderer.NewSaveMenu(),
		HUD:             hud.NewHUD(w),
		Input:           input.NewHandler(w, domain.NewAssocEngine()),
		TooltipProvider: tooltip.NewProvider(),
	}

	// Premier lancement : boutons à 0% d'opacité, aucune infobulle.
	if key := ts.ButtonAt(640, 325); key != "" {
		t.Fatalf("bouton titre actif avant révélation : %q", key)
	}
	if _, content := app.resolveTooltip(640, 325); !content.Empty {
		t.Errorf("infobulle de bouton titre interdite avant 100%% de visibilité : %+v", content)
	}

	// Après les 4 flips (config révélée), l'infobulle du bouton ADVENTURE apparaît.
	ts.SetButtonsRevealed(true)
	if _, content := app.resolveTooltip(640, 325); content.Empty ||
		content.Title != i18n.T("tooltip.menu.start.title") {
		t.Errorf("infobulle du bouton start attendue après révélation : %+v", content)
	}
}

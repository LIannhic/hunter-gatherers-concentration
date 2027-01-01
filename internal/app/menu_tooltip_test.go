package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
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
	if key := ts.ButtonAt(640, 345); key != "" {
		t.Fatalf("bouton titre actif avant révélation : %q", key)
	}
	if _, content := app.resolveTooltip(640, 345); !content.Empty {
		t.Errorf("infobulle de bouton titre interdite avant 100%% de visibilité : %+v", content)
	}

	// Après les 4 flips (config révélée), l'infobulle du bouton ADVENTURE apparaît.
	ts.SetButtonsRevealed(true)
	if _, content := app.resolveTooltip(640, 345); content.Empty ||
		content.Title != i18n.T("tooltip.menu.start.title") {
		t.Errorf("infobulle du bouton start attendue après révélation : %+v", content)
	}

	// Infobulle F/W disponible sur l'écran titre.
	fx, fy, _, _ := ui.FullscreenButtonBounds()
	if _, content := app.resolveTooltip(fx+5, fy+5); content.Empty ||
		content.Title != i18n.T("tooltip.menu.fullscreen.title") {
		t.Errorf("infobulle F/W attendue sur l'écran titre : %+v", content)
	}

	// Fenêtre de langue ouverte : plus aucune infobulle sur l'écran titre.
	ts.HandleClick(1120, 640)
	if !ts.LanguageWindowOpen() {
		t.Fatal("la fenêtre de langue devrait être ouverte")
	}
	for _, pt := range [][2]int{{640, 345}, {fx + 5, fy + 5}} {
		if _, content := app.resolveTooltip(pt[0], pt[1]); !content.Empty {
			t.Errorf("infobulle interdite pendant la fenêtre de langue en (%d,%d) : %+v", pt[0], pt[1], content)
		}
	}
}

func TestFullscreenTooltipOnTutorialAndProfiles(t *testing.T) {
	w := domain.NewWorld()
	app := &Application{
		World:           w,
		TitleScreen:     renderer.NewTitleScreen(),
		SaveMenu:        renderer.NewSaveMenu(),
		HUD:             hud.NewHUD(w),
		Input:           input.NewHandler(w, domain.NewAssocEngine()),
		TooltipProvider: tooltip.NewProvider(),
	}
	fx, fy, _, _ := ui.FullscreenButtonBounds()

	app.State = domain.StateTutorial
	if _, content := app.resolveTooltip(fx+5, fy+5); content.Empty ||
		content.Title != i18n.T("tooltip.menu.fullscreen.title") {
		t.Errorf("infobulle F/W attendue en tutoriel : %+v", content)
	}

	app.State = domain.StateMenu
	app.SaveMenu.SetVisible(true)
	if _, content := app.resolveTooltip(fx+5, fy+5); content.Empty ||
		content.Title != i18n.T("tooltip.menu.fullscreen.title") {
		t.Errorf("infobulle F/W attendue sur l'écran Profils : %+v", content)
	}
}

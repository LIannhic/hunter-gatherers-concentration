package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/hud"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/input"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
)

// TestTitleScreenHoverFullTiltInMenu vérifie que l'ordre réel des Update du menu
// (Input.UpdatePointer puis TitleScreen.Update) laisse l'inclinaison 3D atteindre
// sa pleine amplitude, exactement comme la tuile du tutoriel.
func TestTitleScreenHoverFullTiltInMenu(t *testing.T) {
	am := assets.NewManager()
	w := domain.NewWorld()
	br := renderer.NewBoardRenderer(am)
	ts := renderer.NewTitleScreen()
	ts.SelectRandomTile(am)

	app := &Application{
		World:       w,
		Assets:      am,
		Renderer:    br,
		TitleScreen: ts,
		SaveMenu:    renderer.NewSaveMenu(),
		HUD:         hud.NewHUD(w),
		Input:       input.NewHandler(w, domain.NewAssocEngine()),
	}
	app.Input.SetRenderer(br)
	app.SetState(domain.StateMenu)

	rect := ts.GetTileRect()
	for i := 0; i < 15; i++ {
		// Ordre réel de updateMenu() : UpdatePointer avant TitleScreen.Update.
		if err := app.Input.UpdatePointer(); err != nil {
			t.Fatal(err)
		}
		ts.Update(rect.X+10, rect.Y+10, br)
	}
	if got := br.GetHoverProgress("title_screen_tile"); got != 1.0 {
		t.Fatalf("Progression du survol attendue 1.0 (comme en tutoriel), obtenue %v", got)
	}

	// Départ du curseur : TitleScreen.Update doit ramener la progression à 0.
	for i := 0; i < 15; i++ {
		if err := app.Input.UpdatePointer(); err != nil {
			t.Fatal(err)
		}
		ts.Update(5, 5, br)
	}
	if got := br.GetHoverProgress("title_screen_tile"); got != 0 {
		t.Errorf("Progression attendue 0 après départ du curseur, obtenue %v", got)
	}

	// En jeu, le decay piloté par Input reprend normalement.
	app.SetState(domain.StatePlaying)
	br.NotifyHover("title_screen_tile", entity.FlipTopLeft)
	for i := 0; i < 15; i++ {
		if err := app.Input.UpdatePointer(); err != nil {
			t.Fatal(err)
		}
	}
	if got := br.GetHoverProgress("title_screen_tile"); got != 0 {
		t.Errorf("En jeu, le decay plateau doit ramener la progression à 0, obtenue %v", got)
	}
}

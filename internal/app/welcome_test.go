package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/hud"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/input"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
)

type memoryConfigStore struct {
	saved int
	cfg   *persistence.UserConfig
}

func (s *memoryConfigStore) Load() (*persistence.UserConfig, error) { return s.cfg, nil }
func (s *memoryConfigStore) Save(cfg *persistence.UserConfig) error {
	s.saved++
	c := *cfg
	s.cfg = &c
	return nil
}

func TestFirstGameShowsWelcomeOnce(t *testing.T) {
	w := domain.NewWorld()
	store := &memoryConfigStore{}
	app := &Application{
		World:       w,
		Engine:      domain.NewEngine(w),
		HUD:         hud.NewHUD(w),
		SaveMenu:    renderer.NewSaveMenu(),
		Input:       input.NewHandler(w, domain.NewAssocEngine()),
		UserConfig:  &persistence.UserConfig{},
		ConfigStore: store,
	}

	app.StartGame()
	if !app.HUD.IsModalOpen() {
		t.Error("la fenêtre de bienvenue doit s'ouvrir à la première partie")
	}
	if store.saved != 1 || !app.UserConfig.WelcomeShown {
		t.Errorf("le drapeau WelcomeShown doit être persisté : saved=%d shown=%v", store.saved, app.UserConfig.WelcomeShown)
	}

	app.HUD.CloseAllModals()
	app.StartGame()
	if app.HUD.IsModalOpen() {
		t.Error("la fenêtre de bienvenue ne doit plus s'ouvrir aux parties suivantes")
	}
	if store.saved != 1 {
		t.Errorf("aucune écriture de config supplémentaire attendue, eu %d", store.saved)
	}
}

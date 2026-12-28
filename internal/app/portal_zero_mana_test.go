package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/input"
)

func TestAutoDeployPortablePortalOnZeroManaAdventure(t *testing.T) {
	w := system.NewWorld()
	w.CreateGrid("zone_1", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "zone_1"

	// Une entité dans la première zone 3x3 : le déploiement doit éviter cette
	// zone et choisir une zone vide (0 dégât, 0 taxe butin).
	if _, err := w.SpawnResource("zone_1", "dreamberry", entity.Position{X: 0, Y: 0}); err != nil {
		t.Fatal(err)
	}
	_ = w.AddLootItem(player.NewPortablePortalItem(0))
	_ = w.AddLootItem(player.NewDreamberryItem(0))
	_ = w.AddLootItem(player.NewEchoCrystalItem(0))

	w.Player.Stats.Mana = 0
	initialHealth := w.Player.Stats.Health

	app := &Application{
		World: w,
		Input: input.NewHandler(w, domain.NewAssocEngine()),
	}

	app.autoDeployPortablePortalOnZeroMana()

	if w.HasPortablePortal() {
		t.Error("le portail portable aurait dû être consommé automatiquement")
	}
	if !app.Input.IsVictoryTimerActive() {
		t.Error("le timer d'extraction (Fuite) doit être lancé")
	}
	if w.Player.Stats.Health != initialHealth {
		t.Errorf("aucun dégât attendu sur une zone vide, vie %d -> %d", initialHealth, w.Player.Stats.Health)
	}
	if got := w.Player.Inventory.GetTotalItems(); got != 2 {
		t.Errorf("seul le portail consommé doit être retiré (2 items), eu %d", got)
	}

	// Idempotence : sans portail en inventaire, rien ne se passe.
	app.autoDeployPortablePortalOnZeroMana()
	if got := w.Player.Inventory.GetTotalItems(); got != 2 {
		t.Errorf("un second appel ne doit rien modifier, eu %d items", got)
	}
}

func TestAutoDeployPortablePortalOnZeroManaIgnoredInArcade(t *testing.T) {
	w := system.NewWorld()
	w.CreateGrid("zone_arcade", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "zone_arcade"
	w.IsArcade = true
	_ = w.AddLootItem(player.NewPortablePortalItem(0))
	w.Player.Stats.Mana = 0

	app := &Application{
		World: w,
		Input: input.NewHandler(w, domain.NewAssocEngine()),
	}
	app.autoDeployPortablePortalOnZeroMana()

	if !w.HasPortablePortal() || app.Input.IsVictoryTimerActive() {
		t.Error("en Arcade, la mana à zéro déclenche Game Over et non le portail portable")
	}
}

package usecase

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
)

func newDiscardTrapSetup(t *testing.T) (*system.World, entity.Entity, board.Position) {
	t.Helper()
	w := system.NewWorld()
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.CurrentGridID = "g"
	pos := board.Position{X: 1, Y: 1}
	trap, err := w.SpawnTrap("g", pos)
	if err != nil {
		t.Fatal(err)
	}
	trap.SetState(entity.Revealed)
	return w, trap, pos
}

func TestDiscardTrapCommand_CostAndRemoval(t *testing.T) {
	w, trap, pos := newDiscardTrapSetup(t)
	initialMana, initialSanity := w.Player.Stats.Mana, w.Player.Stats.Sanity
	called := false

	cmd := &DiscardTrapCommand{
		World:     w,
		GridID:    "g",
		Position:  pos,
		OnSuccess: func() { called = true },
	}
	if !cmd.CanExecute() {
		t.Fatal("le retrait d'un piège révélé avec assez de ressources doit être possible")
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := w.Player.Stats.Mana; got != initialMana-3 {
		t.Errorf("mana = %d, attendu %d", got, initialMana-3)
	}
	if got := w.Player.Stats.Sanity; got != initialSanity-1 {
		t.Errorf("sanité = %d, attendu %d", got, initialSanity-1)
	}
	if _, ok := w.Entities.Get(trap.GetID()); ok {
		t.Error("le piège doit être retiré de l'inventaire d'entités")
	}
	if !called {
		t.Error("OnSuccess doit être appelé")
	}
}

func TestDiscardTrapResetsCombo(t *testing.T) {
	w, _, p1 := newDiscardTrapSetup(t)
	e := system.NewEngine(w)
	w.IsArcade = true
	e.IncreaseComboCheat()
	if e.ComboCount() != 1 {
		t.Fatal("combo 1 attendu avant TAKE OFF")
	}

	trapMatches := 0
	w.EventBus.SubscribeFunc("tile_matched", func(ev domain.Event) {
		trapMatches++
	})

	if err := (&DiscardTrapCommand{World: w, GridID: "g", Position: p1}).Execute(); err != nil {
		t.Fatal(err)
	}
	if e.ComboCount() != 0 {
		t.Errorf("TAKE OFF doit réinitialiser le combo, eu %d", e.ComboCount())
	}
	if trapMatches != 0 {
		t.Errorf("TAKE OFF ne doit pas publier de TileMatched, eu %d", trapMatches)
	}
}

func TestDiscardTrapCommand_RefusesInsufficientResourcesOrHiddenTrap(t *testing.T) {
	w, trap, pos := newDiscardTrapSetup(t)
	cmd := &DiscardTrapCommand{World: w, GridID: "g", Position: pos}

	w.Player.Stats.Mana = 2
	if cmd.CanExecute() {
		t.Error("retrait refusé sous 3 mana")
	}
	w.Player.Stats.Mana = 3
	w.Player.Stats.Sanity = 0
	if cmd.CanExecute() {
		t.Error("retrait refusé sans sanité")
	}
	w.Player.Stats.Sanity = 1
	trap.SetState(entity.Hidden)
	if cmd.CanExecute() {
		t.Error("retrait refusé sur un piège caché")
	}
}

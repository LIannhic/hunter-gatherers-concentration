package system

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
)

func TestFacingComponentLifecycleAndSync(t *testing.T) {
	w := NewWorld()
	// BiomeDefault = SlopeFlat sur toutes les parcelles.
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.CurrentGridID = "g"

	p1 := board.Position{X: 0, Y: 0}
	p2 := board.Position{X: 1, Y: 0}
	p3 := board.Position{X: 2, Y: 0}

	r, err := w.SpawnResource("g", "dreamberry", p1)
	if err != nil {
		t.Fatal(err)
	}
	c, err := w.SpawnCreature("g", "lumifly", p2)
	if err != nil {
		t.Fatal(err)
	}
	trap, err := w.SpawnTrap("g", entity.Position{X: 0, Y: 1})
	if err != nil {
		t.Fatal(err)
	}
	grid, _ := w.GetGrid("g")
	grid.Plots[p3].StructureID = "start_portal"
	structure, err := w.SpawnStructure("g", "start_portal", entity.Position{X: p3.X, Y: p3.Y})
	if err != nil {
		t.Fatal(err)
	}
	loot := &player.LootItem{Name: "dreamberry", SourceID: "dreamberry", OriginalType: entity.TypeResource}
	if err := w.AddLootItem(loot); err != nil {
		t.Fatal(err)
	}

	all := []entity.Entity{r, c, trap, structure, loot}
	for _, e := range all {
		comp, ok := w.Components.Get(string(e.GetID()), "facing")
		if !ok {
			t.Fatalf("composant facing manquant pour %v", e.GetType())
		}
		f, ok := comp.(*component.Facing)
		if !ok {
			t.Fatalf("composant facing de type inattendu : %T", comp)
		}
		vo := e.GetFacing()
		if f.Transform != vo.Transform() || f.FlatFlipParity != vo.FlatFlipParity() || f.AltSide != vo.AltSide() {
			t.Errorf("désynchronisation composant/façade pour %v : (%v,%t,%t) vs %+v",
				e.GetType(), f.Transform, f.FlatFlipParity, f.AltSide, vo)
		}
	}

	// Revealed -> Hidden sur SlopeFlat : FlatFlipParity bascule ; puis RevealTile
	// (Hidden -> Revealed) la conserve. FacingSystem garde les deux vues alignées.
	r.SetState(entity.Revealed)
	r.SetFacing(entity.NewFacing(entity.TransRot90, false))
	if _, err := w.FlipTile("g", p1, entity.FlipCenter, "system_hide"); err != nil {
		t.Fatal(err)
	}
	assertFacingSynced(t, w, r)
	if !r.GetFacing().FlatFlipParity() || !r.IsMirrored() {
		t.Error("la transition révélé->caché sur SlopeFlat doit inverser FlatFlipParity")
	}
	if _, err := w.RevealTile("g", p1, entity.FlipLeft, "player_action"); err != nil {
		t.Fatal(err)
	}
	assertFacingSynced(t, w, r)
	if !r.GetFacing().FlatFlipParity() {
		t.Error("RevealTile sur SlopeFlat ne doit pas inverser FlatFlipParity")
	}
	if !r.IsMirrored() {
		t.Error("RevealTile doit conserver AltSide malgré le changement de géométrie")
	}

	// Rotation du plateau (+90°) : composant et façade synchronisés.
	w.Facing().Set(c, w.Facing().Get(c).WithRotation(entity.TransRot90))
	assertFacingSynced(t, w, c)

	// Suppression : aucun composant orphelin.
	w.RemoveEntity(r.GetID())
	if w.Components.Has(string(r.GetID()), "facing") {
		t.Error("le composant facing doit être supprimé avec l'entité")
	}
	if _, ok := w.Entities.Get(r.GetID()); ok {
		t.Error("l'entité doit être supprimée du manager")
	}
}

func assertFacingSynced(t *testing.T, w *World, e entity.Entity) {
	t.Helper()
	comp, ok := w.Components.Get(string(e.GetID()), "facing")
	if !ok {
		t.Fatal("composant facing absent")
	}
	f := comp.(*component.Facing)
	vo := e.GetFacing()
	if f.Transform != vo.Transform() || f.FlatFlipParity != vo.FlatFlipParity() || f.AltSide != vo.AltSide() {
		t.Errorf("désynchronisation : composant (%v,%t,%t) vs façade %+v",
			f.Transform, f.FlatFlipParity, f.AltSide, vo)
	}
	if vo.IsMirrored() != vo.AltSide() {
		t.Error("IsMirrored doit refléter AltSide")
	}
}

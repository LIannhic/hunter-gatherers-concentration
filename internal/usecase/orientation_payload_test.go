package usecase

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
)

func TestMatchTilesCarriesOrientationsBeforeRemoval(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.CurrentGridID = "g"

	p1 := board.Position{X: 0, Y: 0}
	p2 := board.Position{X: 1, Y: 0}
	r1, err := w.SpawnResource("g", "dreamberry", p1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := w.SpawnResource("g", "dreamberry", p2)
	if err != nil {
		t.Fatal(err)
	}
	r1.SetState(entity.Revealed)
	r2.SetState(entity.Revealed)
	r1.SetOrientation(entity.DirNorth)
	r2.SetOrientation(entity.DirSouth)

	var got1, got2 entity.Direction
	var m1, m2 bool
	var removedAtDispatch bool
	var seen bool
	w.EventBus.SubscribeFunc(event.TileMatched, func(e event.Event) {
		seen = true
		got1, _ = e.Payload["orientation"].(entity.Direction)
		got2, _ = e.Payload["other_orientation"].(entity.Direction)
		m1, _ = e.Payload["mirrored"].(bool)
		m2, _ = e.Payload["other_mirrored"].(bool)
		_, ok1 := w.Entities.Get(r1.GetID())
		_, ok2 := w.Entities.Get(r2.GetID())
		removedAtDispatch = !ok1 && !ok2
	})

	cmd := &MatchTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g",
		Pos1:      p1,
		Pos2:      p2,
		EntityID1: string(r1.GetID()),
		EntityID2: string(r2.GetID()),
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !seen {
		t.Fatal("TileMatched non publié")
	}
	if got1 != entity.DirNorth || got2 != entity.DirSouth {
		t.Errorf("orientations = (%v,%v), attendu (North,South)", got1, got2)
	}
	if m1 || m2 {
		t.Errorf("parités miroir = (%t,%t), attendu (false,false)", m1, m2)
	}
	if !removedAtDispatch {
		t.Error("les orientations doivent être capturées avant RemoveEntity")
	}
}

func TestMergeTilesCarriesOrientationsBeforeRemoval(t *testing.T) {
	w := domain.NewWorld()
	w.WorldsCleared = 3 // fusion débloquée
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.CurrentGridID = "g"

	p1 := board.Position{X: 0, Y: 0}
	p2 := board.Position{X: 1, Y: 0}
	c1, err := w.SpawnCreature("g", "lumifly", p1)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := w.SpawnCreature("g", "lumifly", p2)
	if err != nil {
		t.Fatal(err)
	}
	c1.SetState(entity.Revealed)
	c2.SetState(entity.Revealed)
	c1.SetOrientation(entity.DirEast)
	c2.SetOrientation(entity.DirWest)

	var got1, got2 entity.Direction
	var m1, m2 bool
	var removedAtDispatch bool
	var seen bool
	w.EventBus.SubscribeFunc(event.TileMerged, func(e event.Event) {
		seen = true
		got1, _ = e.Payload["orientation"].(entity.Direction)
		got2, _ = e.Payload["other_orientation"].(entity.Direction)
		m1, _ = e.Payload["mirrored"].(bool)
		m2, _ = e.Payload["other_mirrored"].(bool)
		_, ok2 := w.Entities.Get(c2.GetID())
		removedAtDispatch = !ok2
	})

	cmd := &MergeTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g",
		Pos1:      p1,
		Pos2:      p2,
		EntityID1: string(c1.GetID()),
		EntityID2: string(c2.GetID()),
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !seen {
		t.Fatal("TileMerged non publié")
	}
	if got1 != entity.DirEast || got2 != entity.DirWest {
		t.Errorf("orientations = (%v,%v), attendu (East,West)", got1, got2)
	}
	if m1 || m2 {
		t.Errorf("parités miroir = (%t,%t), attendu (false,false)", m1, m2)
	}
	if !removedAtDispatch {
		t.Error("les orientations doivent être capturées avant RemoveEntity(e2)")
	}
}

func TestMatchTilesCapturesMirroredParity(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 4, 4, board.BiomeDefault) // SlopeFlat sur toutes les parcelles
	w.CurrentGridID = "g"

	p1 := board.Position{X: 0, Y: 0}
	p2 := board.Position{X: 1, Y: 0}
	r1, err := w.SpawnResource("g", "dreamberry", p1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := w.SpawnResource("g", "dreamberry", p2)
	if err != nil {
		t.Fatal(err)
	}
	// Une transition Revealed -> Hidden sur parcelle plate (FlipCenter) bascule
	// FlatFlipParity de r1 (false -> true) sans réflexion géométrique.
	r1.SetState(entity.Revealed)
	r1.SetOrientation(entity.DirNorth)
	if _, err := w.FlipTile("g", p1, entity.FlipCenter, "system_hide"); err != nil {
		t.Fatal(err)
	}
	// RevealTile sur SlopeFlat conserve FlatFlipParity=true tout en révélant r1.
	if _, err := w.RevealTile("g", p1, entity.FlipCenter, "player_action"); err != nil {
		t.Fatal(err)
	}
	r2.SetState(entity.Revealed) // pas de flip : parité effective false
	r2.SetOrientation(entity.DirNorth)

	var m1, m2 bool
	var s1, s2 entity.FacingSnapshot
	w.EventBus.SubscribeFunc(event.TileMatched, func(e event.Event) {
		m1, _ = e.Payload["mirrored"].(bool)
		m2, _ = e.Payload["other_mirrored"].(bool)
		s1, _ = e.Payload["facing"].(entity.FacingSnapshot)
		s2, _ = e.Payload["other_facing"].(entity.FacingSnapshot)
	})

	cmd := &MatchTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g",
		Pos1:      p1,
		Pos2:      p2,
		EntityID1: string(r1.GetID()),
		EntityID2: string(r2.GetID()),
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !m1 || m2 {
		t.Errorf("parités miroir = (%t,%t), attendu (true,false)", m1, m2)
	}
	if !s1.Mirrored || s2.Mirrored || s1.Orientation != entity.DirNorth || s2.Orientation != entity.DirNorth {
		t.Errorf("snapshots = (%+v,%+v), attendu parités (true,false) et caps North/North", s1, s2)
	}
}

func TestMatchStonewardenUsesCardinalD4OrientationAndNoFalseSynergy(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.CurrentGridID = "g"

	p1 := board.Position{X: 0, Y: 0}
	p2 := board.Position{X: 1, Y: 0}
	c1, err := w.SpawnCreature("g", "stonewarden", p1)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := w.SpawnCreature("g", "stonewarden", p2)
	if err != nil {
		t.Fatal(err)
	}
	c1.SetState(entity.Revealed)
	c2.SetState(entity.Revealed)

	var got1, got2 entity.Direction
	var assocTypes []string
	w.EventBus.SubscribeFunc(event.TileMatched, func(e event.Event) {
		got1, _ = e.Payload["orientation"].(entity.Direction)
		got2, _ = e.Payload["other_orientation"].(entity.Direction)
		assocTypes, _ = e.Payload["assoc_types"].([]string)
	})

	cmd := &MatchTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g",
		Pos1:      p1,
		Pos2:      p2,
		EntityID1: string(c1.GetID()),
		EntityID2: string(c2.GetID()),
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got1 != entity.DirNorth || got2 != entity.DirNorth {
		t.Errorf("Stonewarden orientations = (%v, %v), attendu (North, North)", got1, got2)
	}
	if len(assocTypes) != 1 || assocTypes[0] != "creature_capture" {
		t.Errorf("assoc_types = %v, attendu [creature_capture] sans faux bonus orientation", assocTypes)
	}
}

package usecase

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/creature"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

func newTestWorldWithAdjacentZone(t *testing.T) *domain.World {
	t.Helper()

	gen := board.NewLayoutGenerator()
	plane := gen.GenerateDreamPlane("plane_test", meta.LevelNormal, 0, 1)

	w := domain.NewWorld()
	w.DreamPlane = plane
	w.CurrentGridID = plane.StartZoneID

	startGrid := board.NewGrid(plane.StartZoneID, 4, 4, board.BiomeForest)
	adjGrid := board.NewGrid("zone_adj", 4, 4, board.BiomeForest)

	w.Grids[plane.StartZoneID] = startGrid
	w.Grids["zone_adj"] = adjGrid
	w.GridOrder = append(w.GridOrder, plane.StartZoneID, "zone_adj")

	plane.Zones = map[string]*board.Grid{
		plane.StartZoneID: startGrid,
		"zone_adj":        adjGrid,
	}
	plane.Connections = map[string]map[board.Direction]string{
		plane.StartZoneID: {board.East: "zone_adj"},
		"zone_adj":        {board.West: plane.StartZoneID},
	}

	return w
}

func addCreature(w *domain.World, gridID string, pos entity.Position, species string, matchID string, withMovement bool) *creature.Creature {
	c := creature.New(species, pos)
	c.SetGridID(gridID)
	if withMovement {
		c.MovementProfile = &creature.MovementProfile{}
	}
	// Remplace Register par la méthode exacte de *entity.Manager si différente
	w.Entities.Register(c)
	return c
}

func TestSpecterAbility_ScalingAndAdjacentZone(t *testing.T) {
	w := newTestWorldWithAdjacentZone(t)
	ability := &SpecterAbility{}

	c1 := addCreature(w, w.CurrentGridID, entity.Position{X: 0, Y: 0}, "wolf", "m1", false)
	c2 := addCreature(w, w.CurrentGridID, entity.Position{X: 1, Y: 0}, "bear", "m2", false)
	c3 := addCreature(w, "zone_adj", entity.Position{X: 0, Y: 0}, "wolf", "m1", false)

	msgKey, args, err := ability.Execute(w, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msgKey != "loot.specter" {
		t.Fatalf("expected message key %q, got %q", "loot.specter", msgKey)
	}
	if len(args) != 2 || args[0] != 0 || args[1] != 1 {
		t.Fatalf("expected args [0 1], got %v", args)
	}

	_, c1Exists := w.Entities.Get(c1.GetID())
	_, c2Exists := w.Entities.Get(c2.GetID())
	if c1Exists == c2Exists {
		t.Fatalf("expected exactly one creature on current zone to flee at level 0 (c1=%v, c2=%v)", c1Exists, c2Exists)
	}
	if _, exists := w.Entities.Get(c3.GetID()); !exists {
		t.Fatalf("expected adjacent zone creature not to flee at level 0")
	}
}

func TestSpecterAbility_EvenCountPrefersIdenticalPairs(t *testing.T) {
	w := newTestWorldWithAdjacentZone(t)
	ability := &SpecterAbility{}

	cPair1 := addCreature(w, w.CurrentGridID, entity.Position{X: 0, Y: 0}, "fox", "pair_a", false)
	cPair2 := addCreature(w, w.CurrentGridID, entity.Position{X: 1, Y: 0}, "fox", "pair_a", false)
	cSolo := addCreature(w, w.CurrentGridID, entity.Position{X: 2, Y: 0}, "stag", "solo_id", false)

	_, _, err := ability.Execute(w, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, exists := w.Entities.Get(cPair1.GetID()); exists {
		t.Fatalf("expected first paired creature to flee")
	}
	if _, exists := w.Entities.Get(cPair2.GetID()); exists {
		t.Fatalf("expected second paired creature to flee")
	}
	if _, exists := w.Entities.Get(cSolo.GetID()); !exists {
		t.Fatalf("expected non-paired creature not to be chosen over a valid pair")
	}
}

func TestBurrowerAbility_DecrementsLevelPerZone(t *testing.T) {
	w := newTestWorldWithAdjacentZone(t)
	ability := &BurrowerAbility{}

	target := addCreature(w, "zone_adj", entity.Position{X: 1, Y: 1}, "boar", "", true)

	msgKey, args, err := ability.Execute(w, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedDuration := applyLootScaling(3, 1)
	if target.MovementProfile.Perception.TrackDuration != expectedDuration {
		t.Fatalf("expected track duration %d (effective level 1), got %d", expectedDuration, target.MovementProfile.Perception.TrackDuration)
	}
	if !target.MovementProfile.Perception.LeavesTracks || target.MovementProfile.Perception.TrackType != "mud" {
		t.Fatalf("expected mud tracks to be enabled on target creature")
	}
	if msgKey != "loot.burrower" {
		t.Fatalf("expected message key %q, got %q", "loot.burrower", msgKey)
	}
	if len(args) != 2 || args[0] != 1 || args[1] != expectedDuration {
		t.Fatalf("expected args [1 %d], got %v", expectedDuration, args)
	}
}

func TestLumiflyAbility_NoTargetReturnsMessageWithoutError(t *testing.T) {
 	w := newTestWorldWithAdjacentZone(t)
 	ability := &LumiflyAbility{}

 	msgKey, _, err := ability.Execute(w, 1)
 	if err != nil {
 		t.Fatalf("expected no blocking error when no target is found so item can be consumed, got %v", err)
 	}
 	if msgKey == "" {
 		t.Fatalf("expected a non-empty message key")
 	}
 }
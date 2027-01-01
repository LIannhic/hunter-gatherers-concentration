package usecase

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
)

// TestAltSideRegressionFromSessionLog vérifie qu'une tuile sur parcelle plate
// bascule AltSide lors du masquage, tandis qu'une tuile pentue conserve son état.
func TestAltSideRegressionFromSessionLog(t *testing.T) {
	w := system.NewWorld()
	w.Difficulty = meta.GetSettings(meta.LevelEasy)
	w.CreateGrid("zone_1", 3, 3, board.BiomeDefault)
	w.CurrentGridID = "zone_1"

	_ = system.NewComboSystem(w)
	var labels []string
	var counts []int
	w.EventBus.SubscribeFunc(event.OrientationSynergy, func(e event.Event) {
		labels = append(labels, e.Payload["label"].(string))
	})
	w.EventBus.SubscribeFunc(event.ComboTriggered, func(e event.Event) {
		counts = append(counts, e.Payload["count"].(int))
	})

	setupTile := func(pos board.Position, tilt board.Slope, initial entity.Transformation,
		hideDir, revealDir entity.FlipDirection) entity.Entity {
		t.Helper()
		r, err := w.SpawnResource("zone_1", "whispering_herb", pos)
		if err != nil {
			t.Fatal(err)
		}
		grid, _ := w.GetGrid("zone_1")
		plot, _ := grid.Get(pos)
		plot.Tilt = tilt
		r.SetFacing(entity.NewFacing(initial, false))
		r.SetState(entity.Revealed) // état prévisualisé avant system_hide
		if _, err := w.FlipTile("zone_1", pos, hideDir, "system_hide"); err != nil {
			t.Fatal(err)
		}
		if _, err := w.RevealTile("zone_1", pos, revealDir, "player_action"); err != nil {
			t.Fatal(err)
		}
		return r
	}

	matchPair := func(a, b entity.Entity) {
		t.Helper()
		cmd := &MatchTilesCommand{
			World:     w,
			AssocEng:  domain.NewAssocEngine(),
			GridID:    "zone_1",
			Pos1:      a.GetPosition(),
			Pos2:      b.GetPosition(),
			EntityID1: string(a.GetID()),
			EntityID2: string(b.GetID()),
		}
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
	}

	// Paire #1 (O / S -> Perpendiculaire, +1 => combo 1, aucun libellé).
	firstA := setupTile(board.Position{X: 1, Y: 1}, board.SlopeTopLeft,
		entity.TransIdentity, entity.FlipTopLeft, entity.FlipRight)
	firstB := setupTile(board.Position{X: 0, Y: 1}, board.SlopeLeft,
		entity.TransRot270, entity.FlipLeft, entity.FlipTopRight)
	if firstA.GetOrientation() != entity.DirWest || firstB.GetOrientation() != entity.DirSouth {
		t.Fatalf("paire #1 orientations = (%v,%v), attendu (West,South)",
			firstA.GetOrientation(), firstB.GetOrientation())
	}
	matchPair(firstA, firstB)

	// Paire #2 (E / E -> Identique, +2 => combo 3, REFLET OPPOSÉ).
	secondA := setupTile(board.Position{X: 0, Y: 2}, board.SlopeLeft,
		entity.TransRot90, entity.FlipLeft, entity.FlipRight)
	// Sur SlopeFlat, la transition Revealed -> Hidden bascule AltSide.
	secondB := setupTile(board.Position{X: 2, Y: 2}, board.SlopeFlat,
		entity.TransMirrorD1, entity.FlipCenter, entity.FlipLeft)

	if secondA.GetOrientation() != entity.DirEast || secondB.GetOrientation() != entity.DirEast {
		t.Fatalf("paire #2 orientations = (%v,%v), attendu (East,East)",
			secondA.GetOrientation(), secondB.GetOrientation())
	}
	if secondA.IsMirrored() || !secondB.IsMirrored() {
		t.Fatalf("paire #2 parités effectives = (%t,%t), attendu (false,true)",
			secondA.IsMirrored(), secondB.IsMirrored())
	}
	matchPair(secondA, secondB)

	if len(labels) != 1 || labels[0] != "REFLET OPPOSÉ" {
		t.Errorf("libellés de synergie = %v, attendu [REFLET OPPOSÉ]", labels)
	}
	if len(counts) != 2 || counts[0] != 1 || counts[1] != 3 {
		t.Errorf("combos = %v, attendu [1 3]", counts)
	}
}

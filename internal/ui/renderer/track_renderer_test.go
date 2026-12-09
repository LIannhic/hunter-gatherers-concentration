package renderer

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
)

func TestTrackRendererPrepareFrameRefreshesImmediatelyOnAttackEnd(t *testing.T) {
	world := domain.NewWorld()
	world.CreateGrid("zone_1", 4, 4, board.BiomeForest)
	world.SetCurrentGrid("zone_1")
	world.SetPlayerPosition(entity.Position{X: 1, Y: 1})

	creaturePos := entity.Position{X: 1, Y: 1}
	c, err := world.SpawnCreature("zone_1", "shadowstalker", creaturePos)
	if err != nil {
		t.Fatalf("SpawnCreature failed: %v", err)
	}

	tr := NewTrackRenderer(ui.TileSize)

	// Première préparation au tour 0 : aucune trace
	tr.PrepareFrame(world)
	if len(tr.overTracks) != 0 {
		t.Fatalf("Expected 0 overTracks initially, got %d", len(tr.overTracks))
	}

	// Simule la fin immédiate de l'animation d'attaque au même tour
	world.EventBus.PublishImmediate(event.Event{
		Type:     event.AnimationEnded,
		SourceID: string(c.GetID()),
		Payload: map[string]interface{}{
			"animation_type": "attack",
			"hit_target":     creaturePos,
		},
	})

	// Même tour et même grille : PrepareFrame doit rafraîchir immédiatement
	tr.PrepareFrame(world)
	if len(tr.overTracks) != 1 {
		t.Fatalf("Expected 1 overTrack immediately after attack animation ended, got %d", len(tr.overTracks))
	}
	if tr.overTracks[0].Kind != "intent_beam" {
		t.Errorf("Expected intent_beam track, got %q", tr.overTracks[0].Kind)
	}

	// La suppression de la trace au même tour doit aussi être reflétée immédiatement
	world.RemoveEntity(tr.overTracks[0].GetID())
	tr.PrepareFrame(world)
	if len(tr.overTracks) != 0 {
		t.Fatalf("Expected 0 overTracks after removing track in same turn, got %d", len(tr.overTracks))
	}
}

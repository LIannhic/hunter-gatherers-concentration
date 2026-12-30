package app

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
)

func TestArcadeMergesAndMatchesCountAsPairs(t *testing.T) {
	w := system.NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.CurrentGridID = "g"
	w.IsArcade = true
	w.SpawnLevel = 2

	app := &Application{World: w}
	app.setupEventSubscriptions()

	// Une fusion compte comme une paire.
	w.EventBus.PublishImmediate(event.NewTileMergedEvent(
		entity.Position{X: 0, Y: 0}, "e1", "dreamberry", entity.TypeResource, 1, "g", entity.DirNorth, entity.DirSouth))
	if got := w.MatchesSinceLastLevel; got != 1 {
		t.Fatalf("après fusion : MatchesSinceLastLevel = %d, attendu 1", got)
	}

	// Un appairage compte aussi comme une paire et fait monter le niveau.
	w.EventBus.PublishImmediate(event.Event{
		Type: event.TileMatched,
		Payload: map[string]interface{}{
			"grid_id":     "g",
			"entity_type": entity.TypeResource,
		},
	})
	if w.SpawnLevel != 3 || w.MatchesSinceLastLevel != 0 {
		t.Errorf("après appairage : SpawnLevel=%d, MatchesSinceLastLevel=%d ; attendu 3/0",
			w.SpawnLevel, w.MatchesSinceLastLevel)
	}

	// Une fusion de pièges ne compte pas.
	w.EventBus.PublishImmediate(event.NewTileMergedEvent(
		entity.Position{X: 0, Y: 0}, "t1", "trap", entity.TypeTrap, 1, "g", entity.DirNorth, entity.DirSouth))
	if got := w.MatchesSinceLastLevel; got != 0 {
		t.Errorf("une fusion de pièges ne doit pas compter, eu %d", got)
	}
}

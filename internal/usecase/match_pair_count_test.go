package usecase

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
)

func TestMatchTilesCountsAsOnePairOnSameGrid(t *testing.T) {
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

	cmd := &MatchTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g",
		Pos1:      p1,
		Pos2:      p2,
		EntityID1: string(r1.GetID()),
		EntityID2: string(r2.GetID()),
	}
	if !cmd.CanExecute() {
		t.Fatal("l'appariement de 2 ressources identiques révélées doit être possible")
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	grid, _ := w.GetGrid("g")
	if grid.MatchedTargetsCount != 1 {
		t.Errorf("2 tuiles appairées doivent compter 1 paire, eu MatchedTargetsCount=%d", grid.MatchedTargetsCount)
	}
}

func TestMatchTrapPairDoesNotIncrementObjectiveInArcade(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.IsArcade = true
	p1 := board.Position{X: 0, Y: 0}
	p2 := board.Position{X: 1, Y: 0}
	t1, err := w.SpawnTrap("g", p1)
	if err != nil {
		t.Fatal(err)
	}
	t2, err := w.SpawnTrap("g", p2)
	if err != nil {
		t.Fatal(err)
	}
	t1.SetState(entity.Revealed)
	t2.SetState(entity.Revealed)

	var matchedEvents []domain.Event
	w.EventBus.SubscribeFunc("tile_matched", func(e domain.Event) {
		matchedEvents = append(matchedEvents, e)
	})

	cmd := &MatchTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g",
		Pos1:      p1,
		Pos2:      p2,
		EntityID1: string(t1.GetID()),
		EntityID2: string(t2.GetID()),
	}
	if !cmd.CanExecute() {
		t.Fatal("l'appariement de 2 pièges en Arcade doit être possible")
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	grid, _ := w.GetGrid("g")
	if grid.MatchedTargetsCount != 0 {
		t.Errorf("une paire de pièges ne doit pas incrémenter l'objectif, eu MatchedTargetsCount=%d", grid.MatchedTargetsCount)
	}
	if len(matchedEvents) != 1 || !domain.IsTrapMatchEvent(matchedEvents[0]) {
		t.Errorf("l'événement TileMatched doit être reconnu comme paire de pièges : %+v", matchedEvents)
	}
}

func TestMatchTilesCrossZoneCountsOnePairPerGrid(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g1", 4, 4, board.BiomeDefault)
	w.CreateGrid("g2", 4, 4, board.BiomeDefault)

	r1, err := w.SpawnResource("g1", "dreamberry", entity.Position{X: 0, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := w.SpawnResource("g2", "dreamberry", entity.Position{X: 0, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	r1.SetState(entity.Revealed)
	r2.SetState(entity.Revealed)

	cmd := &MatchTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g1",
		GridID2:   "g2",
		EntityID1: string(r1.GetID()),
		EntityID2: string(r2.GetID()),
	}
	if !cmd.CanExecute() {
		t.Fatal("l'appariement inter-zones doit être possible")
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	g1, _ := w.GetGrid("g1")
	g2, _ := w.GetGrid("g2")
	if g1.MatchedTargetsCount != 1 || g2.MatchedTargetsCount != 1 {
		t.Errorf("1 paire par grille attendue, eu g1=%d g2=%d", g1.MatchedTargetsCount, g2.MatchedTargetsCount)
	}
}

package usecase

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
)

func TestMergeTileCountsAsOnePair(t *testing.T) {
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

	cmd := &MergeTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g",
		Pos1:      p1,
		Pos2:      p2,
		EntityID1: string(r1.GetID()),
		EntityID2: string(r2.GetID()),
	}
	if !cmd.CanExecute() {
		t.Fatal("la fusion de 2 ressources identiques révélées doit être possible")
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	grid, _ := w.GetGrid("g")
	if grid.MatchedTargetsCount != 1 {
		t.Errorf("2 tuiles fusionnées doivent compter 1 paire, eu MatchedTargetsCount=%d", grid.MatchedTargetsCount)
	}
}

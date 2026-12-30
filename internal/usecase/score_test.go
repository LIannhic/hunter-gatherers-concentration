package usecase

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
)

func TestLootValue(t *testing.T) {
	cases := []struct {
		level int
		want  int
	}{
		{0, 10},
		{1, 25},
		{2, 50},
		{3, 100},
	}
	for _, tc := range cases {
		item := &player.LootItem{Name: "test", SourceID: "test"}
		item.SetCumulationLevel(tc.level)
		if got := LootValue(item); got != tc.want {
			t.Errorf("LootValue(niv.%d) = %d, attendu %d", tc.level, got, tc.want)
		}
	}
}

func TestFinalScore(t *testing.T) {
	item := func(t entity.Type, level int) *player.LootItem {
		i := &player.LootItem{Name: "test", SourceID: "test", OriginalType: t}
		i.SetCumulationLevel(level)
		return i
	}
	items := []*player.LootItem{
		item(entity.TypeResource, 0),
		item(entity.TypeCreature, 1),
		item(entity.TypeArtefact, 2), // exclu du score
	}
	// RunExperience intacte + 10 + 25.
	if got := FinalScore(101, items); got != 136 {
		t.Errorf("FinalScore = %d, attendu 136", got)
	}
	if got := FinalScore(101, nil); got != 101 {
		t.Errorf("FinalScore sans butin = %d, attendu 101", got)
	}
}

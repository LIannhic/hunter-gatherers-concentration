package usecase

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

func TestMergeTileCountsAsOnePair(t *testing.T) {
	w := domain.NewWorld()
	w.WorldsCleared = 3 // fusion débloquée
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

func TestMergesOpenNavigation(t *testing.T) {
	w := domain.NewWorld()
	w.WorldsCleared = 3 // fusion débloquée
	w.Difficulty = meta.GetSettings(meta.LevelNormal) // NavThreshold 0.6 → 7 paires pour 18 tuiles
	w.CreateGrid("g", 6, 3, board.BiomeDefault)
	w.CurrentGridID = "g"

	for i := 0; i < 18; i++ {
		if _, err := w.SpawnResource("g", "dreamberry", entity.Position{X: i % 6, Y: i / 6}); err != nil {
			t.Fatal(err)
		}
	}
	w.InitObjectivePairTarget("g")
	grid, _ := w.GetGrid("g")
	if target, _ := w.RequiredPairsForNavigation("g"); target != 7 {
		t.Fatalf("seuil 7 attendu, eu %d", target)
	}

	opened := 0
	w.EventBus.SubscribeFunc(event.NavigationOpened, func(e domain.Event) {
		opened++
	})

	assocEng := domain.NewAssocEngine()
	for k := 1; k <= 7; k++ {
		// Deux tuiles de niveau 0 non cumulées, révélées.
		var pair [2]entity.Entity
		for _, e := range w.Entities.GetByType(entity.TypeResource) {
			if e.IsCumulated() {
				continue
			}
			e.SetState(entity.Revealed)
			if pair[0] == nil {
				pair[0] = e
			} else {
				pair[1] = e
				break
			}
		}
		if pair[0] == nil || pair[1] == nil {
			t.Fatalf("fusion #%d : pas assez de tuiles niveau 0", k)
		}

		cmd := &MergeTilesCommand{
			World:      w,
			AssocEng:   assocEng,
			GridID:     "g",
			EntityID1:  string(pair[0].GetID()),
			EntityID2:  string(pair[1].GetID()),
		}
		if err := cmd.Execute(); err != nil {
			t.Fatalf("fusion #%d échouée : %v", k, err)
		}

		isOpen := w.IsNavigationOpen("g")
		if k < 7 && isOpen {
			t.Fatalf("navigation ouverte prématurément après %d fusions", k)
		}
		if k == 7 && !isOpen {
			t.Fatal("navigation devrait être ouverte après 7 fusions")
		}
	}
	if opened != 1 {
		t.Errorf("un seul événement NavigationOpened attendu, eu %d", opened)
	}
	if grid.MatchedTargetsCount != 7 {
		t.Errorf("MatchedTargetsCount = 7 attendu, eu %d", grid.MatchedTargetsCount)
	}
}

func TestMergeLockedBeforeThreeVictories(t *testing.T) {
	for _, tc := range []struct {
		wins   int
		arcade bool
		want   bool
	}{
		{0, false, false}, {1, false, false}, {2, false, false},
		{3, false, true}, {4, false, true},
		{0, true, false}, {2, true, false}, {3, true, true},
	} {
		w := domain.NewWorld()
		w.WorldsCleared = tc.wins
		w.IsArcade = tc.arcade
		w.CreateGrid("g", 4, 4, board.BiomeDefault)
		w.CurrentGridID = "g"
		r1, err := w.SpawnResource("g", "dreamberry", board.Position{X: 0, Y: 0})
		if err != nil {
			t.Fatal(err)
		}
		r2, err := w.SpawnResource("g", "dreamberry", board.Position{X: 1, Y: 0})
		if err != nil {
			t.Fatal(err)
		}
		r1.SetState(entity.Revealed)
		r2.SetState(entity.Revealed)

		cmd := &MergeTilesCommand{
			World:     w,
			AssocEng:  domain.NewAssocEngine(),
			GridID:    "g",
			Pos1:      board.Position{X: 0, Y: 0},
			Pos2:      board.Position{X: 1, Y: 0},
			EntityID1: string(r1.GetID()),
			EntityID2: string(r2.GetID()),
		}
		if got := cmd.CanExecute(); got != tc.want {
			t.Errorf("wins=%d arcade=%v : CanExecute=%v, attendu %v", tc.wins, tc.arcade, got, tc.want)
		}
	}
}

func TestMergeProcessesTileMergedBeforeOnSuccess(t *testing.T) {
	w := domain.NewWorld()
	w.WorldsCleared = 3 // fusion débloquée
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

	processed := 0
	w.EventBus.SubscribeFunc(event.TileMerged, func(e domain.Event) { processed++ })
	seenBeforeSuccess := -1
	cmd := &MergeTilesCommand{
		World:     w,
		AssocEng:  domain.NewAssocEngine(),
		GridID:    "g",
		Pos1:      p1,
		Pos2:      p2,
		EntityID1: string(r1.GetID()),
		EntityID2: string(r2.GetID()),
		OnSuccess: func() { seenBeforeSuccess = processed },
	}
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if seenBeforeSuccess != 1 {
		t.Errorf("TileMerged doit être traité avant OnSuccess, eu %d", seenBeforeSuccess)
	}
}

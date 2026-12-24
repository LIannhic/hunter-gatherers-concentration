package system

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

func TestRequiredPairsForNavigation_Thresholds(t *testing.T) {
	cases := []struct {
		level  meta.DifficultyLevel
		target int
	}{
		{meta.LevelEasy, 6},
		{meta.LevelNormal, 7},
		{meta.LevelHard, 8},
		{meta.LevelInsane, 8},
	}
	for _, tc := range cases {
		t.Run(string(tc.level), func(t *testing.T) {
			w := NewWorld()
			w.Difficulty = meta.GetSettings(tc.level)
			w.CreateGrid("g", 6, 3, board.BiomeDefault)
			w.CurrentGridID = "g"
			// 18 entités appairables (9 paires de ressources).
			for i := 0; i < 18; i++ {
				if _, err := w.SpawnResource("g", "dreamberry", entity.Position{X: i % 6, Y: i / 6}); err != nil {
					t.Fatal(err)
				}
			}
			w.InitObjectivePairTarget("g") // entrée dans la zone
			target, done := w.RequiredPairsForNavigation("g")
			if target != tc.target || done != 0 {
				t.Errorf("target/done = %d/%d, attendu %d/0", target, done, tc.target)
			}

			// À target-1 paires, la navigation doit encore être fermée ; à target, ouverte.
			grid, _ := w.GetGrid("g")
			for k := 1; k < tc.target; k++ {
				grid.MatchedTargetsCount = k
				// Simule la disparition de 2 entités par paire trouvée.
				w.RemoveEntity(w.Entities.GetByType(entity.TypeResource)[0].GetID())
				w.RemoveEntity(w.Entities.GetByType(entity.TypeResource)[0].GetID())
				if w.IsNavigationOpen("g") {
					t.Fatalf("navigation ouverte prématurément à %d paires (seuil %d)", k, tc.target)
				}
			}
			grid.MatchedTargetsCount = tc.target
			w.RemoveEntity(w.Entities.GetByType(entity.TypeResource)[0].GetID())
			w.RemoveEntity(w.Entities.GetByType(entity.TypeResource)[0].GetID())
			if !w.IsNavigationOpen("g") {
				t.Errorf("navigation devrait être ouverte à %d paires", tc.target)
			}
			target, done = w.RequiredPairsForNavigation("g")
			if done != tc.target || target != tc.target {
				t.Errorf("après objectif : target/done = %d/%d, attendu %d/%d", target, done, tc.target, tc.target)
			}
		})
	}
}

func TestRequiredPairsForNavigation_OverflowAllowed(t *testing.T) {
	w := NewWorld()
	w.Difficulty = meta.GetSettings(meta.LevelEasy) // seuil 6 pour 18 entités
	w.CreateGrid("g", 6, 3, board.BiomeDefault)
	w.CurrentGridID = "g"
	for i := 0; i < 18; i++ {
		if _, err := w.SpawnResource("g", "dreamberry", entity.Position{X: i % 6, Y: i / 6}); err != nil {
			t.Fatal(err)
		}
	}
	w.InitObjectivePairTarget("g") // seuil figé à 6 avant les matchs
	grid, _ := w.GetGrid("g")
	grid.MatchedTargetsCount = 8
	for i := 0; i < 16; i++ {
		w.RemoveEntity(w.Entities.GetByType(entity.TypeResource)[0].GetID())
	}
	target, done := w.RequiredPairsForNavigation("g")
	if target != 6 || done != 8 {
		t.Errorf("dépassement attendu target/done = 6/8, eu %d/%d", target, done)
	}
}

func TestObjectivePairTargetFrozenOnZoneEntry(t *testing.T) {
	w := NewWorld()
	w.Difficulty = meta.GetSettings(meta.LevelNormal) // seuil 7 pour 18 entités
	grid := w.CreateGrid("g", 6, 4, board.BiomeDefault)
	w.CurrentGridID = "g"
	for i := 0; i < 18; i++ {
		if _, err := w.SpawnResource("g", "dreamberry", entity.Position{X: i % 6, Y: i / 6}); err != nil {
			t.Fatal(err)
		}
	}

	// Entrée dans la zone : le seuil est calculé une fois.
	w.SetCurrentGridFrom("g", entity.DirNorth)
	target, _ := w.RequiredPairsForNavigation("g")
	if target != 7 {
		t.Fatalf("seuil initial 7 attendu, eu %d", target)
	}

	// Propagation de ressources et changement de difficulté en cours de zone.
	for i := 0; i < 4; i++ {
		if _, err := w.SpawnResource("g", "dreamberry", entity.Position{X: i, Y: 3}); err != nil {
			t.Fatal(err)
		}
	}
	w.Difficulty = meta.GetSettings(meta.LevelInsane)
	grid.MatchedTargetsCount = 3
	target, done := w.RequiredPairsForNavigation("g")
	if target != 7 || done != 3 {
		t.Errorf("seuil figé 7 / progression 3 attendus, eu %d/%d", target, done)
	}

	// Quitter puis revenir dans la zone : le seuil est recalculé sur l'état courant.
	w.SetCurrentGridFrom("g", entity.DirNorth)
	target, done = w.RequiredPairsForNavigation("g")
	if target == 7 || done != 3 {
		t.Errorf("seuil recalculé attendu à la réentrée (≠ 7) avec done=3, eu %d/%d", target, done)
	}
}

func TestRequiredPairsForNavigation_ForcedOpen(t *testing.T) {
	w := NewWorld()
	grid := w.CreateGrid("start", 3, 3, board.BiomeDefault)
	grid.NavigationForcedOpen = true
	w.InitObjectivePairTarget("start")
	target, done := w.RequiredPairsForNavigation("start")
	if target != 0 || done != 0 {
		t.Errorf("zone Aventure forcée ouverte : target/done = %d/%d, attendu 0/0", target, done)
	}
}

func TestArcadeObjectiveIgnoresTrapPairs(t *testing.T) {
	w := NewWorld()
	w.GenerateArcadeLayout("arcade")
	gridID := w.CurrentGridID
	for _, e := range w.Entities.GetAllActive() {
		w.RemoveEntity(e.GetID())
	}
	grid, _ := w.GetGrid(gridID)
	grid.MatchedTargetsCount = 0

	// Une grille contenant uniquement 2 pièges ne demande aucune paire.
	if _, err := w.SpawnTrap(gridID, entity.Position{X: 0, Y: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.SpawnTrap(gridID, entity.Position{X: 1, Y: 0}); err != nil {
		t.Fatal(err)
	}
	w.InitObjectivePairTarget(gridID)
	target, done := w.RequiredPairsForNavigation(gridID)
	if target != 0 || done != 0 {
		t.Errorf("les pièges ne comptent pas dans l'objectif (0/0), eu %d/%d", target, done)
	}
}

func countPairable(w *World, gridID string) int {
	n := 0
	for _, e := range w.Entities.GetAllActive() {
		if e.GetGridID() == gridID && (e.GetType() == entity.TypeCreature || e.GetType() == entity.TypeResource) {
			n++
		}
	}
	return n
}

func TestArcadeObjectiveReevaluatedOnSpawnPairs(t *testing.T) {
	w := NewWorld()
	w.GenerateArcadeLayout("arcade") // IsArcade=true, 1 paire initiale, pas de navigation forcée
	gridID := w.CurrentGridID
	grid, ok := w.GetGrid(gridID)
	if !ok || !w.IsArcade || grid.NavigationForcedOpen {
		t.Fatal("grille Arcade simple sans navigation forcée attendue")
	}
	for d := entity.DirNorth; d <= entity.DirWest; d++ {
		for _, s := range grid.ExitsState[d] {
			if s&entity.Revealed != 0 {
				t.Errorf("plateau de sortie %v ne doit pas être révélé en Arcade", d)
			}
		}
	}

	target, done := w.RequiredPairsForNavigation(gridID)
	if target != 1 || done != 0 {
		t.Fatalf("objectif Arcade initial 1/0 attendu, eu %d/%d", target, done)
	}

	// Une propagation seule (sans SpawnPairs) ne modifie ni le seuil ni le compteur.
	var empty *entity.Position
	for y := 0; y < grid.Height && empty == nil; y++ {
		for x := 0; x < grid.Width && empty == nil; x++ {
			pos := entity.Position{X: x, Y: y}
			if plot, _ := grid.Get(board.Position(pos)); len(plot.EntitiesID) == 0 {
				empty = &pos
			}
		}
	}
	if empty == nil {
		t.Fatal("aucune case libre pour tester la propagation")
	}
	grid.MatchedTargetsCount = 1
	if _, err := w.SpawnResource(gridID, "dreamberry", *empty); err != nil {
		t.Fatal(err)
	}
	if got, done := w.RequiredPairsForNavigation(gridID); got != 1 || done != 1 {
		t.Errorf("propagation seule ne doit pas réévaluer le seuil ni le compteur : %d/%d", got, done)
	}

	// Simulation de la paire faite (retrait des tuiles) puis ajout de 2 paires :
	// le compteur repart à 0 et le seuil vaut les paires disponibles.
	for _, e := range w.Entities.GetByType(entity.TypeResource) {
		w.RemoveEntity(e.GetID())
	}
	grid.MatchedTargetsCount = 1
	if spawned := w.SpawnPairs(gridID, 2); spawned != 2 {
		t.Fatalf("2 paires attendues, eu %d", spawned)
	}
	want := countPairable(w, gridID) / 2
	target, done = w.RequiredPairsForNavigation(gridID)
	if target != want || done != 0 {
		t.Errorf("après SpawnPairs : %d/%d attendu, eu %d/%d", want, 0, target, done)
	}
}

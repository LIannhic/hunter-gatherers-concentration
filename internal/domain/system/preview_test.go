package system

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
)

func previewTestGrid(id string, positions []board.Position) *board.Grid {
	grid := board.NewGrid(id, 4, 4, board.BiomeDefault)
	for i, pos := range positions {
		_ = grid.PlaceEntity(pos, "dummy-"+string(rune('a'+i)))
	}
	return grid
}

var previewTestPositions = []board.Position{
	{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}, {X: 3, Y: 0},
	{X: 0, Y: 1}, {X: 1, Y: 1}, {X: 2, Y: 1}, {X: 3, Y: 1},
}

func samePositionSet(a, b map[board.Position]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for pos := range a {
		if !b[pos] {
			return false
		}
	}
	return true
}

func TestPortablePortalIsInitiallyMastered(t *testing.T) {
	w := NewWorld()
	if got := w.Knowledge.GetState(player.PortablePortalItemSourceID); got != knowledge.StateMastered {
		t.Errorf("le portail portable doit être maîtrisé au départ, état = %s", got)
	}
}

func TestSelectPreviewTilesRatios(t *testing.T) {
	grid := previewTestGrid("grid-a", previewTestPositions)

	tests := []struct {
		name  string
		ratio float64
		want  int
	}{
		{"tout", 1.0, len(previewTestPositions)},
		{"moitie", 0.5, 4},
		{"aucun", 0.0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SelectPreviewTiles(grid.ID, grid, tt.ratio, 42)
			if len(got) != tt.want {
				t.Fatalf("taille = %d, want %d", len(got), tt.want)
			}
			// Aucun doublon : la map contient exactement `want` positions uniques.
			seen := make(map[board.Position]bool)
			for pos := range got {
				if seen[pos] {
					t.Errorf("position dupliquée: %v", pos)
				}
				seen[pos] = true
			}
		})
	}

	// Ratio 1.0 : toutes les tuiles éligibles sont sélectionnées.
	full := SelectPreviewTiles(grid.ID, grid, 1.0, 42)
	for _, pos := range previewTestPositions {
		if !full[pos] {
			t.Errorf("ratio 1.0: position %v manquante", pos)
		}
	}

	// Stabilité : deux appels avec la même grille/seed donnent le même ensemble.
	halfA := SelectPreviewTiles(grid.ID, grid, 0.5, 42)
	halfB := SelectPreviewTiles(grid.ID, grid, 0.5, 42)
	if !samePositionSet(halfA, halfB) {
		t.Errorf("sélection instable: %v != %v", halfA, halfB)
	}

	// Variation : des seeds distincts et des grilles distinctes ne donnent pas
	// toujours le même sous-ensemble (pas un "N premiers index" figé).
	distinctSeeds := make(map[string]bool)
	for seed := int64(1); seed <= 20; seed++ {
		distinctSeeds[positionSetKey(SelectPreviewTiles(grid.ID, grid, 0.5, seed))] = true
	}
	if len(distinctSeeds) < 2 {
		t.Error("des seeds distincts doivent produire des sous-ensemble différents")
	}

	distinctGrids := make(map[string]bool)
	for _, id := range []string{"grid-a", "grid-b", "grid-c", "grid-d"} {
		distinctGrids[positionSetKey(SelectPreviewTiles(id, grid, 0.5, 7))] = true
	}
	if len(distinctGrids) < 2 {
		t.Error("des grilles distinctes doivent produire des sous-ensemble différents")
	}
}

func positionSetKey(set map[board.Position]bool) string {
	key := ""
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if set[board.Position{X: x, Y: y}] {
				key += "1"
			} else {
				key += "0"
			}
		}
	}
	return key
}

func TestPreviewSystemRatioAndHide(t *testing.T) {
	makeWorld := func() *World {
		w := NewWorld()
		w.CreateGrid("insane", 4, 4, board.BiomeDefault)
		w.Difficulty = meta.GetSettings(meta.LevelInsane)
		for i, pos := range previewTestPositions {
			if _, err := w.SpawnResource("insane", "dreamberry", entity.Position(pos)); err != nil {
				t.Fatalf("spawn %d: %v", i, err)
			}
		}
		return w
	}

	revealedCount := func(w *World) int {
		grid, _ := w.GetGrid("insane")
		count := 0
		for pos, tile := range grid.Plots {
			_ = pos
			if len(tile.EntitiesID) == 0 {
				continue
			}
			e, ok := w.Entities.Get(entity.ID(tile.EntitiesID[len(tile.EntitiesID)-1]))
			if ok && e.GetState()&entity.Revealed != 0 {
				count++
			}
		}
		return count
	}

	w1, w2 := makeWorld(), makeWorld()
	s1 := NewPreviewSystemWithSeed(11)
	s1.OnEnterGrid(w1, "insane")
	s2 := NewPreviewSystemWithSeed(11)
	s2.OnEnterGrid(w2, "insane")

	if got := revealedCount(w1); got != 4 {
		t.Errorf("ratio 0.5: %d tuiles révélées, want 4", got)
	}
	if !samePositionSet(s1.previewTiles["insane"], s2.previewTiles["insane"]) {
		t.Error("deux mondes avec la même grille/seed doivent révéler les mêmes tuiles")
	}
	if !s1.IsPreviewActive("insane") || s1.PreviewProgress("insane") != 1.0 {
		t.Errorf("prévisualisation active attendue avec jauge pleine, active=%v progress=%v",
			s1.IsPreviewActive("insane"), s1.PreviewProgress("insane"))
	}

	// Arrêt anticipé : idempotent et il masque les tuiles révélées.
	if !s1.HidePreview(w1, "insane") {
		t.Error("premier HidePreview doit retourner true")
	}
	if s1.HidePreview(w1, "insane") {
		t.Error("second HidePreview doit être sans effet (idempotence)")
	}
	if s1.IsPreviewActive("insane") {
		t.Error("prévisualisation devrait être terminée")
	}
	if got := revealedCount(w1); got != 0 {
		t.Errorf("toutes les tuiles prévisualisées doivent être masquées, il en reste %d", got)
	}
	if s1.PreviewProgress("insane") != 0.0 {
		t.Errorf("progress après arrêt = %v, want 0.0", s1.PreviewProgress("insane"))
	}

	// Les ticks correspondent à la durée effective de prévisualisation.
	settings := meta.GetSettings(meta.LevelInsane)
	want := int(meta.PreviewDurationForBuild(settings) * 60)
	if got := s2.previewTimers["insane"]; got != want {
		t.Errorf("timer prévisualisation = %d ticks, want %d", got, want)
	}
}

func TestPreviewDurationTicks(t *testing.T) {
	tests := []struct {
		level meta.DifficultyLevel
	}{
		{meta.LevelEasy},
		{meta.LevelNormal},
		{meta.LevelHard},
		{meta.LevelInsane},
		{meta.LevelArcade},
	}

	for _, tt := range tests {
		t.Run(string(tt.level), func(t *testing.T) {
			w := NewWorld()
			w.CreateGrid("g", 2, 2, board.BiomeDefault)
			w.Difficulty = meta.GetSettings(tt.level)
			s := NewPreviewSystem()
			s.OnEnterGrid(w, "g")
			want := int(meta.PreviewDurationForBuild(w.Difficulty) * 60)
			if got := s.previewTimers["g"]; got != want {
				t.Errorf("ticks = %d, want %d", got, want)
			}
		})
	}
}

func TestPreviewSpawnedTilesMergesAndRestarts(t *testing.T) {
	w := NewWorld()
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.Difficulty = meta.GetSettings(meta.LevelArcade)

	first := []board.Position{{X: 0, Y: 0}, {X: 1, Y: 0}}
	for _, pos := range first {
		if _, err := w.SpawnResource("g", "dreamberry", entity.Position(pos)); err != nil {
			t.Fatalf("spawn %v: %v", pos, err)
		}
	}

	s := NewPreviewSystem()
	if !s.PreviewSpawnedTiles(w, "g", first) {
		t.Fatal("PreviewSpawnedTiles devait démarrer une prévisualisation")
	}
	want := int(meta.PreviewDurationForBuild(w.Difficulty) * 60)
	if got := s.previewTimers["g"]; got != want {
		t.Errorf("ticks = %d, want %d", got, want)
	}
	if s.previewed["g"] {
		t.Error("un lot spawné ne doit pas marquer la grille comme déjà prévisualisée")
	}

	// Un second lot fusionne avec le premier et redémarre le timer complet.
	second := board.Position{X: 2, Y: 0}
	if _, err := w.SpawnResource("g", "dreamberry", entity.Position(second)); err != nil {
		t.Fatal(err)
	}
	s.Update(w)
	if !s.PreviewSpawnedTiles(w, "g", []board.Position{second}) {
		t.Fatal("le second lot devait démarrer une prévisualisation")
	}
	if got := len(s.previewTiles["g"]); got != 3 {
		t.Errorf("taille du lot fusionné = %d, want 3", got)
	}
	if got := s.previewTimers["g"]; got != want {
		t.Errorf("timer après fusion = %d, want %d (redémarrage)", got, want)
	}

	if !s.HidePreview(w, "g") || s.HidePreview(w, "g") {
		t.Error("HidePreview doit être idempotent")
	}
}

func TestSpawnPairsTriggersPreview(t *testing.T) {
	w := NewWorld()
	w.CreateGrid("g", 6, 6, board.BiomeDefault)
	w.Difficulty = meta.GetSettings(meta.LevelArcade)

	engine := NewEngine(w)
	spawned := w.SpawnPairs("g", 2)
	if spawned != 2 {
		t.Fatalf("SpawnPairs a créé %d paires, want 2", spawned)
	}
	if got := len(w.LastSpawnedTiles); got != 4 {
		t.Errorf("LastSpawnedTiles = %d positions, want 4", got)
	}
	if !engine.IsPreviewActive("g") {
		t.Error("SpawnPairs doit démarrer la prévisualisation des nouvelles tuiles")
	}
	want := int(meta.PreviewDurationForBuild(w.Difficulty) * 60)
	if got := engine.previewSystem.previewTimers["g"]; got != want {
		t.Errorf("ticks = %d, want %d", got, want)
	}
	if got := len(engine.previewSystem.previewTiles["g"]); got != 4 {
		t.Errorf("tuiles prévisualisées = %d, want 4", got)
	}
}

func TestStartPortalPreviewLocksPortals(t *testing.T) {
	tests := []struct {
		name string
		auto bool
	}{
		{"arret anticipé", false},
		{"expiration automatique", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.CreateGrid("start", 6, 6, board.BiomeDefault)
			plane := board.NewDreamPlane("plane")
			plane.AddZone(w.Grids["start"])
			plane.StartZoneID = "start"
			w.DreamPlane = plane
			w.Difficulty = meta.GetSettings(meta.LevelNormal)

			portal, err := w.SpawnStructure("start", "start_portal", entity.Position{X: 2, Y: 2})
			if err != nil {
				t.Fatal(err)
			}
			if portal.GetState()&entity.Revealed == 0 {
				t.Fatal("le portail de départ doit être révélé au départ")
			}

			s := NewPreviewSystem()
			s.OnEnterGrid(w, "start")
			if got := s.previewTimers["start"]; got != 120 {
				t.Errorf("durée zone de départ = %d ticks, want 120 (2s)", got)
			}

			if tt.auto {
				for i := 0; i < 120; i++ {
					s.Update(w)
				}
			} else {
				s.HidePreview(w, "start")
			}

			state := portal.GetState()
			if state&entity.Hidden == 0 || state&entity.Blocked == 0 {
				t.Errorf("le portail doit être Hidden|Blocked après prévisualisation, état=%s", state)
			}
		})
	}
}

func TestPreviewHidesEntitiesThatMoved(t *testing.T) {
	tests := []struct {
		name string
		auto bool
	}{
		{"arret anticipé", false},
		{"expiration automatique", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.CreateGrid("g", 4, 4, board.BiomeDefault)
			w.Difficulty = meta.GetSettings(meta.LevelArcade)
			grid, _ := w.GetGrid("g")

			moved, err := w.SpawnResource("g", "dreamberry", entity.Position{X: 0, Y: 0})
			if err != nil {
				t.Fatal(err)
			}
			other, err := w.SpawnResource("g", "dreamberry", entity.Position{X: 1, Y: 1})
			if err != nil {
				t.Fatal(err)
			}
			other.SetState(entity.Revealed) // hors du lot prévisualisé

			s := NewPreviewSystem()
			if !s.PreviewSpawnedTiles(w, "g", []board.Position{{X: 0, Y: 0}}) {
				t.Fatal("preview attendu")
			}

			// L'entité change de case pendant l'aperçu.
			oldPos, newPos := board.Position{X: 0, Y: 0}, board.Position{X: 3, Y: 3}
			id := string(moved.GetID())
			if _, err := grid.RemoveEntity(oldPos, id); err != nil {
				t.Fatal(err)
			}
			if err := grid.PlaceEntity(newPos, id); err != nil {
				t.Fatal(err)
			}
			if err := w.Entities.UpdatePosition(moved.GetID(), entity.Position(newPos)); err != nil {
				t.Fatal(err)
			}
			if moved.GetState()&entity.Revealed == 0 {
				t.Fatal("l'entité déplacée doit être révélée pendant l'aperçu")
			}

			if tt.auto {
				for i := 0; i < 180; i++ {
					s.Update(w)
				}
			} else {
				s.HidePreview(w, "g")
			}

			if moved.GetState()&entity.Revealed != 0 {
				t.Error("l'entité déplacée doit être masquée après la prévisualisation")
			}
			if other.GetState()&entity.Revealed == 0 {
				t.Error("une tuile hors du lot prévisualisé doit rester révélée")
			}
		})
	}
}

func TestPropagationDoesNotTriggerPreview(t *testing.T) {
	w := NewWorld()
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.Difficulty = meta.GetSettings(meta.LevelArcade)
	engine := NewEngine(w)

	r, err := w.SpawnResource("g", "dreamberry", entity.Position{X: 0, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	comp, ok := w.Components.Get(string(r.GetID()), "lifecycle")
	if !ok {
		t.Fatal("composant lifecycle manquant")
	}
	lc := comp.(*component.Lifecycle)
	lc.CanPropagate = true
	lc.PropagationStage = 0 // 0 = dernier stade
	lc.CurrentStage = lc.MaxStages - 1
	lc.TurnsInStage = 0
	lc.PropagationCount = 1
	lc.MaxPropagations = -1

	(&PropagationSystem{}).Update(w)
	if w.Entities.Count() < 2 {
		t.Errorf("la propagation aurait dû créer une ressource, count=%d", w.Entities.Count())
	}

	// Aucun timer de prévisualisation ne doit démarrer pour une tuile née d'une tuile.
	if len(engine.previewSystem.previewTimers) != 0 {
		t.Errorf("propagation a démarré une prévisualisation: %v", engine.previewSystem.previewTimers)
	}
	if engine.IsPreviewActive("g") {
		t.Error("la propagation ne doit pas activer la prévisualisation")
	}
}

func TestPreviewSystemPausesWhenModalOpen(t *testing.T) {
	w := NewWorld()
	w.CreateGrid("g", 4, 4, board.BiomeDefault)
	w.Difficulty = meta.GetSettings(meta.LevelInsane)
	for i, pos := range previewTestPositions[:4] {
		if _, err := w.SpawnResource("g", "dreamberry", entity.Position(pos)); err != nil {
			t.Fatalf("spawn %d: %v", i, err)
		}
	}
	engine := NewEngine(w)
	engine.PreviewSpawnedTiles("g", []board.Position{previewTestPositions[0], previewTestPositions[1]})
	if !engine.IsPreviewActive("g") {
		t.Fatal("prévisualisation attendue")
	}

	before := engine.PreviewProgress("g")
	engine.SetPreviewPaused(true)
	if !engine.IsPreviewPaused() {
		t.Error("SetPreviewPaused(true) doit mettre en pause")
	}
	for i := 0; i < 120; i++ {
		engine.UpdateFrame(1.0 / 60.0)
	}
	if !engine.IsPreviewActive("g") || engine.PreviewProgress("g") != before {
		t.Errorf("la prévisualisation doit rester figée sous modale : active=%v progress=%v (avant %v)",
			engine.IsPreviewActive("g"), engine.PreviewProgress("g"), before)
	}

	engine.SetPreviewPaused(false)
	for i := 0; i < 120; i++ {
		engine.UpdateFrame(1.0 / 60.0)
	}
	if engine.IsPreviewActive("g") {
		t.Error("la prévisualisation doit reprendre et se terminer après la fermeture")
	}
}

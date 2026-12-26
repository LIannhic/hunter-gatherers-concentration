package app

import (
	"math/rand"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/creature"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/debug"
)

func newSpawnTestApp(width, height int, allowed map[string]bool) *Application {
	w := system.NewWorld()
	w.CreateGrid("g", width, height, board.BiomeDefault)
	w.CurrentGridID = "g"
	w.WorldsCleared = 4 // toutes les espèces débloquées pour les tests de spawn debug
	w.Debug.Visible = true
	w.Debug.AllowedCreatures = allowed
	return &Application{
		World:       w,
		debug:       NewDebugStats(),
		DebugWindow: debug.NewDebugWindow(w),
		randSource:  rand.New(rand.NewSource(42)),
	}
}

func allowedAllCreatures() map[string]bool {
	m := make(map[string]bool)
	for _, s := range allCreatureSpecies {
		m[s] = true
	}
	return m
}

func TestFindEmptyPositionsExactAndDistinct(t *testing.T) {
	app := newSpawnTestApp(3, 3, allowedAllCreatures())
	pos := app.findEmptyPositions("g", 4)
	if len(pos) != 4 {
		t.Fatalf("4 positions attendues, eu %d", len(pos))
	}
	seen := make(map[entity.Position]bool)
	for _, p := range pos {
		if seen[p] {
			t.Errorf("position dupliquée : %v", p)
		}
		seen[p] = true
	}
	if got := app.findEmptyPositions("g", 10); got != nil {
		t.Errorf("nil attendu si places insuffisantes, eu %v", got)
	}
}

func TestSpawnRandomCreaturePair_NoPartialSpawn(t *testing.T) {
	app := newSpawnTestApp(3, 3, map[string]bool{"lumifly": true, "specter": true})

	// Remplit 8 cases sur 9 : une seule case libre → aucune paire créée.
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if x == 2 && y == 2 {
				continue
			}
			if _, err := app.World.SpawnTrap("g", board.Position{X: x, Y: y}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if app.spawnRandomCreaturePair("g") {
		t.Error("aucune paire ne doit être créée avec une seule case libre")
	}
	if got := len(app.World.Entities.GetByType(entity.TypeCreature)); got != 0 {
		t.Errorf("apparition partielle détectée : %d créatures", got)
	}

	// Libère une case → exactement une paire de même espèce.
	app.World.RemoveEntity(app.World.Entities.GetByType(entity.TypeTrap)[0].GetID())
	if !app.spawnRandomCreaturePair("g") {
		t.Fatal("la paire aurait dû être créée avec 2 cases libres")
	}
	creatures := app.World.Entities.GetByType(entity.TypeCreature)
	if len(creatures) != 2 {
		t.Fatalf("2 créatures attendues, eu %d", len(creatures))
	}
	c1, c2 := creatures[0].(*creature.Creature), creatures[1].(*creature.Creature)
	if c1.Species != c2.Species {
		t.Errorf("la paire doit être de même espèce : %s vs %s", c1.Species, c2.Species)
	}
	if c1.GetPosition() == c2.GetPosition() {
		t.Error("les 2 créatures doivent occuper 2 cases distinctes")
	}
}

func TestSpawnFilteredEntities_ExcludesUnpairablePortals(t *testing.T) {
	// Ne cocher que les portails dans une zone 4x3 ne doit créer aucune tuile.
	app := newSpawnTestApp(4, 3, map[string]bool{
		"start_portal": true, "finish_portal": true, "portable_portal": true,
	})
	app.spawnFilteredEntities("g")
	if got := len(app.World.Entities.GetAllActive()); got != 0 {
		t.Errorf("aucune tuile ne doit être créée avec uniquement des portails, eu %d", got)
	}

	// Avec des ressources autorisées en plus : uniquement des paires de ressources.
	app = newSpawnTestApp(4, 3, map[string]bool{
		"portable_portal": true, "dreamberry": true,
	})
	app.spawnFilteredEntities("g")
	entities := app.World.Entities.GetAllActive()
	if len(entities) != 12 {
		t.Fatalf("12 tuiles attendues sur 4x3, eu %d", len(entities))
	}
	counts := make(map[string]int)
	for _, e := range entities {
		if e.GetType() == entity.TypeCreature {
			counts["creature:"+e.(*creature.Creature).Species]++
		} else if e.GetType() == entity.TypeResource {
			counts["resource:"+e.GetMatchID()]++
		} else if e.GetType() == entity.TypeTrap {
			counts["trap"]++
		} else {
			counts["other:"+e.GetType().String()]++
		}
	}
	if counts["other:structure"] != 0 {
		t.Errorf("aucune structure/portail ne doit être spawné : %v", counts)
	}
	if counts["resource:dreamberry"]%2 != 0 || counts["trap"]%2 != 0 {
		t.Errorf("toutes les entités doivent former des paires : %v", counts)
	}
}

func TestSpawnAllCreaturePairs_NoPartialSpawn(t *testing.T) {
	app := newSpawnTestApp(3, 3, map[string]bool{"lumifly": true, "specter": true})

	// 2 espèces autorisées → 4 cases nécessaires ; 3 cases libres → rien créé.
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if x == 2 && y == 2 {
				continue
			}
			if _, err := app.World.SpawnTrap("g", board.Position{X: x, Y: y}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if app.spawnAllCreaturePairs("g") {
		t.Error("aucune apparition attendue avec moins de 2*espèces cases libres")
	}
	if got := len(app.World.Entities.GetByType(entity.TypeCreature)); got != 0 {
		t.Errorf("apparition partielle détectée : %d créatures", got)
	}

	// Libère 3 cases supplémentaires → 4 cases libres → 2 paires (4 créatures).
	for i := 0; i < 3; i++ {
		app.World.RemoveEntity(app.World.Entities.GetByType(entity.TypeTrap)[0].GetID())
	}
	if !app.spawnAllCreaturePairs("g") {
		t.Fatal("les paires auraient dû être créées")
	}
	counts := make(map[string]int)
	for _, e := range app.World.Entities.GetByType(entity.TypeCreature) {
		counts[e.(*creature.Creature).Species]++
	}
	if counts["lumifly"] != 2 || counts["specter"] != 2 || len(counts) != 2 {
		t.Errorf("2 exemplaires par espèce attendus, eu %v", counts)
	}
}

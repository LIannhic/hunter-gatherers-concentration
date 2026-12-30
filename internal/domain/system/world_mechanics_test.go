package system

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
)

func TestTileFlippingMechanics_LimitTwo(t *testing.T) {
	w := NewWorld()
	w.Turn = 1

	// Au début du tour, on peut flipper
	if !w.CanFlipTile() {
		t.Error("Should be able to flip at the start of a turn")
	}

	// Premier flip
	w.AddFlippedTile(board.Position{X: 0, Y: 0})
	if w.GetFlippedTilesCount() != 1 {
		t.Errorf("Expected 1 flipped tile, got %d", w.GetFlippedTilesCount())
	}
	if !w.CanFlipTile() {
		t.Error("Should still be able to flip a second tile")
	}

	// Deuxième flip
	w.AddFlippedTile(board.Position{X: 1, Y: 0})
	if w.GetFlippedTilesCount() != 2 {
		t.Errorf("Expected 2 flipped tiles, got %d", w.GetFlippedTilesCount())
	}
	if w.CanFlipTile() {
		t.Error("Should NOT be able to flip a third tile this turn")
	}

	// Changement de tour -> Reset automatique du compteur
	w.Turn = 2
	if w.GetFlippedTilesCount() != 0 {
		t.Errorf("Expected 0 flipped tiles on a new turn, got %d", w.GetFlippedTilesCount())
	}
	if !w.CanFlipTile() {
		t.Error("Should be able to flip again on a new turn")
	}
}

func TestMatchTile(t *testing.T) {
	w := NewWorld()
	w.CreateGrid("test_grid", 4, 4, board.BiomeForest)
	pos := board.Position{X: 1, Y: 1}

	// Pop d'une ressource cachée par défaut
	r, _ := w.SpawnResource("test_grid", "dreamberry", entity.Position(pos))

	// Test Flip (Toggle)
	ent, err := w.FlipTile("test_grid", pos, entity.FlipTop, "player_action")
	if err != nil {
		t.Errorf("FlipTile failed: %v", err)
	}
	if ent.GetState()&entity.Revealed == 0 {
		t.Error("Entity should be revealed after first flip")
	}

	// Test Reveal (Force)
	_, err = w.RevealTile("test_grid", pos, entity.FlipTop, "player_action")
	if err != nil {
		t.Errorf("RevealTile failed: %v", err)
	}
	if ent.GetState()&entity.Revealed == 0 {
		t.Error("Entity should still be revealed after RevealTile")
	}

	// Matcher la tuile
	err = w.MatchTile("test_grid", pos)
	if err != nil {
		t.Fatalf("MatchTile failed: %v", err)
	}

	// Vérifie que l'entité possède bien le bit Matched
	if r.GetState()&entity.Matched == 0 {
		t.Error("Entity state should have the Matched bit flag active")
	}
}

func TestFlipTileLogsOrientationBeforeAndAfter(t *testing.T) {
	w := NewWorld()
	w.CreateGrid("test_grid", 4, 4, board.BiomeDefault)
	pos := board.Position{X: 1, Y: 1}
	r, err := w.SpawnResource("test_grid", "dreamberry", entity.Position(pos))
	if err != nil {
		t.Fatal(err)
	}
	r.SetOrientation(entity.DirSouth)

	orig := os.Stdout
	rd, wr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = wr
	_, err = w.FlipTile("test_grid", pos, entity.FlipTop, "player_action")
	_ = wr.Close()
	os.Stdout = orig
	out, _ := io.ReadAll(rd)
	_ = rd.Close()
	if err != nil {
		t.Fatal(err)
	}

	got := string(out)
	if !strings.Contains(got, "[D4] Tuile ") || !strings.Contains(got, "| orientation South -> North") {
		t.Fatalf("log d'orientation avant/après attendu (South -> North), eu : %q", got)
	}
}

func TestOnlyFlatPlotFlipTogglesMirrored(t *testing.T) {
	pos := board.Position{X: 1, Y: 1}

	// Parcelle plate (SlopeFlat) : chaque retournement inverse Mirrored.
	wFlat := NewWorld()
	wFlat.CreateGrid("flat", 4, 4, board.BiomeDefault)
	rFlat, err := wFlat.SpawnResource("flat", "dreamberry", entity.Position(pos))
	if err != nil {
		t.Fatal(err)
	}
	if rFlat.IsMirrored() {
		t.Fatal("Mirrored doit démarrer à false")
	}
	if _, err := wFlat.FlipTile("flat", pos, entity.FlipTop, "player_action"); err != nil {
		t.Fatal(err)
	}
	if !rFlat.IsMirrored() {
		t.Error("flip caché->révélé sur SlopeFlat doit activer Mirrored")
	}
	if _, err := wFlat.FlipTile("flat", pos, entity.FlipCenter, "system_hide"); err != nil {
		t.Fatal(err)
	}
	if rFlat.IsMirrored() {
		t.Error("flip révélé->caché sur SlopeFlat doit désactiver Mirrored (toggle)")
	}
	if _, err := wFlat.RevealTile("flat", pos, entity.FlipTop, "player_action"); err != nil {
		t.Fatal(err)
	}
	if !rFlat.IsMirrored() {
		t.Error("RevealTile sur SlopeFlat doit activer Mirrored")
	}

	// Parcelle pentue (SlopeTop) : même un flip miroir D4 ne touche pas Mirrored.
	wSlope := NewWorld()
	wSlope.CreateGrid("slope", 4, 4, board.BiomeForest)
	rSlope, err := wSlope.SpawnResource("slope", "dreamberry", entity.Position(pos))
	if err != nil {
		t.Fatal(err)
	}
	grid, _ := wSlope.GetGrid("slope")
	plot, _ := grid.Get(pos)
	plot.Tilt = board.SlopeTop
	if _, err := wSlope.FlipTile("slope", pos, entity.FlipTop, "player_action"); err != nil {
		t.Fatal(err)
	}
	if rSlope.IsMirrored() {
		t.Error("un flip sur parcelle non plate ne doit pas activer Mirrored")
	}
}

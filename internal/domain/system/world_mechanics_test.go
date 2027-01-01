package system

import (
	"fmt"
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
	wantParity := fmt.Sprintf("| miroir %t altSide=%t (plate=%t geom=%t)", r.IsMirrored(), r.GetFacing().AltSide(), r.GetFacing().FlatFlipParity(), r.GetFacing().GeometricParity())
	if !strings.Contains(got, wantParity) {
		t.Fatalf("log AltSide attendu %q, eu : %q", wantParity, got)
	}
}

func TestOnlyFlatPlotHiddenTransitionTogglesFlatFlipParity(t *testing.T) {
	pos := board.Position{X: 1, Y: 1}

	// Parcelle plate (SlopeFlat) : seule la transition Revealed -> Hidden
	// inverse FlatFlipParity ; Hidden -> Revealed et RevealTile la conservent.
	wFlat := NewWorld()
	wFlat.CreateGrid("flat", 4, 4, board.BiomeDefault)
	rFlat, err := wFlat.SpawnResource("flat", "dreamberry", entity.Position(pos))
	if err != nil {
		t.Fatal(err)
	}
	if rFlat.GetFacing().FlatFlipParity() || rFlat.IsMirrored() {
		t.Fatal("la parité doit démarrer à false")
	}
	// Hidden -> Revealed sur SlopeFlat : FlatFlipParity inchangée (false).
	if _, err := wFlat.FlipTile("flat", pos, entity.FlipTop, "player_action"); err != nil {
		t.Fatal(err)
	}
	if rFlat.GetFacing().FlatFlipParity() {
		t.Error("un flip caché->révélé sur SlopeFlat ne doit pas inverser FlatFlipParity")
	}
	if rFlat.IsMirrored() {
		t.Error("un flip caché->révélé ne doit pas activer AltSide")
	}
	// Revealed -> Hidden sur SlopeFlat : FlatFlipParity inversée (false -> true).
	if _, err := wFlat.FlipTile("flat", pos, entity.FlipCenter, "system_hide"); err != nil {
		t.Fatal(err)
	}
	if !rFlat.GetFacing().FlatFlipParity() {
		t.Error("le flip révélé->caché sur SlopeFlat doit inverser FlatFlipParity")
	}
	// RevealTile (Hidden -> Revealed) sur SlopeFlat : FlatFlipParity conservée (true).
	if _, err := wFlat.RevealTile("flat", pos, entity.FlipTop, "player_action"); err != nil {
		t.Fatal(err)
	}
	if !rFlat.GetFacing().FlatFlipParity() {
		t.Error("RevealTile sur SlopeFlat ne doit pas inverser FlatFlipParity")
	}
	if !rFlat.IsMirrored() {
		t.Error("RevealTile doit conserver AltSide")
	}

	// Le masquage sur SlopeFlat bascule AltSide indépendamment de la géométrie D4.
	rFlat.SetState(entity.Revealed)
	rFlat.SetFacing(entity.NewFacing(entity.TransRot90, false))
	if _, err := wFlat.FlipTile("flat", pos, entity.FlipCenter, "system_hide"); err != nil {
		t.Fatal(err)
	}
	if !rFlat.IsMirrored() || !rFlat.GetFacing().FlatFlipParity() {
		t.Fatal("la transition révélé->caché sur SlopeFlat doit activer AltSide et FlatFlipParity")
	}
	if _, err := wFlat.RevealTile("flat", pos, entity.FlipLeft, "player_action"); err != nil {
		t.Fatal(err)
	}
	if got := rFlat.GetFacing().Transform(); got != entity.TransMirrorD1 {
		t.Errorf("Transform attendu MirrorD1 après clic left, eu %v", got)
	}
	if !rFlat.IsMirrored() || !rFlat.GetFacing().AltSide() {
		t.Error("le clic Rot90 -> MirrorD1 ne doit jamais éteindre AltSide")
	}

	// Parcelle pentue (SlopeTop) : aucun flip ne touche FlatFlipParity ni AltSide.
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
	if rSlope.GetFacing().FlatFlipParity() {
		t.Error("un flip caché->révélé sur parcelle non plate ne doit pas activer FlatFlipParity")
	}
	if rSlope.IsMirrored() || !rSlope.GetFacing().GeometricParity() {
		t.Error("AltSide doit rester false sur parcelle pentue malgré la réflexion D4")
	}
	if _, err := wSlope.FlipTile("slope", pos, entity.FlipCenter, "system_hide"); err != nil {
		t.Fatal(err)
	}
	if rSlope.GetFacing().FlatFlipParity() {
		t.Error("un flip révélé->caché sur parcelle non plate ne doit pas activer FlatFlipParity")
	}
}

func TestAltSideTogglesOnRepeatedFlatPlotHideCycles(t *testing.T) {
	pos := board.Position{X: 1, Y: 1}
	w := NewWorld()
	w.CreateGrid("flat", 4, 4, board.BiomeDefault)
	r, err := w.SpawnResource("flat", "dreamberry", entity.Position(pos))
	if err != nil {
		t.Fatal(err)
	}

	r.SetState(entity.Revealed)
	r.SetFacing(entity.NewFacing(entity.TransIdentity, false))
	if _, err := w.FlipTile("flat", pos, entity.FlipCenter, "system_hide"); err != nil {
		t.Fatal(err)
	}
	if !r.GetFacing().AltSide() || !r.IsMirrored() {
		t.Fatal("le premier masquage sur parcelle plate doit activer AltSide")
	}

	for cycle := 1; cycle <= 3; cycle++ {
		if _, err := w.RevealTile("flat", pos, entity.FlipLeft, "player_action"); err != nil {
			t.Fatal(err)
		}
		wantAltSide := cycle%2 == 1
		if r.GetFacing().AltSide() != wantAltSide || r.IsMirrored() != wantAltSide {
			t.Fatalf("cycle %d: RevealTile doit conserver AltSide=%t", cycle, wantAltSide)
		}

		if _, err := w.FlipTile("flat", pos, entity.FlipCenter, "system_hide"); err != nil {
			t.Fatal(err)
		}
		wantAltSide = !wantAltSide
		if r.GetFacing().AltSide() != wantAltSide || r.IsMirrored() != wantAltSide {
			t.Fatalf("cycle %d: le masquage suivant doit basculer AltSide à %t", cycle, wantAltSide)
		}
	}
}

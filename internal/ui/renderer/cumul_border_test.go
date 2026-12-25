package renderer

import (
	"image/color"
	"math"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestCumulBorderPolygonVertexCount(t *testing.T) {
	cases := map[int]int{
		1: 8,  // octogone
		2: 20, // octogone + 4 pointes cardinales (8 sommets + 4×3)
		3: 32, // octogone + 8 pointes (8 sommets + 8×3)
		4: 32, // plafonné à 2 rangées de pointes
		8: 32,
	}
	for level, want := range cases {
		pts := cumulBorderPolygon(level)
		if len(pts) != want {
			t.Errorf("niveau %d : attendu %d sommets, obtenu %d", level, want, len(pts))
		}
		for i, p := range pts {
			if p[0] < 0 || p[0] > 1 || p[1] < 0 || p[1] > 1 {
				t.Errorf("niveau %d, sommet %d hors des bornes [0,1]² : %v", level, i, p)
			}
		}
	}
}

func TestCumulBorderPolygonSymmetry(t *testing.T) {
	const eps = 1e-4
	for level := 1; level <= 4; level++ {
		pts := cumulBorderPolygon(level)
		for _, p := range pts {
			// Symétrie D4 : miroir horizontal (1-x, y) et rotation 90° (1-y, x).
			foundMirror, foundRot90 := false, false
			for _, q := range pts {
				if math.Abs(float64(q[0]-(1-p[0]))) < eps && math.Abs(float64(q[1]-p[1])) < eps {
					foundMirror = true
				}
				if math.Abs(float64(q[0]-(1-p[1]))) < eps && math.Abs(float64(q[1]-p[0])) < eps {
					foundRot90 = true
				}
			}
			if !foundMirror {
				t.Errorf("niveau %d : sommet %v sans symétrique horizontal", level, p)
			}
			if !foundRot90 {
				t.Errorf("niveau %d : sommet %v sans rotation 90°", level, p)
			}
		}
	}
}

func TestCumulBorderColor(t *testing.T) {
	cases := map[int]color.RGBA{
		1: {120, 200, 80, 255},
		2: {180, 160, 30, 255},
		3: {200, 120, 20, 255},
		4: {200, 50, 50, 255},
		6: {200, 50, 50, 255},
	}
	for level, want := range cases {
		if got := cumulBorderColor(level); got != want {
			t.Errorf("niveau %d : couleur %v, attendu %v", level, got, want)
		}
	}
}

func TestMapCumulPolygonToQuad(t *testing.T) {
	const size = 80
	quad := []ebiten.Vertex{
		{DstX: 0, DstY: 0},
		{DstX: size, DstY: 0},
		{DstX: size, DstY: size},
		{DstX: 0, DstY: size},
	}
	pts := [][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0.5, 0.5}}
	mapped := mapCumulPolygonToQuad(pts, quad)
	want := [][2]float32{{0, 0}, {size, 0}, {size, size}, {0, size}, {size / 2, size / 2}}
	for i := range want {
		if mapped[i] != want[i] {
			t.Errorf("sommet %d : obtenu %v, attendu %v", i, mapped[i], want[i])
		}
	}

	// Sur un quad incliné, le centre normalisé tombe au centre des 4 sommets.
	tilted := []ebiten.Vertex{
		{DstX: 10, DstY: 12},
		{DstX: 92, DstY: 8},
		{DstX: 88, DstY: 95},
		{DstX: 6, DstY: 90},
	}
	center := mapCumulPolygonToQuad([][2]float32{{0.5, 0.5}}, tilted)[0]
	wantX := (tilted[0].DstX + tilted[1].DstX + tilted[2].DstX + tilted[3].DstX) / 4
	wantY := (tilted[0].DstY + tilted[1].DstY + tilted[2].DstY + tilted[3].DstY) / 4
	if math.Abs(float64(center[0]-wantX)) > 1e-4 || math.Abs(float64(center[1]-wantY)) > 1e-4 {
		t.Errorf("centre mapé %v, attendu (%v, %v)", center, wantX, wantY)
	}
}

func TestDrawCumulBorderSmoke(t *testing.T) {
	img := ebiten.NewImage(100, 100)
	defer img.Deallocate()
	quad := []ebiten.Vertex{
		{DstX: 10, DstY: 10},
		{DstX: 90, DstY: 10},
		{DstX: 90, DstY: 90},
		{DstX: 10, DstY: 90},
	}
	for level := 1; level <= 4; level++ {
		sprite := assets.GenerateCumulBorderSprite(88, level)
		for _, a := range []float32{0, 0.5, 1} {
			drawCumulBorder(img, sprite, quad, a)
		}
		sprite.Deallocate()
	}
}

func TestCumulFramePolygon(t *testing.T) {
	square := cumulFramePolygon(0)
	if len(square) != 4 {
		t.Fatalf("niveau 0 : attendu un carré de 4 sommets, obtenu %d", len(square))
	}
	for level := 1; level <= 4; level++ {
		frame := cumulFramePolygon(level)
		border := cumulBorderPolygon(level)
		if len(frame) != len(border) {
			t.Fatalf("niveau %d : cadre %d sommets, liseré %d", level, len(frame), len(border))
		}
		for i := range frame {
			if frame[i] != border[i] {
				t.Errorf("niveau %d, sommet %d : cadre %v != liseré %v", level, i, frame[i], border[i])
			}
		}
	}
}

func pointInCumulPolygon(pts [][2]float32, x, y float32) bool {
	inside := false
	for i, j := 0, len(pts)-1; i < len(pts); i++ {
		xi, yi := pts[i][0], pts[i][1]
		xj, yj := pts[j][0], pts[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}

func TestDrawCumulFillMatchesLisere(t *testing.T) {
	quad := []ebiten.Vertex{
		{DstX: 10, DstY: 10},
		{DstX: 90, DstY: 10},
		{DstX: 90, DstY: 90},
		{DstX: 10, DstY: 90},
	}
	fill := mapCumulPolygonToQuad(scaleCumulPolygon(cumulBorderPolygon(2), 0.96), quad)
	if !pointInCumulPolygon(fill, 50, 50) {
		t.Error("le centre devrait être à l'intérieur du fond polygonal")
	}
	if !pointInCumulPolygon(fill, 50, 13) {
		t.Error("la pointe cardinale haute devrait être remplie")
	}
	if pointInCumulPolygon(fill, 14, 14) {
		t.Error("le coin extérieur (chanfrein) ne devrait pas être rempli")
	}

	// Rendu effectif (sans lecture de pixels : indisponible hors boucle Ebiten).
	img := ebiten.NewImage(100, 100)
	defer img.Deallocate()
	white := ebiten.NewImage(1, 1)
	defer white.Deallocate()
	white.Fill(color.White)
	drawCumulFill(img, white, quad, 2, color.RGBA{60, 55, 70, 255}, 1)
}

func TestDrawCumulButtonFrameSmoke(t *testing.T) {
	img := ebiten.NewImage(100, 100)
	defer img.Deallocate()
	for level := 0; level <= 4; level++ {
		sprite := assets.GenerateCumulButtonFrameSprite(32, level)
		drawCumulButtonFrame(img, sprite, 10, 10, 40, color.White)
		sprite.Deallocate()
	}
}

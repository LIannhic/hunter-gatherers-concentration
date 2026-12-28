package renderer

import (
	"image/color"
	"math"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
)

// TestFlipSideScaleEnvelope vérifie l'enveloppe asymétrique de la bascule :
// bord de clic déjà agrandi au départ puis au pic, bord opposé normal au départ
// puis réduit au pic, les deux revenant à 1.0 en fin d'animation.
func TestFlipSideScaleEnvelope(t *testing.T) {
	dirs := []entity.FlipDirection{
		entity.FlipLeft, entity.FlipRight, entity.FlipTop, entity.FlipBottom,
		entity.FlipTopLeft, entity.FlipTopRight, entity.FlipBottomRight, entity.FlipBottomLeft,
	}
	for _, dir := range dirs {
		near, far := -1, -1
		for i := 0; i < 4; i++ {
			switch flipNearWeight(dir, i) {
			case 1:
				near = i
			case 0:
				far = i
			}
		}
		if near < 0 || far < 0 {
			t.Fatalf("%v : sommets proche/opposé introuvables", dir)
		}

		startNear, startFar := flipSideScale(dir, near, 0), flipSideScale(dir, far, 0)
		if startNear <= 1.0 || startFar != 1.0 {
			t.Errorf("%v t=0 : proche=%v (attendu >1), opposé=%v (attendu 1)", dir, startNear, startFar)
		}
		peakNear, peakFar := flipSideScale(dir, near, 0.5), flipSideScale(dir, far, 0.5)
		if peakNear <= startNear || peakFar >= 1.0 {
			t.Errorf("%v t=0.5 : proche=%v (attendu >%v), opposé=%v (attendu <1)", dir, peakNear, startNear, peakFar)
		}
		endNear, endFar := flipSideScale(dir, near, 1), flipSideScale(dir, far, 1)
		if endNear != 1.0 || endFar != 1.0 {
			t.Errorf("%v t=1 : proche=%v opposé=%v, attendu 1/1", dir, endNear, endFar)
		}
		for _, tt := range []float64{0, 0.25, 0.5, 0.75, 1} {
			for i := 0; i < 4; i++ {
				s := flipSideScale(dir, i, tt)
				if s < 0.5 || s > 1.5 {
					t.Errorf("%v t=%v sommet %d : facteur hors bornes %v", dir, tt, i, s)
				}
			}
		}
	}
}

// TestFlipSideScaleExtrusionCoherence vérifie que l'extrusion suit les sommets
// modulés sans inverser le sens de la tranche ni créer d'auto-intersection.
func TestFlipSideScaleExtrusionCoherence(t *testing.T) {
	r := NewBoardRenderer(assets.NewManager())
	const tx, ty float32 = 100, 100
	s := float32(ui.FaceSize)
	thick := float32(ui.FlipThickness)
	cx, cy := tx+s/2, ty+s/2
	clr := color.RGBA{100, 180, 255, 180}

	dirs := []entity.FlipDirection{
		entity.FlipLeft, entity.FlipRight, entity.FlipTop, entity.FlipBottom,
		entity.FlipTopLeft, entity.FlipTopRight, entity.FlipBottomRight, entity.FlipBottomLeft,
	}
	// Décalage de tranche attendu (côté du sens de bascule, non inversé).
	offsets := map[entity.FlipDirection][2]float32{
		entity.FlipLeft:        {-thick, 0},
		entity.FlipRight:       {thick, 0},
		entity.FlipTop:         {0, -thick},
		entity.FlipBottom:      {0, thick},
		entity.FlipTopLeft:     {-thick * 0.707, -thick * 0.707},
		entity.FlipTopRight:    {thick * 0.707, -thick * 0.707},
		entity.FlipBottomLeft:  {-thick * 0.707, thick * 0.707},
		entity.FlipBottomRight: {thick * 0.707, thick * 0.707},
	}

	cross2D := func(a, b, c [2]float32) float32 {
		return (b[0]-a[0])*(c[1]-b[1]) - (b[1]-a[1])*(c[0]-b[0])
	}

	for _, dir := range dirs {
		for _, tt := range []float64{0, 0.25, 0.5, 0.75, 1} {
			tp := smoothProgress(tt)
			g := r.createGeometry()
			r.initVerts(g.V)
			g.V[0].DstX, g.V[0].DstY = tx, ty
			g.V[1].DstX, g.V[1].DstY = tx+s, ty
			g.V[2].DstX, g.V[2].DstY = tx+s, ty+s
			g.V[3].DstX, g.V[3].DstY = tx, ty+s

			for i := 0; i < 4; i++ {
				sc := flipSideScale(dir, i, tp)
				g.V[i].DstX = cx + (g.V[i].DstX-cx)*sc
				g.V[i].DstY = cy + (g.V[i].DstY-cy)*sc
			}

			// Pas de retournement de la face (hors écrasement exact à t=0.5).
			if math.Abs(tp-0.5) > 1e-6 {
				for i := 0; i < 4; i++ {
					a := [2]float32{g.V[i].DstX, g.V[i].DstY}
					b := [2]float32{g.V[(i+1)%4].DstX, g.V[(i+1)%4].DstY}
					c := [2]float32{g.V[(i+2)%4].DstX, g.V[(i+2)%4].DstY}
					if cross2D(a, b, c) <= 0 {
						t.Errorf("%v t=%v : face non convexe au coin %d", dir, tt, i)
					}
				}
			}

			r.extrude(g.V, dir, false, 0, float32(tp), clr)
			thicknessAnim := 1 + float32(math.Sin(tp*math.Pi))*0.6
			wantDX := offsets[dir][0] * thicknessAnim
			wantDY := offsets[dir][1] * thicknessAnim
			for i := 0; i < 4; i++ {
				gotDX := g.V[4+i].DstX - g.V[i].DstX
				gotDY := g.V[4+i].DstY - g.V[i].DstY
				if math.Abs(float64(gotDX-wantDX)) > 1e-3 || math.Abs(float64(gotDY-wantDY)) > 1e-3 {
					t.Errorf("%v t=%v sommet %d : extrusion (%v,%v), attendu (%v,%v)",
						dir, tt, i, gotDX, gotDY, wantDX, wantDY)
				}
			}
		}
	}
}

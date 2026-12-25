package assets

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// CumulBorderColor renvoie la couleur du liseré de fusion selon le niveau de cumul.
// Palette conservée : vert doux -> jaune doré -> orange ambré -> rouge profond.
func CumulBorderColor(level int) color.RGBA {
	switch {
	case level >= 4:
		return color.RGBA{200, 50, 50, 255}
	case level == 3:
		return color.RGBA{200, 120, 20, 255}
	case level == 2:
		return color.RGBA{180, 160, 30, 255}
	default:
		return color.RGBA{120, 200, 80, 255}
	}
}

// CumulBorderSpikeRings renvoie le nombre de rangées de pointes ajoutées à l'octogone :
// niveau 1 = octogone seul, niveau 2 = 4 pointes cardinales, niveau 3+ = 8 pointes.
func CumulBorderSpikeRings(level int) int {
	return min(2, max(0, level-1))
}

// CumulBorderPolygon construit le contour du liseré en coordonnées normalisées [0,1]².
// Base : octogone régulier inscrit dans un carré central (demi-côté h), auquel on
// ajoute une pointe triangulaire étroite au milieu des 4 côtés cardinaux (niveau 2),
// puis des 4 côtés diagonaux (niveau 3+). L'ordre des sommets est horaire (axe Y vers le bas).
func CumulBorderPolygon(level int) [][2]float32 {
	rings := CumulBorderSpikeRings(level)

	var h float32
	switch rings {
	case 0:
		h = 0.44
	case 1:
		h = 0.40
	default:
		h = 0.37
	}

	chamfer := h * float32(math.Tan(math.Pi/8))
	octagon := [8][2]float32{
		{0.5 + h, 0.5 + chamfer}, // k=0 : extrémité haute du côté droit
		{0.5 + chamfer, 0.5 + h}, // k=1 : extrémité droite du côté bas
		{0.5 - chamfer, 0.5 + h}, // k=2 : extrémité gauche du côté bas
		{0.5 - h, 0.5 + chamfer}, // k=3 : extrémité basse du côté gauche
		{0.5 - h, 0.5 - chamfer}, // k=4 : extrémité haute du côté gauche
		{0.5 - chamfer, 0.5 - h}, // k=5 : extrémité gauche du côté haut
		{0.5 + chamfer, 0.5 - h}, // k=6 : extrémité droite du côté haut
		{0.5 + h, 0.5 - chamfer}, // k=7 : extrémité basse du côté droit
	}

	pts := make([][2]float32, 0, 8+12*rings)
	for k := 0; k < 8; k++ {
		a, b := octagon[k], octagon[(k+1)%8]
		pts = append(pts, a)

		// k impair = côté cardinal (bas, gauche, haut, droite), k pair = chanfrein diagonal.
		spiked := (k%2 == 1 && rings >= 1) || (k%2 == 0 && rings >= 2)
		if spiked {
			dx, dy := b[0]-a[0], b[1]-a[1]
			length := float32(math.Hypot(float64(dx), float64(dy)))
			tx, ty := dx/length, dy/length // tangente dans le sens du contour
			nx, ny := ty, -tx              // normale sortante (contour horaire, Y vers le bas)
			mx, my := (a[0]+b[0])/2, (a[1]+b[1])/2

			halfBase, depth := float32(0.055), float32(0.085)
			if k%2 == 1 {
				halfBase, depth = 0.085, 0.095
			}
			pts = append(pts,
				[2]float32{mx - halfBase*tx, my - halfBase*ty},
				[2]float32{mx + depth*nx, my + depth*ny},
				[2]float32{mx + halfBase*tx, my + halfBase*ty},
			)
		}
	}
	return pts
}

// CumulFramePolygon renvoie le polygone du cadre d'icône des boutons contextuels :
// carré au niveau 0, puis la même silhouette que le liseré de fusion.
func CumulFramePolygon(level int) [][2]float32 {
	if level <= 0 {
		return [][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	}
	return CumulBorderPolygon(level)
}

// ScaleCumulPolygon dilate/rétracte un contour autour du centre de la tuile.
func ScaleCumulPolygon(pts [][2]float32, scale float32) [][2]float32 {
	out := make([][2]float32, len(pts))
	for i, p := range pts {
		out[i] = [2]float32{
			0.5 + (p[0]-0.5)*scale,
			0.5 + (p[1]-0.5)*scale,
		}
	}
	return out
}

// MapCumulPolygonToQuad projette un contour normalisé [0,1]² sur un quad
// (TL, TR, BR, BL) par interpolation bilinéaire.
func MapCumulPolygonToQuad(pts [][2]float32, quad [4][2]float32) [][2]float32 {
	out := make([][2]float32, len(pts))
	for i, p := range pts {
		u, w := p[0], p[1]
		out[i] = [2]float32{
			(1-u)*(1-w)*quad[0][0] + u*(1-w)*quad[1][0] + u*w*quad[2][0] + (1-u)*w*quad[3][0],
			(1-u)*(1-w)*quad[0][1] + u*(1-w)*quad[1][1] + u*w*quad[2][1] + (1-u)*w*quad[3][1],
		}
	}
	return out
}

// GenerateCumulTile génère une tuile de fusion d'un niveau donné, sans entité :
// fond de tuile révélée + remplissage polygonal + double liseré (atlas / debug visuel).
func GenerateCumulTile(size int, level int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(ThemeDefault.RevealedBg)

	// Quadrillage subtil identique à la tuile révélée
	gridSpacing := float32(size / 4)
	for i := float32(1); i < 4; i++ {
		vector.StrokeLine(img, i*gridSpacing, 0, i*gridSpacing, float32(size), 1, ThemeDefault.RevealedPattern, true)
		vector.StrokeLine(img, 0, i*gridSpacing, float32(size), i*gridSpacing, 1, ThemeDefault.RevealedPattern, true)
	}
	vector.StrokeRect(img, 1, 1, float32(size-2), float32(size-2), 2, ThemeDefault.HiddenBorder, true)

	if level <= 0 {
		return img
	}

	s := float32(size)
	quad := [4][2]float32{{0, 0}, {s, 0}, {s, s}, {0, s}}
	base := CumulBorderPolygon(level)

	// Fond polygonal neutre (sans silhouette d'entité)
	filled := MapCumulPolygonToQuad(ScaleCumulPolygon(base, 0.96), quad)
	var path vector.Path
	path.MoveTo(filled[0][0], filled[0][1])
	for _, p := range filled[1:] {
		path.LineTo(p[0], p[1])
	}
	path.Close()
	fillColor := color.RGBA{95, 72, 58, 255}
	vertices, indices := path.AppendVerticesAndIndicesForFilling(nil, nil)
	fr, fg, fb, fa := float32(fillColor.R)/255, float32(fillColor.G)/255, float32(fillColor.B)/255, float32(fillColor.A)/255
	for i := range vertices {
		vertices[i].SrcX, vertices[i].SrcY = 0.5, 0.5
		vertices[i].ColorR, vertices[i].ColorG, vertices[i].ColorB, vertices[i].ColorA = fr, fg, fb, fa
	}
	white := ebiten.NewImage(1, 1)
	white.Fill(color.White)
	img.DrawTriangles(vertices, indices, white, &ebiten.DrawTrianglesOptions{AntiAlias: true})
	white.Deallocate()

	// Liseré pré-rendu une seule fois (contour sombre + couleur + filet interne).
	border := GenerateCumulBorderSprite(size, level)
	img.DrawImage(border, nil)
	border.Deallocate()
	return img
}

// GenerateCumulBorderSprite génère une sprite transparente du liseré de fusion
// (contour sombre + couleur de niveau + filet interne dès le niveau 2).
// Pré-rendue au démarrage pour éviter les appels vector.StrokeLine par frame en WASM.
func GenerateCumulBorderSprite(size int, level int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	if level <= 0 {
		return img
	}

	s := float32(size)
	quad := [4][2]float32{{0, 0}, {s, 0}, {s, s}, {0, s}}
	base := CumulBorderPolygon(level)
	bright := CumulBorderColor(level)
	widthScale := s / 88 // référence : 88px (taille des tuiles)

	strokeCumulTilePolygon(img, MapCumulPolygonToQuad(base, quad), 3.5*widthScale, color.RGBA{20, 15, 25, 235})
	strokeCumulTilePolygon(img, MapCumulPolygonToQuad(ScaleCumulPolygon(base, 0.96), quad), 2*widthScale, bright)
	if level >= 2 {
		highlight := color.RGBA{
			R: uint8(min(255, int(bright.R)+55)),
			G: uint8(min(255, int(bright.G)+55)),
			B: uint8(min(255, int(bright.B)+55)),
			A: 220,
		}
		strokeCumulTilePolygon(img, MapCumulPolygonToQuad(ScaleCumulPolygon(base, 0.91), quad), 1*widthScale, highlight)
	}
	return img
}

// GenerateCumulButtonFrameSprite génère une sprite blanche transparente du cadre
// d'icône de bouton selon le niveau de cumul ; le renderer la teinte avec la
// couleur du bouton via ColorScale (forme seule, couleur inchangée).
func GenerateCumulButtonFrameSprite(size int, level int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	s := float32(size)
	quad := [4][2]float32{{0, 0}, {s, 0}, {s, s}, {0, s}}
	pts := MapCumulPolygonToQuad(CumulFramePolygon(level), quad)
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		vector.StrokeLine(img, a[0], a[1], b[0], b[1], max(1, s/32), color.White, true)
	}
	return img
}

func strokeCumulTilePolygon(dst *ebiten.Image, pts [][2]float32, width float32, clr color.Color) {
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		vector.StrokeLine(dst, a[0], a[1], b[0], b[1], width, clr, true)
	}
}

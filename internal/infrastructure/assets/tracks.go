// Package assets - Indices de traces (mud, griffes, etc.)
//
// ⚠️  ASSETS TEMPORAIRES / PLACEHOLDERS
// Ces indices sont générés procéduralement avec fonds transparents
// pour se superposer aux autres assets. À remplacer par des sprites
// finaux avant la release.
//
// TODO: Remplacer par des assets finaux avant release
package assets

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TrackPalette contient les couleurs pour chaque type de trace
type TrackPalette struct {
	Primary   color.Color
	Secondary color.Color
	Shadow    color.Color
	Alpha     uint8 // Transparence
}

// Palettes des traces
var (
	// Mud - Boue / empreintes dans la terre
	MudPalette = TrackPalette{
		Primary:   color.RGBA{120, 100, 80, 180},  // Brun terreux semi-transparent
		Secondary: color.RGBA{150, 130, 110, 150}, // Brun clair
		Shadow:    color.RGBA{80, 60, 40, 200},    // Brun foncé
		Alpha:     180,
	}

	// Claws - Griffes / marques de griffes
	ClawsPalette = TrackPalette{
		Primary:   color.RGBA{200, 100, 100, 150}, // Rouge-brun semi-transparent
		Secondary: color.RGBA{255, 150, 150, 120}, // Rose clair
		Shadow:    color.RGBA{150, 50, 50, 200},   // Rouge foncé
		Alpha:     150,
	}

	// BrokenGrass - Herbe cassée / végétation écrasée
	BrokenGrassPalette = TrackPalette{
		Primary:   color.RGBA{100, 140, 60, 140},  // Vert herbe semi-transparent
		Secondary: color.RGBA{150, 180, 100, 110}, // Vert clair
		Shadow:    color.RGBA{70, 100, 40, 180},   // Vert foncé
		Alpha:     140,
	}

	// Footprints - Empreintes de pas
	FootprintsPalette = TrackPalette{
		Primary:   color.RGBA{100, 100, 100, 130}, // Gris semi-transparent
		Secondary: color.RGBA{150, 150, 150, 100}, // Gris clair
		Shadow:    color.RGBA{60, 60, 60, 170},    // Gris foncé
		Alpha:     130,
	}

	// IntentBeam - Rayon d'intention d'attaque
	IntentBeamPalette = TrackPalette{
		Primary:   color.RGBA{255, 100, 100, 180}, // Rouge lumineux
		Secondary: color.RGBA{255, 200, 200, 150}, // Rose très clair
		Shadow:    color.RGBA{200, 50, 50, 220},   // Rouge intense
		Alpha:     180,
	}

	// IntentThreat - Marqueur blanc de menace
	IntentThreatPalette = TrackPalette{
		Primary: color.RGBA{255, 255, 255, 120},
		Alpha:   120,
	}

	// IntentBeamWhite - Version blanche du rayon d'intention
	IntentBeamWhitePalette = TrackPalette{
		Primary:   color.RGBA{255, 255, 255, 180},
		Secondary: color.RGBA{255, 255, 255, 150},
		Shadow:    color.RGBA{200, 200, 200, 220},
		Alpha:     180,
	}
)

// generateMudTrack crée l'indice de trace dans la boue
func generateMudTrack(size int, p TrackPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	// Fond transparent
	img.Fill(color.RGBA{0, 0, 0, 0})

	centerX := float32(size / 2)
	centerY := float32(size/2) + 8 // Décalé vers le bas

	// Empreinte principale (irrégulière)
	vector.DrawFilledCircle(img, centerX, centerY, float32(size/5), p.Primary, true)
	// Ombres pour donner de la profondeur
	vector.DrawFilledCircle(img, centerX-3, centerY+2, float32(size/6), p.Shadow, true)
	vector.DrawFilledCircle(img, centerX+2, centerY-2, float32(size/7), p.Secondary, true)

	// Détails de boue éclaboussée
	vector.DrawFilledCircle(img, centerX-8, centerY-8, 2, p.Secondary, true)
	vector.DrawFilledCircle(img, centerX+7, centerY+7, 2, p.Secondary, true)

	return img
}

// generateClawsTrack crée l'indice de griffes (3 petites encoches discrètes)
func generateClawsTrack(size int, p TrackPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	// Fond transparent
	img.Fill(color.RGBA{0, 0, 0, 0})

	centerX := float32(size / 2)
	centerY := float32(size / 2)

	// Trois petites encoches discrètes en haut
	encokeWidth := float32(1.5)
	encokeLengths := []float32{8, 6, 8} // Longueurs variables pour plus de discrétion

	// Gauche
	vector.StrokeLine(img, centerX-6, centerY-8, centerX-6, centerY-8-encokeLengths[0], encokeWidth, p.Shadow, true)
	// Centre
	vector.StrokeLine(img, centerX, centerY-12, centerX, centerY-12-encokeLengths[1], encokeWidth, p.Shadow, true)
	// Droite
	vector.StrokeLine(img, centerX+6, centerY-8, centerX+6, centerY-8-encokeLengths[2], encokeWidth, p.Shadow, true)

	return img
}

// generateBrokenGrassTrack crée l'indice d'herbe cassée
func generateBrokenGrassTrack(size int, p TrackPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	// Fond transparent
	img.Fill(color.RGBA{0, 0, 0, 0})

	centerX := float32(size / 2)
	centerY := float32(size / 2)

	// Herbe cassée - plusieurs traits croisés
	// Trait principal
	vector.StrokeLine(img, centerX-10, centerY-8, centerX+10, centerY+8, 2, p.Primary, true)
	// Trait secondaire
	vector.StrokeLine(img, centerX-8, centerY+10, centerX+12, centerY-6, 2, p.Primary, true)
	// Petits brins
	vector.StrokeLine(img, centerX-5, centerY-12, centerX-2, centerY-6, 1, p.Secondary, true)
	vector.StrokeLine(img, centerX+6, centerY+10, centerX+8, centerY+4, 1, p.Secondary, true)

	// Tache d'humidité ou d'écrasement
	vector.DrawFilledCircle(img, centerX, centerY, float32(size/6), p.Shadow, true)

	return img
}

// drawColoredPath remplit et/ou contourne un vector.Path avec la couleur donnée
func drawColoredPath(dst *ebiten.Image, path *vector.Path, fillColor color.Color, strokeColor color.Color, strokeWidth float32) {
	whiteImage := ebiten.NewImage(3, 3)
	whiteImage.Fill(color.White)

	if fillColor != nil {
		vertices, indices := path.AppendVerticesAndIndicesForFilling(nil, nil)
		r, g, b, a := fillColor.RGBA()
		for i := range vertices {
			vertices[i].SrcX = 1
			vertices[i].SrcY = 1
			vertices[i].ColorR = float32(r) / 0xffff
			vertices[i].ColorG = float32(g) / 0xffff
			vertices[i].ColorB = float32(b) / 0xffff
			vertices[i].ColorA = float32(a) / 0xffff
		}
		dst.DrawTriangles(vertices, indices, whiteImage, &ebiten.DrawTrianglesOptions{})
	}

	if strokeColor != nil && strokeWidth > 0 {
		strokeVertices, strokeIndices := path.AppendVerticesAndIndicesForStroke(nil, nil, &vector.StrokeOptions{
			Width:    strokeWidth,
			LineJoin: vector.LineJoinRound,
		})
		r, g, b, a := strokeColor.RGBA()
		for i := range strokeVertices {
			strokeVertices[i].SrcX = 1
			strokeVertices[i].SrcY = 1
			strokeVertices[i].ColorR = float32(r) / 0xffff
			strokeVertices[i].ColorG = float32(g) / 0xffff
			strokeVertices[i].ColorB = float32(b) / 0xffff
			strokeVertices[i].ColorA = float32(a) / 0xffff
		}
		dst.DrawTriangles(strokeVertices, strokeIndices, whiteImage, &ebiten.DrawTrianglesOptions{})
	}
}

// rotatePoint fait pivoter un point (x, y) autour de (cx, cy) d'un angle en radians
func rotatePoint(x, y, cx, cy, angle float32) (float32, float32) {
	s, c := float32(math.Sin(float64(angle))), float32(math.Cos(float64(angle)))
	dx, dy := x-cx, y-cy
	return cx + dx*c - dy*s, cy + dx*s + dy*c
}

// drawSingleFootRight dessine une empreinte humaine orientée vers la droite (+X).
// mirrorY == false : pied du haut (voûte vers +Y, gros orteil vers +Y).
// mirrorY == true  : pied du bas (voûte vers -Y, gros orteil vers -Y).
func drawSingleFootRight(dst *ebiten.Image, originX, originY, scale, tilt float32, mirrorY bool, p TrackPalette) {
	signY := float32(1.0)
	if mirrorY {
		signY = -1.0
	}

	pt := func(lx, ly float32) (float32, float32) {
		wx := originX + lx*scale
		wy := originY + (ly * signY)*scale
		return rotatePoint(wx, wy, originX, originY, tilt)
	}

	// Silhouette de la plante : talon à gauche (-lx), avant-pied à droite (+lx)
	var sole vector.Path
	x0, y0 := pt(-15, -5.2)
	sole.MoveTo(x0, y0)

	// Bord supérieur / externe vers l'avant-pied
	c1x, c1y := pt(-5, -7.2)
	c2x, c2y := pt(6, -8.2)
	x1, y1 := pt(12, -6.5)
	sole.CubicTo(c1x, c1y, c2x, c2y, x1, y1)

	// Bout de l'avant-pied vers la zone du gros orteil
	c3x, c3y := pt(14.5, -4.0)
	c4x, c4y := pt(14.5, 2.5)
	x2, y2 := pt(12, 6.2)
	sole.CubicTo(c3x, c3y, c4x, c4y, x2, y2)

	// Bord inférieur / interne avec voûte plantaire marquée
	c5x, c5y := pt(5, 4.2)
	c6x, c6y := pt(-5, 3.2)
	x3, y3 := pt(-15, 5.2)
	sole.CubicTo(c5x, c5y, c6x, c6y, x3, y3)

	// Talon arrondi à gauche
	c7x, c7y := pt(-19.5, 3.5)
	c8x, c8y := pt(-19.5, -3.5)
	sole.CubicTo(c7x, c7y, c8x, c8y, x0, y0)
	sole.Close()

	drawColoredPath(dst, &sole, p.Primary, p.Shadow, 1.15*scale)

	// Zones d'appui (talon + coussinet sous les métatarses)
	heelX, heelY := pt(-15.2, 0)
	vector.DrawFilledCircle(dst, heelX, heelY, 3.3*scale, p.Shadow, true)

	ballX, ballY := pt(8.5, -0.5)
	vector.DrawFilledCircle(dst, ballX, ballY, 4.0*scale, p.Secondary, true)

	// Cinq orteils dégressifs (gros orteil côté intérieur +Y avant mirrorY, petit orteil côté extérieur -Y)
	type toeSpec struct {
		lx, ly, r float32
	}
	toes := []toeSpec{
		{lx: 16.5, ly: 5.0, r: 2.0},  // Gros orteil
		{lx: 17.6, ly: 1.5, r: 1.55}, // 2e orteil
		{lx: 17.2, ly: -1.6, r: 1.35}, // 3e orteil
		{lx: 16.0, ly: -4.2, r: 1.15}, // 4e orteil
		{lx: 14.3, ly: -6.3, r: 0.95}, // Petit orteil
	}

	for _, t := range toes {
		tx, ty := pt(t.lx, t.ly)
		vector.DrawFilledCircle(dst, tx, ty, t.r*scale, p.Primary, true)
		vector.StrokeCircle(dst, tx, ty, t.r*scale, 0.8*scale, p.Shadow, true)
	}
}

// generateFootprintTrack crée deux empreintes humaines côte à côte orientées vers la droite (taille réduite de 30 %)
func generateFootprintTrack(size int, p TrackPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{0, 0, 0, 0})

	cx := float32(size) / 2
	cy := float32(size) / 2
	scale := (float32(size) / 64.0) * 0.70 // Réduction de 30 % de la taille des empreintes

	// Empreinte du haut : légèrement en retrait vers la gauche, inclinaison subtile
	drawSingleFootRight(img, cx-2.5*scale, cy-11.5*scale, scale*0.95, 0.06, false, p)

	// Empreinte du bas : légèrement avancée vers la droite, inclinaison subtile opposée
	drawSingleFootRight(img, cx+2.5*scale, cy+11.5*scale, scale*0.95, -0.06, true, p)

	return img
}

// generateIntentBeam crée une éclaboussure de sang générée aléatoirement pour l'intention d'attaque
func generateIntentBeam(size int, p TrackPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{0, 0, 0, 0})

	cx := float32(size) / 2
	cy := float32(size) / 2
	scale := float32(size) / 64.0
	baseRadius := float32(size) * 0.16

	// 1. Noyau central irrégulier (forme organique)
	const lobes = 12
	var core vector.Path
	for i := 0; i < lobes; i++ {
		angle := (float64(i) / float64(lobes)) * 2 * math.Pi
		jitter := 0.72 + rand.Float64()*0.48 // Variation de 72 % à 120 % du rayon
		r := baseRadius * float32(jitter)
		px := cx + float32(math.Cos(angle))*r
		py := cy + float32(math.Sin(angle))*r
		if i == 0 {
			core.MoveTo(px, py)
		} else {
			core.LineTo(px, py)
		}
	}
	core.Close()
	drawColoredPath(img, &core, p.Primary, p.Shadow, 1.2*scale)

	// Centre plus sombre pour donner de la profondeur
	vector.DrawFilledCircle(img, cx, cy, baseRadius*0.55, p.Shadow, true)

	// 2. Éclaboussures radiales (projections allongées)
	streakCount := 7 + rand.Intn(6) // 7 à 12 projections
	for i := 0; i < streakCount; i++ {
		angle := rand.Float64() * 2 * math.Pi
		cosA := float32(math.Cos(angle))
		sinA := float32(math.Sin(angle))
		perpX := -sinA
		perpY := cosA

		startDist := baseRadius * (0.4 + rand.Float32()*0.3)
		length := baseRadius * (0.8 + rand.Float32()*1.35)
		startWidth := (1.4 + rand.Float32()*2.0) * scale

		sx := cx + cosA*startDist
		sy := cy + sinA*startDist
		ex := cx + cosA*(startDist+length)
		ey := cy + sinA*(startDist+length)

		var streak vector.Path
		streak.MoveTo(sx+perpX*startWidth, sy+perpY*startWidth)
		streak.LineTo(ex, ey)
		streak.LineTo(sx-perpX*startWidth, sy-perpY*startWidth)
		streak.Close()

		drawColoredPath(img, &streak, p.Primary, nil, 0)
	}

	// 3. Gouttelettes isolées autour de l'impact
	dropletCount := 10 + rand.Intn(10) // 10 à 19 gouttes
	maxDist := float32(size)*0.44 - 2*scale
	for i := 0; i < dropletCount; i++ {
		angle := rand.Float64() * 2 * math.Pi
		dist := baseRadius*1.1 + rand.Float32()*(maxDist-baseRadius*1.1)
		dx := cx + float32(math.Cos(angle))*dist
		dy := cy + float32(math.Sin(angle))*dist

		r := (0.9 + rand.Float32()*2.2) * scale
		col := p.Secondary
		if rand.Float32() < 0.45 {
			col = p.Primary
		}

		vector.DrawFilledCircle(img, dx, dy, r, col, true)
		if r > 1.8*scale {
			vector.StrokeCircle(img, dx, dy, r, 0.7*scale, p.Shadow, true)
		}
	}

	return img
}

// generateIntentThreat crée un marqueur de menace (carré blanc semi-transparent avec bordure)
func generateIntentThreat(size int, p TrackPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{0, 0, 0, 0})

	// Remplissage blanc semi-transparent
	vector.DrawFilledRect(img, 2, 2, float32(size-4), float32(size-4), p.Primary, true)
	// Bordure blanche opaque
	vector.StrokeRect(img, 2, 2, float32(size-4), float32(size-4), 2, color.White, true)

	return img
}

// GenerateTrackAsset génère l'asset visual d'une trace selon son type
func GenerateTrackAsset(kind string, size int) *ebiten.Image {
	switch kind {
	case "mud":
		return generateMudTrack(size, MudPalette)
	case "claws":
		return generateClawsTrack(size, ClawsPalette)
	case "broken_grass":
		return generateBrokenGrassTrack(size, BrokenGrassPalette)
	case "footprints":
		return generateFootprintTrack(size, FootprintsPalette)
	case "nav_footprints":
		// Empreinte de navigation : réutilise le sprite d'empreinte de pas,
		// l'orientation et le placement sont gérés côté renderer.
		return generateFootprintTrack(size, FootprintsPalette)
	case "intent_beam":
		return generateIntentBeam(size, IntentBeamPalette)
	case "intent_beam_white":
		return generateIntentBeam(size, IntentBeamWhitePalette)
	case "intent_threat":
		return generateIntentThreat(size, IntentThreatPalette)
	default:
		// Fallback : retourne une trace générique
		return generateMudTrack(size, MudPalette)
	}
}

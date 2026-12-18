package tutorial

import (
	"image/color"
	"math"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	crownGap      = 16.0
	crownIconSize = 48.0
	crownLabelGap = 18.0
)

// IndicatorSide désigne le côté de la couronne où se place l'indication.
type IndicatorSide int

const (
	IndicatorSideTop IndicatorSide = iota
	IndicatorSideTopRight
	IndicatorSideRight
	IndicatorSideBottomRight
	IndicatorSideBottom
	IndicatorSideBottomLeft
	IndicatorSideLeft
	IndicatorSideTopLeft
	indicatorSideCount
)

// IndicatorRect décrit la position et la direction d'une indication de la couronne.
type IndicatorRect struct {
	Side   IndicatorSide
	IconX  float64
	IconY  float64
	LabelX float64
	LabelY float64
	Dir    assets.TutorialDirection8 // direction de l'icône (flèche convergente)
	Flip   entity.FlipDirection      // bascule appliquée si le joueur clique sur cette branche
}

// CrownLayout calcule les positions des 8 indications autour de la tuile centrale.
// gap est la distance de base entre le bord de la tuile et l'icône d'indication.
// Les textes restent droits (jamais tournés) et espacés sans chevauchement.
func CrownLayout(centerX, centerY, tileSize float64, gap float64) [indicatorSideCount]IndicatorRect {
	const (
		labelW = 160.0
		labelH = 20.0
	)
	iconS := crownIconSize
	radial := gap + 18.0
	labelGap := crownLabelGap

	var rects [indicatorSideCount]IndicatorRect

	// Haut : icône au-dessus, label au-dessus de l'icône.
	topIconY := centerY - tileSize/2 - radial - iconS
	rects[IndicatorSideTop] = IndicatorRect{
		Side:   IndicatorSideTop,
		IconX:  centerX - iconS/2,
		IconY:  topIconY,
		LabelX: centerX - labelW/2,
		LabelY: topIconY - labelGap - labelH,
		Dir:    assets.TutorialDirN,
		Flip:   entity.FlipTop,
	}

	// Haut-droite : label à droite de l'icône, centré verticalement sur l'icône.
	rightIconX := centerX + tileSize/2 + radial
	rects[IndicatorSideTopRight] = IndicatorRect{
		Side:   IndicatorSideTopRight,
		IconX:  rightIconX,
		IconY:  topIconY,
		LabelX: rightIconX + iconS + labelGap,
		LabelY: topIconY + iconS/2 - labelH/2,
		Dir:    assets.TutorialDirNE,
		Flip:   entity.FlipTopRight,
	}

	// Droite : label à droite de l'icône, centré verticalement.
	midIconY := centerY - iconS/2
	rects[IndicatorSideRight] = IndicatorRect{
		Side:   IndicatorSideRight,
		IconX:  rightIconX,
		IconY:  midIconY,
		LabelX: rightIconX + iconS + labelGap,
		LabelY: centerY - labelH/2,
		Dir:    assets.TutorialDirE,
		Flip:   entity.FlipRight,
	}

	// Bas-droite : label à droite de l'icône, centré verticalement sur l'icône.
	botIconY := centerY + tileSize/2 + radial
	rects[IndicatorSideBottomRight] = IndicatorRect{
		Side:   IndicatorSideBottomRight,
		IconX:  rightIconX,
		IconY:  botIconY,
		LabelX: rightIconX + iconS + labelGap,
		LabelY: botIconY + iconS/2 - labelH/2,
		Dir:    assets.TutorialDirSE,
		Flip:   entity.FlipBottomRight,
	}

	// Bas : icône en dessous, label en dessous de l'icône.
	rects[IndicatorSideBottom] = IndicatorRect{
		Side:   IndicatorSideBottom,
		IconX:  centerX - iconS/2,
		IconY:  botIconY,
		LabelX: centerX - labelW/2,
		LabelY: botIconY + iconS + labelGap,
		Dir:    assets.TutorialDirS,
		Flip:   entity.FlipBottom,
	}

	// Bas-gauche : label à gauche de l'icône, centré verticalement sur l'icône.
	leftIconX := centerX - tileSize/2 - radial - iconS
	rects[IndicatorSideBottomLeft] = IndicatorRect{
		Side:   IndicatorSideBottomLeft,
		IconX:  leftIconX,
		IconY:  botIconY,
		LabelX: leftIconX - labelGap - labelW,
		LabelY: botIconY + iconS/2 - labelH/2,
		Dir:    assets.TutorialDirSW,
		Flip:   entity.FlipBottomLeft,
	}

	// Gauche : label à gauche de l'icône, centré verticalement.
	rects[IndicatorSideLeft] = IndicatorRect{
		Side:   IndicatorSideLeft,
		IconX:  leftIconX,
		IconY:  midIconY,
		LabelX: leftIconX - labelGap - labelW,
		LabelY: centerY - labelH/2,
		Dir:    assets.TutorialDirW,
		Flip:   entity.FlipLeft,
	}

	// Haut-gauche : label à gauche de l'icône, centré verticalement sur l'icône.
	rects[IndicatorSideTopLeft] = IndicatorRect{
		Side:   IndicatorSideTopLeft,
		IconX:  leftIconX,
		IconY:  topIconY,
		LabelX: leftIconX - labelGap - labelW,
		LabelY: topIconY + iconS/2 - labelH/2,
		Dir:    assets.TutorialDirNW,
		Flip:   entity.FlipTopLeft,
	}

	// Ajustement pour que les labels ne dépassent pas les bords de l'écran.
	for i := 0; i < int(indicatorSideCount); i++ {
		r := &rects[i]
		if r.LabelX < 8 {
			r.LabelX = 8
		}
		if r.LabelX+labelW > ui.ScreenWidth-8 {
			r.LabelX = ui.ScreenWidth - 8 - labelW
		}
		if r.LabelY < 8 {
			r.LabelY = 8
		}
		if r.LabelY+labelH > ui.ScreenHeight-8 {
			r.LabelY = ui.ScreenHeight - 8 - labelH
		}
	}

	return rects
}

// direction4To8 convertit une Direction4 (cardinale) en index modulo 8 :
// DirUp→0, DirRight→2, DirDown→4, DirLeft→6.
func direction4To8(d Direction4) int {
	switch d {
	case DirUp:
		return 0
	case DirRight:
		return 2
	case DirDown:
		return 4
	case DirLeft:
		return 6
	}
	return 0
}

// direction8To4 convertit un index modulo 8 en Direction4 (cardinale).
func direction8To4(d8 int) Direction4 {
	m := ((d8 % 8) + 8) % 8
	switch m {
	case 0:
		return DirUp
	case 2:
		return DirRight
	case 4:
		return DirDown
	case 6:
		return DirLeft
	}
	return DirUp
}

// ZoneResult calcule la direction résultante quand le joueur clique sur la zone p
// avec l'orientation courante d de la tuile.
// Règles :
// - Côté pointé ou opposé : (d + 4) mod 8 (inverse 180°, bascule caché<->révélé)
// - Angle anti-horaire le plus proche ou son opposé : (d + 2) mod 8 (rotation 90° horaire)
// - Angle horaire le plus proche ou son opposé : (d - 2 + 8) mod 8 (rotation 90° anti-horaire)
// - Côtés adjacents : d (direction conservée)
func ZoneResult(d Direction4, p IndicatorSide) Direction4 {
	d8 := direction4To8(d)
	p8 := ((int(p) % 8) + 8) % 8

	if p8 == d8 || p8 == (d8+4)%8 {
		return direction8To4((d8 + 4) % 8)
	}
	ccwDiag := (d8 - 1 + 8) % 8
	cwDiag := (d8 + 1) % 8
	if p8 == ccwDiag || p8 == (ccwDiag+4)%8 {
		return direction8To4((d8 + 2) % 8)
	}
	if p8 == cwDiag || p8 == (cwDiag+4)%8 {
		return direction8To4((d8 - 2 + 8) % 8)
	}
	// Côtés adjacents : direction conservée.
	return d
}

// baseFlips pour l'orientation DirUp (d8=0), indexés par zone p (0..7).
var baseFlips = [8]entity.FlipDirection{
	entity.FlipTop,         // p=0 N
	entity.FlipTopRight,    // p=1 NE
	entity.FlipRight,       // p=2 E
	entity.FlipBottomRight, // p=3 SE
	entity.FlipBottom,      // p=4 S
	entity.FlipBottomLeft,  // p=5 SW
	entity.FlipLeft,        // p=6 W
	entity.FlipTopLeft,     // p=7 NW
}

// rotateFlip tourne un FlipDirection de rot * 90° horaire.
func rotateFlip(f entity.FlipDirection, rot int) entity.FlipDirection {
	for i := 0; i < rot; i++ {
		switch f {
		case entity.FlipTop:
			f = entity.FlipRight
		case entity.FlipRight:
			f = entity.FlipBottom
		case entity.FlipBottom:
			f = entity.FlipLeft
		case entity.FlipLeft:
			f = entity.FlipTop
		case entity.FlipTopRight:
			f = entity.FlipBottomRight
		case entity.FlipBottomRight:
			f = entity.FlipBottomLeft
		case entity.FlipBottomLeft:
			f = entity.FlipTopLeft
		case entity.FlipTopLeft:
			f = entity.FlipTopRight
		}
	}
	return f
}

// ZoneFlip retourne le FlipDirection à appliquer quand le joueur clique sur la
// zone p avec l'orientation courante d.
func ZoneFlip(d Direction4, p IndicatorSide) entity.FlipDirection {
	d8 := direction4To8(d)
	rot := d8 / 2

	baseP := (int(p) - rot*2 + 8) % 8
	baseFlip := baseFlips[baseP]
	return rotateFlip(baseFlip, rot)
}

// FlipToSide retourne l'IndicatorSide de la couronne associée à un FlipDirection,
// ou indicatorSideCount si aucune zone ne correspond.
func FlipToSide(layout [indicatorSideCount]IndicatorRect, flipDir entity.FlipDirection) IndicatorSide {
	for i := 0; i < int(indicatorSideCount); i++ {
		if layout[i].Flip == flipDir {
			return layout[i].Side
		}
	}
	return indicatorSideCount
}

// ResultingLabel retourne le texte localisé à afficher sur une branche de la
// couronne (toujours via des clés constantes pour compatibilité go vet).
func ResultingLabel(side IndicatorSide, current Direction4) string {
	switch ZoneResult(current, side) {
	case DirUp:
		return i18n.T("tutorial.instruction.look_up")
	case DirDown:
		return i18n.T("tutorial.instruction.look_down")
	case DirLeft:
		return i18n.T("tutorial.instruction.look_left")
	case DirRight:
		return i18n.T("tutorial.instruction.look_right")
	}
	return i18n.T("tutorial.instruction.look_up")
}

// SideFromClick détermine quel côté de la couronne a été cliqué, en fonction de
// la position relative au centre de la tuile (retourne indicatorSideCount si sur
// la tuile elle-même ou hors couronne).
func SideFromClick(mouseX, mouseY int, centerX, centerY float64, tileSize float64) IndicatorSide {
	dx := float64(mouseX) - centerX
	dy := float64(mouseY) - centerY

	// Clic à l'intérieur de la tuile centrale : géré directement par le clic tuile.
	halfTile := tileSize / 2
	if math.Abs(dx) <= halfTile && math.Abs(dy) <= halfTile {
		return indicatorSideCount
	}

	// Vérifie d'abord les boîtes exactes des icônes et labels de la couronne.
	layout := CrownLayout(centerX, centerY, tileSize, crownGap)
	for i := 0; i < int(indicatorSideCount); i++ {
		r := layout[i]
		iconRect := Rect{X: r.IconX - 4, Y: r.IconY - 4, W: crownIconSize + 8, H: crownIconSize + 8}
		if iconRect.Contains(mouseX, mouseY) {
			return r.Side
		}
	}

	// Secteur angulaire dans l'anneau de la couronne autour de la tuile.
	maxCrownRadius := halfTile + crownGap + 18.0 + crownIconSize + crownLabelGap + 110.0
	if math.Hypot(dx, dy) > maxCrownRadius {
		return indicatorSideCount
	}

	sector := int(math.Floor((math.Atan2(dy, dx) + math.Pi/8) / (math.Pi / 4)))
	sideIdx := ((sector+2)%8 + 8) % 8
	return IndicatorSide(sideIdx)
}

// CrownRender dessine la couronne d'indications en espace écran : flèches
// convergentes redimensionnées à crownIconSize et textes horizontaux centrés/alignés
// sans aucun chevauchement.
func CrownRender(centerX, centerY, tileSize float64, screen *ebiten.Image,
	assetsManager *assets.Manager, show bool, current Direction4, layout [indicatorSideCount]IndicatorRect) {

	if !show {
		return
	}

	for i := 0; i < int(indicatorSideCount); i++ {
		r := layout[i]

		if assetsManager != nil {
			indicator := assetsManager.GetTutorialIndicator(r.Dir)
			if indicator != nil {
				iw, ih := indicator.Bounds().Dx(), indicator.Bounds().Dy()
				op := &ebiten.DrawImageOptions{}
				if iw > 0 && ih > 0 {
					op.GeoM.Scale(crownIconSize/float64(iw), crownIconSize/float64(ih))
				}
				op.GeoM.Translate(r.IconX, r.IconY)
				screen.DrawImage(indicator, op)
			}
		}

		// Cadre discret autour de l'icône cliquable
		vector.StrokeRect(screen, float32(r.IconX), float32(r.IconY), float32(crownIconSize), float32(crownIconSize), 1,
			color.RGBA{100, 100, 100, 100}, true)

		// Texte de l'indication : recalculé dynamiquement selon current, toujours droit.
		label := ResultingLabel(r.Side, current)
		textW := float64(textutil.MeasureWidth(label))

		var labelX float64
		switch r.Side {
		case IndicatorSideTop, IndicatorSideBottom:
			labelX = centerX - textW/2
		case IndicatorSideTopRight, IndicatorSideRight, IndicatorSideBottomRight:
			labelX = r.IconX + crownIconSize + crownLabelGap
		case IndicatorSideTopLeft, IndicatorSideLeft, IndicatorSideBottomLeft:
			labelX = r.IconX - crownLabelGap - textW
		}

		if labelX < 8 {
			labelX = 8
		}
		if labelX+textW > ui.ScreenWidth-8 {
			labelX = ui.ScreenWidth - 8 - textW
		}

		textutil.Draw(screen, label, int(labelX), int(r.LabelY+15), color.RGBA{255, 220, 100, 255})
	}
}

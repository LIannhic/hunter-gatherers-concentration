package assets

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TutorialDirection8 désigne les 8 axes convergents vers la tuile centrale.
type TutorialDirection8 int

const (
	TutorialDirN  TutorialDirection8 = iota // Haut
	TutorialDirNE                           // Haut-droite
	TutorialDirE                            // Droite
	TutorialDirSE                           // Bas-droite
	TutorialDirS                            // Bas
	TutorialDirSW                           // Bas-gauche
	TutorialDirW                            // Gauche
	TutorialDirNW                           // Haut-gauche
	tutorialDirCount
)

// generateTutorialDirectionIndicator génère un sprite de flèche directionnelle
// pointant vers le centre de la tuile (convergent), pour l'une des 8 directions.
// L'image retournée a la taille indiquée (carré). La flèche est centrée dans
// le sprite et dessinée en espace écran, prête à être placée autour de la tuile.
func generateTutorialDirectionIndicator(direction TutorialDirection8, size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)

	cx := float32(size) / 2
	cy := float32(size) / 2
	arrowColor := color.RGBA{255, 220, 100, 255} // Ambre lumineux
	lineWidth := float32(size) * 0.06
	if lineWidth < 3 {
		lineWidth = 3
	}
	headLen := float32(size) * 0.24
	margin := float32(size) * 0.16
	far := float32(size) - margin

	// Position de départ (périphérie) et point d'arrivée (côté tuile) selon la direction.
	var startX, startY, endX, endY float32
	switch direction {
	case TutorialDirN:
		startX, startY = cx, margin
		endX, endY = cx, far
	case TutorialDirNE:
		startX, startY = far, margin
		endX, endY = margin, far
	case TutorialDirE:
		startX, startY = far, cy
		endX, endY = margin, cy
	case TutorialDirSE:
		startX, startY = far, far
		endX, endY = margin, margin
	case TutorialDirS:
		startX, startY = cx, far
		endX, endY = cx, margin
	case TutorialDirSW:
		startX, startY = margin, far
		endX, endY = far, margin
	case TutorialDirW:
		startX, startY = margin, cy
		endX, endY = far, cy
	case TutorialDirNW:
		startX, startY = margin, margin
		endX, endY = far, far
	}

	// Tronc de la flèche (shaft) : de l'extérieur vers la tuile centrale.
	vector.StrokeLine(img, startX, startY, endX, endY, lineWidth, arrowColor, true)

	// Tête de flèche : deux segments formant un chevron orienté vers la tuile.
	dx := endX - startX
	dy := endY - startY
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length > 0 {
		invLen := 1.0 / length // normalisation exacte via math.Hypot
		ux := dx * invLen * headLen
		uy := dy * invLen * headLen
		// Perpendiculaire
		px := -uy
		py := ux
		// Pointe de la flèche
		tipX, tipY := endX, endY
		// Ailes du chevron
		vector.StrokeLine(img, tipX-ux+px*0.65, tipY-uy+py*0.65, tipX, tipY, lineWidth, arrowColor, true)
		vector.StrokeLine(img, tipX-ux-px*0.65, tipY-uy-py*0.65, tipX, tipY, lineWidth, arrowColor, true)
	}

	return img
}

// generateTutorialDirectionIndicators génère les 8 sprites d'indication et les
// stocke dans le cache du manager sous les clés tutorial_indicator_<dir>.
func (m *Manager) generateTutorialDirectionIndicators(size int) {
	names := [tutorialDirCount]string{
		"tutorial_indicator_n",
		"tutorial_indicator_ne",
		"tutorial_indicator_e",
		"tutorial_indicator_se",
		"tutorial_indicator_s",
		"tutorial_indicator_sw",
		"tutorial_indicator_w",
		"tutorial_indicator_nw",
	}
	for i := TutorialDirection8(0); i < tutorialDirCount; i++ {
		m.images[names[int(i)]] = generateTutorialDirectionIndicator(TutorialDirection8(i), size)
	}
}

// GetTutorialIndicator retourne le sprite d'indication pour la direction donnée.
func (m *Manager) GetTutorialIndicator(direction TutorialDirection8) *ebiten.Image {
	names := [tutorialDirCount]string{
		"tutorial_indicator_n",
		"tutorial_indicator_ne",
		"tutorial_indicator_e",
		"tutorial_indicator_se",
		"tutorial_indicator_s",
		"tutorial_indicator_sw",
		"tutorial_indicator_w",
		"tutorial_indicator_nw",
	}
	if direction < 0 || direction >= tutorialDirCount {
		return m.GetImage("default")
	}
	return m.GetImage(names[int(direction)])
}

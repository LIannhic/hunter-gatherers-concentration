package assets

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var behaviorDotColors = map[string]color.RGBA{
	"hunting":     {255, 100, 100, 255},
	"fleeing":     {100, 100, 255, 255},
	"pollinating": {100, 255, 100, 255},
}

// GenerateBehaviorDotSprite pré-rend le point d'état d'IA d'une créature
// (rouge chasse, bleu fuite, vert pollinisation, gris sinon).
func GenerateBehaviorDotSprite(state string) *ebiten.Image {
	const size = 16
	img := ebiten.NewImage(size, size)
	clr, ok := behaviorDotColors[state]
	if !ok {
		clr = color.RGBA{200, 200, 200, 255}
	}
	vector.DrawFilledCircle(img, size/2, size/2, size/2, clr, true)
	return img
}

// GenerateStageBadgeSprite pré-rend le cercle sombre accueillant la lettre de stade.
func GenerateStageBadgeSprite() *ebiten.Image {
	const size = 24
	img := ebiten.NewImage(size, size)
	vector.DrawFilledCircle(img, size/2, size/2, size/2, color.RGBA{15, 15, 20, 235}, true)
	return img
}

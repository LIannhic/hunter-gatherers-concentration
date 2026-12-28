package ui

import (
	"image/color"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// FullscreenButtonBounds retourne le rectangle du bouton F/W à sa position
// d'origine en haut à droite, commun à tous les écrans.
func FullscreenButtonBounds() (x, y, w, h int) {
	size := int(FullscreenIconSize)
	return ScreenWidth - size - PortraitX, PortraitY + int(FullscreenIconRelativeY), size, size
}

// IsFullscreenButtonAt indique si (x,y) touche le bouton F/W.
func IsFullscreenButtonAt(x, y int) bool {
	bx, by, bw, bh := FullscreenButtonBounds()
	return x >= bx && x <= bx+bw && y >= by && y <= by+bh
}

// ToggleFullscreen bascule le mode plein écran.
func ToggleFullscreen() {
	ebiten.SetFullscreen(!ebiten.IsFullscreen())
}

// DrawFullscreenButton dessine le bouton F/W (gris au repos, or au survol).
func DrawFullscreenButton(screen *ebiten.Image) {
	DrawFullscreenButtonWithHover(screen, true)
}

// DrawFullscreenButtonWithHover dessine le bouton F/W en inhibant le survol
// lorsqu'une fenêtre modale bloque les interactions.
func DrawFullscreenButtonWithHover(screen *ebiten.Image, allowHover bool) {
	bx, by, bw, bh := FullscreenButtonBounds()
	mx, my := ebiten.CursorPosition()
	hovered := allowHover && mx >= bx && mx <= bx+bw && my >= by && my <= by+bh

	fill := color.RGBA{150, 150, 150, 255}
	if hovered {
		fill = ButtonHoverFill
	}
	vector.DrawFilledRect(screen, float32(bx), float32(by), float32(bw), float32(bh), fill, true)
	if hovered {
		vector.StrokeRect(screen, float32(bx), float32(by), float32(bw), float32(bh), 2, ButtonHoverStroke, true)
	}
	label := "F"
	if ebiten.IsFullscreen() {
		label = "W"
	}
	textutil.Draw(screen, label, bx+15, by+23, color.Black)
}

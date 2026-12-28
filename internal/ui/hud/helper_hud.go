package hud

import (
	"image/color"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type rectInt struct {
	x, y, w, h int
}

func (r rectInt) contains(px, py int) bool {
	return px >= r.x && px <= r.x+r.w && py >= r.y && py <= r.y+r.h
}

func modalBounds(winW, winH int) rectInt {
	return rectInt{
		x: (ui.ScreenWidth - winW) / 2,
		y: (ui.ScreenHeight - winH) / 2,
		w: winW,
		h: winH,
	}
}

func closeButtonRect(winW, winH int) rectInt {
	b := modalBounds(winW, winH)
	return rectInt{
		x: b.x + b.w - 30,
		y: b.y + 10,
		w: 20,
		h: 20,
	}
}

// drawCloseButton dessine le bouton fermer en haut à droite d'une fenêtre de largeur winW et hauteur winH.
func (h *HUD) drawCloseButton(screen *ebiten.Image, winW, winH int) {
	btn := closeButtonRect(winW, winH)
	vector.DrawFilledRect(screen, float32(btn.x), float32(btn.y), float32(btn.w), float32(btn.h), color.RGBA{150, 50, 50, 255}, true)
	mx, my := ebiten.CursorPosition()
	if mx >= btn.x && mx <= btn.x+btn.w && my >= btn.y && my <= btn.y+btn.h {
		vector.StrokeRect(screen, float32(btn.x), float32(btn.y), float32(btn.w), float32(btn.h), 2, ui.ButtonHoverStroke, true)
	}
	textutil.Draw(screen, i18n.T("btn.close"), btn.x+6, btn.y+15, color.White)
}

// handleModalCloseOrOutside gère la fermeture par bouton ou clic hors fenêtre,
// et retourne true dès que la fenêtre est active pour bloquer les actions en jeu.
func (h *HUD) handleModalCloseOrOutside(x, y, winW, winH int, closeFn func()) bool {
	if closeButtonRect(winW, winH).contains(x, y) || !modalBounds(winW, winH).contains(x, y) {
		closeFn()
	}
	return true
}

type modalSpec struct {
	minW, minH         int
	padX, padY         int
	lines              []string
	lineHeights        []int // optionnel : si vide, vaut 20 par ligne
	defaultLineHeight  int
}

func computeModalGeometry(spec modalSpec) (winW, winH, winX, winY int) {
	lineH := spec.defaultLineHeight
	if lineH <= 0 {
		lineH = 20
	}

	maxTextW := 0
	for _, line := range spec.lines {
		if w := textutil.MeasureWidth(line); w > maxTextW {
			maxTextW = w
		}
	}

	totalLinesH := 0
	for i := range spec.lines {
		if i < len(spec.lineHeights) && spec.lineHeights[i] > 0 {
			totalLinesH += spec.lineHeights[i]
		} else {
			totalLinesH += lineH
		}
	}

	winW = maxTextW + spec.padX*2
	if winW < spec.minW {
		winW = spec.minW
	}

	winH = totalLinesH + spec.padY*2
	if winH < spec.minH {
		winH = spec.minH
	}

	// Plafond si la fenêtre dépasse la taille logique de l'écran
	if maxAvailW := ui.ScreenWidth - 20; maxAvailW > 0 && winW > maxAvailW {
		winW = maxAvailW
	}
	if maxAvailH := ui.ScreenHeight - 20; maxAvailH > 0 && winH > maxAvailH {
		winH = maxAvailH
	}

	b := modalBounds(winW, winH)
	return winW, winH, b.x, b.y
}

package hud

import (
	"image/color"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// DifficultySelection est une petite modal pour choisir la difficulté.
type DifficultySelection struct {
	visible    bool
	x, y, w, h float32
	options    []meta.DifficultyLevel
	OnSelected func(level meta.DifficultyLevel)
	overlay    *ebiten.Image
}

// NewDifficultySelection crée la modal par défaut.
func NewDifficultySelection() *DifficultySelection {
	return &DifficultySelection{
		visible: false,
		x:       440,
		y:       200,
		w:       400,
		h:       250,
		options: []meta.DifficultyLevel{meta.LevelEasy, meta.LevelNormal, meta.LevelHard, meta.LevelInsane},
		overlay: ebiten.NewImage(1280, 720),
	}
}

func (d *DifficultySelection) Render(screen *ebiten.Image) {
	if !d.visible {
		return
	}
	// Fond semi-transparent couvrant tout l'écran pour l'aspect modal
	d.overlay.Clear()
	d.overlay.Fill(color.RGBA{0, 0, 0, 180})
	screen.DrawImage(d.overlay, nil)

	// Fenêtre
	vector.DrawFilledRect(screen, d.x, d.y, d.w, d.h, color.RGBA{20, 20, 35, 255}, true)
	vector.StrokeRect(screen, d.x, d.y, d.w, d.h, 2, color.RGBA{100, 100, 200, 255}, true)

	// Titre de la fenêtre à gauche avec marge (charte des autres fenêtres).
	title := i18n.T("difficulty.title")
	textutil.Draw(screen, title, int(d.x)+15, int(d.y)+30, color.RGBA{255, 220, 100, 255})

	// Bouton de fermeture (carré rouge en haut à droite).
	d.drawCloseButton(screen, int(d.w), int(d.h))

	mx, my := ebiten.CursorPosition()

	// Options
	baseY := int(d.y) + 70
	for i, o := range d.options {
		oy := baseY + i*40
		rect := Rect{X: int(d.x) + 50, Y: oy, W: 300, H: 30}

		isHovered := mx >= rect.X && mx <= rect.X+rect.W && my >= rect.Y && my <= rect.Y+rect.H

		bgColor := color.RGBA{40, 40, 60, 255}
		var textColor color.Color = color.RGBA{200, 200, 255, 255}
		if isHovered {
			bgColor = ui.ButtonHoverFill
			textColor = color.White
		}

		vector.DrawFilledRect(screen, float32(rect.X), float32(rect.Y), float32(rect.W), float32(rect.H), bgColor, true)
		if isHovered {
			vector.StrokeRect(screen, float32(rect.X), float32(rect.Y), float32(rect.W), float32(rect.H), 2, ui.ButtonHoverStroke, true)
		}

		// Nom de la difficulté traduit via i18n.
		var diffName string
		switch o {
		case meta.LevelEasy:
			diffName = i18n.T("difficulty.easy")
		case meta.LevelNormal:
			diffName = i18n.T("difficulty.normal")
		case meta.LevelHard:
			diffName = i18n.T("difficulty.hard")
		case meta.LevelInsane:
			diffName = i18n.T("difficulty.insane")
		default:
			diffName = string(o)
		}
		textutil.Draw(screen, diffName, rect.X+110, rect.Y+20, textColor)
	}
}

// Rect est une structure utilitaire pour les zones cliquables
type Rect struct {
	X, Y, W, H int
}

// OptionAt retourne le niveau de difficulté sous le curseur, ou "".
func (d *DifficultySelection) OptionAt(mx, my int) meta.DifficultyLevel {
	if !d.visible {
		return ""
	}
	baseY := int(d.y) + 70
	for i, o := range d.options {
		rect := Rect{X: int(d.x) + 50, Y: baseY + i*40, W: 300, H: 30}
		if mx >= rect.X && mx <= rect.X+rect.W && my >= rect.Y && my <= rect.Y+rect.H {
			return o
		}
	}
	return ""
}

// HandleClick retourne (level, ok) si une option est cliquée.
func (d *DifficultySelection) HandleClick(mx, my int) (meta.DifficultyLevel, bool) {
	if !d.visible {
		return "", false
	}
	fx, fy := float32(mx), float32(my)
	if fx < d.x || fx > d.x+d.w || fy < d.y || fy > d.y+d.h {
		return "", false
	}

	// Options positions
	baseY := int(d.y) + 70
	for i, o := range d.options {
		oy := baseY + i*40
		rect := Rect{X: int(d.x) + 50, Y: oy, W: 300, H: 30}

		if mx >= rect.X && mx <= rect.X+rect.W && my >= rect.Y && my <= rect.Y+rect.H {
			if d.OnSelected != nil {
				d.OnSelected(o)
			}
			return o, true
		}
	}
	return "", false
}

// HandleCloseClick ferme la fenêtre si le bouton de fermeture a été cliqué.
// Retourne true si le clic a été géré par le bouton de fermeture.
func (d *DifficultySelection) HandleCloseClick(mx, my int) bool {
	if !d.visible {
		return false
	}
	btnX := int(d.x) + int(d.w) - 30
	btnY := int(d.y) + 10
	btnW, btnH := 20, 20
	if mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH {
		d.visible = false
		return true
	}
	// Clic hors de la fenêtre -> fermer aussi
	if mx < int(d.x) || mx > int(d.x+d.w) || my < int(d.y) || my > int(d.y+d.h) {
		d.visible = false
		return true
	}
	return false
}

func (d *DifficultySelection) drawCloseButton(screen *ebiten.Image, winW, winH int) {
	btnX := int(d.x) + winW - 30
	btnY := int(d.y) + 10
	btnW, btnH := 20, 20
	vector.DrawFilledRect(screen, float32(btnX), float32(btnY), float32(btnW), float32(btnH), color.RGBA{150, 50, 50, 255}, true)
	mx, my := ebiten.CursorPosition()
	if mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH {
		vector.StrokeRect(screen, float32(btnX), float32(btnY), float32(btnW), float32(btnH), 2, ui.ButtonHoverStroke, true)
	}
	textutil.Draw(screen, i18n.T("btn.close"), btnX+6, btnY+15, color.White)
}

func (d *DifficultySelection) SetVisible(v bool) { d.visible = v }

func (d *DifficultySelection) IsVisible() bool { return d.visible }

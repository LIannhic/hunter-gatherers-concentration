package tutorial

import (
	"image/color"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TutorialScreen est l'écran de sélection des exercices du tutoriel.
type TutorialScreen struct {
	width, height int

	// Rectangle du bouton d'exercice unique (Orientation & Bascule).
	exerciseBtn Rect
	// Rectangle du bouton Retour (haut-gauche, même position que le menu Profils).
	backBtn Rect

	// Callbacks
	OnStartExercise func()
	OnBack          func()

	// État visuel
	hoverButton string // "" | "exercise" | "back"
}

// Rect décrit un bouton cliquable.
type Rect struct {
	X, Y, W, H float64
}

func (r Rect) Contains(x, y int) bool {
	return float64(x) >= r.X && float64(x) <= r.X+r.W &&
		float64(y) >= r.Y && float64(y) <= r.Y+r.H
}

// NewTutorialScreen crée un écran de sélection d'exercices.
func NewTutorialScreen() *TutorialScreen {
	const (
		exBtnW, exBtnH     = 260.0, 56.0
		backBtnW, backBtnH = 120.0, 56.0
	)
	cx := float64(ui.ScreenWidth / 2)
	cy := float64(ui.ScreenHeight / 2)

	return &TutorialScreen{
		width:  ui.ScreenWidth,
		height: ui.ScreenHeight,
		// Bouton d'exercice unique, centré.
		exerciseBtn: Rect{
			X: cx - exBtnW/2, Y: cy - exBtnH/2, W: exBtnW, H: exBtnH,
		},
		// Bouton Retour en haut à gauche, comme sur l'écran Profils (< BACK).
		backBtn: Rect{
			X: 30, Y: 30, W: backBtnW, H: backBtnH,
		},
	}
}

// SetCallbacks configure les callbacks de navigation.
func (s *TutorialScreen) SetCallbacks(onStartExercise, onBack func()) {
	s.OnStartExercise = onStartExercise
	s.OnBack = onBack
}

// Update met à jour l'état de survol.
func (s *TutorialScreen) Update(mx, my int) {
	s.hoverButton = ""
	if s.exerciseBtn.Contains(mx, my) {
		s.hoverButton = "exercise"
	} else if s.backBtn.Contains(mx, my) {
		s.hoverButton = "back"
	}
}

// HandleClick traite un clic et retourne true s'il a été consommé.
func (s *TutorialScreen) HandleClick(mx, my int) bool {
	if ui.IsFullscreenButtonAt(mx, my) {
		ui.ToggleFullscreen()
		return true
	}
	switch {
	case s.exerciseBtn.Contains(mx, my):
		if s.OnStartExercise != nil {
			s.OnStartExercise()
		}
		return true
	case s.backBtn.Contains(mx, my):
		if s.OnBack != nil {
			s.OnBack()
		}
		return true
	}
	return false
}

// Render dessine l'écran de sélection.
func (s *TutorialScreen) Render(screen *ebiten.Image) {
	screen.Fill(color.Black)

	// Titre
	title := i18n.T("tutorial.title")
	tx := float64(ui.ScreenWidth)/2 - float64(textutil.MeasureWidth(title))/2
	textutil.Draw(screen, title, int(tx), 180, color.RGBA{200, 180, 100, 255})

	// Sous-titre
	sub := i18n.T("menu.tutorial")
	sx := float64(ui.ScreenWidth)/2 - float64(textutil.MeasureWidth(sub))/2
	textutil.Draw(screen, sub, int(sx), 220, color.RGBA{150, 150, 255, 255})

	s.drawButton(screen, s.exerciseBtn, i18n.T("tutorial.exercise.orientation"), s.hoverButton == "exercise", color.RGBA{100, 100, 180, 255})
	s.drawButton(screen, s.backBtn, i18n.T("tutorial.back"), s.hoverButton == "back", color.White)
	ui.DrawFullscreenButton(screen)
}

func (s *TutorialScreen) drawButton(screen *ebiten.Image, r Rect, label string, hovered bool, baseStroke color.Color) {
	// Fond bleu-gris au repos ; palette or uniquement au survol.
	fill := color.RGBA{40, 40, 60, 255}
	stroke := baseStroke
	if hovered {
		fill = ui.ButtonHoverFill
		stroke = ui.ButtonHoverStroke
	}

	vector.DrawFilledRect(screen, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), fill, true)
	vector.StrokeRect(screen, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), 2, stroke, true)

	lx := r.X + r.W/2 - float64(textutil.MeasureWidth(label))/2
	ly := r.Y + r.H/2 + 6
	textutil.Draw(screen, label, int(lx), int(ly), color.White)
}

// Layout retourne la taille de l'écran.
func (s *TutorialScreen) Layout() (int, int) {
	return s.width, s.height
}

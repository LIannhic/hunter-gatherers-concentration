package ui

import "image/color"

// Palette de survol commune à tous les boutons du jeu (alignée sur le menu
// Tutoriel). Les couleurs au repos restent propres à chaque écran.
var (
	ButtonHoverFill   = color.RGBA{60, 60, 90, 255}
	ButtonHoverStroke = color.RGBA{255, 220, 100, 255}
)

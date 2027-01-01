// Package tooltip fournit un provider indépendant du rendu pour construire
// les infobulles. Il ne révèle jamais d'information sur une tuile cachée.
package tooltip

import (
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

type Kind int

const (
	KindNone Kind = iota
	KindDifficulty
	KindActionButton
	KindGauge
	KindMinimap
	KindLoot
	KindMenuButton
	KindExit
)

// Target décrit la cible survolée. ID est selon le cas : niveau de difficulté,
// clé de bouton, nom de jauge, ID de grille ou SourceID d'un butin.
type Target struct {
	Kind   Kind
	ID     string
	Index  int    // index dans l'inventaire pour un butin
	Source string // source de l'événement (debug, tactile, ...)
}

// Context contient les données nécessaires au provider, injectées par l'app.
type Context struct {
	World              *domain.World
	RevealedCount      int
	CumulationLevel    int
	Active             bool
	ActiveLabel        string // libellé courant du bouton (Cacher, CAST, ...)
	CostMana           int
	CostHealth         int
	CostSanity         int
	RiskCreatureCount  int
	RiskResourceCount  int
	TurnRemaining      float64
	TurnMax            float64
	TurnPanic          bool
	PreviewActive      bool
	PreviewProgress    float64
	SelectedDifficulty meta.DifficultyLevel
}

// Line est une ligne d'infobulle. Visible permet de masquer une information
// lorsque l'élément auquel elle se rapporte n'est pas présent.
type Line struct {
	Text    string
	Visible bool
}

// VisibleLine construit une ligne affichée.
func VisibleLine(text string) Line { return Line{Text: text, Visible: true} }

// Content est le contenu prêt à être rendu.
type Content struct {
	Title        string
	Lines        []Line
	StatusLabel  string // badge court en haut à droite (actif/inactif)
	StatusActive bool
	State        knowledge.State
	Resistance   float64
	Mastered     bool
	Empty        bool // aucune information à afficher (anti-triche)
}

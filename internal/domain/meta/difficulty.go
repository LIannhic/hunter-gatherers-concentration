package meta

type DifficultyLevel string

const (
	LevelEasy   DifficultyLevel = "Easy"   // Prévisualisation longue, tout est révélé
	LevelNormal DifficultyLevel = "Normal" // Prévisualisation réduite, tout est révélé
	LevelHard   DifficultyLevel = "Hard"   // Prévisualisation courte, tout est révélé
	LevelInsane DifficultyLevel = "Insane" // Prévisualisation très courte, la moitié des tuiles est révélée
	LevelArcade DifficultyLevel = "Arcade" // Mode Arcade dense (utilise les réglages Normal)
)

// DifficultySettings décrit les règles temporelles et de révélation d'un niveau.
// PreviewRatio est la part des tuiles éligibles révélées à la première entrée
// dans une grille (1.0 = toutes, 0.5 = une sur deux, sélection déterministe).
type DifficultySettings struct {
	Level                DifficultyLevel
	PreviewDuration      float64 // Durée d'affichage de la prévisualisation (s)
	PreviewRatio         float64 // Part des tuiles éligibles révélées à la première entrée dans une grille
	NavThreshold         float64 // Pourcentage de paires à trouver pour ouvrir les sorties
	TurnTimerDuration    float64 // Durée max du compte à rebours par tour (en secondes)
	MaxSafeReveals       int     // Nombre de révélations avant attaque automatique
	AggressionMult       float64 // Multiplicateur global d'agressivité
	ForceHiddenInventory bool    // Si vrai, l'inventaire est toujours face caché
	PairXP               int     // XP de base par paire (multipliée par comboCount)
	PairManaCost         int     // Mana consommé par appairage
}

// GetSettings retourne les réglages d'un niveau de difficulté.
// Le mode Arcade n'a pas de profil dédié : il utilise les réglages Normal.
// Les valeurs inconnues retombent également sur Normal.
func GetSettings(level DifficultyLevel) DifficultySettings {
	switch level {
	case LevelEasy:
		return DifficultySettings{Level: LevelEasy, PreviewDuration: 5.0, PreviewRatio: 1.0, NavThreshold: 0.5, TurnTimerDuration: 15.0, MaxSafeReveals: 3, AggressionMult: 0.5, PairXP: 1, PairManaCost: 3}
	case LevelNormal:
		return DifficultySettings{Level: LevelNormal, PreviewDuration: 3.0, PreviewRatio: 1.0, NavThreshold: 0.6, TurnTimerDuration: 10.0, MaxSafeReveals: 2, AggressionMult: 1.0, PairXP: 2, PairManaCost: 2}
	case LevelHard:
		return DifficultySettings{Level: LevelHard, PreviewDuration: 1.0, PreviewRatio: 1.0, NavThreshold: 0.7, TurnTimerDuration: 5.0, MaxSafeReveals: 1, AggressionMult: 1.5, PairXP: 3, PairManaCost: 1}
	case LevelInsane:
		return DifficultySettings{Level: LevelInsane, PreviewDuration: 1.0, PreviewRatio: 0.5, NavThreshold: 0.8, TurnTimerDuration: 5.0, MaxSafeReveals: 0, AggressionMult: 2.0, ForceHiddenInventory: true, PairXP: 3, PairManaCost: 1}
	case LevelArcade:
		return GetSettings(LevelNormal)
	default:
		return GetSettings(LevelNormal)
	}
}

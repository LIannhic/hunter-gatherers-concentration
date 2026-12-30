package usecase

// Issues de fin de run. Les libellés sont conservés pour l'affichage et Game Jolt.
const (
	OutcomeVictory = "Victoire"
	OutcomeEscape  = "Fuite" // extraction via le portail portable
	OutcomeAbandon = "Abandon"
	OutcomeDeath   = "Défaite" // Mort
)

// RetainedRunExperience retourne la contribution d'XP de run retenue pour la
// sauvegarde / progression selon l'issue, sans butin :
// Victoire = RunExperience, Fuite = floor(RunExperience * 0.5), Abandon/Mort = 0.
// Le score de fin de run n'utilise PAS cette valeur : il conserve RunExperience intacte.
// La taxe butin 50% du portail portable est appliquée séparément au déploiement.
func RetainedRunExperience(runExperience int, outcome string) int {
	switch outcome {
	case OutcomeVictory:
		return max(0, runExperience)
	case OutcomeEscape:
		return max(0, runExperience/2) // division entière = floor pour xp >= 0
	case OutcomeAbandon, OutcomeDeath:
		return 0
	default:
		return max(0, runExperience)
	}
}

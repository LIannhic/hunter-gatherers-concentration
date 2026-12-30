package usecase

import (
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
)

// LootValue convertit un butin en valeur de score selon son niveau de cumul.
// Valeurs : niv.0 = 10, niv.1 = 25, niv.2 = 50, niv.3 = 100...
func LootValue(item *player.LootItem) int {
	level := item.GetCumulationLevel()
	if level == 0 {
		return 10
	}
	// Formule : (2^level * 100 + (2^(level-1) * 100 / 2)) / 10
	return (1<<level)*10 + (1<<(level-1))*5
}

// FinalScore est l'unique calcul du score de fin de run :
// XP gagnée durant la run (intacte, non divisée) + valeur des butins restants.
// L'XP conservée pour la sauvegarde est calculée séparément par RetainedRunExperience.
func FinalScore(runExperience int, items []*player.LootItem) int {
	score := runExperience
	for _, item := range items {
		if item.OriginalType == entity.TypeResource || item.OriginalType == entity.TypeCreature {
			score += LootValue(item)
		}
	}
	return score
}

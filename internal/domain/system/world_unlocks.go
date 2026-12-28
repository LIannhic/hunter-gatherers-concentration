package system

// Déblocages pilotés par le nombre de victoires Aventure du profil actif
// (World.WorldsCleared). Ils s'appliquent en Aventure comme en Arcade :
// les victoires ne peuvent être obtenues qu'en Aventure.
const (
	victoriesForSpecter       = 1
	victoriesForMossMonkey    = 2
	victoriesForMerge         = 3
	victoriesForShadowstalker = 4
)

// IsCreatureAllowed indique si une espèce est débloquée pour les apparitions.
func (w *World) IsCreatureAllowed(species string) bool {
	switch species {
	case "specter":
		return w.WorldsCleared >= victoriesForSpecter
	case "moss_monkey":
		return w.WorldsCleared >= victoriesForMossMonkey
	case "shadowstalker":
		return w.WorldsCleared >= victoriesForShadowstalker
	default:
		return true
	}
}

// IsMergeUnlocked indique si le mécanisme de fusion est débloqué.
func (w *World) IsMergeUnlocked() bool {
	return w.WorldsCleared >= victoriesForMerge
}

// UnlockSummary retourne les déblocages actifs pour le nombre de victoires courant.
func (w *World) UnlockSummary() (specter, mossMonkey, merge, shadowstalker bool) {
	return w.IsCreatureAllowed("specter"),
		w.IsCreatureAllowed("moss_monkey"),
		w.IsMergeUnlocked(),
		w.IsCreatureAllowed("shadowstalker")
}

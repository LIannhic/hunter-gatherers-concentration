package tutorial

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
)

// Direction4 représente les 4 directions cardinales utilisables comme consigne.
type Direction4 int

const (
	DirUp Direction4 = iota
	DirDown
	DirLeft
	DirRight
	dir4Count
)

// Direction4Name retourne le nom technique de la direction.
func Direction4Name(d Direction4) string {
	names := [dir4Count]string{"up", "down", "left", "right"}
	if d < 0 || d >= dir4Count {
		return "unknown"
	}
	return names[d]
}

// Effect désigne un effet négatif applicable au tutoriel (niveau 5+).
type Effect int

const (
	EffectNone Effect = iota
	EffectBubble
	EffectBlur
	EffectInvert
)

// maxTutorialLevel est le dernier palier du tutoriel (tous effets + Attaque).
const maxTutorialLevel = 12

// EffectLabel retourne le libellé localisé d'un effet négatif.
func EffectLabel(e Effect) string {
	switch e {
	case EffectBubble:
		return i18n.T("tutorial.effect.bubble")
	case EffectBlur:
		return i18n.T("tutorial.effect.blur")
	case EffectInvert:
		return i18n.T("tutorial.effect.invert")
	}
	return ""
}

// SetAnchor définit l'ancrage du joueur par clic sur un bord de l'écran.
func (m *TutorialManager) SetAnchor(anchor player.BorderPosition) {
	m.Anchor = anchor
	m.AnchorSet = true
	fmt.Printf("[TUTORIAL] Ancre du joueur définie : %s\n", anchor)
}

// AnchorToDirection8 mappe l'ancrage du joueur vers une direction d8.
func AnchorToDirection8(anchor player.BorderPosition) int {
	switch anchor {
	case player.BorderTop:
		return 0
	case player.BorderTopRight:
		return 1
	case player.BorderRight:
		return 2
	case player.BorderBottomRight:
		return 3
	case player.BorderBottom:
		return 4
	case player.BorderBottomLeft:
		return 5
	case player.BorderLeft:
		return 6
	case player.BorderTopLeft:
		return 7
	}
	return 0
}

// IsAnchorThreatened vérifie si l'ancrage du joueur se trouve dans le cône de
// menace de l'orientation donnée.
func (m *TutorialManager) IsAnchorThreatened(orientation Direction4) bool {
	if !m.AnchorSet {
		return false
	}
	d8 := direction4To8(orientation)
	anchorD8 := AnchorToDirection8(m.Anchor)
	cone := [3]int{d8, (d8 + 1) % 8, (d8 + 7) % 8}
	for _, c := range cone {
		if c == anchorD8 {
			return true
		}
	}
	return false
}

// ExerciseState décrit l'état actuel de l'exercice.
type ExerciseState int

const (
	StateWaiting          ExerciseState = iota // En attente de la consigne / prêt
	StateFlippingToHidden                      // La tuile bascule vers le dos (phase initiale)
	StatePlayerTurn                            // Le joueur doit cliquer pour obtenir l'orientation
	StateSuccess                               // Succès en cours d'affichage
	StateError                                 // Erreur en cours d'affichage
)

// feedbackDuration est la durée d'affichage du message de réussite/erreur en secondes.
const feedbackDuration = 1.0

// TutorialManager gère l'état global du module tutoriel : niveaux, consignes,
// progression, succès/échec et effets négatifs.
type TutorialManager struct {
	// Progression
	Level              int // 1 à 10
	ConsecutiveSuccess int // succès consécutifs au niveau courant
	// Niveaux avec attaque active : tours consécutifs validés avec "Succès" + "Missed!"
	ConsecutiveSuccessAndMiss int

	// Consigne courante
	CurrentInstruction Direction4 // orientation cible demandée
	lastInstruction    Direction4 // consigne précédente (pour éviter la répétition immédiate)

	// État de l'exercice
	State             ExerciseState
	ShowIndicators    bool // indications actuellement visibles à l'écran
	indicatorsAllowed bool // règle de visibilité selon le niveau et les succès/erreurs

	// Tuile : orientation actuelle (D4 simplifiée en direction cardinale)
	CurrentOrientation Direction4 // orientation "regard" courante de la tuile
	HasBack            bool       // niveau 2+ : la tuile possède un dos distinct

	// Effets négatifs (niveau 5+)
	ActiveEffects []Effect // effets actuellement appliqués

	// Timing / feedback
	SuccessTimer float64 // durée d'affichage du message de succès
	ErrorTimer   float64 // durée d'affichage du message d'erreur
	AttackTimer  float64 // timer de l'attaque directionnelle
	AttackTick   int     // compteur de ticks de l'attaque (25 ticks = ~0.42s, comme le jeu principal)
	IsAttacking  bool    // une attaque directionnelle est en cours
	InExercise   bool    // vrai quand l'exercice central est en cours (vs écran de sélection)

	// Ancrage du joueur (défini par clic sur un bord de l'écran)
	Anchor    player.BorderPosition // ancrage actuel du joueur
	AnchorSet bool                  // vrai si l'ancre a été définie par le joueur
	HitPlayer bool                  // le joueur est-il touché par l'attaque en cours ?

	// Progression des niveaux débloqués
	MaxUnlockedLevel int // niveau le plus élevé débloqué (1 par défaut)

	// Callback appelé quand MaxUnlockedLevel change (pour persistance config).
	OnMaxUnlockedLevelChanged func(int)

	rng *rand.Rand
}

// NewTutorialManager crée un gestionnaire de tutoriel initialisé au niveau 1.
func NewTutorialManager() *TutorialManager {
	m := &TutorialManager{
		Level:             1,
		ShowIndicators:    true,
		indicatorsAllowed: true,
		HasBack:           false,
		State:             StateWaiting,
		InExercise:        false,
		lastInstruction:   -1,
		MaxUnlockedLevel:  1,
		rng:               rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	m.PickNewInstruction()
	return m
}

// PickNewInstruction tire une nouvelle consigne parmi les 4 directions, en
// évitant de répéter exactement la consigne précédente.
func (m *TutorialManager) PickNewInstruction() {
	candidates := make([]Direction4, 0, dir4Count)
	for d := Direction4(0); d < dir4Count; d++ {
		if d != m.lastInstruction {
			candidates = append(candidates, d)
		}
	}
	if len(candidates) == 0 {
		candidates = append(candidates, DirUp)
	}
	m.CurrentInstruction = candidates[m.rng.Intn(len(candidates))]
	m.lastInstruction = m.CurrentInstruction
	fmt.Printf("[TUTORIAL] Niveau %d - Nouvelle consigne : %s\n", m.Level, m.InstructionLabel())
}

// variedStartOrientation retourne une orientation de départ différente de la
// direction exclue (ou de "haut" par défaut), pour varier les orientations de départ.
func (m *TutorialManager) variedStartOrientation(exclude ...Direction4) Direction4 {
	excluded := DirUp
	if len(exclude) > 0 {
		excluded = exclude[0]
	}
	candidates := make([]Direction4, 0, dir4Count-1)
	for d := Direction4(0); d < dir4Count; d++ {
		if d != excluded {
			candidates = append(candidates, d)
		}
	}
	return candidates[m.rng.Intn(len(candidates))]
}

// InstructionLabel retourne le libellé i18n de la consigne courante.
func (m *TutorialManager) InstructionLabel() string {
	switch m.CurrentInstruction {
	case DirUp:
		return i18n.T("tutorial.instruction.look_up")
	case DirDown:
		return i18n.T("tutorial.instruction.look_down")
	case DirLeft:
		return i18n.T("tutorial.instruction.look_left")
	case DirRight:
		return i18n.T("tutorial.instruction.look_right")
	}
	return i18n.T("tutorial.instruction.look_up")
}

// successThreshold retourne le nombre de succès consécutifs requis pour
// débloquer le passage au niveau suivant (3 pour tous les niveaux).
func (m *TutorialManager) successThreshold() int {
	return 3
}

func (m *TutorialManager) recordAttackLevelOutcome(isSuccess bool, hitPlayer bool) {
	if isSuccess && !hitPlayer {
		m.ConsecutiveSuccessAndMiss++
		m.ConsecutiveSuccess = m.ConsecutiveSuccessAndMiss
		fmt.Printf("[TUTORIAL] Niveau %d - Succès + Missed #%d/3\n", m.Level, m.ConsecutiveSuccessAndMiss)

		// Le seuil débloque le niveau suivant mais n'interrompt pas les exercices.
		if m.ConsecutiveSuccessAndMiss >= m.successThreshold() {
			m.UnlockLevel(m.Level + 1)
		}

		m.PickNewInstruction()
		m.State = StateSuccess
		m.SuccessTimer = feedbackDuration
		return
	}

	// Toute autre combinaison ("Succès" + "Hit!", "Échec" + "Hit!", "Échec" + "Missed!")
	// réinitialise la série de validation du niveau.
	m.ConsecutiveSuccessAndMiss = 0
	m.ConsecutiveSuccess = 0
	fmt.Printf("[TUTORIAL] Niveau %d - Échec validation (succès=%v, hit=%v), série remise à 0\n", m.Level, isSuccess, hitPlayer)

	if isSuccess {
		m.PickNewInstruction()
		m.State = StateSuccess
		m.SuccessTimer = feedbackDuration
	} else {
		m.State = StateError
		m.ErrorTimer = feedbackDuration
	}
}

// RegisterSuccess enregistre une réussite : incrémente le compteur, met à jour
// la visibilité des indications selon le niveau, choisit la prochaine consigne
// et lance le timer de feedback (et l'attaque sur les niveaux concernés).
// Le seuil de 3 succès débloque le niveau suivant sans arrêter les exercices.
func (m *TutorialManager) RegisterSuccess() {
	m.ConsecutiveSuccess++
	m.CurrentOrientation = m.CurrentInstruction
	fmt.Printf("[TUTORIAL] Niveau %d - Succès #%d\n", m.Level, m.ConsecutiveSuccess)

	// Masquage progressif des indications selon le niveau sur les réussites suivantes
	switch m.Level {
	case 1, 2:
		m.indicatorsAllowed = true
	case 3, 4:
		m.indicatorsAllowed = false // masquées après une réussite, réaffichées en cas d'erreur
	default:
		m.indicatorsAllowed = false
	}
	m.ShowIndicators = m.indicatorsAllowed

	// Effets négatifs du palier courant (à partir du niveau 5)
	m.ActiveEffects = effectsForLevel(m.Level)

	// Niveaux avec attaque (4, 6, 8, 10) : chaque réussite déclenche une attaque
	if m.HasActiveAttackLevel() {
		m.StartAttack()
		m.recordAttackLevelOutcome(true, m.HitPlayer)
		fmt.Printf("[TUTORIAL] Niveau %d - Attaque déclenchée\n", m.Level)
		return
	}

	// 3 succès consécutifs débloquent le niveau suivant, puis on continue.
	if m.ConsecutiveSuccess >= m.successThreshold() {
		m.UnlockLevel(m.Level + 1)
	}

	m.PickNewInstruction()
	m.State = StateSuccess
	m.SuccessTimer = feedbackDuration
}

// RegisterError enregistre une erreur : réaffiche les indications si applicable,
// réinitialise la série de réussites et lance le timer de feedback d'erreur.
func (m *TutorialManager) RegisterError() {
	m.ConsecutiveSuccess = 0
	m.IsAttacking = false
	m.State = StateError
	m.ErrorTimer = feedbackDuration
	fmt.Printf("[TUTORIAL] Niveau %d - Erreur, série réinitialisée\n", m.Level)

	// L'erreur réaffiche systématiquement la couronne, y compris sur les
	// niveaux avec attaque (avant le retour anticipé ci-dessous).
	m.indicatorsAllowed = true
	m.ShowIndicators = true
	m.ActiveEffects = effectsForLevel(m.Level)

	// Niveaux avec attaque : chaque bascule du joueur déclenche aussi une attaque
	if m.HasActiveAttackLevel() {
		m.StartAttack()
		m.recordAttackLevelOutcome(false, m.HitPlayer)
		fmt.Printf("[TUTORIAL] Niveau %d - Attaque déclenchée après bascule\n", m.Level)
		return
	}
}

// SyncIndicatorsForTurn applique la règle de visibilité du niveau courant.
func (m *TutorialManager) SyncIndicatorsForTurn() {
	m.ShowIndicators = m.indicatorsAllowed
}

// ApplyLevelRules applique les règles spécifiques à chaque niveau.
func (m *TutorialManager) ApplyLevelRules() {
	m.HasBack = m.Level >= 2
	m.ConsecutiveSuccessAndMiss = 0
	m.ActiveEffects = effectsForLevel(m.Level)

	// À partir du niveau 3, la couronne n'est plus affichée au lancement :
	// elle n'apparaît qu'après une erreur (RegisterError) puis se masque
	// de nouveau sur la réussite suivante.
	m.indicatorsAllowed = m.Level <= 2
	m.ShowIndicators = m.indicatorsAllowed
}

// effectsForLevel retourne la combinaison d'effets négatifs du palier :
//   - 1 à 4 : aucun
//   - 5 et 6 : Invert (seul, puis avec attaque)
//   - 7 et 8 : Bulle (seule, puis avec attaque)
//   - 9 et 10 : Flou (seul, puis avec attaque)
//   - 11 et 12 : Bulle + Flou + Invert (puis avec attaque)
func effectsForLevel(level int) []Effect {
	switch {
	case level >= 5 && level <= 6:
		return []Effect{EffectInvert}
	case level >= 7 && level <= 8:
		return []Effect{EffectBubble}
	case level >= 9 && level <= 10:
		return []Effect{EffectBlur}
	case level >= 11 && level <= 12:
		return []Effect{EffectBubble, EffectBlur, EffectInvert}
	default:
		return nil
	}
}

// HasEffect indique si un effet donné est actif.
func (m *TutorialManager) HasEffect(e Effect) bool {
	for _, active := range m.ActiveEffects {
		if active == e {
			return true
		}
	}
	return false
}

// Update fait progresser les timers (à appeler chaque frame).
func (m *TutorialManager) Update(dt float64) {
	if m.SuccessTimer > 0 {
		m.SuccessTimer -= dt
		if m.SuccessTimer <= 0 {
			m.SuccessTimer = 0
			m.State = StateWaiting
			if m.Level >= 2 && m.HasBack {
				m.State = StateFlippingToHidden
			}
		}
	}
	if m.ErrorTimer > 0 {
		m.ErrorTimer -= dt
		if m.ErrorTimer <= 0 {
			m.ErrorTimer = 0
			m.State = StateWaiting
			if m.Level >= 2 && m.HasBack {
				m.State = StateFlippingToHidden
			}
		}
	}
	if m.IsAttacking {
		m.AttackTimer += dt
		m.AttackTick++
		if m.AttackTick >= 25 {
			m.AttackTick = 0
			m.IsAttacking = false
			m.AttackTimer = 0
			m.State = StateWaiting
			if m.Level >= 2 && m.HasBack {
				m.State = StateFlippingToHidden
			}
		}
	}
}

// StartAttack marque le début d'une attaque directionnelle (niveaux 4, 6, 8, 10).
func (m *TutorialManager) StartAttack() {
	m.IsAttacking = true
	m.AttackTimer = 0
	m.AttackTick = 0
	m.State = StateWaiting
	m.HitPlayer = m.IsAnchorThreatened(m.CurrentOrientation)
	fmt.Printf("[TUTORIAL] Niveau %d - Attaque lancée (joueur touché: %v)\n", m.Level, m.HitPlayer)
}

// EndAttack termine l'attaque directionnelle et prépare l'exercice suivant.
func (m *TutorialManager) EndAttack() {
	m.IsAttacking = false
	m.AttackTimer = 0
	m.State = StateWaiting
	fmt.Printf("[TUTORIAL] Niveau %d - Attaque terminée, exercice suivant\n", m.Level)
	if m.Level >= 2 && m.HasBack {
		m.State = StateFlippingToHidden
	}
}

// UnlockLevel débloque un niveau pour la sélection directe (10 maximum).
func (m *TutorialManager) UnlockLevel(level int) {
	if level > maxTutorialLevel {
		return
	}
	if level > m.MaxUnlockedLevel {
		m.MaxUnlockedLevel = level
		fmt.Printf("[TUTORIAL] Niveau %d débloqué\n", level)
		if m.OnMaxUnlockedLevelChanged != nil {
			m.OnMaxUnlockedLevelChanged(m.MaxUnlockedLevel)
		}
	}
}

// IsLevelUnlocked indique si un niveau est débloqué.
func (m *TutorialManager) IsLevelUnlocked(level int) bool {
	return level >= 1 && level <= m.MaxUnlockedLevel
}

// NextLevel passe au niveau suivant et applique les règles du nouveau niveau.
// La progression s'arrête au niveau 10.
func (m *TutorialManager) NextLevel() {
	m.ConsecutiveSuccess = 0
	m.ConsecutiveSuccessAndMiss = 0
	if m.Level >= maxTutorialLevel {
		fmt.Printf("[TUTORIAL] Niveau maximal (%d) atteint\n", maxTutorialLevel)
		m.ApplyLevelRules()
		m.State = StateWaiting
		return
	}
	m.Level++
	fmt.Printf("[TUTORIAL] Passage au niveau %d\n", m.Level)
	m.ApplyLevelRules()
	m.PickNewInstruction()
	m.State = StateWaiting
	if m.Level >= 2 && m.HasBack {
		m.State = StateFlippingToHidden
	}
}

// Reset remet le tutoriel à son état initial (niveau 1, aucun effet, pas
// d'attaque en cours). Utilisé par le bouton Retour de l'exercice.
func (m *TutorialManager) Reset() {
	m.Level = 1
	m.ConsecutiveSuccess = 0
	m.ConsecutiveSuccessAndMiss = 0
	m.IsAttacking = false
	m.SuccessTimer = 0
	m.ErrorTimer = 0
	m.indicatorsAllowed = true
	m.ShowIndicators = true
	m.HasBack = false
	m.ActiveEffects = nil
	m.State = StateWaiting
	m.InExercise = false
	m.CurrentOrientation = DirUp
	m.Anchor = player.BorderPosition(0)
	m.AnchorSet = false
	m.HitPlayer = false
	m.AttackTimer = 0
	m.AttackTick = 0
	m.PickNewInstruction()
	fmt.Printf("[TUTORIAL] Reset au niveau %d\n", m.Level)
}

// HasActiveAttackLevel indique si le niveau courant comporte une mécanique
// d'attaque : niveaux pairs 4, 6, 8, 10 et 12.
func (m *TutorialManager) HasActiveAttackLevel() bool {
	return m.Level >= 4 && m.Level%2 == 0
}

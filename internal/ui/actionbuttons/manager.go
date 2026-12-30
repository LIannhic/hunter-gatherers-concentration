package actionbuttons

import (
	"math"

	"sort"
	"time"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
)

// ButtonID identifie un des 4 boutons d'action
type ButtonID int

const (
	BtnMatch ButtonID = iota
	BtnSkip
	BtnEndTurn
	BtnMerge
	BtnTakeOff // Action contextuelle « RETIRER / TAKE OFF » quand un seul piège est révélé
)

const btnCount = 4

// FillMode distingue la jauge du tour (violet/rouge brique) de celle de la
// prévisualisation (cyan/ambre).
type FillMode int

const (
	FillModeTurn FillMode = iota
	FillModePreview
)

// ButtonState représente l'état calculé d'un bouton pour la frame courante
type ButtonState struct {
	ID               ButtonID // Identifiant physique du bouton (position/animation)
	EffectiveID      ButtonID // Identifiant de l'action déclenchée (BtnTakeOff si piège isolé)
	Label            string
	Visible          bool
	Active           bool
	Hovered          bool // Vrai si le curseur survole ce bouton
	X, Y             float64 // Coordonnées cibles
	CurrentX         float64 // Coordonnées réelles pour l'animation
	CurrentY         float64 //
	Width            float64
	Height           float64
	Scrambled        bool     // Vrai si les coordonnées ont été altérées par un trouble
	IsAgnosia        bool     // Vrai si l'agnosie est active
	IsAtaxia         bool     // Vrai si l'ataxie est active
	FillProgress     float64  // 0.0 → 1.0, remplissage temporel
	FillAlert        bool     // Vrai si le timer est en phase critique ou expiré
	FillMode         FillMode // Palette de remplissage (tour ou prévisualisation)
	TextScale        float64  // Facteur d'échelle du texte (Aphasia)
	RevealedEntities []string // IDs des entités révélées ce tour
}

// Manager gère l'état réactif des 4 boutons d'action du Playmat.
// Il est purement réactif : l'état des boutons est recalculé à chaque frame
// en fonction de l'état de la grille et des troubles cognitifs du joueur.
type Manager struct {
	// Références externes
	getRevealedTileCount func() int
	getRevealedEntities  func() []string
	getPlayer            func() *player.Player
	getTimerProgress     func() float64 // 0.0 → 1.0 (temps écoulé)
	getTimerPanic        func() bool    // true si < 3s restantes
	getVictoryProgress   func() float64 // 0.0 → 1.0 (V0.2)
	isVictoryActive      func() bool    // true si portail déployé (V0.2)
	isPortalMatch        func() bool    // true si duo de portails sélectionnés
	isObeliskProposal    func() bool    // true si 4 obélisques basculés, en attente de proposition
	isSingleRevealedTrap func() bool    // true si exactement 1 piège révélé (action RETIRER / TAKE OFF)
	isPreviewing         func() bool    // true pendant la prévisualisation de grille
	getPreviewProgress   func() float64 // 0.0 → 1.0, progression du timer de prévisualisation
	isMergeUnlocked      func() bool    // true si le mécanisme de fusion est débloqué
	hoveredButton        ButtonID       // bouton physiquement survolé (-1 si aucun)

	// Base coordinates (fixed by UI spec)
	baseCoords [btnCount]struct{ x, y float64 }
	baseLabels [btnCount]string

	// Animation state
	currentPos   [btnCount]struct{ x, y float64 }
	glitchLabels [btnCount]string
	lastGlitch   time.Time
	startTime    time.Time
	// Ataxia state (remplace jumpTime/jumpTarget/jumpPhase)
	ataxiaPhase     [btnCount]int     // 0=stable, 1=sortie, 2=entrée
	ataxiaPhaseTime [btnCount]float64 // elapsed au début de la phase
	ataxiaSlot      [btnCount]int     // slot stable ou cible

	// Cache du frame précédent pour stabilité visuelle
	lastScrambleSeed int64
	scrambleMapping  [btnCount]int // index -> permuted index
	rng              *xorshift     // générateur léger local (pas de verrou math/rand)
}

// SetSingleTrapChecker branche la détection du cas « un seul piège révélé ».
// Sans checker, le bouton RETIRER / TAKE OFF n'est jamais activé.
func (m *Manager) SetSingleTrapChecker(fn func() bool) {
	m.isSingleRevealedTrap = fn
}

// SetMergeUnlockedChecker branche le déblocage progressif de la fusion.
// Sans checker, la fusion est considérée comme débloquée.
func (m *Manager) SetMergeUnlockedChecker(fn func() bool) {
	m.isMergeUnlocked = fn
}

// SetHoveredButton enregistre le bouton survolé par le curseur (-1 si aucun).
func (m *Manager) SetHoveredButton(id ButtonID) {
	m.hoveredButton = id
}

// NewManager crée un nouveau gestionnaire de boutons d'action.
// getRevealedTileCount doit retourner le nombre de tuiles révélées ce tour.
// getPlayer doit retourner le joueur courant (pour les StatusEffects).
// getTimerProgress / getTimerPanic fournissent l'état du compte à rebours temps réel.
func NewManager(getRevealedTileCount func() int, getRevealedEntities func() []string, getPlayer func() *player.Player, getTimerProgress func() float64, getTimerPanic func() bool, getVictoryProgress func() float64, isVictoryActive func() bool, isPortalMatch func() bool, isObeliskProposal func() bool, isPreviewing func() bool, getPreviewProgress func() float64) *Manager {
	m := &Manager{
		getRevealedTileCount: getRevealedTileCount,
		getRevealedEntities:  getRevealedEntities,
		getPlayer:            getPlayer,
		getTimerProgress:     getTimerProgress,
		getTimerPanic:        getTimerPanic,
		getVictoryProgress:   getVictoryProgress,
		isVictoryActive:      isVictoryActive,
		isPortalMatch:        isPortalMatch,
		isObeliskProposal:    isObeliskProposal,
		isPreviewing:         isPreviewing,
		getPreviewProgress:   getPreviewProgress,
		baseCoords: [btnCount]struct{ x, y float64 }{
			{ui.ActionBtn1X, ui.ActionBtn1Y},
			{ui.ActionBtn2X, ui.ActionBtn2Y},
			{ui.ActionBtn3X, ui.ActionBtn3Y},
			{ui.ActionBtn4X, ui.ActionBtn4Y},
		},
		baseLabels: [btnCount]string{"MATCH", "SKIP", "TURN", "MERGE"},
		startTime:  time.Now(),
		rng:        newXorshift(time.Now().UnixNano()),
	}
	for i := 0; i < btnCount; i++ {
		m.currentPos[i].x = ui.PlaymatX + m.baseCoords[i].x
		m.currentPos[i].y = ui.PlaymatY + m.baseCoords[i].y
	}
	m.resetScramble()
	return m
}

// resetScramble réinitialise la permutation à l'identité
func (m *Manager) resetScramble() {
	for i := 0; i < btnCount; i++ {
		m.scrambleMapping[i] = i
	}
}

// ComputeStates recalcule l'état complet des 4 boutons pour la frame courante.
// Cette méthode est purement réactive : aucun état interne persistant n'est modifié
// hormis le cache de scrambling pour éviter le clignotement épileptique.
func (m *Manager) ComputeStates() [btnCount]ButtonState {
	revealedCount := m.getRevealedTileCount()
	var revealedEntities []string
	if m.getRevealedEntities != nil {
		revealedEntities = m.getRevealedEntities()
	}
	p := m.getPlayer()
	elapsed := time.Since(m.startTime).Seconds()

	var states [btnCount]ButtonState
	for i := 0; i < btnCount; i++ {
		// Label traduit via i18n
		var label string
		switch ButtonID(i) {
		case BtnMatch:
			label = i18n.T("btn.match")
		case BtnSkip:
			label = i18n.T("btn.skip")
		case BtnEndTurn:
			label = i18n.T("btn.turn")
		case BtnMerge:
			label = i18n.T("btn.merge")
		}
		states[i] = ButtonState{
			ID:               ButtonID(i),
			EffectiveID:      ButtonID(i),
			Label:            label,
			Visible:          true,
			Active:           false,
			X:                ui.PlaymatX + m.baseCoords[i].x,
			Y:                ui.PlaymatY + m.baseCoords[i].y,
			Width:            ui.ActionButtonW,
			Height:           ui.ActionButtonH,
			RevealedEntities: revealedEntities,
		}
	}
	mergeUnlocked := m.isMergeUnlocked == nil || m.isMergeUnlocked()
	states[BtnMerge].Visible = mergeUnlocked

	// --- PRÉVISUALISATION DE GRILLE ---
	// Tous les boutons deviennent "Cacher"/"Hide" et déclenchent l'arrêt anticipé.
	// Les troubles cognitifs sont appliqués ensuite (voir plus bas).
	previewing := m.isPreviewing != nil && m.isPreviewing()
	if previewing {
		hideLabel := i18n.T("preview_hide")
		for i := 0; i < btnCount; i++ {
			states[i].Label = hideLabel
			states[i].Active = true
			states[i].FillMode = FillModePreview
			if m.getPreviewProgress != nil {
				states[i].FillProgress = m.getPreviewProgress()
				// Ambre dans les 25 % finales avant le masquage automatique.
				states[i].FillAlert = states[i].FillProgress <= 0.25
			}
		}
	}

	if !previewing {
		// --- RÈGLE MÉTIER : Activation selon le nombre de tuiles révélées ---
		if revealedCount >= 2 {
			states[BtnSkip].Active = true
			states[BtnMerge].Active = states[BtnMerge].Visible
			states[BtnMatch].Active = true

			// V0.3 : Changement de labels pour le portail
			if m.isPortalMatch != nil && m.isPortalMatch() {
				states[BtnMatch].Label = "EXTRACT"
				states[BtnMatch].EffectiveID = BtnMatch
				if states[BtnMerge].Visible {
					states[BtnMerge].Active = true
				}
				states[BtnMerge].Label = "EXTRACT"
				states[BtnMerge].EffectiveID = BtnMerge
				states[BtnSkip].Label = "STAY"
			}
		}
		// TURN est actif sauf quand 2+ tuiles sont révélées (le joueur doit choisir)
		// Exception : victoire active (END GAME)
		if revealedCount < 2 || (m.isVictoryActive != nil && m.isVictoryActive()) {
			states[BtnEndTurn].Active = true
			if m.isPortalMatch != nil && m.isPortalMatch() {
				states[BtnEndTurn].Label = "STAY"
			}
		}

		// --- PIÈGE ISOLÉ : MATCH et MERGE deviennent RETIRER / TAKE OFF ---
		// Condition stricte : exactement une tuile révélée et c'est un piège.
		if revealedCount == 1 && m.isSingleRevealedTrap != nil && m.isSingleRevealedTrap() {
			takeOffLabel := i18n.T("btn.take_off")
			for _, idx := range []ButtonID{BtnMatch, BtnMerge} {
				if idx == BtnMerge && !states[BtnMerge].Visible {
					continue
				}
				states[idx].Label = takeOffLabel
				states[idx].Active = true
				states[idx].EffectiveID = BtnTakeOff
			}
		}

		// --- PROPOSITION SÉQUENCE OBÉLISQUE (zone de fin) ---
		// Quand les 4 obélisques sont basculés face cachée, le joueur peut proposer sa solution.
		if m.isObeliskProposal != nil && m.isObeliskProposal() {
			states[BtnMatch].Active = true
			states[BtnMatch].Label = "CAST"
			states[BtnMatch].EffectiveID = BtnMatch
			if states[BtnMerge].Visible {
				states[BtnMerge].Active = true
				states[BtnMerge].Label = "CAST"
				states[BtnMerge].EffectiveID = BtnMerge
			}
			states[BtnSkip].Active = true
			states[BtnSkip].Label = "ABORT"
			states[BtnEndTurn].Active = true
			states[BtnEndTurn].Label = "ABORT"
			// Pas de remplissage timer pendant la proposition
		}

		// --- V0.2 : TRANSITION END GAME ---
		if m.isVictoryActive != nil && m.isVictoryActive() {
			states[BtnEndTurn].Label = "END GAME"
			if m.getVictoryProgress != nil {
				states[BtnEndTurn].FillProgress = m.getVictoryProgress()
				states[BtnEndTurn].FillAlert = true
			}
		} else if revealedCount >= 2 && m.isPortalMatch != nil && m.isPortalMatch() {
			// V0.3 : STAY prend le pas sur TURN/END TURN si portail sélectionné
			states[BtnEndTurn].Label = "STAY"
		}

		// --- FEEDBACK TEMPS RÉEL : Remplissage des boutons Skip et Turn ---
		if m.getTimerProgress != nil {
			timerProgress := m.getTimerProgress()
			states[BtnSkip].FillProgress = timerProgress
			states[BtnSkip].FillAlert = states[BtnSkip].FillProgress >= 1.0
			// Turn utilise le timer seulement si la victoire n'est pas active
			if !(m.isVictoryActive != nil && m.isVictoryActive()) {
				states[BtnEndTurn].FillProgress = timerProgress
				states[BtnEndTurn].FillAlert = states[BtnEndTurn].FillProgress >= 1.0
			}
		}
		if m.getTimerPanic != nil && m.getTimerPanic() {
			states[BtnSkip].FillAlert = true
			if !(m.isVictoryActive != nil && m.isVictoryActive()) {
				states[BtnEndTurn].FillAlert = true
			}
		}
	}

	// --- TROUBLES COGNITIFS ---
	if p != nil && (p.AphasiaTurns > 0 || p.AtaxiaTurns > 0 || p.AgnosiaTurns > 0) {
		m.applyImpairments(p, &states, elapsed)
	} else {
		m.resetScramble()
		for i := 0; i < btnCount; i++ {
			m.ataxiaPhaseTime[i] = 0
			m.ataxiaSlot[i] = i
			m.ataxiaPhase[i] = 0
		}
	}

	// --- ANIMATION ET INTERPOLATION ---
	dt := 0.15 // Vitesse de l'interpolation
	ataxiaActive := p != nil && p.AtaxiaTurns > 0
	for i := 0; i < btnCount; i++ {
		targetX, targetY := states[i].X, states[i].Y

		if ataxiaActive && m.ataxiaPhase[i] != 0 {
			// Ataxia en phase 1 ou 2 : utilisation directe des positions calculées
			m.currentPos[i].x = targetX
			m.currentPos[i].y = targetY
		} else {
			speed := dt
			m.currentPos[i].x += (targetX - m.currentPos[i].x) * speed
			m.currentPos[i].y += (targetY - m.currentPos[i].y) * speed
		}

		states[i].CurrentX = m.currentPos[i].x
		states[i].CurrentY = m.currentPos[i].y
		states[i].TextScale = 1.0

		// Pulsation pour Aphasia (Désynchronisée par bouton)
		if p != nil && p.AphasiaTurns > 0 {
			states[i].TextScale = 1.0 + 0.15*math.Sin(elapsed*7.0+float64(i)*1.5)
		}
	}

	// Le survol ne s'applique qu'aux boutons visibles ET actifs : un bouton
	// désactivé ne doit jamais paraître cliquable.
	for i := 0; i < btnCount; i++ {
		states[i].Hovered = m.hoveredButton == ButtonID(i) && states[i].Visible && states[i].Active
	}

	return states
}

// applyImpairments modifie les coordonnées et/ou labels des boutons
func (m *Manager) applyImpairments(p *player.Player, states *[btnCount]ButtonState, elapsed float64) {
	isAgnosia := p.AgnosiaTurns > 0
	isAtaxia := p.AtaxiaTurns > 0

	for i := 0; i < btnCount; i++ {
		states[i].IsAgnosia = isAgnosia
		states[i].IsAtaxia = isAtaxia
	}

	// Ataxia : boutons sortent de l'écran et reviennent à une nouvelle position
	if isAtaxia {
		const btnHalfH = 21.88
		exitTop := -btnHalfH
		exitBottom := float64(ui.ScreenHeight) + btnHalfH
		centerY := float64(ui.PlaymatY) + float64(ui.PlaymatH)/2

		// Initialisation
		if m.ataxiaPhaseTime[0] == 0 {
			for i := 0; i < btnCount; i++ {
				m.ataxiaPhase[i] = 0
				m.ataxiaPhaseTime[i] = elapsed
				m.ataxiaSlot[i] = i
			}
		}

		// Bitmap des slots occupés (stable + incoming)
		occupied := 0
		for i := 0; i < btnCount; i++ {
			if m.ataxiaPhase[i] == 0 || m.ataxiaPhase[i] == 2 {
				occupied |= 1 << uint(m.ataxiaSlot[i])
			}
		}

		for i := 0; i < btnCount; i++ {
			states[i].Scrambled = true
			slot := m.ataxiaSlot[i]
			base := m.baseCoords[slot]
			slotY := float64(ui.PlaymatY) + base.y

			switch m.ataxiaPhase[i] {
			case 0: // Stable — assis au slot
				states[i].X = float64(ui.PlaymatX) + base.x
				states[i].Y = slotY

				duration := 0.8 + m.rng.float64()*1.2 // 0.8–2.0s
				if elapsed-m.ataxiaPhaseTime[i] >= duration {
					occupied &^= 1 << uint(slot) // libère le slot
					m.ataxiaPhase[i] = 1
					m.ataxiaPhaseTime[i] = elapsed
				}

			case 1: // Sortie ease-out (0.2s)
				duration := 0.2
				progress := (elapsed - m.ataxiaPhaseTime[i]) / duration
				if progress >= 1.0 {
					progress = 1.0
					// Choisit un slot libre
					available := (0x0F) & ^occupied
					if available == 0 {
						available = 0x0F & ^(1 << uint(slot))
						if available == 0 {
							available = 0x0F
						}
					}
					candidates := make([]int, 0, btnCount)
					for b := 0; b < btnCount; b++ {
						if available&(1<<uint(b)) != 0 {
							candidates = append(candidates, b)
						}
					}
					slot = candidates[m.rng.intn(len(candidates))]
					m.ataxiaSlot[i] = slot
					occupied |= 1 << uint(slot) // réserve le nouveau slot
					m.ataxiaPhase[i] = 2
					m.ataxiaPhaseTime[i] = elapsed
				}

				states[i].X = float64(ui.PlaymatX) + base.x
				exitY := exitBottom
				if slotY < centerY {
					exitY = exitTop
				}
				t := 1.0 - (1.0-progress)*(1.0-progress) // ease-out quad
				states[i].Y = slotY + (exitY-slotY)*t

			case 2: // Entrée ease-in (0.2s)
				duration := 0.2
				progress := (elapsed - m.ataxiaPhaseTime[i]) / duration
				if progress >= 1.0 {
					progress = 1.0
					m.ataxiaPhase[i] = 0
					m.ataxiaPhaseTime[i] = elapsed
				}

				targetBase := m.baseCoords[slot]
				targetY := float64(ui.PlaymatY) + targetBase.y
				states[i].X = float64(ui.PlaymatX) + targetBase.x

				enterY := exitBottom
				if targetY < centerY {
					enterY = exitTop
				}
				t := progress * progress // ease-in quad
				states[i].Y = enterY + (targetY-enterY)*t
			}
		}
	}

	// Aphasia : Brouille les labels périodiquement (toutes les 0.5s)
	if p.AphasiaTurns > 0 {
		// La prévisualisation impose son libellé immédiatement : on force un
		// nouveau glitch plutôt que d'attendre la fin du cycle de 500 ms.
		forceGlitch := false
		for i := 0; i < btnCount; i++ {
			if states[i].FillMode == FillModePreview {
				forceGlitch = true
				break
			}
		}
		if forceGlitch || time.Since(m.lastGlitch) > 500*time.Millisecond {
			m.lastGlitch = time.Now()
			symbols := []rune{'@', '#', '$', '!', '%', '&', '*', '?', '0', '3', '4', '7', '1', '8'}
			for i := 0; i < btnCount; i++ {
				sourceLabel := states[i].Label
				if p.AgnosiaTurns > 0 {
					sourceLabel = "BUTTON"
				}
				label := []rune(sourceLabel)

				// Glitch proportionnel à la longueur (environ 30-40% des caractères)
				numGlitches := (len(label) / 3) + 1
				for n := 0; n < numGlitches; n++ {
					idx := m.rng.intn(len(label))
					// Remplacement par un symbole ou un chiffre "glitché"
					label[idx] = symbols[m.rng.intn(len(symbols))]
				}
				m.glitchLabels[i] = string(label)
			}
		}
		for i := 0; i < btnCount; i++ {
			states[i].Label = m.glitchLabels[i]
		}
	}

	// Agnosia : rend les boutons indifférenciés (identiques)
	if p.AgnosiaTurns > 0 {
		for i := 0; i < btnCount; i++ {
			states[i].Label = "BUTTON"
			states[i].Scrambled = true
			// Applique le timer actif à tous les boutons pour l'uniformité
			if states[i].FillMode == FillModePreview {
				if m.getPreviewProgress != nil {
					states[i].FillProgress = m.getPreviewProgress()
					states[i].FillAlert = states[i].FillProgress <= 0.25
				}
			} else if m.getTimerProgress != nil {
				states[i].FillProgress = m.getTimerProgress()
				states[i].FillAlert = states[i].FillProgress >= 1.0
			}
		}
	}
}

// Key retourne l'identifiant stable d'un bouton pour les infobulles/i18n.
func (id ButtonID) Key() string {
	switch id {
	case BtnMatch:
		return "match"
	case BtnSkip:
		return "skip"
	case BtnEndTurn:
		return "turn"
	case BtnMerge:
		return "merge"
	case BtnTakeOff:
		return "take_off"
	default:
		return "unknown"
	}
}

// EstimateActionCost calcule le coût potentiel d'un bouton à partir de son
// état et du coût en mana de la difficulté. Partagé entre le HUD (retour au
// survol) et le provider de tooltips.
func EstimateActionCost(id ButtonID, revealedCount, cumulationLevel, pairManaCost int) (mana, health, sanity int) {
	if id == BtnTakeOff {
		return 3, 0, 1 // 3 mana et 1 sanité pour retirer un piège isolé
	}
	if revealedCount >= 2 {
		switch id {
		case BtnMatch:
			return pairManaCost, 0, 1
		case BtnMerge:
			return 3 * (cumulationLevel + 1), 0, 1
		case BtnSkip, BtnEndTurn:
			return 0, 0, 1 // passer coûte 1 sanité
		}
	} else if id == BtnEndTurn {
		return 0, 0, 1
	}
	return 0, 0, 0
}

// regenerateScramble crée une nouvelle permutation des positions de boutons.
// Le seed est dérivé du temps et des troubles actifs pour garantir
// la reproductibilité sur une frame donnée tout en changeant régulièrement.
func (m *Manager) regenerateScramble(effects *player.StatusEffects, seed int64) {
	// Construit un seed composite basé sur les troubles actifs
	composite := seed
	imps := effects.GetActiveImpairments()
	sort.Slice(imps, func(i, j int) bool { return imps[i] < imps[j] })
	for _, imp := range imps {
		composite += int64(imp) * 997
	}

	perm := newXorshift(composite).perm(btnCount)
	for i := 0; i < btnCount; i++ {
		m.scrambleMapping[i] = perm[i]
	}
}

// EffectiveButtonID retourne l'action portée par un bouton physique.
// BtnTakeOff n'étant pas un emplacement du Playmat, il ne doit jamais être
// utilisé pour indexer states ; on le résout uniquement après le HitTest.
func (m *Manager) EffectiveButtonID(id ButtonID, states [btnCount]ButtonState) ButtonID {
	if int(id) < 0 || int(id) >= len(states) {
		return id
	}
	return states[id].EffectiveID
}

// HitTestIncludingInactive détecte un bouton même s'il est désactivé.
// Retourne l'ID physique (index de states), utilisé uniquement pour les infobulles.
func (m *Manager) HitTestIncludingInactive(x, y int, states [btnCount]ButtonState) (ButtonID, bool) {
	fx, fy := float64(x), float64(y)
	for i := 0; i < btnCount; i++ {
		s := states[i]
		if !s.Visible {
			continue
		}
		if fx >= s.CurrentX && fx <= s.CurrentX+s.Width &&
			fy >= s.CurrentY && fy <= s.CurrentY+s.Height {
			return s.ID, true
		}
	}
	return -1, false
}

// HitTest détecte si les coordonnées écran (x,y) sont sur un bouton actif.
// Retourne l'ID physique (index de states) et true si actif.
func (m *Manager) HitTest(x, y int, states [btnCount]ButtonState) (ButtonID, bool) {
	fx, fy := float64(x), float64(y)
	for i := 0; i < btnCount; i++ {
		s := states[i]
		if !s.Visible || !s.Active {
			continue
		}
		if fx >= s.CurrentX && fx <= s.CurrentX+s.Width &&
			fy >= s.CurrentY && fy <= s.CurrentY+s.Height {
			return s.ID, true
		}
	}
	return -1, false
}

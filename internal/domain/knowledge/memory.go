package knowledge

import (
	"math/rand"
)

// Snapshot décrit l'état observable du joueur avant et après l'utilisation
// d'un butin. Confirmed indique que l'abilité a réussi et fourni un retour
// explicite ; Invalid indique que l'objet n'a pas pu être utilisé.
type Snapshot struct {
	Health    int
	MaxHealth int
	Mana      int
	MaxMana   int
	Sanity    int
	MaxSanity int
	Turn      int
	Confirmed bool
	Invalid   bool
}

// Outcome est le résultat d'une évaluation ou d'une altération.
type Outcome struct {
	State      State
	Reason     Reason
	Resisted   bool
	Resistance float64
}

// Entry est l'état persistant d'un butin identifié par son SourceID.
type Entry struct {
	State           State `json:"state"`
	Level           int   `json:"level"`
	ClearUsesCount  int   `json:"clear_uses_count"`
	AnchorCount     int   `json:"anchor_count"`
	Degradation     int   `json:"degradation"`       // résidu temporaire d'altération
	LastAmnesiaTurn int   `json:"last_amnesia_turn"` // dernier choc subi
}

// Memory est la mémoire du personnage. Elle est sérialisée dans SaveData.
type Memory struct {
	Entries         map[string]*Entry `json:"entries"`
	AmnesiaSnapshot map[string]State  `json:"amnesia_snapshot,omitempty"`
	RollFunc        func() float64    `json:"-"` // injectable pour les tests
}

// NewMemory crée une mémoire vide avec un générateur aléatoire par défaut.
func NewMemory() *Memory {
	return NewMemoryWithRoll(rand.Float64)
}

// NewMemoryWithRoll permet d'injecter un jet déterministe (tests, debug).
func NewMemoryWithRoll(roll func() float64) *Memory {
	if roll == nil {
		roll = rand.Float64
	}
	return &Memory{
		Entries:         make(map[string]*Entry),
		AmnesiaSnapshot: make(map[string]State),
		RollFunc:        roll,
	}
}

// Ensure retourne (et crée si besoin) l'entrée d'un butin.
func (m *Memory) Ensure(sourceID string, level int) *Entry {
	if m == nil {
		return nil
	}
	if m.Entries == nil {
		m.Entries = make(map[string]*Entry)
	}
	e, ok := m.Entries[sourceID]
	if !ok {
		e = &Entry{State: StateUnknown, Level: level}
		m.Entries[sourceID] = e
	}
	if level > e.Level {
		e.Level = level
	}
	return e
}

// GetState retourne l'état courant d'un butin (Unknown par défaut).
func (m *Memory) GetState(sourceID string) State {
	if m == nil {
		return StateUnknown
	}
	if e, ok := m.Entries[sourceID]; ok {
		return e.State
	}
	return StateUnknown
}

// Force fixe un état (utilisé par le debug F12).
func (m *Memory) Force(sourceID string, state State, level int) {
	if m == nil {
		return
	}
	e := m.Ensure(sourceID, level)
	e.State = state
}

// MasteryThreshold retourne le nombre d'usages valides nécessaires à la
// maîtrise. Plus le niveau est élevé, plus la consolidation est lente.
// Règle table-driven explicite, bornée pour rester lisible.
func MasteryThreshold(level int) int {
	switch {
	case level <= 0:
		return 2
	case level == 1:
		return 3
	case level == 2:
		return 4
	case level == 3:
		return 5
	case level <= 5:
		return 6
	default:
		return 8
	}
}

// BaseResistance est la résistance intrinsèque d'un état aux altérations.
func BaseResistance(state State) float64 {
	switch state {
	case StateMastered:
		return 0.55
	case StateKnown:
		return 0.30
	case StatePartial:
		return 0.15
	case StateForgotten:
		return 0.10
	case StateUnclear:
		return 0.05
	default:
		return 0.0
	}
}

// EffectiveResistance = base + ancrage - penalite de niveau, bornee [0.05, 0.95].
// Un butin de haut niveau est plus dur a maitriser et resiste moins bien.
func EffectiveResistance(e *Entry) float64 {
	if e == nil {
		return 0.05
	}
	anchorBonus := float64(e.AnchorCount) * 0.05
	if anchorBonus > 0.30 {
		anchorBonus = 0.30
	}
	levelPenalty := float64(e.Level) * 0.05
	if levelPenalty > 0.40 {
		levelPenalty = 0.40
	}
	v := BaseResistance(e.State) + anchorBonus - levelPenalty
	return clamp(v, 0.05, 0.95)
}

// MarkUsed enregistre un usage réussi sans changer l'état de connaissance.
// Utilisé notamment par le portail portable (premier déploiement).
func (m *Memory) MarkUsed(sourceID string, level int) {
	if m == nil {
		return
	}
	e := m.Ensure(sourceID, level)
	e.ClearUsesCount++
	e.AnchorCount++
}

// MasteryResistance retourne la résistance lisible pour une infobulle Mastered.
func (m *Memory) MasteryResistance(sourceID string) float64 {
	if m == nil {
		return 0.05
	}
	if e, ok := m.Entries[sourceID]; ok {
		return EffectiveResistance(e)
	}
	return 0.05
}

// EvaluateUseOutcome compare l'état avant/après et met à jour la mémoire.
// Un simple clic sur jauge pleine (Saturated) ne fait jamais régresser
// Known ou Mastered.
func (m *Memory) EvaluateUseOutcome(sourceID string, level int, before, after Snapshot) Outcome {
	if m == nil {
		return Outcome{State: StateUnknown, Reason: ReasonInvalidUse}
	}
	e := m.Ensure(sourceID, level)
	current := e.State
	if after.Invalid {
		return Outcome{State: current, Reason: ReasonInvalidUse, Resistance: EffectiveResistance(e)}
	}

	delta := abs(after.Health-before.Health) + abs(after.Mana-before.Mana) + abs(after.Sanity-before.Sanity)
	if delta == 0 {
		if gaugeFull(before) {
			return Outcome{State: current, Reason: ReasonSaturated, Resistance: EffectiveResistance(e)}
		}
		// Un effet perceptible sans delta de jauge (scanner, révélation)
		// compte comme un signal clair.
		if after.Confirmed {
			return m.consolidate(e, level, current)
		}
		if current == StateUnknown {
			e.State = StateUnclear
			return Outcome{State: e.State, Reason: ReasonNoSignal, Resistance: EffectiveResistance(e)}
		}
		return Outcome{State: current, Reason: ReasonNoSignal, Resistance: EffectiveResistance(e)}
	}

	if !after.Confirmed {
		if current == StateUnknown || current == StateUnclear || current == StateForgotten {
			e.State = StatePartial
		}
		return Outcome{State: e.State, Reason: ReasonPartialSignal, Resistance: EffectiveResistance(e)}
	}

	return m.consolidate(e, level, current)
}

// consolidate applique un signal clair, sans jamais régresser.
func (m *Memory) consolidate(e *Entry, level int, current State) Outcome {
	e.ClearUsesCount++
	e.AnchorCount++
	if e.ClearUsesCount >= MasteryThreshold(level) || current == StateMastered {
		e.State = StateMastered
		return Outcome{State: e.State, Reason: ReasonMastered, Resistance: EffectiveResistance(e)}
	}
	e.State = StateKnown
	return Outcome{State: e.State, Reason: ReasonClearSignal, Resistance: EffectiveResistance(e)}
}

// OnAmnesiaStart enregistre un snapshot temporaire avant l'altération.
// Les résidus (Degradation) sont conservés après la fin de l'effet.
func (m *Memory) OnAmnesiaStart(turn int) {
	if m == nil {
		return
	}
	if m.AmnesiaSnapshot == nil {
		m.AmnesiaSnapshot = make(map[string]State)
	}
	for id, e := range m.Entries {
		m.AmnesiaSnapshot[id] = e.State
		e.Degradation++
		e.LastAmnesiaTurn = turn
	}
}

// OnAmnesiaEnd tente une résistance probabiliste pour chaque entrée non
// ancrée, puis applique une dégradation. Les états Mastered et Forgotten sont
// persistants : ils survivent à la transition de tour.
func (m *Memory) OnAmnesiaEnd(turn int, severity Severity) map[string]Outcome {
	results := make(map[string]Outcome)
	if m == nil {
		return results
	}
	for id := range m.Entries {
		results[id] = m.applyAlteration(id, severity)
	}
	m.AmnesiaSnapshot = make(map[string]State)
	return results
}

// SimulateAlteration applique un choc à un seul butin (debug F12).
func (m *Memory) SimulateAlteration(sourceID string, severity Severity) Outcome {
	if m == nil {
		return Outcome{State: StateUnknown, Reason: ReasonInvalidUse}
	}
	return m.applyAlteration(sourceID, severity)
}

func (m *Memory) applyAlteration(sourceID string, severity Severity) Outcome {
	e := m.Ensure(sourceID, 0)
	resistance := EffectiveResistance(e)
	roll := 0.0
	if m.RollFunc != nil {
		roll = m.RollFunc()
	}
	if roll < resistance {
		e.Degradation = 0
		if snapshot, ok := m.AmnesiaSnapshot[sourceID]; ok {
			e.State = snapshot
		}
		return Outcome{State: e.State, Reason: ReasonResisted, Resisted: true, Resistance: resistance}
	}

	e.State = degrade(e.State, severity)
	e.Degradation++
	return Outcome{State: e.State, Reason: ReasonAmnesia, Resistance: resistance}
}

// degrade est volontairement table-driven et déterministe.
func degrade(state State, severity Severity) State {
	if severity == SeverityStrong {
		switch state {
		case StateMastered, StateKnown, StatePartial, StateUnclear:
			return StateForgotten
		default:
			return state
		}
	}
	switch state {
	case StateMastered:
		return StateKnown
	case StateKnown, StatePartial:
		return StateUnclear
	case StateUnclear:
		return StateForgotten
	default:
		return state
	}
}

func gaugeFull(s Snapshot) bool {
	return (s.MaxHealth > 0 && s.Health >= s.MaxHealth) ||
		(s.MaxMana > 0 && s.Mana >= s.MaxMana) ||
		(s.MaxSanity > 0 && s.Sanity >= s.MaxSanity)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

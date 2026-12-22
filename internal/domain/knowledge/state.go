// Package knowledge contient la mémoire persistante du personnage concernant
// les butins. Il est volontairement indépendant du rendu : les troubles
// cognitifs ne_modifient_ jamais ces états, ils ne changent que l'affichage.
package knowledge

// State est l'état de connaissance d'un butin.
type State string

const (
	StateUnknown   State = "Unknown"
	StateUnclear   State = "Unclear"
	StatePartial   State = "Partial"
	StateKnown     State = "Known"
	StateMastered  State = "Mastered"
	StateForgotten State = "Forgotten"
)

// Reason décrit pourquoi une évaluation a abouti à tel état.
type Reason string

const (
	ReasonNone          Reason = ""
	ReasonSaturated     Reason = "saturated"
	ReasonNoSignal      Reason = "no_signal"
	ReasonPartialSignal Reason = "partial_signal"
	ReasonClearSignal   Reason = "clear_signal"
	ReasonMastered      Reason = "mastered"
	ReasonInvalidUse    Reason = "invalid_use"
	ReasonAmnesia       Reason = "amnesia"
	ReasonResisted      Reason = "resisted"
)

// Severity qualifie un choc d'altération (Amnesia, Void Bloom, ...).
type Severity string

const (
	SeverityMild   Severity = "mild"
	SeverityStrong Severity = "strong"
)

// AllStates est utilisé par le debug et les tests (ordre d'affichage stable).
var AllStates = []State{
	StateUnknown, StateUnclear, StatePartial, StateKnown, StateMastered, StateForgotten,
}

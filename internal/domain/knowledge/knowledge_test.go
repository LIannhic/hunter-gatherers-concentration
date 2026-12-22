package knowledge

import (
	"encoding/json"
	"testing"
)

func fullSnapshot() Snapshot {
	return Snapshot{Health: 10, MaxHealth: 10, Mana: 5, MaxMana: 5, Sanity: 10, MaxSanity: 10}
}

func partialSnapshot() Snapshot {
	return Snapshot{Health: 9, MaxHealth: 20, Mana: 5, MaxMana: 10, Sanity: 10, MaxSanity: 20}
}

func TestEvaluateUseOutcomeTable(t *testing.T) {
	tests := []struct {
		name       string
		current    State
		before     Snapshot
		after      Snapshot
		wantState  State
		wantReason Reason
	}{
		{"sans signal", StateUnknown, partialSnapshot(), partialSnapshot(), StateUnclear, ReasonNoSignal},
		{"jauge pleine", StateKnown, fullSnapshot(), fullSnapshot(), StateKnown, ReasonSaturated},
		{"maitrise saturee", StateMastered, fullSnapshot(), fullSnapshot(), StateMastered, ReasonSaturated},
		{"signal partiel", StateUnknown, fullSnapshot(), Snapshot{Health: 12, MaxHealth: 20, Mana: 5, MaxMana: 5, Sanity: 10, MaxSanity: 10}, StatePartial, ReasonPartialSignal},
		{"signal clair", StateUnknown, fullSnapshot(), Snapshot{Health: 15, MaxHealth: 20, Mana: 5, MaxMana: 5, Sanity: 10, MaxSanity: 10, Confirmed: true}, StateKnown, ReasonClearSignal},
		{"oubli reapprendu", StateForgotten, fullSnapshot(), Snapshot{Health: 15, MaxHealth: 20, Mana: 5, MaxMana: 5, Sanity: 10, MaxSanity: 10, Confirmed: true}, StateKnown, ReasonClearSignal},
		{"connu sans signal", StateKnown, partialSnapshot(), partialSnapshot(), StateKnown, ReasonNoSignal},
		{"utilisation invalide", StateKnown, fullSnapshot(), Snapshot{Invalid: true}, StateKnown, ReasonInvalidUse},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMemory()
			m.Force("dreamberry", tt.current, 1)
			got := m.EvaluateUseOutcome("dreamberry", 1, tt.before, tt.after)
			if got.State != tt.wantState {
				t.Errorf("etat = %s, want %s", got.State, tt.wantState)
			}
			if got.Reason != tt.wantReason {
				t.Errorf("raison = %s, want %s", got.Reason, tt.wantReason)
			}
		})
	}
}

func TestMasteryThresholdByLevel(t *testing.T) {
	tests := []struct {
		level int
		want  int
	}{
		{0, 2}, {1, 3}, {2, 4}, {3, 5}, {5, 6}, {9, 8},
	}
	for _, tt := range tests {
		if got := MasteryThreshold(tt.level); got != tt.want {
			t.Errorf("MasteryThreshold(%d) = %d, want %d", tt.level, got, tt.want)
		}
	}

	// Un butin de niveau élevé demande plus d'usages pour être maîtrisé.
	m := NewMemory()
	for i := 0; i < 4; i++ {
		m.EvaluateUseOutcome("x", 5, fullSnapshot(), Snapshot{Health: 15, MaxHealth: 20, Confirmed: true})
	}
	if got := m.GetState("x"); got != StateKnown {
		t.Errorf("4 usages au niveau 5 donnent %s, want Known", got)
	}
	m.EvaluateUseOutcome("x", 5, fullSnapshot(), Snapshot{Health: 15, MaxHealth: 20, Confirmed: true})
	if got := m.EvaluateUseOutcome("x", 5, fullSnapshot(), Snapshot{Health: 15, MaxHealth: 20, Confirmed: true}); got.State != StateMastered {
		t.Errorf("6 usages au niveau 5 donnent %s, want Mastered", got.State)
	}
}

func TestEffectiveResistance(t *testing.T) {
	e := &Entry{State: StateMastered, Level: 2, AnchorCount: 2}
	want := clamp(0.55+0.10-0.10, 0.05, 0.95)
	if got := EffectiveResistance(e); got != want {
		t.Errorf("resistance = %.2f, want %.2f", got, want)
	}

	// Borne basse même pour un butin de haut niveau inconnu.
	if got := EffectiveResistance(&Entry{State: StateUnknown, Level: 99}); got != 0.05 {
		t.Errorf("resistance borne basse = %.2f, want 0.05", got)
	}
}

func TestAmnesiaTransientVsPersistent(t *testing.T) {
	m := NewMemoryWithRoll(func() float64 { return 0.0 }) // résiste toujours
	m.Force("dreamberry", StateMastered, 1)
	m.OnAmnesiaStart(3)
	got := m.OnAmnesiaEnd(4, SeverityStrong)["dreamberry"]
	if !got.Resisted || got.State != StateMastered {
		t.Errorf("jet favorable doit conserver Mastered: %+v", got)
	}
	if e := m.Entries["dreamberry"]; e.LastAmnesiaTurn != 3 {
		t.Errorf("LastAmnesiaTurn = %d, want 3", e.LastAmnesiaTurn)
	}

	// Jet défavorable : choc fort fait oublier, choc faible fait régresser d'un palier.
	m2 := NewMemoryWithRoll(func() float64 { return 0.99 })
	m2.Force("a", StateMastered, 1)
	m2.Force("b", StateKnown, 1)
	if got := m2.SimulateAlteration("a", SeverityStrong); got.State != StateForgotten {
		t.Errorf("choc fort sur Mastered = %s, want Forgotten", got.State)
	}
	if got := m2.SimulateAlteration("b", SeverityMild); got.State != StateUnclear {
		t.Errorf("choc faible sur Known = %s, want Unclear", got.State)
	}

	// Forgotten reste persistant tant qu'il n'est pas réappris.
	if got := m2.GetState("a"); got != StateForgotten {
		t.Errorf("Forgotten doit survivre au tour, got %s", got)
	}
}

func TestNoSilentRegressionOnFullGauge(t *testing.T) {
	for _, state := range []State{StateKnown, StateMastered} {
		m := NewMemory()
		m.Force("x", state, 2)
		m.EvaluateUseOutcome("x", 2, fullSnapshot(), fullSnapshot())
		if got := m.GetState("x"); got != state {
			t.Errorf("jauge pleine: %s a régressé en %s", state, got)
		}
	}
}

func TestMemoryJSONRoundTrip(t *testing.T) {
	m := NewMemory()
	m.Force("moonstone", StateMastered, 3)
	e := m.Entries["moonstone"]
	e.ClearUsesCount = 6
	e.AnchorCount = 4
	e.Degradation = 1

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var restored Memory
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	got := restored.Entries["moonstone"]
	if got == nil || got.State != StateMastered || got.ClearUsesCount != 6 || got.AnchorCount != 4 || got.Level != 3 {
		t.Fatalf("round-trip incomplet: %+v", got)
	}
}

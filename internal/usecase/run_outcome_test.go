package usecase

import "testing"

func TestRetainedRunExperience(t *testing.T) {
	cases := []struct {
		name     string
		xp       int
		outcome  string
		expected int
	}{
		{"victoire", 101, OutcomeVictory, 101},
		{"victoire_zero", 0, OutcomeVictory, 0},
		{"fuite_impaire_floor", 101, OutcomeEscape, 50},
		{"fuite_paire", 100, OutcomeEscape, 50},
		{"fuite_un", 1, OutcomeEscape, 0},
		{"fuite_zero", 0, OutcomeEscape, 0},
		{"fuite_negatif", -5, OutcomeEscape, 0},
		{"abandon", 101, OutcomeAbandon, 0},
		{"mort", 101, OutcomeDeath, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RetainedRunExperience(tc.xp, tc.outcome); got != tc.expected {
				t.Errorf("RetainedRunExperience(%d, %q) = %d, attendu %d",
					tc.xp, tc.outcome, got, tc.expected)
			}
		})
	}
}

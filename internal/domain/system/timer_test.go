package system

import "testing"

func TestNewTurnTimer(t *testing.T) {
	timer := NewTurnTimer(10.0)
	if timer.MaxTime != 10.0 {
		t.Errorf("Expected MaxTime 10.0, got %v", timer.MaxTime)
	}
	if timer.Remaining != 10.0 {
		t.Errorf("Expected Remaining 10.0, got %v", timer.Remaining)
	}
	if timer.Running {
		t.Error("New timer should not be running")
	}
}

func TestTurnTimerUpdate(t *testing.T) {
	timer := NewTurnTimer(10.0)
	timer.Start()

	expired := timer.Update(5.0)
	if expired {
		t.Error("Should not be expired after 5s")
	}
	if timer.Remaining != 5.0 {
		t.Errorf("Expected Remaining 5.0, got %v", timer.Remaining)
	}

	expired = timer.Update(5.0)
	if !expired {
		t.Error("Should be expired after 10s total")
	}
	if timer.Remaining != 0 {
		t.Errorf("Expected Remaining 0, got %v", timer.Remaining)
	}
}

func TestTurnTimerReset(t *testing.T) {
	timer := NewTurnTimer(8.0)
	timer.Start()
	timer.Update(3.0)
	timer.Reset()

	if timer.Remaining != 8.0 {
		t.Errorf("Expected Remaining 8.0 after reset, got %v", timer.Remaining)
	}
	if !timer.Running {
		t.Error("Timer should be running after reset")
	}
}

func TestTurnTimerProgress(t *testing.T) {
	timer := NewTurnTimer(10.0)
	timer.Start()
	timer.Update(2.5)

	p := timer.Progress()
	expected := 0.25
	if p != expected {
		t.Errorf("Expected progress %v, got %v", expected, p)
	}
}

func TestTurnTimerIsPanic(t *testing.T) {
	timer := NewTurnTimer(10.0)
	timer.Start()
	timer.Update(7.5)

	if !timer.IsPanic() {
		t.Error("Should be in panic with 2.5s remaining")
	}

	timer.Reset()
	timer.Update(5.0)
	if timer.IsPanic() {
		t.Error("Should not be in panic with 5s remaining")
	}
}

func TestTurnTimerSetMaxTime(t *testing.T) {
	timer := NewTurnTimer(10.0)
	timer.Start()
	timer.Update(3.0)

	timer.SetMaxTime(5.0)
	if timer.MaxTime != 5.0 {
		t.Errorf("Expected MaxTime 5.0, got %v", timer.MaxTime)
	}
	// Remaining était 7.0, supérieur au nouveau max → clamp à 5.0
	if timer.Remaining != 5.0 {
		t.Errorf("Expected Remaining clamped to 5.0, got %v", timer.Remaining)
	}

	// Baisse le max en dessous du remaining actuel
	timer.SetMaxTime(4.0)
	if timer.Remaining != 4.0 {
		t.Errorf("Expected Remaining clamped to 4.0, got %v", timer.Remaining)
	}
}

func TestTurnTimerUpdateTransition(t *testing.T) {
	tests := []struct {
		name        string
		maxTime     float64
		remaining   float64
		running     bool
		dt          float64
		wantExpired bool
		wantLeft    float64
	}{
		{"inactif", 10, 10, false, 20, false, 10},
		{"partiel", 10, 10, true, 4, false, 6},
		{"transition exacte", 10, 10, true, 10, true, 0},
		{"depassement", 5, 5, true, 9, true, 0},
		{"deja expire", 5, 0, true, 1, false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timer := NewTurnTimer(tt.maxTime)
			timer.Remaining = tt.remaining
			timer.Running = tt.running

			if got := timer.Update(tt.dt); got != tt.wantExpired {
				t.Errorf("Update(%v) expired = %v, want %v", tt.dt, got, tt.wantExpired)
			}
			if timer.Remaining != tt.wantLeft {
				t.Errorf("Remaining = %v, want %v", timer.Remaining, tt.wantLeft)
			}
			// Une seconde mise à jour ne doit pas redéclencher l'expiration.
			if timer.Update(tt.dt) {
				t.Error("Update should return true only on the transition to zero")
			}
		})
	}
}

func TestTurnTimerProgressBounds(t *testing.T) {
	tests := []struct {
		name      string
		maxTime   float64
		remaining float64
		want      float64
	}{
		{"nominal", 10, 7.5, 0.25},
		{"max nul", 0, 0, 1.0},
		{"max negatif", -1, 5, 1.0},
		{"remaining negatif", 10, -3, 1.0},
		{"remaining superieur", 10, 42, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timer := NewTurnTimer(tt.maxTime)
			timer.Remaining = tt.remaining
			if got := timer.Progress(); got != tt.want {
				t.Errorf("Progress() = %v, want %v", got, tt.want)
			}
			if got := timer.Progress(); got < 0.0 || got > 1.0 {
				t.Errorf("Progress() = %v, hors bornes [0,1]", got)
			}
		})
	}
}

func TestTurnTimerIsPanicTable(t *testing.T) {
	tests := []struct {
		name      string
		running   bool
		remaining float64
		want      bool
	}{
		{"inactif", false, 2.0, false},
		{"expire", true, 0.0, false},
		{"nominal", true, 3.5, false},
		{"seuil strict", true, 3.0, false},
		{"panique", true, 2.9, true},
		{"duree courte", true, 1.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timer := NewTurnTimer(10.0)
			timer.Running = tt.running
			timer.Remaining = tt.remaining
			if got := timer.IsPanic(); got != tt.want {
				t.Errorf("IsPanic() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTurnTimerSetMaxTimeTable(t *testing.T) {
	tests := []struct {
		name      string
		maxTime   float64
		remaining float64
		newMax    float64
		wantLeft  float64
	}{
		{"aucun clamp", 10, 3, 15, 3},
		{"clamp superieur", 10, 8, 5, 5},
		{"clamp exact", 10, 10, 5, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timer := NewTurnTimer(tt.maxTime)
			timer.Remaining = tt.remaining
			timer.SetMaxTime(tt.newMax)
			if timer.MaxTime != tt.newMax {
				t.Errorf("MaxTime = %v, want %v", timer.MaxTime, tt.newMax)
			}
			if timer.Remaining != tt.wantLeft {
				t.Errorf("Remaining = %v, want %v", timer.Remaining, tt.wantLeft)
			}
		})
	}
}

package hud

import "testing"

func TestGaugeOverlayPixels(t *testing.T) {
	tests := []struct {
		name         string
		value, max   int
		total        float32
		want         float32
	}{
		{"aucun cout", 0, 10, 100, 0},
		{"max invalide", 1, 0, 100, 0},
		{"unitaire", 1, 10, 100, 10},
		{"clamp", 20, 10, 100, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gaugeOverlayPixels(tt.value, tt.max, tt.total); got != tt.want {
				t.Errorf("overlay = %v, want %v", got, tt.want)
			}
		})
	}
}

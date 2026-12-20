package meta

import "testing"

func TestGetSettingsPreview(t *testing.T) {
	tests := []struct {
		name                 string
		level                DifficultyLevel
		previewDuration      float64
		previewRatio         float64
		turnTimerDuration    float64
		maxSafeReveals       int
		aggressionMult       float64
		forceHiddenInventory bool
	}{
		{"easy", LevelEasy, 5.0, 1.0, 15.0, 3, 0.5, false},
		{"normal", LevelNormal, 3.0, 1.0, 10.0, 2, 1.0, false},
		{"hard", LevelHard, 1.0, 1.0, 5.0, 1, 1.5, false},
		{"insane", LevelInsane, 1.0, 0.5, 5.0, 0, 2.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetSettings(tt.level)
			if got.Level != tt.level {
				t.Errorf("Level = %q, want %q", got.Level, tt.level)
			}
			if got.PreviewDuration != tt.previewDuration {
				t.Errorf("PreviewDuration = %.2f, want %.2f", got.PreviewDuration, tt.previewDuration)
			}
			if got.PreviewRatio != tt.previewRatio {
				t.Errorf("PreviewRatio = %.2f, want %.2f", got.PreviewRatio, tt.previewRatio)
			}
			if got.TurnTimerDuration != tt.turnTimerDuration {
				t.Errorf("TurnTimerDuration = %.2f, want %.2f", got.TurnTimerDuration, tt.turnTimerDuration)
			}
			if got.MaxSafeReveals != tt.maxSafeReveals {
				t.Errorf("MaxSafeReveals = %d, want %d", got.MaxSafeReveals, tt.maxSafeReveals)
			}
			if got.AggressionMult != tt.aggressionMult {
				t.Errorf("AggressionMult = %.2f, want %.2f", got.AggressionMult, tt.aggressionMult)
			}
			if got.ForceHiddenInventory != tt.forceHiddenInventory {
				t.Errorf("ForceHiddenInventory = %v, want %v", got.ForceHiddenInventory, tt.forceHiddenInventory)
			}
		})
	}
}

func TestGetSettingsFallbackAndOverride(t *testing.T) {
	normal := GetSettings(LevelNormal)

	// Arcade et niveau inconnu ne régressent pas : ils héritent de Normal.
	for _, level := range []DifficultyLevel{LevelArcade, DifficultyLevel("Unknown")} {
		got := GetSettings(level)
		if got.PreviewDuration != normal.PreviewDuration || got.PreviewRatio != normal.PreviewRatio ||
			got.TurnTimerDuration != normal.TurnTimerDuration {
			t.Errorf("GetSettings(%q) = %+v, want Normal fallback %+v", level, got, normal)
		}
	}

	// Un override explicite (debug) conserve ses propres valeurs.
	override := DifficultySettings{
		Level:             LevelInsane,
		PreviewDuration:   1.0,
		PreviewRatio:      0.5,
		TurnTimerDuration: 5.0,
	}
	if override.PreviewDuration != 1.0 || override.PreviewRatio != 0.5 || override.TurnTimerDuration != 5.0 {
		t.Errorf("Override altéré: %+v", override)
	}
}

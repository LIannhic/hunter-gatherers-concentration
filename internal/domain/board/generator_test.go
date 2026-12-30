package board

import (
	"strings"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

func TestCalculateWorldExtensionGuard(t *testing.T) {
	cases := []struct {
		name         string
		difficulty   meta.DifficultyLevel
		worldsCleared int
		playerLevel  int
		want         int
	}{
		{"level_inferieur", meta.LevelNormal, 10, 3, 3},
		{"level_superieur", meta.LevelNormal, 2, 8, 2},
		{"egalite", meta.LevelNormal, 4, 4, 4},
		{"zero_zero", meta.LevelNormal, 0, 0, 0},
		{"cleared_zero", meta.LevelNormal, 0, 5, 0},
		{"level_zero", meta.LevelNormal, 5, 0, 0},
		{"negatif_cleared", meta.LevelNormal, -3, 5, 0},
		{"negatif_level", meta.LevelNormal, 5, -2, 0},
		{"cap_minimap", meta.LevelInsane, 1000, 1000, (maxPathZones - 6) / 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CalculateWorldExtension(tc.difficulty, tc.worldsCleared, tc.playerLevel); got != tc.want {
				t.Errorf("CalculateWorldExtension(%s, %d, %d) = %d, attendu %d",
					tc.difficulty, tc.worldsCleared, tc.playerLevel, got, tc.want)
			}
		})
	}
}

func TestCalculatePathLengthRespectsMinAndCap(t *testing.T) {
	g := NewLayoutGenerator()
	if got := g.calculatePathLength(meta.LevelEasy, 10, 3); got != 7 {
		t.Errorf("Easy(cleared=10, level=3) = %d, attendu 7", got)
	}
	if got := g.calculatePathLength(meta.LevelNormal, 2, 8); got != 9 {
		t.Errorf("Normal(cleared=2, level=8) = %d, attendu 9", got)
	}
	if got := g.calculatePathLength(meta.LevelHard, 0, 5); got != 6 {
		t.Errorf("Hard(cleared=0, level=5) = %d, attendu 6", got)
	}
	if got := g.calculatePathLength(meta.LevelInsane, 1000, 1000); got > maxPathZones {
		t.Errorf("chemin hors cap : %d > %d", got, maxPathZones)
	}
}

func TestDeadEndSizesFollowProgressiveRule(t *testing.T) {
	g := NewLayoutGenerator()
	for _, tc := range []struct {
		difficulty     meta.DifficultyLevel
		cleared, level int
	}{
		{meta.LevelEasy, 0, 1},
		{meta.LevelNormal, 4, 2},
		{meta.LevelNormal, 10, 10},
		{meta.LevelHard, 5, 5},
		{meta.LevelInsane, 2, 3},
	} {
		t.Run(string(tc.difficulty), func(t *testing.T) {
			deadEnds := 0
			// La marche aléatoire peut saturer la minimap : on réessaie jusqu'à
			// observer au moins une impasse pour valider la règle de taille.
			for attempt := 0; attempt < 30 && deadEnds == 0; attempt++ {
				plane := g.GenerateDreamPlane("deadend_test", tc.difficulty, tc.cleared, tc.level)
				for deadID, deadGrid := range plane.Zones {
					if !strings.HasPrefix(deadID, "deadend_") {
						continue
					}
					deadEnds++
					parentID := ""
					for fromID, conns := range plane.Connections {
						for _, toID := range conns {
							if toID == deadID {
								parentID = fromID
							}
						}
					}
					if parentID == "" {
						t.Fatalf("%s sans parent", deadID)
					}
					if parentID == plane.EndZoneID {
						t.Errorf("%s ne doit pas être rattachée à la zone de fin", deadID)
					}
					var want [2]int
					if parentID == plane.StartZoneID {
						want = ZoneSizes(tc.difficulty)[0] // taille minimale
					} else {
						parentGrid := plane.Zones[parentID]
						want = [2]int{parentGrid.Width, parentGrid.Height}
					}
					if got := [2]int{deadGrid.Width, deadGrid.Height}; got != want {
						t.Errorf("%s (parent %s) = %v, attendu %v", deadID, parentID, got, want)
					}
				}
			}
			if deadEnds == 0 {
				t.Error("aucune impasse générée sur 30 tentatives")
			}
		})
	}
}

func TestGenerateDreamPlaneStaysWithinMinimap(t *testing.T) {
	g := NewLayoutGenerator()
	for _, tc := range []struct {
		difficulty    meta.DifficultyLevel
		cleared, level int
	}{
		{meta.LevelEasy, 0, 1},
		{meta.LevelNormal, 2, 8},
		{meta.LevelHard, 100, 100},
		{meta.LevelInsane, 1000, 1000},
	} {
		plane := g.GenerateDreamPlane("test", tc.difficulty, tc.cleared, tc.level)
		// maxPathZones zones de chemin + zone_start + zone_end + 2 impasses.
		if len(plane.Zones) > maxPathZones+4 {
			t.Errorf("%s(%d,%d) : %d zones, attendu <= %d",
				tc.difficulty, tc.cleared, tc.level, len(plane.Zones), maxPathZones+4)
		}
		for id, pos := range plane.Coords {
			if pos.X < 0 || pos.X >= minimapSize || pos.Y < 0 || pos.Y >= minimapSize {
				t.Errorf("zone %s hors minimap 9x9 : %+v", id, pos)
			}
		}
		if plane.StartZoneID == "" || plane.EndZoneID == "" {
			t.Error("zones de départ/fin manquantes")
		}
	}
}

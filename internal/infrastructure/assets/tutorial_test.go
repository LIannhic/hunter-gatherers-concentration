package assets

import "testing"

// TestTutorialDirectionIndicators vérifie que les 8 flèches convergentes du
// tutoriel sont générées et accessibles, avec un repli pour une direction
// invalide.
func TestTutorialDirectionIndicators(t *testing.T) {
	m := NewManager()

	for d := TutorialDirection8(0); d < tutorialDirCount; d++ {
		img := m.GetTutorialIndicator(d)
		if img == nil {
			t.Errorf("Direction %d : sprite d'indication manquant", d)
			continue
		}
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		if w <= 0 || h <= 0 {
			t.Errorf("Direction %d : sprite de taille %dx%d", d, w, h)
		}
	}

	if img := m.GetTutorialIndicator(TutorialDirection8(-1)); img == nil {
		t.Error("Une direction invalide doit renvoyer le sprite par défaut")
	}
}

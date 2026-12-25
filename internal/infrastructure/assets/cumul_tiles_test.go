package assets

import (
	"image/color"
	"testing"
)

func TestCumulBorderPolygonAndColors(t *testing.T) {
	counts := map[int]int{1: 8, 2: 20, 3: 32, 4: 32}
	for level, want := range counts {
		pts := CumulBorderPolygon(level)
		if len(pts) != want {
			t.Errorf("niveau %d : %d sommets, attendu %d", level, len(pts), want)
		}
		for i, p := range pts {
			if p[0] < 0 || p[0] > 1 || p[1] < 0 || p[1] > 1 {
				t.Errorf("niveau %d, sommet %d hors bornes : %v", level, i, p)
			}
		}
	}
	if got := CumulFramePolygon(0); len(got) != 4 {
		t.Errorf("cadre niveau 0 : attendu 4 sommets, obtenu %d", len(got))
	}
	if CumulBorderColor(1) != (color.RGBA{120, 200, 80, 255}) || CumulBorderColor(2) != (color.RGBA{180, 160, 30, 255}) {
		t.Error("palette de cumul inattendue")
	}
}

func TestGenerateCumulTile(t *testing.T) {
	for level := 1; level <= 2; level++ {
		img := GenerateCumulTile(88, level)
		if img == nil {
			t.Fatalf("niveau %d : image nil", level)
		}
		w, h := img.Size()
		if w != 88 || h != 88 {
			t.Errorf("niveau %d : taille %dx%d, attendu 88x88", level, w, h)
		}
		img.Deallocate()
	}
}

func TestGenerateCumulSpritesAndManagerCache(t *testing.T) {
	for level := 1; level <= 4; level++ {
		border := GenerateCumulBorderSprite(88, level)
		frame := GenerateCumulButtonFrameSprite(32, level)
		if border == nil || frame == nil {
			t.Fatalf("niveau %d : sprite nil", level)
		}
		border.Deallocate()
		frame.Deallocate()
	}

	m := NewManager()
	for level := 1; level <= 4; level++ {
		if m.GetCumulBorderSprite(level) == nil || m.GetCumulFrameSprite(level) == nil {
			t.Errorf("niveau %d : sprite manquant dans le manager", level)
		}
	}
	if m.GetCumulFrameSprite(0) == nil {
		t.Error("cadre carré niveau 0 manquant")
	}
	if m.GetCumulBorderSprite(9) != m.GetCumulBorderSprite(4) {
		t.Error("niveaux >4 devraient partager le sprite du niveau 4")
	}
}

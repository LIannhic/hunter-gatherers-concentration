package ui

import "testing"

func TestFullscreenButtonTopRight(t *testing.T) {
	x, y, w, h := FullscreenButtonBounds()
	wantX := ScreenWidth - int(FullscreenIconSize) - PortraitX
	wantY := PortraitY + int(FullscreenIconRelativeY)
	if x != wantX || y != wantY || w != int(FullscreenIconSize) || h != int(FullscreenIconSize) {
		t.Errorf("position F/W = (%d,%d,%d,%d), attendu (%d,%d,%d,%d)", x, y, w, h, wantX, wantY, int(FullscreenIconSize), int(FullscreenIconSize))
	}
	if !IsFullscreenButtonAt(x+5, y+5) {
		t.Error("le centre du bouton F/W doit être reconnu")
	}
	if IsFullscreenButtonAt(ScreenWidth-10, ScreenHeight-10) {
		t.Error("le bas à droite ne doit plus être la zone du bouton F/W")
	}
}

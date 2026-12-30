package hud

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestComboZoneOrientationEphemeralComboPersists(t *testing.T) {
	w := domain.NewWorld()
	h := NewHUD(w)

	w.EventBus.PublishImmediate(event.NewOrientationSynergyEvent("MÊME CAP", string(system.OrientationIdentical)))
	w.EventBus.PublishImmediate(event.NewComboTriggeredEvent("EXCELLENT!", 6, 24, 4))

	if h.orientationMsg == nil || h.orientationMsg.Text != i18n.T("combo.orientation.same") {
		t.Fatalf("orientationMsg attendu MÊME CAP, eu %+v", h.orientationMsg)
	}
	if h.comboMsg == nil || h.comboMsg.Text != "EXCELLENT!" || h.comboMsg.Count != 6 {
		t.Fatalf("comboMsg persistant attendu EXCELLENT! x6, eu %+v", h.comboMsg)
	}

	screen := ebiten.NewImage(ui.ScreenWidth, ui.ScreenHeight)
	h.renderJuicyCombo(screen) // orientation éphémère, même hauteur

	// Seule la synergie s'efface à la fin de son timer ; le combo reste.
	for i := 0; i < comboZoneOrientationFrames; i++ {
		h.Update()
	}
	if h.orientationMsg != nil {
		t.Error("orientationMsg doit s'effacer à la fin de son timer")
	}
	if h.comboMsg == nil || h.comboMsg.Text != "EXCELLENT!" || h.comboMsg.Count != 6 {
		t.Fatalf("comboMsg doit rester affiché, eu %+v", h.comboMsg)
	}
	h.renderJuicyCombo(screen) // combo persistant
}

func TestComboZoneAutreNoOrientation(t *testing.T) {
	w := domain.NewWorld()
	h := NewHUD(w)
	w.EventBus.PublishImmediate(event.NewComboTriggeredEvent("GOOD!", 1, 1, 1))

	if h.orientationMsg != nil {
		t.Errorf("Autre ne doit pas afficher d'orientation, eu %+v", h.orientationMsg)
	}
	if h.comboMsg == nil || h.comboMsg.Text != "GOOD!" {
		t.Fatalf("comboMsg attendu GOOD!, eu %+v", h.comboMsg)
	}
}

func TestComboZoneOppositeAndStrictClipping(t *testing.T) {
	w := domain.NewWorld()
	h := NewHUD(w)
	w.EventBus.PublishImmediate(event.NewOrientationSynergyEvent("OPPOSÉ", string(system.OrientationOpposite)))
	w.EventBus.PublishImmediate(event.NewComboTriggeredEvent("GODLIKE!!!", 99, 999, 5))

	if h.orientationMsg == nil || h.orientationMsg.Text != i18n.T("combo.orientation.opposite") {
		t.Errorf("libellé OPPOSÉ attendu, eu %+v", h.orientationMsg)
	}
	if got := h.comboZoneBuffer.Bounds(); got.Dx() != ui.ComboZoneW || got.Dy() != ui.ComboZoneH {
		t.Fatalf("tampon ComboZone = %v, attendu %dx%d", got, ui.ComboZoneW, ui.ComboZoneH)
	}
	screen := ebiten.NewImage(ui.ScreenWidth, ui.ScreenHeight)
	h.renderJuicyCombo(screen)
	for i := 0; i < comboZoneOrientationFrames; i++ {
		h.Update()
	}
	h.renderJuicyCombo(screen)
}

func TestComboZoneLineYMatchesOriginalComboBaseline(t *testing.T) {
	want := float64(ui.ComboZoneH)/2 + float64(ui.ComboTextOffY)
	if got := comboZoneLineY(); got != want {
		t.Errorf("comboZoneLineY = %v, attendu %v (baseline historique du combo)", got, want)
	}
	if want <= float64(ui.ComboZoneH-10)/2 {
		t.Error("la ligne doit être placée plus bas que le tiers supérieur du cadre")
	}
}

func TestComboZoneReflectionLabels(t *testing.T) {
	cases := []struct {
		label string
		key   string
	}{
		{"REFLET", "combo.orientation.reflection"},
		{"REFLET OPPOSÉ", "combo.orientation.reflection_opposite"},
	}
	screen := ebiten.NewImage(ui.ScreenWidth, ui.ScreenHeight)
	for _, tc := range cases {
		w := domain.NewWorld()
		h := NewHUD(w)
		w.EventBus.PublishImmediate(event.NewOrientationSynergyEvent(tc.label, string(system.OrientationIdentical)))
		if h.orientationMsg == nil || h.orientationMsg.Text != i18n.T(tc.key) {
			t.Errorf("%q : libellé HUD = %+v, attendu %q", tc.label, h.orientationMsg, i18n.T(tc.key))
		}
		h.renderJuicyCombo(screen) // clipping via comboZoneBuffer
	}
}

func TestComboZoneTextFitsWithinFrame(t *testing.T) {
	for _, key := range []string{
		"combo.orientation.same", "combo.orientation.opposite",
		"combo.orientation.reflection", "combo.orientation.reflection_opposite",
	} {
		if got := textutil.MeasureWidth(i18n.T(key)); got > ui.ComboZoneW-4 {
			t.Errorf("%q trop large pour ComboZone : %d > %d", key, got, ui.ComboZoneW-4)
		}
	}
	for _, en := range []string{"REFLET", "REFLET OPPOSÉ", "REFLECTION", "OPPOSITE REFLECTION"} {
		if got := textutil.MeasureWidth(en); got > ui.ComboZoneW-4 {
			t.Errorf("%q trop large pour ComboZone : %d > %d", en, got, ui.ComboZoneW-4)
		}
	}
	// Pire cas du mot juicy + multiplicateur séparés de 14 px.
	worst := textutil.MeasureWidth("UNSTOPPABLE!") + 14 + textutil.MeasureWidth("x99")
	if worst > ui.ComboZoneW-4 {
		t.Errorf("mot juicy + multiplicateur trop larges : %d > %d", worst, ui.ComboZoneW-4)
	}
}

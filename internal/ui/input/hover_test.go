package input

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
)

func TestHoverAllowedMouseVsTouch(t *testing.T) {
	cases := []struct {
		name       string
		cursorX    int
		cursorY    int
		frame      int
		lastTouch  int
		lastMouse  int
		want       bool
	}{
		{"curseur absent", -1, -1, 100, -1000, 99, false},
		{"touch récent", 640, 360, 100, 90, 99, false},
		{"curseur figé sans mouvement récent", 960, 620, 100, -1000, -1000, false},
		{"souris active", 640, 360, 100, -1000, 99, true},
		{"souris active après touch ancien", 640, 360, 200, 90, 199, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := &Handler{
				frameCount:         tc.frame,
				lastTouchFrame:     tc.lastTouch,
				lastMouseMoveFrame: tc.lastMouse,
			}
			if got := h.hoverAllowed(tc.cursorX, tc.cursorY); got != tc.want {
				t.Errorf("hoverAllowed = %v, attendu %v", got, tc.want)
			}
		})
	}
}

func TestHandleReleaseSchedulesTooltipCloseAfterLongPress(t *testing.T) {
	w := domain.NewWorld()
	w.CreateGrid("g", 4, 4, domain.BiomeForest)
	h := NewHandler(w, domain.NewAssocEngine())
	h.SetRenderer(renderer.NewBoardRenderer(assets.NewManager()))

	ended := 0
	h.OnLongPressTooltipEnd = func() { ended++ }

	// Appui long : le relâchement programme la fermeture, sans action de tap.
	h.isLongPressFired = true
	h.hasPointerPosition = true
	if err := h.handleRelease(); err != nil {
		t.Fatal(err)
	}
	if ended != 1 {
		t.Errorf("fermeture programmée attendue après appui long, eu %d", ended)
	}
	if h.isLongPressFired {
		t.Error("isLongPressFired doit être réinitialisé")
	}

	// Tap normal : aucune fermeture d'infobulle d'appui long.
	if err := h.handleRelease(); err != nil {
		t.Fatal(err)
	}
	if ended != 1 {
		t.Errorf("aucune fermeture attendue sur un tap normal, eu %d", ended)
	}
}

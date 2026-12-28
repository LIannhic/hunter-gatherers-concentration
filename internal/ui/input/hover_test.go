package input

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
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
		{"curseur figé sans mouvement récent (jeu)", 960, 620, 100, -1000, -1000, false},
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
			if got := h.hoverAllowed(tc.cursorX, tc.cursorY, true); got != tc.want {
				t.Errorf("hoverAllowed(strict) = %v, attendu %v", got, tc.want)
			}
		})
	}
}

func TestMenuHoverAllowsStaticCursorButNotTouch(t *testing.T) {
	h := &Handler{frameCount: 100, lastTouchFrame: -1000, lastMouseMoveFrame: -1000}
	if !h.hoverAllowed(640, 360, false) {
		t.Error("un curseur statique doit autoriser les infobulles de difficulté en menu")
	}
	if h.hoverAllowed(-1, -1, false) {
		t.Error("curseur absent doit être refusé")
	}
	h.lastTouchFrame = 90
	if h.hoverAllowed(640, 360, false) {
		t.Error("un touch récent doit bloquer le survol en menu")
	}
}

func TestTrackPointerFrameInitializesCounters(t *testing.T) {
	h := NewHandler(domain.NewWorld(), domain.NewAssocEngine())
	if h.frameCount != 0 || h.lastMouseMoveFrame != -1000 {
		t.Fatal("conteneurs initiaux attendus")
	}
	h.TrackPointerFrame()
	if h.frameCount != 1 {
		t.Errorf("frameCount = %d, attendu 1", h.frameCount)
	}
}

func TestSetDifficultyIgnoredInArcade(t *testing.T) {
	w := domain.NewWorld()
	w.Difficulty = meta.GetSettings(meta.LevelArcade)
	w.IsArcade = true
	h := NewHandler(w, domain.NewAssocEngine())

	before := w.Difficulty
	h.setDifficulty(meta.LevelHard)
	if w.Difficulty != before {
		t.Errorf("les réglages Arcade ne doivent pas changer, eu %+v", w.Difficulty)
	}

	w.IsArcade = false
	h.setDifficulty(meta.LevelHard)
	if w.Difficulty != meta.GetSettings(meta.LevelHard) {
		t.Errorf("Aventure doit pouvoir changer de difficulté, eu %+v", w.Difficulty)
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

// hoverDecaySpy isole l'appel à DecayHoverStates déclenché par updateHover().
type hoverDecaySpy struct {
	Renderer
	decays int
}

func (s *hoverDecaySpy) ScreenToGrid(int, int, *domain.World) (board.Position, string, bool) {
	return board.Position{}, "", false
}

func (s *hoverDecaySpy) DecayHoverStates(map[string]bool) {
	s.decays++
}

func TestBoardHoverEnabledSuspendsDecay(t *testing.T) {
	w := domain.NewWorld()
	h := NewHandler(w, domain.NewAssocEngine())
	spy := &hoverDecaySpy{}
	h.SetRenderer(spy)

	// En menu : UpdatePointer ne doit pas décroître l'inclinaison de la tuile titre.
	h.SetBoardHoverEnabled(false)
	if err := h.UpdatePointer(); err != nil {
		t.Fatal(err)
	}
	if spy.decays != 0 {
		t.Errorf("decay plateau attendu 0 en menu, eu %d", spy.decays)
	}

	// En jeu : le decay du plateau reprend normalement.
	h.SetBoardHoverEnabled(true)
	if err := h.UpdatePointer(); err != nil {
		t.Fatal(err)
	}
	if spy.decays != 1 {
		t.Errorf("decay plateau attendu 1 en jeu, eu %d", spy.decays)
	}
}

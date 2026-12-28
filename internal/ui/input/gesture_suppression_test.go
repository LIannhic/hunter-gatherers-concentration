package input

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
)

func TestSuppressNextGestureConsumesReleaseWithoutAction(t *testing.T) {
	w := system.NewWorld()
	h := NewHandler(w, domain.NewAssocEngine())

	h.SuppressNextGesture()
	if !h.suppressGesture {
		t.Fatal("le geste doit être marqué supprimé")
	}
	// Première frame après fermeture de modale : le geste est consommé,
	// sans appui long, ni drag, ni état de survol résiduel.
	if !h.pointerGestureSuppressed() {
		t.Fatal("le geste doit être consommé à la frame suivant la fermeture")
	}
	if h.isDragging || h.isLongPressFired || h.hasPointerPosition || h.suppressGesture {
		t.Errorf("état de geste résiduel : drag=%v long=%v pos=%v suppress=%v",
			h.isDragging, h.isLongPressFired, h.hasPointerPosition, h.suppressGesture)
	}
	// Les frames suivantes redeviennent normales.
	if err := h.Update(); err != nil {
		t.Fatal(err)
	}
}

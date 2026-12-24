package debug

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
)

func TestDebugWindowSpawnButtons(t *testing.T) {
	w := system.NewWorld()
	dw := NewDebugWindow(w)
	w.Debug.Visible = true

	calls := [3]int{}
	dw.OnSpawnPair = func() { calls[0]++ }
	dw.OnSpawnAllPairs = func() { calls[1]++ }
	dw.OnSpawnFiltered = func() { calls[2]++ }

	for i := 0; i < 3; i++ {
		x, y, wBtn, hBtn := dw.spawnButtonRect(i)
		if !dw.HandleClick(int(x+wBtn/2), int(y+hBtn/2)) {
			t.Fatalf("clic sur le bouton de spawn %d non consommé", i)
		}
		if calls[i] != 1 {
			t.Errorf("callback %d appelé %d fois, attendu 1", i, calls[i])
		}
	}
	for i := 0; i < 3; i++ {
		if calls[i] != 1 {
			t.Errorf("les autres callbacks ne doivent pas être déclenchés : %v", calls)
		}
	}
}

func TestDebugWindowSpawnButtonsBelowFiltersAndMemoryToTheRight(t *testing.T) {
	w := system.NewWorld()
	dw := NewDebugWindow(w)

	// Les boutons de spawn sont sous la dernière rangée de filtres et sous le titre.
	lastFilterY := dw.y + 250 + 30 + float32(((len(dw.sortedEntities)-1)/4)*30) + 16
	_, spawnY, _, spawnH := dw.spawnButtonRect(0)
	if spawnY <= lastFilterY || spawnY+spawnH > dw.y+dw.h || spawnY <= dw.y+debugPanelTitleY {
		t.Errorf("boutons de spawn mal placés : y=%.0f..%.0f, filtres jusqu'à %.0f", spawnY, spawnY+spawnH, lastFilterY)
	}

	// Le panneau MEMORY / LOOT est à droite des boutons de spawn (pas de chevauchement).
	lastBtnX, _, lastBtnW, _ := dw.spawnButtonRect(2)
	if dw.memoryPanelX() <= lastBtnX+lastBtnW {
		t.Errorf("panneau mémoire (x=%.0f) chevauche les boutons de spawn (fin x=%.0f)", dw.memoryPanelX(), lastBtnX+lastBtnW)
	}
}

func TestDebugWindowDifficultyLockedInArcade(t *testing.T) {
	w := system.NewWorld()
	dw := NewDebugWindow(w)
	w.Debug.Visible = true

	// En Aventure, la case Override bascule.
	startX, startY := dw.x+450, dw.y+70
	dw.HandleClick(int(startX+8), int(startY+38))
	if !w.Debug.OverrideDifficulty {
		t.Error("Override doit pouvoir être activé en Aventure")
	}
	w.Debug.OverrideDifficulty = false

	// En Arcade, la section difficulté est verrouillée.
	w.IsArcade = true
	dw.HandleClick(int(startX+8), int(startY+38))
	if w.Debug.OverrideDifficulty {
		t.Error("Override ne doit pas être activable en Arcade")
	}
}

func TestDebugWindowOnlySpawnableEntities(t *testing.T) {
	w := system.NewWorld()
	dw := NewDebugWindow(w)

	unspawnable := []string{"start_portal", "finish_portal", "dolmen", "obelisk", "portable_portal"}
	if len(dw.sortedEntities) != 18 {
		t.Fatalf("18 entités apparaissables attendues, eu %d : %v", len(dw.sortedEntities), dw.sortedEntities)
	}
	for _, key := range unspawnable {
		for _, e := range dw.sortedEntities {
			if e == key {
				t.Errorf("entité non apparaissable dans la liste des filtres : %s", key)
			}
		}
		if _, ok := w.Debug.AllowedCreatures[key]; ok {
			t.Errorf("entité non apparaissable dans AllowedCreatures (NewWorld) : %s", key)
		}
	}
	for _, e := range dw.sortedEntities {
		if !w.Debug.AllowedCreatures[e] {
			t.Errorf("entité %s absente de AllowedCreatures par défaut", e)
		}
	}

	dw.ResetDefaults()
	for _, key := range unspawnable {
		if _, ok := w.Debug.AllowedCreatures[key]; ok {
			t.Errorf("entité non apparaissable réintroduite par ResetDefaults : %s", key)
		}
	}
	if len(w.Debug.AllowedCreatures) != 18 {
		t.Errorf("18 clés attendues après ResetDefaults, eu %d", len(w.Debug.AllowedCreatures))
	}
}

func TestDebugWindowClickDetectionFollowsMovedPanels(t *testing.T) {
	w := system.NewWorld()
	dw := NewDebugWindow(w)
	w.Debug.Visible = true

	calls := 0
	dw.OnSpawnPair = func() { calls++ }
	dw.OnSpawnAllPairs = func() { calls++ }
	dw.OnSpawnFiltered = func() { calls++ }

	// L'ancienne position (sous les stats) ne déclenche plus rien.
	x, _, wBtn, hBtn := dw.spawnButtonRect(0)
	dw.HandleClick(int(x), int(dw.y+222+hBtn/2))
	if calls != 0 {
		t.Error("l'ancienne position des boutons ne doit plus déclencher de spawn")
	}

	// La nouvelle position déclenche bien le callback.
	_, y, _, _ := dw.spawnButtonRect(0)
	dw.HandleClick(int(x+wBtn/2), int(y+hBtn/2))
	if calls != 1 {
		t.Errorf("callback de spawn attendu à la nouvelle position, appelé %d fois", calls)
	}
}

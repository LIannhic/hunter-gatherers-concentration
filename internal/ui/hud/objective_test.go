package hud

import (
	"fmt"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
)

func TestObjectiveText(t *testing.T) {
	w := domain.NewWorld()
	w.Difficulty = meta.GetSettings(meta.LevelNormal)
	w.CreateGrid("g", 6, 3, board.BiomeDefault)
	w.CurrentGridID = "g"
	h := NewHUD(w)

	for i := 0; i < 18; i++ {
		if _, err := w.SpawnResource("g", "dreamberry",
			domain.Position{X: i % 6, Y: i / 6}); err != nil {
			t.Fatal(err)
		}
	}
	w.InitObjectivePairTarget("g") // entrée dans la zone, seuil 7 pour 18 entités
	grid, _ := w.GetGrid("g")
	grid.MatchedTargetsCount = 3
	// 3 paires retirées = 6 entités.
	for i := 0; i < 6; i++ {
		w.RemoveEntity(w.Entities.GetByType(domain.TypeResource)[0].GetID())
	}

	want := fmt.Sprintf(i18n.T("objective.pairs"), 7, 3, 7)
	if got := h.objectiveText(); got != want {
		t.Errorf("objectif = %q, attendu %q", got, want)
	}
}

func TestObjectiveTextSpecialZones(t *testing.T) {
	w := domain.NewWorld()
	start := w.CreateGrid("start", 3, 3, board.BiomeDefault)
	middle := w.CreateGrid("middle", 4, 4, board.BiomeDefault)
	end := w.CreateGrid("end", 3, 3, board.BiomeDefault)
	plane := board.NewDreamPlane("plane")
	plane.AddZone(start)
	plane.AddZone(middle)
	plane.AddZone(end)
	plane.StartZoneID = "start"
	plane.EndZoneID = "end"
	w.DreamPlane = plane
	h := NewHUD(w)

	w.CurrentGridID = "start"
	if got := h.objectiveText(); got != i18n.T("objective.change_zone") {
		t.Errorf("zone de commencement : %q, attendu %q", got, i18n.T("objective.change_zone"))
	}

	w.CurrentGridID = "end"
	if got := h.objectiveText(); got != i18n.T("objective.leave_plane") {
		t.Errorf("zone de fin : %q, attendu %q", got, i18n.T("objective.leave_plane"))
	}

	// Zone intermédiaire vide : inviter à changer de zone.
	w.CurrentGridID = "middle"
	if got := h.objectiveText(); got != i18n.T("objective.change_zone") {
		t.Errorf("zone vide : %q, attendu %q", got, i18n.T("objective.change_zone"))
	}

	// Dès qu'une entité appairable est présente, l'objectif de paires reprend.
	if _, err := w.SpawnResource("middle", "dreamberry", domain.Position{X: 0, Y: 0}); err != nil {
		t.Fatal(err)
	}
	w.InitObjectivePairTarget("middle")
	if got := h.objectiveText(); got == i18n.T("objective.change_zone") {
		t.Error("une zone contenant une ressource ne doit pas afficher « changer de zone »")
	}
}

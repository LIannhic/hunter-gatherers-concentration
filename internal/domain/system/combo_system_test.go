package system

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

func TestComboSystem_onMatch(t *testing.T) {
	world := NewWorld()
	comboSys := NewComboSystem(world)

	// Simule un match
	ev := event.Event{
		Type: event.TileMatched,
		Payload: map[string]interface{}{
			"assoc_types": []string{"identical"},
		},
	}

	// On vérifie qu'un événement ComboTriggered est publié
	var triggered bool
	world.EventBus.SubscribeFunc(event.ComboTriggered, func(e event.Event) {
		triggered = true
		if e.Payload["count"].(int) != 1 {
			t.Errorf("Attendu combo count 1, eu %d", e.Payload["count"].(int))
		}
		if e.Payload["text"].(string) != "GOOD!" {
			t.Errorf("Attendu 'GOOD!', eu '%s'", e.Payload["text"].(string))
		}
	})

	comboSys.onMatch(ev)
	world.EventBus.ProcessQueue()

	if !triggered {
		t.Error("Événement ComboTriggered non publié")
	}
}

func TestComboSystem_Synergy(t *testing.T) {
	world := NewWorld()
	comboSys := NewComboSystem(world)

	// Simule un match synergy (multiple types)
	ev := event.Event{
		Type: event.TileMatched,
		Payload: map[string]interface{}{
			"assoc_types": []string{"identical", "elemental"},
		},
	}

	world.EventBus.SubscribeFunc(event.ComboTriggered, func(e event.Event) {
		if e.Payload["text"].(string) != "SYNERGY!" {
			t.Errorf("Attendu 'SYNERGY!', eu '%s'", e.Payload["text"].(string))
		}
		if e.Payload["juiciness"].(int) < 2 {
			t.Errorf("Synergie devrait avoir une juiciness élevée, eu %d", e.Payload["juiciness"].(int))
		}
	})

	comboSys.onMatch(ev)
	world.EventBus.ProcessQueue()
}

func TestComboSystem_TrapMatchKeepsComboActive(t *testing.T) {
	world := NewWorld()
	comboSys := NewComboSystem(world)

	// Monte un combo à 2 avec des matchs classiques.
	normal := event.Event{Type: event.TileMatched, Payload: map[string]interface{}{"assoc_types": []string{"identical"}}}
	comboSys.onMatch(normal)
	comboSys.onMatch(normal)
	if comboSys.comboCount != 2 {
		t.Fatalf("combo 2 attendu, eu %d", comboSys.comboCount)
	}

	bonusBefore := world.Player.Stats.TotalComboBonus
	triggered := 0
	world.EventBus.SubscribeFunc(event.ComboTriggered, func(e event.Event) {
		triggered++
		if e.Payload["count"].(int) != 2 || e.Payload["score"].(int) != 0 || e.Payload["text"].(string) != "TRAP!" {
			t.Errorf("événement de maintien du combo incorrect : %+v", e.Payload)
		}
	})

	// Une paire de pièges ne doit ni incrémenter le combo ni attribuer de bonus,
	// mais doit rafraîchir l'affichage au niveau courant.
	trap := event.Event{Type: event.TileMatched, Payload: map[string]interface{}{
		"entity_type": "trap",
		"assoc_types": []string{"trap_neutralization"},
	}}
	comboSys.onMatch(trap)
	if comboSys.comboCount != 2 {
		t.Errorf("le combo doit rester à 2 après une paire de pièges, eu %d", comboSys.comboCount)
	}
	if world.Player.Stats.TotalComboBonus != bonusBefore || triggered != 1 {
		t.Errorf("maintien du combo attendu sans bonus : bonus=%d triggered=%d", world.Player.Stats.TotalComboBonus, triggered)
	}

	// Le combo reste actif au tour suivant (pas de reset faute de match).
	world.Turn++
	comboSys.Update(world)
	if comboSys.comboCount != 2 {
		t.Errorf("le combo doit rester actif au tour suivant, eu %d", comboSys.comboCount)
	}
}

func TestComboSystem_Reset(t *testing.T) {
	world := NewWorld()
	comboSys := NewComboSystem(world)

	// Monte un combo
	comboSys.onMatch(event.Event{Type: event.TileMatched})
	if comboSys.comboCount != 1 {
		t.Fatal("Combo devrait être à 1")
	}

	// Simule des dégâts par match invalide
	world.EventBus.Publish(event.NewPlayerDamagedEvent("system", 10, "creature_fail", "invalid_match"))
	world.EventBus.ProcessQueue()

	if comboSys.comboCount != 0 {
		t.Errorf("Le combo devrait être reset à 0 après une erreur, eu %d", comboSys.comboCount)
	}
}

func TestComboSystem_TurnTimeout(t *testing.T) {
	world := NewWorld()
	comboSys := NewComboSystem(world)

	// Monte un combo
	comboSys.onMatch(event.Event{Type: event.TileMatched}) // Turn 0, matchThisTurn = true

	// Simule la fin du tour 0
	comboSys.Update(world) // matchThisTurn -> false
	world.Turn++           // Turn -> 1

	// Passe au tour suivant sans match (Update du tour 1)
	comboSys.Update(world) // Reset car world.Turn(1) > lastMatchTurn(0) ET !matchThisTurn

	if comboSys.comboCount != 0 {
		t.Errorf("Le combo devrait être reset si aucun match n'est fait pendant le tour, eu %d", comboSys.comboCount)
	}
}

func TestComboSystem_XPBaseDifficultyAndMultiplier(t *testing.T) {
	cases := []struct {
		difficulty meta.DifficultyLevel
		base       int
	}{
		{meta.LevelEasy, 1},
		{meta.LevelNormal, 2},
		{meta.LevelArcade, 2},
		{meta.LevelHard, 3},
		{meta.LevelInsane, 3},
	}
	for _, tc := range cases {
		t.Run(string(tc.difficulty), func(t *testing.T) {
			world := NewWorld()
			world.Difficulty = meta.GetSettings(tc.difficulty)
			comboSys := NewComboSystem(world)
			ev := event.Event{Type: event.TileMatched, Payload: map[string]interface{}{
				"assoc_types": []string{"identical"},
			}}
			comboSys.onMatch(ev)
			if got := world.Player.Stats.RunExperience; got != tc.base {
				t.Errorf("1er match XP = %d, attendu %d", got, tc.base)
			}
			comboSys.onMatch(ev)
			if got := world.Player.Stats.RunExperience; got != 3*tc.base {
				t.Errorf("2 matchs XP cumulée = %d, attendu %d", got, 3*tc.base)
			}
		})
	}
}

func TestComboSystem_SynergyAndMergeXP(t *testing.T) {
	world := NewWorld()
	world.Difficulty = meta.GetSettings(meta.LevelNormal) // base 2
	comboSys := NewComboSystem(world)

	// Synergie : message "SYNERGY!" mais pas de +50 sur l'XP.
	synergy := event.Event{Type: event.TileMatched, Payload: map[string]interface{}{
		"assoc_types": []string{"identical", "elemental"},
	}}
	comboSys.onMatch(synergy)
	if got := world.Player.Stats.RunExperience; got != 2 {
		t.Errorf("XP synergie = %d, attendu 2 (sans +50)", got)
	}

	// Fusion : incrémente le combo et rapporte base * comboCount, sans effet du niveau.
	merge := event.Event{Type: event.TileMerged, Payload: map[string]interface{}{
		"entity_type": "resource",
		"level":       2,
	}}
	comboSys.onMerge(merge)
	if comboSys.comboCount != 2 {
		t.Errorf("combo attendu 2 après fusion, eu %d", comboSys.comboCount)
	}
	if got := world.Player.Stats.RunExperience; got != 6 {
		t.Errorf("XP après fusion = %d, attendu 6 (2*2 + 2*2)", got)
	}

	// Fusion de piège : aucun gain.
	before := world.Player.Stats.RunExperience
	comboSys.onMerge(event.Event{Type: event.TileMerged, Payload: map[string]interface{}{
		"entity_type": "trap",
	}})
	if world.Player.Stats.RunExperience != before || comboSys.comboCount != 2 {
		t.Errorf("fusion de piège ne doit rien changer : XP=%d combo=%d",
			world.Player.Stats.RunExperience, comboSys.comboCount)
	}
}

func TestClassifyOrientations(t *testing.T) {
	cases := []struct {
		name  string
		dirs  []entity.Direction
		want  OrientationClass
	}{
		{"N/N", []entity.Direction{entity.DirNorth, entity.DirNorth}, OrientationIdentical},
		{"S/S", []entity.Direction{entity.DirSouth, entity.DirSouth}, OrientationIdentical},
		{"E/E", []entity.Direction{entity.DirEast, entity.DirEast}, OrientationIdentical},
		{"O/O", []entity.Direction{entity.DirWest, entity.DirWest}, OrientationIdentical},
		{"N/S", []entity.Direction{entity.DirNorth, entity.DirSouth}, OrientationOpposite},
		{"S/N", []entity.Direction{entity.DirSouth, entity.DirNorth}, OrientationOpposite},
		{"E/O", []entity.Direction{entity.DirEast, entity.DirWest}, OrientationOpposite},
		{"O/E", []entity.Direction{entity.DirWest, entity.DirEast}, OrientationOpposite},
		{"N/E perpendiculaire", []entity.Direction{entity.DirNorth, entity.DirEast}, OrientationPerpendicular},
		{"S/O perpendiculaire", []entity.Direction{entity.DirSouth, entity.DirWest}, OrientationPerpendicular},
		{"diagonale", []entity.Direction{entity.DirNorthEast, entity.DirNorthEast}, OrientationOther},
		{"N/diagonale", []entity.Direction{entity.DirNorth, entity.DirNorthEast}, OrientationOther},
		{"payload vide", nil, OrientationOther},
		{"un seul", []entity.Direction{entity.DirNorth}, OrientationOther},
		{"3+ opposee", []entity.Direction{entity.DirNorth, entity.DirSouth, entity.DirNorth}, OrientationOpposite},
		{"3+ identique", []entity.Direction{entity.DirEast, entity.DirEast, entity.DirEast}, OrientationIdentical},
		{"3+ mixte", []entity.Direction{entity.DirNorth, entity.DirSouth, entity.DirEast}, OrientationOpposite},
		{"3+ perpendiculaire", []entity.Direction{entity.DirNorth, entity.DirNorth, entity.DirEast}, OrientationPerpendicular},
		{"3+ avec diagonale", []entity.Direction{entity.DirNorth, entity.DirNorth, entity.DirNorthEast}, OrientationOther},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyOrientations(tc.dirs); got != tc.want {
				t.Errorf("ClassifyOrientations(%v) = %q, attendu %q", tc.dirs, got, tc.want)
			}
		})
	}
}

func TestComboDeltaByDifficulty(t *testing.T) {
	cases := []struct {
		difficulty meta.DifficultyLevel
		class      OrientationClass
		want       int
	}{
		{meta.LevelEasy, OrientationIdentical, 2},
		{meta.LevelEasy, OrientationOpposite, 1},
		{meta.LevelEasy, OrientationPerpendicular, 1},
		{meta.LevelEasy, OrientationOther, 1},
		{meta.LevelNormal, OrientationIdentical, 2},
		{meta.LevelNormal, OrientationOpposite, 1},
		{meta.LevelNormal, OrientationPerpendicular, 1},
		{meta.LevelNormal, OrientationOther, 1},
		{meta.LevelArcade, OrientationIdentical, 2},
		{meta.LevelArcade, OrientationOpposite, 1},
		{meta.LevelArcade, OrientationPerpendicular, 1},
		{meta.LevelArcade, OrientationOther, 1},
		{meta.LevelHard, OrientationIdentical, 2},
		{meta.LevelHard, OrientationOpposite, -1},
		{meta.LevelHard, OrientationPerpendicular, 1},
		{meta.LevelHard, OrientationOther, 1},
		{meta.LevelInsane, OrientationIdentical, 2},
		{meta.LevelInsane, OrientationOpposite, -1},
		{meta.LevelInsane, OrientationPerpendicular, 1},
		{meta.LevelInsane, OrientationOther, 1},
	}
	for _, tc := range cases {
		if got := ComboDelta(tc.difficulty, tc.class); got != tc.want {
			t.Errorf("ComboDelta(%s,%s) = %d, attendu %d", tc.difficulty, tc.class, got, tc.want)
		}
	}
}

func facingPayload(a, b entity.FacingSnapshot) map[string]interface{} {
	payload := map[string]interface{}{
		"assoc_types": []string{"identical"},
	}
	event.AttachFacingPayload(payload, a, b)
	return payload
}

func orientationPayload(o1, o2 entity.Direction) map[string]interface{} {
	return facingPayload(
		entity.FacingSnapshot{Orientation: o1},
		entity.FacingSnapshot{Orientation: o2},
	)
}

func TestComboOrientationDeltasAndFloor(t *testing.T) {
	cases := []struct {
		difficulty    meta.DifficultyLevel
		o1, o2        entity.Direction
		initialCombo int
		wantCombo    int
		wantXP       int
	}{
		{meta.LevelEasy, entity.DirNorth, entity.DirNorth, 0, 2, 2},
		{meta.LevelEasy, entity.DirNorth, entity.DirSouth, 0, 1, 1},
		{meta.LevelEasy, entity.DirNorth, entity.DirEast, 0, 1, 1},
		{meta.LevelNormal, entity.DirEast, entity.DirEast, 1, 3, 6},
		{meta.LevelArcade, entity.DirWest, entity.DirEast, 1, 2, 4},
		{meta.LevelHard, entity.DirSouth, entity.DirNorth, 0, 0, 0}, // plancher strict
		{meta.LevelHard, entity.DirSouth, entity.DirNorth, 3, 2, 6},
		{meta.LevelInsane, entity.DirNorth, entity.DirSouth, 0, 0, 0},
		{meta.LevelInsane, entity.DirNorth, entity.DirNorth, 0, 2, 6},
	}
	for _, tc := range cases {
		t.Run(string(tc.difficulty), func(t *testing.T) {
			world := NewWorld()
			world.Difficulty = meta.GetSettings(tc.difficulty)
			comboSys := NewComboSystem(world)
			comboSys.comboCount = tc.initialCombo
			comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: orientationPayload(tc.o1, tc.o2)})
			if comboSys.comboCount != tc.wantCombo {
				t.Errorf("comboCount = %d, attendu %d", comboSys.comboCount, tc.wantCombo)
			}
			if got := world.Player.Stats.RunExperience; got != tc.wantXP {
				t.Errorf("RunExperience = %d, attendu %d", got, tc.wantXP)
			}
			if got := world.Player.Stats.TotalComboBonus; got != tc.wantXP {
				t.Errorf("TotalComboBonus = %d, attendu %d", got, tc.wantXP)
			}
		})
	}
}

func TestOrientationSynergyEventOrder(t *testing.T) {
	world := NewWorld()
	world.Difficulty = meta.GetSettings(meta.LevelNormal)
	comboSys := NewComboSystem(world)

	var seq []string
	var beforeCombo, beforeXP int
	var xpAtCombo int
	world.EventBus.SubscribeFunc(event.OrientationSynergy, func(e event.Event) {
		seq = append(seq, "orientation:"+e.Payload["class"].(string))
		if comboSys.comboCount != beforeCombo || world.Player.Stats.RunExperience != beforeXP {
			t.Errorf("OrientationSynergy émis après mise à jour du combo/XP")
		}
	})
	world.EventBus.SubscribeFunc(event.ComboTriggered, func(e event.Event) {
		seq = append(seq, "combo:"+e.Payload["text"].(string))
		xpAtCombo = world.Player.Stats.RunExperience
	})

	// Identique : N/N -> combo 0->2, OrientationSynergy puis ComboTriggered("NICE!").
	beforeCombo, beforeXP = comboSys.comboCount, world.Player.Stats.RunExperience
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: orientationPayload(entity.DirNorth, entity.DirNorth)})
	if len(seq) != 2 || seq[0] != "orientation:Identique" || seq[1] != "combo:NICE!" {
		t.Fatalf("ordre attendu [orientation:Identique combo:NICE!], eu %v", seq)
	}
	if xpAtCombo != 4 { // base 2 × combo 2
		t.Errorf("XP au ComboTriggered = %d, attendu 4", xpAtCombo)
	}

	seq = nil
	// Opposée en Normal : N/S -> +1 (combo 3) -> OrientationSynergy puis "GREAT!".
	beforeCombo, beforeXP = comboSys.comboCount, world.Player.Stats.RunExperience
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: orientationPayload(entity.DirNorth, entity.DirSouth)})
	if len(seq) != 2 || seq[0] != "orientation:Opposée" || seq[1] != "combo:GREAT!" {
		t.Fatalf("ordre attendu [orientation:Opposée combo:GREAT!], eu %v", seq)
	}

	seq = nil
	// Perpendiculaire (N/E) : silencieux dans ComboZone (aucun OrientationSynergy), +1 combo.
	beforeCombo, beforeXP = comboSys.comboCount, world.Player.Stats.RunExperience
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: orientationPayload(entity.DirNorth, entity.DirEast)})
	if len(seq) != 1 || seq[0] != "combo:SUPER!" {
		t.Fatalf("Perpendiculaire ne doit publier que le combo, eu %v", seq)
	}
}

func TestComboFourActionOrientationFlow(t *testing.T) {
	world := NewWorld()
	world.Difficulty = meta.GetSettings(meta.LevelNormal) // base 2
	comboSys := NewComboSystem(world)
	var messages []string
	var labels []string
	world.EventBus.SubscribeFunc(event.ComboTriggered, func(e event.Event) {
		messages = append(messages, e.Payload["text"].(string))
	})
	world.EventBus.SubscribeFunc(event.OrientationSynergy, func(e event.Event) {
		labels = append(labels, e.Payload["label"].(string))
	})

	// 1. Match sans synergie (Autre, +1) -> combo 1 "GOOD!"
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: orientationPayload(entity.DirNorth, entity.DirEast)})
	// 2. Merge même cap (Identique, +2) -> combo 3 "GREAT!"
	comboSys.onMerge(event.Event{Type: event.TileMerged, Payload: orientationPayload(entity.DirSouth, entity.DirSouth)})
	// 3. Merge opposé (Opposée, +1 en Normal) -> combo 4 "SUPER!"
	comboSys.onMerge(event.Event{Type: event.TileMerged, Payload: orientationPayload(entity.DirNorth, entity.DirSouth)})
	// 4. Match sans synergie (Autre, +1) -> combo 5 "AWESOME!"
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: orientationPayload(entity.DirWest, entity.DirNorth)})

	wantMessages := []string{"GOOD!", "GREAT!", "SUPER!", "AWESOME!"}
	wantLabels := []string{"MÊME CAP", "OPPOSÉ"}
	if len(messages) != len(wantMessages) {
		t.Fatalf("messages = %v, attendu %v", messages, wantMessages)
	}
	for i, want := range wantMessages {
		if messages[i] != want {
			t.Errorf("message[%d] = %q, attendu %q", i, messages[i], want)
		}
	}
	if len(labels) != len(wantLabels) {
		t.Fatalf("libellés = %v, attendu %v", labels, wantLabels)
	}
	for i, want := range wantLabels {
		if labels[i] != want {
			t.Errorf("label[%d] = %q, attendu %q", i, labels[i], want)
		}
	}
	if comboSys.comboCount != 5 {
		t.Errorf("comboCount final = %d, attendu 5", comboSys.comboCount)
	}
	if got := world.Player.Stats.RunExperience; got != 2*(1+3+4+5) {
		t.Errorf("RunExperience = %d, attendu %d", got, 2*(1+3+4+5))
	}
}

func TestComboOrientationLabelTruthTable(t *testing.T) {
	type wantCase struct {
		rel       entity.OrientationClass
		refDir    entity.Direction
		aFlipped  bool
		bFlipped  bool
		wantLabel string
	}
	cases := []wantCase{
		// XNOR : parité identique, axe et relation sans effet.
		{OrientationIdentical, entity.DirNorth, false, false, orientationLabelSame},
		{OrientationIdentical, entity.DirSouth, true, true, orientationLabelSame},
		{OrientationIdentical, entity.DirEast, false, false, orientationLabelSame},
		{OrientationIdentical, entity.DirWest, true, true, orientationLabelSame},
		{OrientationOpposite, entity.DirNorth, false, false, orientationLabelOpposite},
		{OrientationOpposite, entity.DirEast, true, true, orientationLabelOpposite},
		// XOR + Identique : N/S -> REFLET, E/O -> REFLET OPPOSÉ.
		{OrientationIdentical, entity.DirNorth, false, true, orientationLabelReflection},
		{OrientationIdentical, entity.DirSouth, true, false, orientationLabelReflection},
		{OrientationIdentical, entity.DirEast, false, true, orientationLabelReflectionOpposite},
		{OrientationIdentical, entity.DirWest, true, false, orientationLabelReflectionOpposite},
		// XOR + Opposé : E/O -> REFLET, N/S -> REFLET OPPOSÉ.
		{OrientationOpposite, entity.DirEast, false, true, orientationLabelReflection},
		{OrientationOpposite, entity.DirWest, true, false, orientationLabelReflection},
		{OrientationOpposite, entity.DirNorth, false, true, orientationLabelReflectionOpposite},
		{OrientationOpposite, entity.DirSouth, true, false, orientationLabelReflectionOpposite},
		// Silence sur Perpendiculaire / Autre / cap non cardinal.
		{OrientationPerpendicular, entity.DirNorth, false, true, ""},
		{OrientationOther, entity.DirNorth, true, false, ""},
		{OrientationIdentical, entity.DirNorthEast, false, true, ""},
	}
	for _, tc := range cases {
		if got := comboOrientationLabel(tc.rel, tc.refDir, tc.aFlipped, tc.bFlipped); got != tc.wantLabel {
			t.Errorf("comboOrientationLabel(%s, %v, %t, %t) = %q, attendu %q",
				tc.rel, tc.refDir, tc.aFlipped, tc.bFlipped, got, tc.wantLabel)
		}
	}
}

func TestComboSystemMirroredPayloadLabels(t *testing.T) {
	world := NewWorld()
	world.Difficulty = meta.GetSettings(meta.LevelNormal) // base 2
	comboSys := NewComboSystem(world)
	var labels []string
	world.EventBus.SubscribeFunc(event.OrientationSynergy, func(e event.Event) {
		labels = append(labels, e.Payload["label"].(string))
	})

	// Identique + XOR + axe Nord/Sud -> REFLET ; delta +2 -> combo 2 -> XP 4.
	ev := facingPayload(
		entity.FacingSnapshot{Orientation: entity.DirNorth, Mirrored: false},
		entity.FacingSnapshot{Orientation: entity.DirNorth, Mirrored: true})
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: ev})
	if comboSys.comboCount != 2 || world.Player.Stats.RunExperience != 4 {
		t.Errorf("delta/XP inchangés attendus (2/4), eu %d/%d", comboSys.comboCount, world.Player.Stats.RunExperience)
	}

	// Opposé + XOR + axe Est/Ouest -> REFLET ; delta +1 -> combo 3 -> XP 6.
	ev = facingPayload(
		entity.FacingSnapshot{Orientation: entity.DirEast, Mirrored: true},
		entity.FacingSnapshot{Orientation: entity.DirWest, Mirrored: false})
	comboSys.onMerge(event.Event{Type: event.TileMerged, Payload: ev})

	// Opposé + XOR + axe Nord/Sud -> REFLET OPPOSÉ ; delta +1 -> combo 4 -> XP 8.
	ev = facingPayload(
		entity.FacingSnapshot{Orientation: entity.DirSouth, Mirrored: false},
		entity.FacingSnapshot{Orientation: entity.DirNorth, Mirrored: true})
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: ev})

	want := []string{orientationLabelReflection, orientationLabelReflection, orientationLabelReflectionOpposite}
	if len(labels) != len(want) {
		t.Fatalf("libellés = %v, attendu %v", labels, want)
	}
	for i := range want {
		if labels[i] != want[i] {
			t.Errorf("label[%d] = %q, attendu %q", i, labels[i], want[i])
		}
	}
	if world.Player.Stats.RunExperience != 4+6+8 {
		t.Errorf("RunExperience = %d, attendu 18", world.Player.Stats.RunExperience)
	}
}

func TestComboOrientationConsoleLog(t *testing.T) {
	world := NewWorld()
	world.Difficulty = meta.GetSettings(meta.LevelHard)
	comboSys := NewComboSystem(world)

	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: orientationPayload(entity.DirNorth, entity.DirSouth)})
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: orientationPayload(entity.DirNorthEast, entity.DirEast)})
	_ = w.Close()
	os.Stdout = orig
	out, _ := io.ReadAll(r)
	_ = r.Close()

	text := string(out)
	if !strings.Contains(text, "[COMBO] Orientations des tuiles : N / S -> Opposée (delta -1, combo 0)") {
		t.Errorf("log d'opposition attendu, eu : %q", text)
	}
	if !strings.Contains(text, "[COMBO] Orientations des tuiles : North-East / E -> Autre (delta +1, combo 1)") {
		t.Errorf("log de diagonale attendu, eu : %q", text)
	}
}

func TestComboOrientationTrapCheatAndSynergy(t *testing.T) {
	world := NewWorld()
	world.Difficulty = meta.GetSettings(meta.LevelHard)
	comboSys := NewComboSystem(world)

	// Piège : aucun delta ni XP, message TRAP!.
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: map[string]interface{}{
		"entity_type": "trap",
		"orientation": entity.DirNorth,
		"other_orientation": entity.DirSouth,
	}})
	if comboSys.comboCount != 0 || world.Player.Stats.RunExperience != 0 {
		t.Errorf("piège ne doit rien modifier : combo=%d XP=%d", comboSys.comboCount, world.Player.Stats.RunExperience)
	}

	// Cheat : payload sans orientation -> Autre (+1), XP = base 3.
	comboSys.CheatIncreaseCombo()
	if comboSys.comboCount != 1 || world.Player.Stats.RunExperience != 3 {
		t.Errorf("cheat : combo=%d XP=%d, attendu 1/3", comboSys.comboCount, world.Player.Stats.RunExperience)
	}

	// SYNERGY! sans +50 XP : assoc_types multiples + Identique (+2).
	synergyPayload := facingPayload(
		entity.FacingSnapshot{Orientation: entity.DirEast},
		entity.FacingSnapshot{Orientation: entity.DirEast})
	synergyPayload["assoc_types"] = []string{"identical", "elemental"}
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: synergyPayload})
	if comboSys.comboCount != 3 || world.Player.Stats.RunExperience != 3+9 {
		t.Errorf("synergie : combo=%d XP=%d, attendu 3/12 (sans +50)", comboSys.comboCount, world.Player.Stats.RunExperience)
	}
}

// TestComboSystemRefletOpposeRot90MirrorD2 rejoue la paire du log : Rot90 (cap E,
// parité false) vs MirrorD2 (cap E, parité true) -> Identique, delta +2, combo 3,
// libellé REFLET OPPOSÉ, sans modifier l'XP ni l'association. Les snapshots sont
// fournis directement à ComboSystem (indépendamment du chemin de reveal).
func TestComboSystemRefletOpposeRot90MirrorD2(t *testing.T) {
	world := NewWorld()
	world.Difficulty = meta.GetSettings(meta.LevelEasy) // base 1
	comboSys := NewComboSystem(world)

	var labels []string
	world.EventBus.SubscribeFunc(event.OrientationSynergy, func(e event.Event) {
		labels = append(labels, e.Payload["label"].(string))
	})

	// Paire précédente : O / S -> Perpendiculaire, +1 => combo 1, XP 1.
	first := map[string]interface{}{}
	event.AttachFacingPayload(first,
		entity.FacingSnapshot{Orientation: entity.DirWest, Mirrored: false},
		entity.FacingSnapshot{Orientation: entity.DirSouth, Mirrored: false})
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: first})

	// Paire cible : Rot90 (E, false) vs MirrorD2 (E, true).
	second := map[string]interface{}{}
	event.AttachFacingPayload(second,
		entity.FacingSnapshot{Orientation: entity.DirEast, Mirrored: false},
		entity.FacingSnapshot{Orientation: entity.DirEast, Mirrored: true})

	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	comboSys.onMatch(event.Event{Type: event.TileMatched, Payload: second})
	_ = w.Close()
	os.Stdout = orig
	out, _ := io.ReadAll(r)
	_ = r.Close()

	if got := comboSys.comboCount; got != 3 {
		t.Errorf("combo = %d, attendu 3", got)
	}
	if got := world.Player.Stats.RunExperience; got != 4 {
		t.Errorf("XP = %d, attendu 4 (1 + 3, sans bonus de parité)", got)
	}
	if len(labels) != 1 || labels[0] != orientationLabelReflectionOpposite {
		t.Errorf("libellés = %v, attendu [%s]", labels, orientationLabelReflectionOpposite)
	}
	if !strings.Contains(string(out), "E / E -> Identique (delta +2, combo 3) | parité miroir false/true") {
		t.Errorf("log attendu (E/E, delta +2, combo 3, parité false/true), eu : %q", string(out))
	}
}

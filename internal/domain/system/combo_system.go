package system

import (
	"fmt"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

// OrientationClass classe la synergie d'orientation d'une paire (ou plus)
// d'orientations de tuiles selon les règles cardinales N/E/S/O.
type OrientationClass = entity.OrientationClass

const (
	OrientationIdentical     = entity.OrientationIdentical
	OrientationOpposite      = entity.OrientationOpposite
	OrientationPerpendicular = entity.OrientationPerpendicular
	OrientationOther         = entity.OrientationOther
)

const (
	orientationLabelSame              = "MÊME CAP"
	orientationLabelOpposite          = "OPPOSÉ"
	orientationLabelReflection        = "REFLET"
	orientationLabelReflectionOpposite = "REFLET OPPOSÉ"
)

// comboOrientationLabel retourne le libellé court de synergie pour une paire
// (A, B) selon la relation d'orientation, le cap de référence A (première tuile
// cliquée) et la parité miroir D4 de chaque tuile (IsMirrored).
// La parité ne modifie que l'affichage : jamais l'association ni l'XP.
// Sur une parcelle plate (SlopeFlat), elle permet de distinguer l'envers sans
// dépendre du relief.
func comboOrientationLabel(rel entity.OrientationClass, refDir entity.Direction, aFlipped, bFlipped bool) string {
	if rel != OrientationIdentical && rel != OrientationOpposite {
		return "" // Perpendiculaire / Autre : silencieux
	}
	if aFlipped == bFlipped { // XNOR : parité identique
		if rel == OrientationIdentical {
			return orientationLabelSame
		}
		return orientationLabelOpposite
	}
	// XOR : parité inversée, l'axe est celui du cap de référence A.
	vertical := refDir == entity.DirNorth || refDir == entity.DirSouth
	if !vertical && refDir != entity.DirEast && refDir != entity.DirWest {
		return "" // cap de référence non cardinal : silence défensif
	}
	if (rel == OrientationIdentical && vertical) || (rel == OrientationOpposite && !vertical) {
		return orientationLabelReflection
	}
	return orientationLabelReflectionOpposite
}

// orientationShort renvoie le code court d'une orientation pour les logs console.
func orientationShort(d entity.Direction) string {
	switch d {
	case entity.DirNorth:
		return "N"
	case entity.DirSouth:
		return "S"
	case entity.DirEast:
		return "E"
	case entity.DirWest:
		return "O"
	default:
		return d.String()
	}
}

// ClassifyOrientations applique les règles canoniques du domaine D4 :
// 1. paire opposée -> Opposée ;
// 2. toutes identiques et cardinales -> Identique ;
// 3. paire perpendiculaire -> Perpendiculaire ;
// 4. sinon -> Autre.
func ClassifyOrientations(orientations []entity.Direction) OrientationClass {
	return entity.ClassifyOrientations(orientations)
}

// ComboDelta retourne le delta de comboCount selon la difficulté et la classe
// d'orientation : Identique +2, Opposée +1 (Hard/Insane -1), Perpendiculaire +1, Autre +1.
func ComboDelta(level meta.DifficultyLevel, class OrientationClass) int {
	if class == OrientationIdentical {
		return 2
	}
	if class == OrientationOpposite && (level == meta.LevelHard || level == meta.LevelInsane) {
		return -1
	}
	return 1
}

// payloadOrientations extrait les orientations transportées par l'événement.
// Un payload absent ou incomplet retourne nil -> classé Autre.
func payloadOrientations(payload map[string]interface{}) []entity.Direction {
	o1, ok1 := payload["orientation"].(entity.Direction)
	o2, ok2 := payload["other_orientation"].(entity.Direction)
	if !ok1 || !ok2 {
		return nil
	}
	return []entity.Direction{o1, o2}
}

// payloadMirrors extrait les parités miroir D4 transportées par l'événement.
// Un payload absent retourne (false, false) : comportement historique préservé.
func payloadMirrors(payload map[string]interface{}) (bool, bool) {
	m1, _ := payload["mirrored"].(bool)
	m2, _ := payload["other_mirrored"].(bool)
	return m1, m2
}

// ComboSystem gère la progression des combos et les récompenses associées.
type ComboSystem struct {
	world          *World
	comboCount     int
	lastMatchTurn  int
	matchThisTurn  bool
}

func NewComboSystem(world *World) *ComboSystem {
	s := &ComboSystem{
		world: world,
	}
	s.initListeners()
	return s
}

func (s *ComboSystem) Priority() int {
	return 10 // S'exécute après les autres systèmes logiques
}

func (s *ComboSystem) initListeners() {
	// S'abonne aux matchs réussis
	s.world.EventBus.SubscribeFunc(event.TileMatched, func(e event.Event) {
		s.onMatch(e)
	})

	// S'abonne aux fusions
	s.world.EventBus.SubscribeFunc(event.TileMerged, func(e event.Event) {
		s.onMerge(e)
	})

	// S'abonne aux dégâts pour réinitialiser en cas d'erreur
	s.world.EventBus.SubscribeFunc(event.PlayerDamaged, func(e event.Event) {
		reason, _ := e.Payload["reason"].(string)
		if reason == "invalid_match" || reason == "skipped_valid_match" {
			s.Reset()
		}
	})
}

func (s *ComboSystem) Update(world *World) {
	// Si le tour se termine et qu'on n'a pas fait de match, on perd le combo
	if world.Turn > s.lastMatchTurn && !s.matchThisTurn && s.comboCount > 0 {
		s.Reset()
	}
	s.matchThisTurn = false
}

// IsTrapMatchEvent détecte un appariement de 2 tuiles piège (via entity_type ou
// le type d'association "trap_neutralization").
func IsTrapMatchEvent(e event.Event) bool {
	if fmt.Sprint(e.Payload["entity_type"]) == "trap" {
		return true
	}
	if assocTypes, ok := e.Payload["assoc_types"].([]string); ok {
		for _, t := range assocTypes {
			if t == "trap_neutralization" {
				return true
			}
		}
	}
	return false
}

// applyComboStep applique la synergie d'orientation, le delta de combo, l'XP
// et l'événement ComboTriggered dans l'ordre imposé pour onMatch et onMerge.
func (s *ComboSystem) applyComboStep(e event.Event, isSynergy bool) {
	orients := payloadOrientations(e.Payload)
	m1, m2 := payloadMirrors(e.Payload)
	class := ClassifyOrientations(orients)
	delta := ComboDelta(s.world.Difficulty.Level, class)
	if len(orients) >= 2 {
		fmt.Printf("[COMBO] Orientations des tuiles : %s / %s -> %s (delta %+d, combo %d) | parité miroir %t/%t\n",
			orientationShort(orients[0]), orientationShort(orients[1]), class, delta, max(0, s.comboCount+delta), m1, m2)
	}

	// 1. Affichage d'orientation AVANT toute actualisation du combo ou de l'XP.
	// La parité miroir D4 n'influe que sur le libellé ; Perpendiculaire et Autre
	// restent silencieux dans la ComboZone.
	refDir := entity.DirNorth
	if len(orients) > 0 {
		refDir = orients[0] // cap de la première tuile A
	}
	if label := comboOrientationLabel(class, refDir, m1, m2); label != "" {
		s.world.EventBus.PublishImmediate(event.NewOrientationSynergyEvent(label, string(class)))
	}

	// 2. Delta sur comboCount avec plancher strict à 0.
	s.comboCount = max(0, s.comboCount+delta)

	// 3. XP = base de la difficulté × nouveau comboCount (pas de +50 synergie).
	scoreBonus := s.world.Difficulty.PairXP * s.comboCount
	s.world.Player.GainExperience(scoreBonus)
	s.world.Player.Stats.TotalComboBonus += scoreBonus

	// 4. Juiciness et message calculés sur le NOUVEAU comboCount.
	juiciness := 1
	if s.comboCount > 2 {
		juiciness = 2
	}
	if s.comboCount > 4 {
		juiciness = 3
	}
	if s.comboCount > 7 {
		juiciness = 4
	}
	if s.comboCount > 10 {
		juiciness = 5
	}
	if isSynergy {
		juiciness++
		if juiciness > 5 {
			juiciness = 5
		}
	}

	msg := s.getJuicyMessage(s.comboCount, isSynergy)
	s.world.EventBus.PublishImmediate(event.NewComboTriggeredEvent(msg, s.comboCount, scoreBonus, juiciness))
}

func (s *ComboSystem) onMatch(e event.Event) {
	s.matchThisTurn = true
	s.lastMatchTurn = s.world.Turn

	// Une paire de pièges garde le combo actif à son niveau actuel :
	// ni delta, ni bonus XP, ni reset. On réémet l'affichage du combo
	// pour qu'il reste visible dans la ComboZone.
	if IsTrapMatchEvent(e) {
		s.world.EventBus.PublishImmediate(event.NewComboTriggeredEvent("TRAP!", s.comboCount, 0, 1))
		return
	}

	assocTypes, _ := e.Payload["assoc_types"].([]string)
	isSynergy := len(assocTypes) > 1
	s.applyComboStep(e, isSynergy)
}

func (s *ComboSystem) onMerge(e event.Event) {
	// Une fusion de pièges ne rapporte ni XP ni delta de combo.
	if fmt.Sprint(e.Payload["entity_type"]) == "trap" {
		return
	}
	s.matchThisTurn = true
	s.lastMatchTurn = s.world.Turn

	assocTypes, _ := e.Payload["assoc_types"].([]string)
	s.applyComboStep(e, len(assocTypes) > 1)
}

func (s *ComboSystem) CheatIncreaseCombo() {
	s.onMatch(event.Event{
		Type:     event.TileMatched,
		SourceID: "cheat",
		Payload:  map[string]interface{}{"is_cheat": true},
	})
}

func (s *ComboSystem) Reset() {
	if s.comboCount > 0 {
		fmt.Printf("[COMBO] Combo brisé à %d\n", s.comboCount)
	}
	s.comboCount = 0
	s.lastMatchTurn = 0
	s.matchThisTurn = false
}

func (s *ComboSystem) getJuicyMessage(count int, isSynergy bool) string {
	if isSynergy {
		return "SYNERGY!"
	}

	switch count {
	case 1:
		return "GOOD!"
	case 2:
		return "NICE!"
	case 3:
		return "GREAT!"
	case 4:
		return "SUPER!"
	case 5:
		return "AWESOME!"
	case 6:
		return "EXCELLENT!"
	case 7:
		return "MARVELOUS!"
	case 8:
		return "INCREDIBLE!"
	case 9:
		return "UNSTOPPABLE!"
	default:
		return "GODLIKE!!!"
	}
}

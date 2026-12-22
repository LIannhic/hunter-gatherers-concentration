package system

import (
	"fmt"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/creature"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

const revealAttackThreshold = 100

// RevealAttackSystem déclenche les attaques de créatures uniquement en fonction
// de la difficulté et du nombre de révélations manuelles de chaque tuile (par entité).
// Contrairement à AggressionSystem (conservé mais non enregistré), il n'utilise
// ni agressivité de base ni facteurs dynamiques : deux créatures de la même espèce
// évoluent indépendamment.
type RevealAttackSystem struct {
	world *World
}

func NewRevealAttackSystem(world *World) *RevealAttackSystem {
	s := &RevealAttackSystem{world: world}
	world.EventBus.SubscribeFunc(event.TileRevealed, s.onTileRevealed)
	world.EventBus.SubscribeFunc(event.AnimationEnded, s.onAnimationEnded)
	return s
}

func (s *RevealAttackSystem) Priority() int { return 1 } // Doit passer avant le mouvement

func (s *RevealAttackSystem) Update(world *World) {
	// Toute la logique est événementielle (révélation + fin d'animation de flip).
}

func (s *RevealAttackSystem) difficultySettings() meta.DifficultySettings {
	if s.world.Debug.OverrideDifficulty {
		return s.world.Debug.Difficulty
	}
	return s.world.Difficulty
}

func (s *RevealAttackSystem) onTileRevealed(e event.Event) {
	reason, _ := e.Payload["reason"].(string)
	if reason != "player_action" {
		return
	}

	ent, ok := s.world.Entities.Get(entity.ID(e.SourceID))
	if !ok || ent.GetType() != entity.TypeCreature {
		return
	}
	c := ent.(*creature.Creature)

	// Compteur strictement local à cette entité (pas de propagation aux congénères).
	c.Behavior.RevealCount++

	settings := s.difficultySettings()
	revealAgg := 0
	if settings.MaxSafeReveals >= 0 {
		// Formule documentée : chaque révélation vaut 100 / (MaxSafeReveals + 1).
		increment := 100.0 / float64(settings.MaxSafeReveals+1)
		revealAgg = int(float64(c.Behavior.RevealCount)*increment + 0.5)
	}
	if revealAgg > revealAttackThreshold {
		revealAgg = revealAttackThreshold
	}
	if revealAgg < 0 {
		revealAgg = 0
	}

	// Ni AggressionBase ni AggressionFactors ne sont pris en compte.
	c.Behavior.Aggression = revealAgg

	fmt.Printf("[REVEAL-ATTACK] %s révélée (%d fois). Agressivité: %d%%\n", c.Species, c.Behavior.RevealCount, revealAgg)
}

func (s *RevealAttackSystem) onAnimationEnded(e event.Event) {
	animType, _ := e.Payload["animation_type"].(string)
	if animType != "flip" {
		return
	}

	// Uniquement les fins d'animation de RÉVÉLATION (pas de fermeture).
	finalState, ok := e.Payload["tile_state"].(entity.TileState)
	if ok && finalState&entity.Revealed == 0 {
		return
	}

	ent, ok := s.world.Entities.Get(entity.ID(e.SourceID))
	if !ok || ent.GetType() != entity.TypeCreature {
		return
	}

	c := ent.(*creature.Creature)
	if c.Behavior.Aggression >= revealAttackThreshold {
		s.triggerRevealAttack(c)
	}
}

func (s *RevealAttackSystem) triggerRevealAttack(c *creature.Creature) {
	if !s.world.IsPlayerOnBoard() {
		return
	}

	playerPos := s.world.GetPlayerPosition()
	if playerPos == nil {
		// Position indéterminée (0 tuile retournée / spawn Arcade) : pas de confrontation.
		return
	}

	fmt.Printf("[REVEAL-ATTACK] %s est excédée ! ATTAQUE IMMÉDIATE.\n", c.Species)

	creaturePos := c.GetPosition()
	anchor := s.world.Player.GetAnchor()

	isThreateningPlayer := false
	if playerPos.X == creaturePos.X && playerPos.Y == creaturePos.Y {
		// Joueur sur la même case : l'ancrage (bord cliqué) détermine la direction menacée.
		outwardDir := anchor.GetOutwardDirection()
		for _, threat := range c.GetActiveThreatDirections() {
			if threat == outwardDir {
				isThreateningPlayer = true
				break
			}
		}
	} else {
		isThreateningPlayer = c.IsPositionThreatened(*playerPos)
	}

	// Publiée même en cas d'esquive pour déclencher le lunge et les indicateurs visuels.
	var hitTarget *entity.Position
	if isThreateningPlayer {
		hitTarget = playerPos
	}

	s.world.EventBus.Publish(event.Event{
		Type:     event.CreatureAttacked,
		SourceID: string(c.GetID()),
		Payload: map[string]interface{}{
			"hit_target": hitTarget,
		},
	})

	// Les effets par espèce (séisme, troubles cognitifs, shaders) sont appliqués
	// par CreatureAttackEffectSystem et les listeners existants via CreatureAttacked.
	if s.world.Player != nil && isThreateningPlayer {
		damage := 10
		if s.world.Player.GraceTurns > 0 {
			fmt.Printf("[REVEAL-ATTACK] Grâce active : l'attaque de %s est évitée !\n", c.Species)
			return
		}

		s.world.Player.TakeDamage(damage, "physical")
		s.world.EventBus.Publish(event.NewPlayerDamagedEvent(
			string(c.GetID()),
			damage,
			"physical",
			"confrontation",
			map[string]interface{}{"position": *playerPos},
		))
	}
}

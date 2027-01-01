package system

import (
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
)

// FacingSystem est l'unique chemin d'écriture du facing d'une entité du monde.
// Il synchronise le composant ECS de données pures (component.Facing) et la
// façade BaseEntity.Facing (Value Object entity.Facing) à partir du même VO :
// aucune double source de vérité non synchronisée.
//
// La logique d'AltSide et de composition D4 appartient au VO entity.Facing ;
// ce système ne fait que propager le résultat vers les deux vues ECS/DDD.
type FacingSystem struct {
	world *World
}

// Facing retourne le système de facing attaché au monde.
func (w *World) Facing() *FacingSystem { return &FacingSystem{world: w} }

// Register crée le composant facing lors de l'enregistrement ECS d'une entité.
func (s *FacingSystem) Register(e entity.Entity) {
	if e == nil || s.world == nil || s.world.Components == nil {
		return
	}
	s.syncComponent(e, e.GetFacing())
}

// Get retourne le VO porté par la façade BaseEntity (source de vérité en
// mémoire) et resynchronise la projection ECS si un setter historique a écrit
// directement sur l'entité. Aucune divergence durable entre les deux vues.
func (s *FacingSystem) Get(e entity.Entity) entity.Facing {
	if e == nil {
		return entity.NewFacing(entity.TransIdentity, false)
	}
	vo := e.GetFacing()
	if s.world != nil && s.world.Components != nil {
		c, ok := s.world.Components.Get(string(e.GetID()), "facing")
		if !ok {
			s.syncComponent(e, vo)
		} else if f, ok := c.(*component.Facing); ok {
			if f.Transform != vo.Transform() || f.FlatFlipParity != vo.FlatFlipParity() || f.AltSide != vo.AltSide() {
				s.syncComponent(e, vo)
			}
		}
	}
	return vo
}

// Set écrit le VO sur la façade et sur le composant ECS en une seule opération.
func (s *FacingSystem) Set(e entity.Entity, f entity.Facing) {
	if e == nil {
		return
	}
	e.SetFacing(f)
	if s.world != nil && s.world.Components != nil {
		s.syncComponent(e, f)
	}
}

// ApplyFlip applique un retournement via entity.Facing.ApplyFlip et synchronise
// les deux vues. C'est le seul mutateur de retournement du plateau.
func (s *FacingSystem) ApplyFlip(e entity.Entity, flipDir entity.FlipDirection, flatPlot bool) (entity.Facing, entity.Facing) {
	before := s.Get(e)
	after := before.ApplyFlip(flipDir, flatPlot)
	s.Set(e, after)
	return before, after
}

func (s *FacingSystem) syncComponent(e entity.Entity, f entity.Facing) {
	s.world.Components.Add(string(e.GetID()), &component.Facing{
		Transform:      f.Transform(),
		FlatFlipParity: f.FlatFlipParity(),
		AltSide:        f.AltSide(),
	})
}

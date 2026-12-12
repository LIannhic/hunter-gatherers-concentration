package system

import (
	"fmt"
	"math/rand"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
)

// dolmenRef référence un dolmen sur une grille (entité + position).
type dolmenRef struct {
	ent entity.Entity
	pos board.Position
}

// StructureFlipSystem gère le basculement séquentiel des structures (dolmen/obelisk).
//
// Zone de départ : une seule fois par partie, les 4 dolmens basculent l'un après
// l'autre dans un ordre aléatoire avec un sens aléatoire (excluant FlipCenter /
// SlopeFlat). Après la séquence, les dolmens sont bloqués.
//
// Zone de fin : le joueur tente de reproduire la séquence à l'identique avec les
// 4 obélisques.
type StructureFlipSystem struct {
	sequenceIndex int // Index courant dans la séquence des dolmens
	isSequencing  bool // True tant que la séquence des dolmens est en cours
	sequenceTimer int  // Compteur de frames pour espacer les basculements (l'une après l'autre)
}

// Priority s'exécute après les systèmes de combat et d'agression mais avant le nettoyage.
func (s *StructureFlipSystem) Priority() int { return 50 }

// Update est appelé à chaque fin de tour par l'Engine.
func (s *StructureFlipSystem) Update(world *World) {
	if world.DreamPlane == nil {
		return
	}

	// Zone de départ : séquence des dolmens (une seule fois par partie)
	if world.CurrentGridID == world.DreamPlane.StartZoneID && !world.DolmenSequencePlayed {
		s.playDolmenSequence(world)
		return
	}

	// Zone de fin : aucun séquençage automatique (c'est le joueur qui agit via ses clics)
	_ = world.CurrentGridID == world.DreamPlane.EndZoneID
}

// UpdateFrame est appelé à chaque frame (60 FPS) pour gérer le séquençage
// visuel "l'une après l'autre" des dolmens.
func (s *StructureFlipSystem) UpdateFrame(world *World, dt float64) {
	if world.DreamPlane == nil {
		return
	}
	if world.CurrentGridID != world.DreamPlane.StartZoneID {
		return
	}
	if world.DolmenSequencePlayed {
		return
	}
	if len(world.DolmenSequence) == 0 {
		return
	}

	// Espacer les basculements : un dolmen toutes les 30 frames (~0.5s à 60fps)
	const framesPerFlip = 30
	s.sequenceTimer++

	fmt.Printf("[STRUCTURE-FLIP-FRAME] timer=%d/%d index=%d/%d played=%v\n",
		s.sequenceTimer, framesPerFlip, s.sequenceIndex, len(world.DolmenSequence), world.DolmenSequencePlayed)

	if s.sequenceTimer < framesPerFlip {
		return
	}
	s.sequenceTimer = 0

	if s.sequenceIndex >= len(world.DolmenSequence) {
		// Séquence terminée : bloquer tous les dolmens
		world.DolmenSequencePlayed = true
		s.isSequencing = false
		grid, _ := world.GetGrid(world.CurrentGridID)
		if grid != nil {
			for _, plot := range grid.Plots {
				if len(plot.EntitiesID) == 0 {
					continue
				}
				topID := plot.EntitiesID[len(plot.EntitiesID)-1]
				ent, ok := world.Entities.Get(entity.ID(topID))
				if !ok {
					continue
				}
				if ent.GetType() == entity.TypeStructure && ent.HasTag("dolmen") {
					state := ent.GetState()
					ent.SetState(state | entity.Blocked)
				}
			}
		}
		fmt.Println("[STRUCTURE-FLIP] Séquence des dolmens terminée. Tous les dolmens sont bloqués.")
		world.EventBus.PublishImmediate(event.Event{
			Type:     event.Type("dolmen_sequence_completed"),
			SourceID: "structure_flip_system",
		})
		return
	}

	step := world.DolmenSequence[s.sequenceIndex]
	grid, _ := world.GetGrid(world.CurrentGridID)
	if grid == nil {
		return
	}

	plot, err := grid.Get(step.Position)
	if err != nil || len(plot.EntitiesID) == 0 {
		s.sequenceIndex++ // Passe à l'étape suivante si la position est vide
		return
	}

	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	ent, ok := world.Entities.Get(entity.ID(topID))
	if !ok {
		s.sequenceIndex++
		return
	}

	if ent.GetType() != entity.TypeStructure || !ent.HasTag("dolmen") {
		s.sequenceIndex++
		return
	}

	// Si le dolmen est déjà caché, l'étape a déjà été effectuée, on passe à la suivante.
	if ent.GetState()&entity.Revealed == 0 {
		fmt.Printf("[STRUCTURE-FLIP] Dolmen en %v déjà caché, étape ignorée\n", step.Position)
		s.sequenceIndex++
		return
	}

	// Réinitialiser la transformation pour éviter que le tilt du biome
	// ne parasitte le sens de basculement spécifié dans la séquence.
	ent.SetTransformation(entity.TransIdentity)

	_, _ = world.FlipTile(world.CurrentGridID, step.Position, step.FlipDir, "structure_sequence")
	fmt.Printf("[STRUCTURE-FLIP] Dolmen basculé en %v (sens %s) - étape %d/%d\n",
		step.Position, step.FlipDir, s.sequenceIndex+1, len(world.DolmenSequence))
	s.sequenceIndex++
}

// playDolmenSequence génère la séquence aléatoire des dolmens au premier appel.
// Le basculement visuel séquentiel est géré par UpdateFrame.
func (s *StructureFlipSystem) playDolmenSequence(world *World) {
	grid, ok := world.GetGrid(world.CurrentGridID)
	if !ok {
		return
	}

	// Si la séquence est déjà en cours ou déjà jouée, on ne fait rien.
	if s.isSequencing || world.DolmenSequencePlayed {
		return
	}

	// Collecter les dolmens présents sur la grille
	var dolmens []dolmenRef
	for _, plot := range grid.Plots {
		if len(plot.EntitiesID) == 0 {
			continue
		}
		topID := plot.EntitiesID[len(plot.EntitiesID)-1]
		ent, ok := world.Entities.Get(entity.ID(topID))
		if !ok {
			continue
		}
		if ent.GetType() == entity.TypeStructure && ent.HasTag("dolmen") {
			dolmens = append(dolmens, dolmenRef{ent: ent, pos: plot.Position})
		}
	}

	if len(dolmens) == 0 {
		return
	}

	// Générer la séquence aléatoire une seule fois
	if len(world.DolmenSequence) == 0 {
		s.isSequencing = true
		s.generateDolmenSequence(world, dolmens)
		fmt.Printf("[STRUCTURE-FLIP] Séquence des dolmens générée (%d étapes)\n", len(world.DolmenSequence))
	}
}

// generateDolmenSequence crée une séquence aléatoire : ordre des positions + sens de bascule.
// FlipCenter (SlopeFlat, basculement neutre) est exclu des sens possibles.
func (s *StructureFlipSystem) generateDolmenSequence(world *World, dolmens []dolmenRef) {
	positions := make([]board.Position, len(dolmens))
	for i, d := range dolmens {
		positions[i] = d.pos
	}

	// Mélanger l'ordre des positions
	rand.Shuffle(len(positions), func(i, j int) {
		positions[i], positions[j] = positions[j], positions[i]
	})

	// Sens de bascule possibles (excluant FlipCenter qui est le basculement neutre/SlopeFlat)
	dirs := []entity.FlipDirection{
		entity.FlipTop,
		entity.FlipRight,
		entity.FlipBottom,
		entity.FlipLeft,
	}

	for _, pos := range positions {
		dir := dirs[rand.Intn(len(dirs))]
		world.DolmenSequence = append(world.DolmenSequence, StructureSequenceStep{
			Position: pos,
			FlipDir:  dir,
		})
	}

	fmt.Printf("[STRUCTURE-FLIP] Séquence des dolmens générée (%d étapes)\n", len(world.DolmenSequence))
}

// Reset réinitialise l'état du système (appelé par Engine.Reset()).
func (s *StructureFlipSystem) Reset() {
	s.sequenceIndex = 0
	s.isSequencing = false
	s.sequenceTimer = 0
}

package system

import (
	"fmt"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
)

// GetGridForEntity retourne le grid sur lequel se trouve une entité
func (w *World) GetGridForEntity(entityID string) (*board.Grid, bool) {
	e, ok := w.Entities.Get(entity.ID(entityID))
	if !ok {
		return nil, false
	}
	return w.GetGrid(e.GetGridID())
}

// HasResourceAt vérifie s'il y a déjà une ressource à une position donnée
func (w *World) HasResourceAt(gridID string, pos board.Position) bool {
	grid, ok := w.Grids[gridID]
	if !ok {
		return false
	}
	plot, err := grid.Get(pos)
	if err != nil {
		return false
	}
	for _, id := range plot.EntitiesID {
		if e, ok := w.Entities.Get(entity.ID(id)); ok {
			if e.GetType() == entity.TypeResource {
				return true
			}
		}
	}
	return false
}

// SetPlayerPosition définit la position logique du joueur sur la grille.
// Une position non nulle signifie que le joueur a retourné au moins une tuile ce tour.
func (w *World) SetPlayerPosition(pos entity.Position) {
	fmt.Printf("[WORLD] Joueur déplacé en %v\n", pos)
	w.playerPosition = &pos
}

// ClearPlayerPosition rend la position du joueur indéterminée (nil).
// Le joueur reste présent sur le tapis (playerOnBoard) mais n'a pas de position sur le plateau de jeu.
func (w *World) ClearPlayerPosition() {
	w.playerPosition = nil
}

// GetPlayerPosition retourne la position logique du joueur, ou nil si indéterminée.
func (w *World) GetPlayerPosition() *entity.Position {
	return w.playerPosition
}

// HasPlayerPosition indique si le joueur a une position déterminée sur le plateau de jeu.
func (w *World) HasPlayerPosition() bool {
	return w.playerPosition != nil
}

// SetPlayerOnBoard définit si le joueur est physiquement présent sur le plateau
func (w *World) SetPlayerOnBoard(on bool) {
	w.playerOnBoard = on
}

// IsPlayerOnBoard indique si le joueur est présent sur le plateau
func (w *World) IsPlayerOnBoard() bool {
	return w.playerOnBoard
}

// MoveSpeciesOneStepTowards est un wrapper pratique pour appeler le CreatureMovementSystem
// depuis d'autres couches (usecases, UI) sans exposer directement le movementSystem.
func (w *World) MoveSpeciesOneStepTowards(species string, target entity.Position) {
	if w.Engine != nil && w.Engine.movementSystem != nil {
		w.Engine.movementSystem.MoveSpeciesOneStepTowards(species, target, w)
	}
}

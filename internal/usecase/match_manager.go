package usecase

import (
	"errors"
	"fmt"
	"time"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/association"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
)

type MatchManager struct {
	grid       *board.Grid
	entities   *entity.Manager
	components *component.Store
	engine     *association.Engine
	eventBus   *event.Bus

	firstSelected entity.ID
}

func NewMatchManager(g *board.Grid, m *entity.Manager, s *component.Store, e *association.Engine, b *event.Bus) *MatchManager {
	fmt.Println("[MatchManager] Initialisation du gestionnaire d'associations")
	return &MatchManager{
		grid:          g,
		entities:      m,
		components:    s,
		engine:        e,
		eventBus:      b,
		firstSelected: "",
	}
}

func (mm *MatchManager) AttemptMatch(pos board.Position) (*association.Result, error) {
	fmt.Printf("\n[Input] Clic détecté sur la position : %s\n", pos.String())

	tile, err := mm.grid.Get(pos)
	if err != nil {
		fmt.Printf("[Erreur] Position invalide : %v\n", err)
		return nil, err
	}

	if len(tile.EntitiesID) == 0 {
		fmt.Println("[Action] Clic sur une tuile vide, rien ne se passe.")
		return nil, errors.New("tuile vide")
	}

	topID := tile.EntitiesID[len(tile.EntitiesID)-1]
	entityID := entity.ID(topID)
	ent, ok := mm.entities.Get(entityID)
	if !ok {
		return nil, errors.New("entité non trouvée")
	}

	if mm.firstSelected == "" {
		mm.firstSelected = entityID
		// L'état appartient maintenant à l'entité
		ent.SetState(entity.Revealed)
		fmt.Printf("[Sélection] Première tuile choisie : %s (ID: %s)\n", pos.String(), entityID)

		// Récupère la pente de la parcelle pour le sens de bascule
		flipDir := entity.FlipCenter
		if plot, err := mm.grid.Get(pos); err == nil {
			flipDir = plot.Tilt.ToFlipDirection()
		}
		mm.eventBus.PublishImmediate(event.NewEntityRevealedEvent(entity.Position(pos), string(entityID), mm.grid.ID, flipDir))
		return nil, nil
	}

	if mm.firstSelected == entityID {
		fmt.Println("[Info] Le joueur a cliqué deux fois sur la même tuile.")
		return nil, errors.New("même tuile sélectionnée")
	}

	firstID := mm.firstSelected
	secondID := entityID
	fmt.Printf("[Analyse] Tentative d'association entre %s et %s\n", firstID, secondID)

	ent1, _ := mm.entities.Get(firstID)

	compA, okA := mm.components.Get(string(firstID), "matchable")
	compB, okB := mm.components.Get(string(secondID), "matchable")

	if !okA || !okB {
		fmt.Println("[Erreur] L'une des entités ne possède pas le composant 'matchable'")
		mm.ResetSelection(pos)
		return nil, errors.New("entités non matchables")
	}

	matchA := compA.(association.Matchable)
	matchB := compB.(association.Matchable)

	result, err := mm.engine.TryAssociate(matchA, matchB)

	if result.Success {
		typeName := "unknown"
		if len(result.Types) > 0 {
			typeName = result.Types[0].String()
		}
		fmt.Printf("[SUCCÈS] Type: %s | Message: %s\n", typeName, result.Message)

		level := ent.GetCumulationLevel()
		maxLevel := 2

		if level < maxLevel {
			// --- FUSION ---
			ent.SetCumulationLevel(level + 1)
			ent.SetState(entity.Hidden)
			mm.entities.Remove(secondID)

			mm.eventBus.PublishImmediate(event.Event{
				Type:     event.TileMerged,
				SourceID: string(firstID),
				Payload: map[string]interface{}{
					"position":    entity.Position(pos),
					"entity_id":   string(firstID),
					"name":        ent.GetType().String(),
					"entity_type": ent.GetType(),
					"level":       level + 1,
				},
				Timestamp: time.Now(),
			})
		} else {
			// --- MATCH FINAL ---
			ent.SetState(entity.Matched)
			ent1.SetState(entity.Matched)

			// On envoie les deux IDs pour que le LootSystem puisse identifier la paire
			mm.eventBus.PublishImmediate(event.Event{
				Type:     event.TileMatched,
				SourceID: string(secondID),
				Payload: map[string]interface{}{
					"position":    entity.Position(pos),
					"entity_id":   string(secondID),
					"other_id":    string(firstID),
					"name":        ent.GetType().String(), // Fallback simple
					"entity_type": ent.GetType(),
					"level":       level,
				},
				Timestamp: time.Now(),
			})
		}

		for _, eff := range result.Effects {
			fmt.Printf("  -> Effet détecté : %s sur la cible %s\n", eff.Type, eff.Target)
		}
	} else {
		fmt.Printf("[ÉCHEC] Les tuiles ne correspondent pas. Raison : %v\n", err)

		// On recache les entités
		ent.SetState(entity.Hidden)
		ent1.SetState(entity.Hidden)
	}

	mm.firstSelected = ""
	assocTypeStr := ""
	if len(result.Types) > 0 {
		assocTypeStr = result.Types[0].String()
	}
	mm.eventBus.PublishImmediate(event.NewAssociationMadeEvent("player", assocTypeStr, result.Success))

	return &result, nil
}

func (mm *MatchManager) ResetSelection(currentPos board.Position) {
	fmt.Println("[Action] Réinitialisation de la sélection forcée.")
	if mm.firstSelected != "" {
		if ent, ok := mm.entities.Get(mm.firstSelected); ok {
			ent.SetState(entity.Hidden)
		}
	}
	if tile, err := mm.grid.Get(currentPos); err == nil && len(tile.EntitiesID) > 0 {
		topID := tile.EntitiesID[len(tile.EntitiesID)-1]
		if ent, ok := mm.entities.Get(entity.ID(topID)); ok {
			ent.SetState(entity.Hidden)
		}
	}
	mm.firstSelected = ""
}

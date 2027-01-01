package system

import (
	"fmt"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
)

// System interface pour les systèmes ECS
type System interface {
	Update(world *World)
	Priority() int // Ordre d'exécution
}

// Engine orchestre tous les systèmes
type Engine struct {
	systems             []System
	world               *World
	movementSystem      *CreatureMovementSystem // Référence directe pour les mises à jour
	previewSystem       *PreviewSystem          // Référence pour les événements
	lootSystem          *LootSystem
	comboSystem         *ComboSystem
	structureFlipSystem *StructureFlipSystem // Séquence des structures (dolmen/obelisk)
	// Cache: true si la grille courante contient au moins une entité matchable (défaut: true = non vide)
	hasMatchableEntities bool
}

// NewEngine initialise le moteur de jeu avec ses systèmes
func NewEngine(world *World) *Engine {
	moveSys := NewCreatureMovementSystem(world)
	prevSys := NewPreviewSystem()
	lootSys := NewLootSystem(world)
	comboSys := NewComboSystem(world)
	structFlipSys := &StructureFlipSystem{}

	e := &Engine{
		world:                world,
		hasMatchableEntities: true, // Par défaut non vide (comportement original)
		systems: []System{
			&LifecycleSystem{},
			&PropagationSystem{},
			newDifficultyAggressionSystem(world),
			NewCreatureAttackEffectSystem(world),
			&CreatureAISystem{},
			moveSys,
			&TriggerSystem{},
			&ToxicitySystem{},
			&TrackSystem{},
			structFlipSys, // Séquence des dolmens (zone de départ) et obélisques (zone de fin)
			lootSys,
			comboSys,
		},
		movementSystem:      moveSys,
		previewSystem:       prevSys,
		lootSystem:          lootSys,
		comboSystem:         comboSys,
		structureFlipSystem: structFlipSys,
	}

	// Lie l'engine au monde pour permettre aux systèmes de communiquer
	world.Engine = e

	// Tri initial des systèmes par priorité (une seule fois, l'ordre est constant)
	for i := 0; i < len(e.systems)-1; i++ {
		for j := i + 1; j < len(e.systems); j++ {
			if e.systems[i].Priority() > e.systems[j].Priority() {
				e.systems[i], e.systems[j] = e.systems[j], e.systems[i]
			}
		}
	}

	// S'abonne aux entrées de grille
	world.EventBus.SubscribeFunc(event.GridEntered, func(ev event.Event) {
		gridID, _ := ev.Payload["grid_id"].(string)
		prevSys.OnEnterGrid(world, gridID)
	})

	// L'amnésie est un effet temporaire : on snapshotte la mémoire à son début,
	// puis on tente une résistance probabiliste à sa fin.
	world.EventBus.SubscribeFunc(event.AmnesiaStarted, func(ev event.Event) {
		if world.Knowledge != nil {
			world.Knowledge.OnAmnesiaStart(world.Turn)
		}
	})
	world.EventBus.SubscribeFunc(event.AmnesiaEnded, func(ev event.Event) {
		if world.Knowledge == nil {
			return
		}
		severity := knowledge.SeverityMild
		if ev.SourceID == "void_bloom" {
			severity = knowledge.SeverityStrong
		}
		world.Knowledge.OnAmnesiaEnd(world.Turn, severity)
	})

	return e
}

// Reset réinitialise tous les systèmes ayant un état interne (pour une nouvelle partie)
func (e *Engine) Reset() {
	if e.previewSystem != nil {
		e.previewSystem.Reset()
	}
	if e.movementSystem != nil {
		e.movementSystem.Reset()
	}
	if e.comboSystem != nil {
		e.comboSystem.Reset()
	}
	if e.structureFlipSystem != nil {
		e.structureFlipSystem.Reset()
	}
	e.hasMatchableEntities = true
}

// Update fait progresser le tour de jeu
func (e *Engine) Update() {
	// d'abord on traite les événements (AnimationEnded, etc.) afin que
	// les nouvelles traces créées par exemple soient prises en compte
	// avant le décrément des durées par les systèmes
	e.world.EventBus.ProcessQueue()

	for _, sys := range e.systems {
		sys.Update(e.world)
	}

	// Nettoie les révélations après le traitement des systèmes
	if e.movementSystem != nil {
		e.movementSystem.ClearReveals()
	}

	e.world.EventBus.ProcessQueue()
	e.world.Turn++

	// Bascule les tuiles retournées : le tour courant devient le tour précédent
	// (pour l'affichage des empreintes résiduelles jusqu'à leur remplacement).
	e.world.tilesFlippedLastTurn = e.world.tilesFlippedThisTurn
	e.world.tilesFlippedThisTurn = make([]board.Position, 0)

	if e.world.Player != nil {
		playerPosStr := "(indéterminée)"
		if e.world.HasPlayerPosition() {
			playerPosStr = e.world.GetPlayerPosition().String()
		}
		fmt.Printf("[TURN-END] Fin du tour %d. Position du joueur : %s sur %s (sur le plateau: %v)\n", e.world.Turn-1, playerPosStr, e.world.CurrentGridID, e.world.IsPlayerOnBoard())
	}

	// Rafraîchit l'état de navigation à la fin du tour pour détecter les changements de population
	e.world.IsNavigationOpen(e.world.CurrentGridID)

	// Diminue la santé mentale à chaque tour
	if e.world.Player != nil {
		wasAmnesiac := e.world.Player.AmnesiaTurns > 0
		e.world.Player.ConsumeSanity(1)

		// Détection de fin d'amnésie : révèle l'inventaire avec animation
		if wasAmnesiac && e.world.Player.AmnesiaTurns == 0 {
			fmt.Println("[AMNESIA] L'amnésie se dissipe - révélation de l'inventaire")
			flipDir := entity.FlipTop
			if e.world.Player != nil {
				flipDir = e.world.Player.GetAnchor().GetFlipDirection()
			}
			e.world.RevealInventory(flipDir)
			e.world.EventBus.Publish(event.NewAmnesiaEndedEvent("amnesia_system"))
			e.world.EventBus.Publish(event.NewItemMessageEvent("La mémoire revient..."))
		}

		// Décrémente la grâce (Flutterwing)
		if e.world.Player.GraceTurns > 0 {
			e.world.Player.GraceTurns--
		}

		// Met à jour les durées des effets visuels
		for name, duration := range e.world.Player.VisualEffects {
			if duration > 0 {
				e.world.Player.VisualEffects[name]--
			}
		}
	}

	e.world.EventBus.Publish(event.NewTurnEndedEvent(e.world.Turn))

	// Recalcule le cache des entités matchables pour UpdateFrame
	e.recomputeMatchableCount()
}

// recomputeMatchableCount vérifie si la grille courante contient au moins une entité matchable (resource ou creature).
// Le résultat est mis en cache dans hasMatchableEntities pour éviter de rescanner à chaque frame.
func (e *Engine) recomputeMatchableCount() {
	hadMatchables := e.hasMatchableEntities
	e.hasMatchableEntities = false
	hasAnyEntity := false
	grid, ok := e.world.GetGrid(e.world.CurrentGridID)
	if !ok {
		return
	}
	for _, tile := range grid.Plots {
		if len(tile.EntitiesID) > 0 {
			hasAnyEntity = true
			if ent, ok := e.world.Entities.Get(entity.ID(tile.EntitiesID[len(tile.EntitiesID)-1])); ok {
				if ent.GetType() == entity.TypeResource || ent.GetType() == entity.TypeCreature {
					e.hasMatchableEntities = true
					return
				}
			}
		}
	}

	if hadMatchables && !e.hasMatchableEntities && !hasAnyEntity && e.world.IsArcade {
		fmt.Println("[ARCADE] Grille vide - refill automatique")
		e.world.SpawnPairs(e.world.CurrentGridID, 18)
		e.world.EventBus.PublishImmediate(event.NewGridRefilledEvent(e.world.CurrentGridID, 18))
	}
}

// UpdateFrame effectue les mises à jour visuelles et les systèmes temps réel (pseudo-systèmes de frame)
func (e *Engine) UpdateFrame(dt float64) {
	// 1. Utilise le cache calculé à la fin du dernier Update()
	isEmptyGrid := !e.hasMatchableEntities

	// 2. Détecter prévisualisation active
	isPreviewing := e.previewSystem != nil && e.previewSystem.IsPreviewActive(e.world.CurrentGridID)

	// 3. Détecter animations actives (via compteur dans World)
	isAnimating := e.world.ActiveAnimationCount > 0

	// 4. Calculer le facteur de temps
	timeScale := 1.0
	if isEmptyGrid || isPreviewing {
		timeScale = 0.0 // Le tour ne progresse ni sur grille vide, ni pendant la prévisualisation
	} else if isAnimating {
		timeScale = 0.5 // 50% vitesse pendant les animations
	}

	// 5. Mise à jour du TurnTimer (Pression temporelle)
	if e.world.TurnTimer != nil {
		if timeScale > 0 {
			if e.world.TurnTimer.Update(dt * timeScale) {
				fmt.Println("[TIMER] Temps écoulé ! Auto-skip forcé.")
				e.world.TurnTimer.Reset()
				e.world.EventBus.PublishImmediate(event.Event{
					Type:     event.Type("turn_timer_expired"),
					SourceID: "engine",
				})
			}
		} else if isEmptyGrid {
			// Grille vide : le tour est réellement suspendu.
			e.world.TurnTimer.Stop()
		}
		// Pendant la prévisualisation, le timer n'est ni décrémenté ni arrêté :
		// il reprend exactement là où il en était dès que l'aperçu se termine.

		targetDuration := e.world.Difficulty.TurnTimerDuration
		if e.world.Debug.OverrideDifficulty {
			targetDuration = e.world.Debug.Difficulty.TurnTimerDuration
		}
		if e.world.TurnTimer.MaxTime != targetDuration {
			e.world.TurnTimer.SetMaxTime(targetDuration)
		}
	}

	// 6. Mise à jour des systèmes temps réel (PreviewSystem, etc.)
	if e.previewSystem != nil {
		e.previewSystem.Update(e.world)
	}

	// Séquençage visuel des dolmens (l'une après l'autre)
	if e.structureFlipSystem != nil {
		e.structureFlipSystem.UpdateFrame(e.world, dt)
	}

	// 7. Traitement de la queue des événements à chaque frame
	// Essentiel pour que les événements Publish() (non-immédiats) soient consommés
	// par le Renderer ou les systèmes entre deux tours.
	e.world.EventBus.ProcessQueue()
}

// TrackTileReveal enregistre une interaction pour les systèmes de proximité
func (e *Engine) TrackTileReveal(pos board.Position, gridID string) {
	if e.movementSystem != nil {
		e.movementSystem.TrackReveal(pos, gridID)
	}
}

// AddSystem ajoute dynamiquement un système au moteur
func (e *Engine) AddSystem(s System) {
	e.systems = append(e.systems, s)
}

func (e *Engine) IncreaseComboCheat() {
	if e.comboSystem != nil {
		e.comboSystem.CheatIncreaseCombo()
	}
}

// ResetCombo brise le combo courant (ex. utilisation du bouton RETIRER / TAKE OFF).
func (e *Engine) ResetCombo() {
	if e.comboSystem != nil {
		e.comboSystem.Reset()
	}
}

// ComboCount retourne le niveau de combo courant.
func (e *Engine) ComboCount() int {
	if e.comboSystem == nil {
		return 0
	}
	return e.comboSystem.comboCount
}

// IsPreviewActive indique si la grille est en phase de prévisualisation.
func (e *Engine) IsPreviewActive(gridID string) bool {
	return e.previewSystem != nil && e.previewSystem.IsPreviewActive(gridID)
}

// PreviewProgress retourne la progression du timer de prévisualisation (0.0 → 1.0).
func (e *Engine) PreviewProgress(gridID string) float64 {
	if e.previewSystem == nil {
		return 0.0
	}
	return e.previewSystem.PreviewProgress(gridID)
}

// SetPreviewPaused suspend ou reprend le décompte de prévisualisation
// (utilisé pendant l'ouverture des fenêtres modales).
func (e *Engine) SetPreviewPaused(paused bool) {
	if e.previewSystem != nil {
		e.previewSystem.SetPaused(paused)
	}
}

// IsPreviewPaused indique si le décompte de prévisualisation est suspendu.
func (e *Engine) IsPreviewPaused() bool {
	return e.previewSystem != nil && e.previewSystem.IsPaused()
}

// PreviewSpawnedTiles démarre la prévisualisation d'un lot de tuiles ajoutées
// au plateau (mode Arcade : paires spawnées après un match ou un refill).
func (e *Engine) PreviewSpawnedTiles(gridID string, positions []board.Position) bool {
	if e.previewSystem == nil {
		return false
	}
	return e.previewSystem.PreviewSpawnedTiles(e.world, gridID, positions)
}

// HidePreview interrompt la prévisualisation (idempotent). Retourne true si
// l'arrêt a réellement été effectué.
func (e *Engine) HidePreview(gridID string) bool {
	if e.previewSystem == nil {
		return false
	}
	return e.previewSystem.HidePreview(e.world, gridID)
}

// GetWorld retourne la référence du monde
func (e *Engine) GetWorld() *World {
	return e.world
}

// GetTurn retourne le numéro du tour actuel
func (e *Engine) GetTurn() int {
	return e.world.Turn
}

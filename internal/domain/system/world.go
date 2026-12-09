package system

import (
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/creature"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/resource"
)

// World contient tout l'état du jeu
type World struct {
	Grids      map[string]*board.Grid // Plusieurs grids indexés par ID
	GridOrder  []string               // Ordre stable des IDs de grid (pour affichage)
	Entities   *entity.Manager
	Components *component.Store
	EventBus   *event.Bus
	Turn       int
	MaxTurns   int
	PlayerID   string

	// Meta progression
	Hub *meta.Hub

	// Player logic
	Player *player.Player

	// Grids actifs pour le joueur (pour navigation entre grids)
	CurrentGridID string

	// Difficulty
	Difficulty meta.DifficultySettings

	// Dream Plane (Mega-board structure)
	DreamPlane *board.DreamPlane

	// Inventory is modeled as a separate logical grid and not part of the game zone list.
	InventoryGrid *board.Grid

	// Factories
	CreatureFactory *creature.Factory
	ResourceFactory *resource.Factory

	// Player
	playerPosition *entity.Position // nil = joueur présent sur le tapis mais position sur le plateau de jeu indéterminée (0 tuile retournée)
	playerOnBoard  bool             // true si le joueur est physiquement présent sur le plateau

	// Turn state tracking
	tilesFlippedThisTurn []board.Position // Tuiles retournées ce tour (max 2)
	tilesFlippedLastTurn []board.Position // Tuiles retournées le tour précédent (pour affichage des empreintes résiduelles)
	lastTurnNumber       int              // Used to detect turn changes

	// Progression
	WorldsCleared int

	// Real-time turn pressure timer
	TurnTimer *TurnTimer

	// Active animation counter (for time scaling during animations)
	ActiveAnimationCount int

	// Référence vers l'engine (pour la communication entre systèmes)
	Engine *Engine

	// Compteur de créatures révélées par espèce (pour species_anger en O(1))
	RevealedBySpecies map[string]int

	// Playtest mode
	IsPlaytest            bool
	IsCheated             bool
	SpawnLevel            int // Niveau de progression du spawn en playtest (1 à 18)
	MatchesSinceLastLevel int  // Réussites depuis le dernier level-up (seuil = SpawnLevel)

	// Debug
	Debug DebugState
}

type DebugState struct {
	Visible            bool
	OverrideDifficulty bool
	Difficulty         meta.DifficultySettings
	AllowedCreatures   map[string]bool
	ActiveShaders      map[string]bool
	DisabledShaders    map[string]bool // Shaders d'environnement (biome) désactivés par le joueur
	DisabledEffects    map[string]bool // Effets négatifs d'attaque de créature désactivés par le joueur
	MessageSpeed       float64
}

// NewWorld initialise un nouveau monde avec les réglages par défaut
func NewWorld() *World {
	p := player.New("player_1")
	w := &World{
		Grids:                make(map[string]*board.Grid),
		GridOrder:            make([]string, 0),
		Entities:             entity.NewManager(),
		Components:           component.NewStore(),
		EventBus:             event.NewBus(),
		Turn:                 0,
		MaxTurns:             p.Stats.MaxSanity,
		CurrentGridID:        "",
		Difficulty:           meta.GetSettings(meta.LevelNormal),
		CreatureFactory:      creature.NewFactory(),
		ResourceFactory:      resource.NewFactory(),
		Hub:                  meta.NewHub(),
		Player:               p,
		playerPosition:       nil, // Position indéterminée jusqu'à ce qu'une tuile soit retournée
		playerOnBoard:        true,
		tilesFlippedThisTurn: make([]board.Position, 0),
		tilesFlippedLastTurn: make([]board.Position, 0),
		lastTurnNumber:       0,
		TurnTimer:            NewTurnTimer(meta.GetSettings(meta.LevelNormal).TurnTimerDuration),
		RevealedBySpecies:    make(map[string]int),
		Debug: DebugState{
			Difficulty: meta.GetSettings(meta.LevelNormal),
			MessageSpeed: 1.0,
			AllowedCreatures: map[string]bool{
				"lumifly":         true,
				"shadowstalker":   true,
				"burrower":        true,
				"specter":         true,
				"echo_hound":      true,
				"fleeing_sprite":  true,
				"moss_monkey":     true,
				"stonewarden":     true,
				"flutterwing":     true,
				"dreamberry":      true,
				"moonstone":       true,
				"whispering_herb": true,
				"crystal_shard":   true,
				"moss_truffle":    true,
				"void_bloom":      true,
				"echo_crystal":    true,
				"sand_core":       true,
				"trap":            true,
				"start_portal":    true,
				"finish_portal":   true,
				"dolmen":          true,
				"obelisk":         true,
				"portable_portal": true,
			},
			ActiveShaders: make(map[string]bool),
			DisabledShaders: make(map[string]bool),
			DisabledEffects: make(map[string]bool),
		},
	}

	// Initialise la grille d'inventaire
	// 3 colonnes, 10 lignes pour 30 slots par défaut
	w.CreateGrid(board.InventoryGridID, 3, 10, board.BiomeDefault)

	w.initListeners()

	return w
}

func (w *World) initListeners() {
	w.EventBus.SubscribeFunc(event.AnimationEnded, func(e event.Event) {
		if animType, ok := e.Payload["animation_type"].(string); ok && animType == "attack" {
			// Vérifie que l'attaque a effectivement touché le joueur (hit_target présent).
			// Si hit_target est absent ou nil, l'attaque n'a pas touché : pas de trace persistante.
			hitTarget, hasHit := e.Payload["hit_target"].(*entity.Position)
			if !hasHit || hitTarget == nil {
				if _, ok := e.Payload["hit_target"].(entity.Position); !ok {
					return
				}
			}
			// Si le joueur n'a pas de position déterminée sur le plateau (0 tuile retournée),
			// on ne crée pas de trace persistante d'attaque (pas d'ancre joueur).
			if w.playerPosition == nil {
				return
			}
			ent, exists := w.Entities.Get(entity.ID(e.SourceID))
			if !exists {
				return
			}
			// La trace persistante part du centre de la créature vers le bord du joueur
			creaturePos := ent.GetPosition()
			outwardDir := w.Player.GetAnchor().GetOutwardDirection()
			edgePos := creaturePos.Add(outwardDir.ToVector())
			track := entity.NewTrack("intent_beam", 3, creaturePos, edgePos)
			track.SetGridID(ent.GetGridID())
			w.Entities.Register(track)
		}
	})
}

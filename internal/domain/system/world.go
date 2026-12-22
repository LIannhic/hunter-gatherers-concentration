package system

import (
	"fmt"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/creature"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/resource"
)

// StructureSequenceStep représente une étape de la séquence (position + sens de bascule).
type StructureSequenceStep struct {
	Position board.Position
	FlipDir  entity.FlipDirection
}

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

	// Mémoire des butins (états persistants, indépendants du rendu)
	Knowledge *knowledge.Memory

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

	// Mode Arcade
	IsArcade              bool
	IsCheated             bool
	SpawnLevel            int              // Niveau de progression du spawn en arcade (1 à 18)
	MatchesSinceLastLevel int              // Réussites depuis le dernier level-up (seuil = SpawnLevel)
	LastSpawnedTiles      []board.Position // Positions du dernier lot de tuiles ajoutées par SpawnPairs

	// Debug
	Debug DebugState

	// --- Séquence des structures (Dolmen / Obélisque) ---

	// DolmenSequence : séquence aléatoire jouée par le jeu dans la zone de départ.
	// Stockée pour comparaison avec la tentative du joueur dans la zone de fin.
	DolmenSequence       []StructureSequenceStep
	DolmenSequencePlayed bool // Une seule fois par partie

	// ObeliskSequence : séquence tentée par le joueur dans la zone de fin.
	ObeliskSequence []StructureSequenceStep
	// ObeliskFlipCount : nombre d'obélisques déjà basculés par le joueur dans la tentative en cours.
	ObeliskFlipCount int
	// ObeliskAttemptCount : nombre de tentatives de résolution dans la zone de fin (coût croissant).
	ObeliskAttemptCount int
}

// VerifyObeliskSequence vérifie si la séquence tentée par le joueur correspond à la séquence des dolmens.
// Retourne true en cas de réussite, false sinon. Le coût en mana est déduit en cas de tentative.
//
// En cas de succès : les 4 obélisques sont bloqués (état Blocked) pour éviter de nouvelles propositions.
// En cas d'échec : les 4 obélisques sont ré-initialisés face révélés (état Revealed).
func (w *World) VerifyObeliskSequence() (success bool, cost int, xpReward int) {
	if len(w.ObeliskSequence) != len(w.DolmenSequence) {
		return false, 0, 0
	}

	// Coût croissant : 20 + 10 par tentative précédente
	cost = 20 + w.ObeliskAttemptCount*10

	// Vérifier que le joueur a assez de mana
	if w.Player.Stats.Mana < cost {
		return false, cost, 0
	}

	// Déduire le mana
	w.Player.ConsumeMana(cost)
	w.ObeliskAttemptCount++

	// Comparer chaque étape : position et sens de bascule doivent correspondre exactement
	success = true
	if len(w.DolmenSequence) == 0 {
		// Aucune séquence n'a été jouée dans la zone de départ : on ne peut pas comparer.
		// Les obélisques sont ré-révélés face visible après la tentative.
		success = false
		w.revealAllObelisks()
		fmt.Printf("[OBELISK] ❌ Aucune séquence de référence (zone de départ non jouée). Tentative %d. Les obélisques sont ré-révélés.\n", w.ObeliskAttemptCount+1)
	} else {
		for i := range w.DolmenSequence {
			if w.ObeliskSequence[i].Position != w.DolmenSequence[i].Position ||
				w.ObeliskSequence[i].FlipDir != w.DolmenSequence[i].FlipDir {
				success = false
				break
			}
		}
	}

	if success {
		// Récompense en XP (fixe à 500)
		xpReward = 500
		w.Player.GainExperience(xpReward)
		fmt.Printf("[OBELISK] ✅ Séquence réussie ! +%d XP\n", xpReward)

		// Bloquer tous les obélisques pour éviter de nouvelles propositions
		w.blockAllObelisks()
		fmt.Println("[OBELISK] Tous les obélisques sont bloqués.")
	} else {
		// Échec : ré-révéler tous les obélisques face visible
		w.revealAllObelisks()
		// Réinitialiser la séquence pour permettre une nouvelle tentative
		w.ObeliskSequence = make([]StructureSequenceStep, 0)
		w.ObeliskFlipCount = 0
		fmt.Printf("[OBELISK] ❌ Séquence échouée. Tentative %d. Les obélisques sont ré-révélés.\n", w.ObeliskAttemptCount)
	}

	return success, cost, xpReward
}

// blockAllObelisks bloque toutes les tuiles obélisque sur la grille actuelle (état Blocked).
func (w *World) blockAllObelisks() {
	if w.DreamPlane == nil || w.CurrentGridID != w.DreamPlane.EndZoneID {
		return
	}
	grid, ok := w.GetGrid(w.CurrentGridID)
	if !ok {
		return
	}
	for _, plot := range grid.Plots {
		if len(plot.EntitiesID) == 0 {
			continue
		}
		topID := plot.EntitiesID[len(plot.EntitiesID)-1]
		ent, ok := w.Entities.Get(entity.ID(topID))
		if !ok {
			continue
		}
		if ent.GetType() == entity.TypeStructure && ent.HasTag("obelisk") {
			state := ent.GetState()
			ent.SetState(state | entity.Blocked)
		}
	}
}

// revealAllObelisks ré-révèle toutes les tuiles obélisque sur la grille actuelle (état Revealed, pas Blocked).
func (w *World) revealAllObelisks() {
	if w.DreamPlane == nil || w.CurrentGridID != w.DreamPlane.EndZoneID {
		return
	}
	grid, ok := w.GetGrid(w.CurrentGridID)
	if !ok {
		return
	}
	for _, plot := range grid.Plots {
		if len(plot.EntitiesID) == 0 {
			continue
		}
		topID := plot.EntitiesID[len(plot.EntitiesID)-1]
		ent, ok := w.Entities.Get(entity.ID(topID))
		if !ok {
			continue
		}
		if ent.GetType() == entity.TypeStructure && ent.HasTag("obelisk") {
			state := ent.GetState()
			state &^= entity.Blocked // Retirer le blocage s'il y en a
			state |= entity.Revealed // Forcer face révélée
			ent.SetState(state)
		}
	}
}

// IsObeliskProposalActive retourne vrai si les 4 obélisques ont été basculés par le joueur
// et qu'il est en attente de proposition (Cast/Abort).
func (w *World) IsObeliskProposalActive() bool {
	if w.DreamPlane == nil {
		return false
	}
	if w.CurrentGridID != w.DreamPlane.EndZoneID {
		return false
	}
	return w.ObeliskFlipCount >= 4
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
		Knowledge:            knowledge.NewMemory(),
		Player:               p,
		playerPosition:       nil, // Position indéterminée jusqu'à ce qu'une tuile soit retournée
		playerOnBoard:        true,
		tilesFlippedThisTurn: make([]board.Position, 0),
		tilesFlippedLastTurn: make([]board.Position, 0),
		lastTurnNumber:       0,
		TurnTimer:            NewTurnTimer(meta.GetSettings(meta.LevelNormal).TurnTimerDuration),
		RevealedBySpecies:    make(map[string]int),
		DolmenSequence:       make([]StructureSequenceStep, 0),
		ObeliskSequence:      make([]StructureSequenceStep, 0),
		Debug: DebugState{
			Difficulty:   meta.GetSettings(meta.LevelNormal),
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
			ActiveShaders:   make(map[string]bool),
			DisabledShaders: make(map[string]bool),
			DisabledEffects: make(map[string]bool),
		},
	}

	// Le portail portable est la seule connaissance maîtrisée au départ :
	// c'est son dernier recours pour qu'il puisse quitter les éclats de plan.
	w.Knowledge.Force(player.PortablePortalItemSourceID, knowledge.StateMastered, 0)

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

package component

import (
	"time"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
)

// Component est l'interface marqueur pour l'ECS
type Component interface {
	Type() string
}

// Store stocke les composants par entité
type Store struct {
	components  map[string]map[string]Component // entityID -> componentType -> Component
	byComponent map[string]map[string]bool      // componentType -> entityID -> present
}

func NewStore() *Store {
	return &Store{
		components:  make(map[string]map[string]Component),
		byComponent: make(map[string]map[string]bool),
	}
}

func (s *Store) Add(entityID string, c Component) {
	if s.components[entityID] == nil {
		s.components[entityID] = make(map[string]Component)
	}
	s.components[entityID][c.Type()] = c
	if s.byComponent[c.Type()] == nil {
		s.byComponent[c.Type()] = make(map[string]bool)
	}
	s.byComponent[c.Type()][entityID] = true
}

func (s *Store) Get(entityID string, componentType string) (Component, bool) {
	if s.components[entityID] == nil {
		return nil, false
	}
	c, ok := s.components[entityID][componentType]
	return c, ok
}

func (s *Store) Remove(entityID string, componentType string) {
	if s.components[entityID] != nil {
		delete(s.components[entityID], componentType)
	}
	if s.byComponent[componentType] != nil {
		delete(s.byComponent[componentType], entityID)
	}
}

func (s *Store) Has(entityID string, componentType string) bool {
	if s.components[entityID] == nil {
		return false
	}
	_, ok := s.components[entityID][componentType]
	return ok
}

func (s *Store) GetAll(entityID string) []Component {
	if s.components[entityID] == nil {
		return nil
	}
	result := make([]Component, 0, len(s.components[entityID]))
	for _, c := range s.components[entityID] {
		result = append(result, c)
	}
	return result
}

// queryBuf est un buffer réutilisable pour QueryByComponent, afin d'éviter les allocations.
var queryBuf = make([]string, 0, 64)

func (s *Store) QueryByComponent(componentType string) []string {
	ids := s.byComponent[componentType]
	queryBuf = queryBuf[:0]
	for entityID := range ids {
		queryBuf = append(queryBuf, entityID)
	}
	return queryBuf
}

func (s *Store) RemoveEntity(entityID string) {
	if comps, ok := s.components[entityID]; ok {
		for compType := range comps {
			if s.byComponent[compType] != nil {
				delete(s.byComponent[compType], entityID)
			}
		}
		delete(s.components, entityID)
	}
}

// --- Composants concrets ---

// Lifecycle gère les stades de maturation/dégradation
type Lifecycle struct {
	CurrentStage     int
	MaxStages        int
	StageNames       []string // ex: ["bourgeon", "fruit", "gâté"]
	TurnsInStage     int
	TurnsToNext      int  // -1 pour infini
	Cyclic           bool // Cycle circulaire : après le dernier stade, revient au stade 0
	CanPropagate     bool
	PropagationStage int // Stade auquel la propagation se déclenche (-1 pour désactivé, 0 par défaut = dernier stade)
	PropagationCount int // Nombre de nouvelles entités créées lors de la propagation par cycle
	MaxPropagations  int // Nombre total de cycles de propagation possibles (-1 pour infini)
	PropagationsDone int // Nombre de cycles déjà effectués
	PropagationLevel int // 0 pour au plus bas
}

func (l Lifecycle) Type() string { return "lifecycle" }

func (l *Lifecycle) Progress() bool {
	l.TurnsInStage++
	if l.TurnsToNext > 0 && l.TurnsInStage >= l.TurnsToNext {
		if l.CurrentStage < l.MaxStages-1 {
			l.CurrentStage++
			l.TurnsInStage = 0
			return true // Stage changé
		}
	}
	return false
}

func (l *Lifecycle) GetCurrentStageName() string {
	if l.CurrentStage < len(l.StageNames) {
		return l.StageNames[l.CurrentStage]
	}
	return "unknown"
}

func (l *Lifecycle) ShouldCycle() bool {
	return l.Cyclic && l.CurrentStage == l.MaxStages-1 && l.TurnsInStage >= l.TurnsToNext
}

func (l *Lifecycle) Cycle() {
	l.CurrentStage = 0
	l.TurnsInStage = 0
	l.PropagationsDone = 0
}

// Hazard définit les propriétés toxiques ou dangereuses d'une entité
type Hazard struct {
	BaseDamage       float64
	DamageType       string
	Radius           int
	IsConstant       bool
	DegressionFactor float64
	ActiveStages     []int // Stages où le danger est actif (-1 pour tous)
}

func (h Hazard) Type() string { return "hazard" }

func (h *Hazard) IsActive(currentStage int) bool {
	if len(h.ActiveStages) == 0 {
		return true
	}
	for _, s := range h.ActiveStages {
		if s == -1 || s == currentStage {
			return true
		}
	}
	return false
}

func (l *Lifecycle) IsMature() bool {
	return l.CurrentStage >= l.MaxStages/2
}

func (l *Lifecycle) IsDecayed() bool {
	return l.CurrentStage == l.MaxStages-1
}

// Visual indique comment la tuile apparaît (face cachée vs révélée)
type Visual struct {
	HiddenSprite   string
	RevealedSprite string
	BackHint       string // Indice sur le verso (rayonner)
	HasBackHint    bool
}

func (v Visual) Type() string { return "visual" }

// Matchable définit les propriétés d'association
type Matchable struct {
	MatchID      string   // ID de correspondance (pour paires identiques)
	MatchTypes   []string // Types d'association possibles
	LogicKey     string   // Pour associations logiques (clé/serrure)
	Element      string   // Pour associations élémentaires
	NarrativeTag string   // Pour associations narratives
}

func (m Matchable) Type() string { return "matchable" }

func (m Matchable) GetMatchID() string               { return m.MatchID }
func (m Matchable) GetLogicKey() string              { return m.LogicKey }
func (m Matchable) GetElement() string               { return m.Element }
func (m Matchable) GetNarrativeTag() string          { return m.NarrativeTag }
func (m Matchable) GetMatchTypes() []string          { return m.MatchTypes }
func (m Matchable) GetCumulationLevel() int          { return 0 }
func (m Matchable) IsCumulated() bool                { return false }
func (m Matchable) GetCategory() string              { return "resource" }
func (m Matchable) GetOrientation() entity.Direction { return entity.DirNorth }

// Mobility pour créatures
type Mobility struct {
	CanMove      bool
	MovePattern  string // "static", "random", "hunter", "flee"
	Speed        int    // Tuiles par tour
	LastMoveTime time.Time
	Size         Size
	Weight       Weight
}

func (m Mobility) Type() string { return "mobility" }

type Size int

const (
	SizeSmall Size = iota
	SizeMedium
	SizeLarge
)

type Weight int

const (
	WeightLight Weight = iota
	WeightMedium
	WeightHeavy
)

// Behavior pour IA des créatures
type Behavior struct {
	State             string         // "idle", "hunting", "fleeing", "pollinating"
	Aggression        int            // 0-100 (Total calculé)
	AggressionBase    int            // Agressivité statique
	AggressionFactors map[string]int // Facteurs d'agressivité (ex: "reveals", "inventory", "grid")
	RevealCount       int            // Nombre de fois que la créature a été révélée manuellement
	Territorial       bool
	Transformation    string // ex: "pollinize", "break", "fertilize"
	LeavesTracks      bool
}

func (b Behavior) Type() string { return "behavior" }

// Inventory pour stockage
type Inventory struct {
	Slots    []string // IDs des entités contenues
	MaxSlots int
}

func (i Inventory) Type() string { return "inventory" }

func (i *Inventory) Add(itemID string) bool {
	if len(i.Slots) >= i.MaxSlots {
		return false
	}
	i.Slots = append(i.Slots, itemID)
	return true
}

func (i *Inventory) Remove(itemID string) bool {
	for idx, id := range i.Slots {
		if id == itemID {
			i.Slots = append(i.Slots[:idx], i.Slots[idx+1:]...)
			return true
		}
	}
	return false
}

func (i *Inventory) Has(itemID string) bool {
	for _, id := range i.Slots {
		if id == itemID {
			return true
		}
	}
	return false
}

func (i *Inventory) Count() int {
	return len(i.Slots)
}

// Value pour ressources et score
type Value struct {
	BaseValue    int
	CurrentValue int
	DegradeRate  int // Valeur perdue par tour si non récolté
}

func (v Value) Type() string { return "value" }

// Trigger pour structures interactives
type Trigger struct {
	Condition string // ex: "reveal_with_creature"
	Action    string // ex: "creature_flee"
	Consumed  bool   // Si le trigger se désactive après usage
}

func (t Trigger) Type() string { return "trigger" }

// Concealment pour dissimulation
type Concealment struct {
	Concealed       bool
	ConcealmentType string   // "grass", "fog", "burrow"
	RevealedBy      []string // Tags qui révèlent cette dissimulation
}

func (c Concealment) Type() string { return "concealment" }

// --- Types partagés pour le Domaine ---

// MovementDirection est un composant qui stocke la direction de déplacement IA actuelle.
type MovementDirection struct {
	Direction entity.Direction
}

// Orientation est conservé comme alias temporaire vers MovementDirection pour la compatibilité des tests IA.
type Orientation = MovementDirection

func (o MovementDirection) Type() string { return "orientation" }

func (o *MovementDirection) ToVector() entity.Position {
	switch o.Direction {
	case entity.DirNorth:
		return entity.Position{X: 0, Y: -1}
	case entity.DirEast:
		return entity.Position{X: 1, Y: 0}
	case entity.DirSouth:
		return entity.Position{X: 0, Y: 1}
	case entity.DirWest:
		return entity.Position{X: -1, Y: 0}
	case entity.DirNorthEast:
		return entity.Position{X: 1, Y: -1}
	case entity.DirSouthEast:
		return entity.Position{X: 1, Y: 1}
	case entity.DirSouthWest:
		return entity.Position{X: -1, Y: 1}
	case entity.DirNorthWest:
		return entity.Position{X: -1, Y: -1}
	}
	return entity.Position{X: 0, Y: 0}
}

func (o *MovementDirection) Rotate(degrees int) {
	o.Direction = entity.RotateDirection(o.Direction, degrees)
}

// MovingAnimation gère l'état d'un déplacement fluide dans le temps
type MovingAnimation struct {
	StartX, StartY           float64
	FromGridX, FromGridY     int
	CurrentX, CurrentY       float64
	TargetGridX, TargetGridY int
	CurrentTick              int
	DurationTicks            int
}

func (m MovingAnimation) Type() string { return "moving_animation" }

// AttackingAnimation gère un décalage visuel brusque (lunge) sans changer la position logique
type AttackingAnimation struct {
	OffsetX, OffsetY float64
	CurrentTick      int
	DurationTicks    int
	HitTarget        *entity.Position
}

func (a AttackingAnimation) Type() string { return "attacking_animation" }

type RotationAnimation struct {
	CurrentAngle  float64
	TargetAngle   float64
	DurationTicks int
	CurrentTick   int
}

func (r RotationAnimation) Type() string { return "rotation_animation" }

// Facing est le composant ECS de données pures portant l'état D4 d'une tuile :
// la transformation diédrique, la parité des retournements sur parcelle plate
// et l'état AltSide. La logique de bascule, les synergies d'orientation et le
// rendu appartiennent au Value Object entity.Facing et aux systèmes du domaine.
type Facing struct {
	Transform      entity.Transformation
	FlatFlipParity bool
	AltSide        bool
}

func (f Facing) Type() string { return "facing" }

// Package renderer gère l'affichage du jeu
package renderer

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/actionbuttons"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// BoardRenderer dessine le plateau de jeu
type BoardRenderer struct {
	assets      *assets.Manager
	tileSize    float64
	gridOffsetX float64 // Position écran du coin haut-gauche du plateau
	gridOffsetY float64 //
	gridSpacing int     // Espace entre les cases (parcelles)
	gridsPerRow int     // Nombre de cases par ligne

	// Rotation visuelle globale du plateau (en degrés)
	boardRotation float64

	// Animations de flip en cours: clé = "gridID:x,y", valeur = état de l'animation
	flipAnimations map[string]*FlipAnimation

	// Gestionnaire réactif des boutons d'action
	ActionButtons *actionbuttons.Manager

	// Effet renderer pour les shaders
	effectRenderer *EffectRenderer

	// Effets de scanner en cours: clé = gridID
	activeScannerEffects map[string]*ScannerEffect

	// Effets de séisme en cours: clé = gridID
	activeQuakeEffects map[string]*QuakeEffect

	// États de survol et rebond pour les animations avancées
	hoverStates  map[string]*HoverState  // Clé: EntityID
	bounceStates map[string]*BounceState // Clé: EntityID

	// Temps de pulsation pour l'animation des demi-flèches de navigation
	navPulseTime float64

	trackRenderer *TrackRenderer
	// Animation manager pour translations et calques
	AnimManager *AnimationManager

	// Hits en attente d'être affichés (creatureID -> position)
	pendingHits map[string]entity.Position

	// Snapshot du playmat de la frame précédente (pour le fantôme de rotation)
	playmatSnapshot *ebiten.Image

	// Frame buffer pour le shader quake (700×700, taille du playmat)
	quakeFrameBuffer *ebiten.Image

	// Debug: entités révélées visuellement sans modifier l'état réel
	debugRevealed map[entity.ID]bool

	// Scratch buffer pour le rendu des boutons (évite les allocations par frame)
	buttonScratch *ebiten.Image

	// Buffer pour la rotation des boutons SKIP/TURN
	buttonRotateBuffer *ebiten.Image

	// Animations d'icônes de bouton (clé = buttonID)
	buttonIconAnims map[int]*ButtonIconAnim

	// Effet Lumifly actif (nil si aucun)
	lumiflyEffect *LumiflyEffect

	// Buffers pré-alloués pour les effets (évite ebiten.NewImage à chaque frame)
	scannerBuffer *ebiten.Image
	lumiflyBuffer *ebiten.Image

	// Dernier tour rendu (pour détecter le changement de tour et clear les silhouettes)
	lastRenderedTurn int
}

// LumiflyEffect représente l'onde lumineuse circulaire du Lumifly
type LumiflyEffect struct {
	GridID       string
	Centers      []entity.Position // Positions des lumifly émetteurs (en cases)
	Radius       float64           // Rayon maximal de l'onde (en cases)
	WaveDuration float64           // Durée de l'onde animée (fixe, ~0.5s)
	WaveElapsed  float64           // Temps écoulé pour l'onde
}

// HoverState suit le progrès du survol pour une tuile
type HoverState struct {
	Progress float32 // 0.0 à 1.0
	Dir      entity.FlipDirection
}

// BounceState suit le progrès du rebond élastique après un flip
type BounceState struct {
	ImpactT float32 // 0.0 à 1.0
	Dir     entity.FlipDirection
}

// FlipAnimation représente l'état d'une animation de flip
type FlipAnimation struct {
	GridID         string
	Position       board.Position
	FlipDirection  entity.FlipDirection
	StartTransform entity.Transformation
	EndTransform   entity.Transformation
	Progress       float64 // 0.0 à 1.0
	Speed          float64
	EntityID       string           // L'entité à afficher à la fin
	TileState      entity.TileState // État final de la tuile
}

// Optimization: string cache to avoid fmt.Sprintf in render loop
var (
	gridPosCache = make(map[string]string) // "gridID:x,y"
)

func getGridPosKey(gridID string, x, y int) string {
	// Simple manual concatenation is faster than fmt.Sprintf for frequent calls
	return gridID + ":" + string(rune(x)) + "," + string(rune(y))
}

// ScannerEffect représente l'état d'un effet de scanner
type ScannerEffect struct {
	GridID    string
	Positions []board.Position
	Progress  float64 // 0.0 à 1.0
	Duration  float64 // Durée totale en secondes
	Elapsed   float64 // Temps écoulé en secondes
}

// QuakeEffect représente l'état d'un effet de séisme (Stonewarden)
type QuakeEffect struct {
	GridID        string
	Progress      float64 // 0.0 à 1.0
	Duration      float64 // Durée totale en secondes
	Elapsed       float64 // Temps écoulé en secondes
	RotationAngle float32 // Angle de rotation de l'ancienne orientation (radians)
	Clockwise     bool    // Sens de la rotation (true = horaire, false = antihoraire)
}

// IsActive retourne true si l'animation est en cours
func (a *FlipAnimation) IsActive() bool {
	return a.Progress < 1.0
}

// NewBoardRenderer crée un nouveau renderer
func NewBoardRenderer(am *assets.Manager) *BoardRenderer {
	effectRenderer, err := NewEffectRenderer()
	if err != nil {
		fmt.Printf("[ERROR] Failed to initialize effect renderer: %v\n", err)
		effectRenderer = nil
	}

	r := &BoardRenderer{
		assets:               am,
		tileSize:             ui.TileSize,
		gridOffsetX:          ui.PlaymatX + ui.BoardRelativeX,
		gridOffsetY:          ui.PlaymatY + ui.BoardRelativeY,
		gridSpacing:          0,
		gridsPerRow:          1,
		flipAnimations:       make(map[string]*FlipAnimation),
		effectRenderer:       effectRenderer,
		activeScannerEffects: make(map[string]*ScannerEffect),
		activeQuakeEffects:   make(map[string]*QuakeEffect),
		hoverStates:          make(map[string]*HoverState),
		bounceStates:         make(map[string]*BounceState),
		trackRenderer:        NewTrackRenderer(ui.TileSize),
		pendingHits:          make(map[string]entity.Position),
		buttonScratch:        ebiten.NewImage(int(math.Round(ui.ActionButtonW)), 30),
		buttonIconAnims:      make(map[int]*ButtonIconAnim),
	}
	// Initialise le gestionnaire d'animations lié au renderer
	r.AnimManager = NewAnimationManager(r)
	return r
}

// getScannerBuffer retourne le buffer pré-alloué pour l'effet scanner (lazy init).
func (r *BoardRenderer) getScannerBuffer() *ebiten.Image {
	if r.scannerBuffer == nil {
		r.scannerBuffer = ebiten.NewImage(int(ui.PlaymatW), int(ui.PlaymatH))
	}
	r.scannerBuffer.Clear()
	return r.scannerBuffer
}

// getLumiflyBuffer retourne le buffer pré-alloué pour l'effet lumifly (lazy init).
func (r *BoardRenderer) getLumiflyBuffer() *ebiten.Image {
	if r.lumiflyBuffer == nil {
		r.lumiflyBuffer = ebiten.NewImage(int(ui.PlaymatW), int(ui.PlaymatH))
	}
	r.lumiflyBuffer.Clear()
	return r.lumiflyBuffer
}

// SetGridOffset change la position du plateau à l'écran
func (r *BoardRenderer) SetGridOffset(x, y float64) {
	r.gridOffsetX = x
	r.gridOffsetY = y
}

// SetBoardRotation définit la rotation visuelle globale du plateau (en degrés)
func (r *BoardRenderer) SetBoardRotation(degrees float64) {
	r.boardRotation = math.Mod(degrees, 360)
}

// GetBoardRotation retourne la rotation actuelle du plateau
func (r *BoardRenderer) GetBoardRotation() float64 {
	return r.boardRotation
}

// RotateBoard ajoute une rotation au plateau (delta en degrés)
func (r *BoardRenderer) RotateBoard(delta float64) {
	r.SetBoardRotation(r.boardRotation + delta)
}

// TriggerQuakeEffect déclenche manuellement l'effet séisme (debug)
func (r *BoardRenderer) TriggerQuakeEffect(gridID string, clockwise bool, angle float32) {
	if gridID == "" {
		return
	}
	r.activeQuakeEffects[gridID] = &QuakeEffect{
		GridID:        gridID,
		Progress:      0.0,
		Duration:      0.75,
		Elapsed:       0.0,
		RotationAngle: angle,
		Clockwise:     clockwise,
	}
}

// ClearAnimations arrête toutes les animations de flip en cours
func (r *BoardRenderer) ClearAnimations() {
	r.flipAnimations = make(map[string]*FlipAnimation)
}

func (r *BoardRenderer) SetDebugReveal(entityID entity.ID, revealed bool) {
	if r.debugRevealed == nil {
		r.debugRevealed = make(map[entity.ID]bool)
	}
	r.debugRevealed[entityID] = revealed
}

func (r *BoardRenderer) SetDebugRevealAll(entities map[entity.ID]bool) {
	r.debugRevealed = entities
}

func (r *BoardRenderer) ClearDebugReveal() {
	r.debugRevealed = make(map[entity.ID]bool)
}

// StartFlipAnimation démarre une animation de flip pour une tuile
func (r *BoardRenderer) StartFlipAnimation(gridID string, pos board.Position, flipDir entity.FlipDirection, entityID string, finalState entity.TileState, startTrans, endTrans entity.Transformation) {
	key := gridID + ":" + fmt.Sprint(pos.X) + "," + fmt.Sprint(pos.Y) + ":" + entityID
	r.flipAnimations[key] = &FlipAnimation{
		GridID:         gridID,
		Position:       pos,
		FlipDirection:  flipDir,
		StartTransform: startTrans,
		EndTransform:   endTrans,
		Progress:       0.0,
		Speed:          1.5 / (flipDuration * 60.0),
		EntityID:       entityID,
		TileState:      finalState,
	}
}

// UpdateAnimations met à jour toutes les animations de flip, survol et rebond
func (r *BoardRenderer) UpdateAnimations(world *domain.World) {
	// --- Mise à jour des rotations (ECS) ---
	rotationIDs := world.Components.QueryByComponent("rotation_animation")
	for _, id := range rotationIDs {
		if comp, ok := world.Components.Get(id, "rotation_animation"); ok {
			ra := comp.(*component.RotationAnimation)
			ra.CurrentTick++
			if ra.CurrentTick >= ra.DurationTicks {
				world.Components.Remove(id, "rotation_animation")
			}
		}
	}

	for key, anim := range r.flipAnimations {
		anim.Progress += anim.Speed
		if anim.Progress >= 1.0 {
			anim.Progress = 1.0
			if ent, ok := world.Entities.Get(entity.ID(anim.EntityID)); ok {
				// Unique chemin d'écriture : FacingSystem synchronise composant ECS
				// et façade BaseEntity sans altérer flatFlipParity (pas de double XOR).
				world.Facing().Set(ent, world.Facing().Get(ent).WithTransform(anim.EndTransform))
			}
			r.bounceStates[anim.EntityID] = &BounceState{ImpactT: 0, Dir: anim.FlipDirection}
			delete(r.flipAnimations, key)

			// Publie l'événement de fin pour débloquer l'UI
			world.EventBus.PublishImmediate(event.Event{
				Type:     event.AnimationEnded,
				SourceID: anim.EntityID,
				Payload: map[string]interface{}{
					"grid_id":        anim.GridID,
					"position":       anim.Position,
					"animation_type": "flip", // Précise le type pour filtrage
					"tile_state":     anim.TileState,
				},
			})
		}
	}

	for id, bounce := range r.bounceStates {
		bounce.ImpactT += 0.04
		if bounce.ImpactT >= 1.0 {
			delete(r.bounceStates, id)
		}
	}

	// Update des translations gérées par le AnimationManager
	if r.AnimManager != nil {
		r.AnimManager.Update(world)
	}
}

// NotifyHover informe le renderer qu'une entité est survolée
func (r *BoardRenderer) NotifyHover(entityID string, dir entity.FlipDirection) {
	state, ok := r.hoverStates[entityID]
	if !ok {
		state = &HoverState{Progress: 0, Dir: dir}
		r.hoverStates[entityID] = state
	}
	state.Dir = dir
	state.Progress += 0.1
	if state.Progress > 1.0 {
		state.Progress = 1.0
	}
}

// GetHoverProgress retourne la progression de l'inclinaison au survol pour une
// entité (0 si aucun état actif). Utile pour vérifier le chaînage Update des écrans.
func (r *BoardRenderer) GetHoverProgress(entityID string) float32 {
	if state, ok := r.hoverStates[entityID]; ok {
		return state.Progress
	}
	return 0
}

// DecayHoverStates réduit le hover des entités non notifiées
func (r *BoardRenderer) DecayHoverStates(activeThisFrame map[string]bool) {
	for id, state := range r.hoverStates {
		if !activeThisFrame[id] {
			state.Progress -= 0.1
			if state.Progress <= 0 {
				delete(r.hoverStates, id)
			}
		}
	}
}

// UpdateEffects met à jour tous les effets actifs
func (r *BoardRenderer) UpdateEffects(deltaTime float64, world *domain.World) {
	r.navPulseTime += deltaTime

	for gridID, effect := range r.activeScannerEffects {
		effect.Elapsed += deltaTime
		effect.Progress = effect.Elapsed / effect.Duration
		if effect.Progress >= 1.0 {
			effect.Progress = 1.0
			delete(r.activeScannerEffects, gridID)
		}
	}

	for gridID, effect := range r.activeQuakeEffects {
		effect.Elapsed += deltaTime
		effect.Progress = effect.Elapsed / effect.Duration
		if effect.Progress >= 1.0 {
			effect.Progress = 1.0
			delete(r.activeQuakeEffects, gridID)
		}
	}

	if r.lumiflyEffect != nil {
		r.lumiflyEffect.WaveElapsed += deltaTime

		// On coupe l'effet immédiatement si le tour a changé
		if world.Turn > r.lastRenderedTurn {
			r.lumiflyEffect = nil
		}
	}
	r.lastRenderedTurn = world.Turn
}

// SubscribeToEvents inscrit le renderer aux événements du monde
func (r *BoardRenderer) SubscribeToEvents(world *domain.World) {
	world.EventBus.SubscribeFunc(event.Type("scanner_triggered"), func(e event.Event) {
		if gridID, ok := e.Payload["grid_id"].(string); ok {
			positions, _ := e.Payload["positions"].([]board.Position)
			r.activeScannerEffects[gridID] = &ScannerEffect{
				GridID:    gridID,
				Positions: positions,
				Progress:  0.5,
				Duration:  3.0,
				Elapsed:   0.0,
			}
		}
	})

	world.EventBus.SubscribeFunc(event.Type("lumifly_effect_triggered"), func(e event.Event) {
		centers, _ := e.Payload["centers"].([]entity.Position)
		radius, _ := e.Payload["radius"].(float64)
		waveDuration, _ := e.Payload["duration"].(float64)

		gridID, _ := e.Payload["grid_id"].(string)
		if gridID == "" && world != nil {
			gridID = world.CurrentGridID
		}

		r.lumiflyEffect = &LumiflyEffect{
			GridID:       gridID,
			Centers:      centers,
			Radius:       radius,
			WaveDuration: waveDuration,
			WaveElapsed:  0.0,
		}
		fmt.Printf("[LUMIFLY] Onde dorée déclenchée (%s): %d centre(s), rayon=%.1f, durée=%.1fs\n", gridID, len(centers), radius, waveDuration)
	})

	// Démarre les animations de translation quand une créature se déplace
	world.EventBus.SubscribeFunc(event.CreatureMoved, func(e event.Event) {
		// On ne saute l'animation QUE si hidden est explicitement à true (furtivité)
		if hidden, ok := e.Payload["hidden"].(bool); ok && hidden {
			return
		}

		// Récupère les positions
		from, _ := e.Payload["from"].(entity.Position)
		to, _ := e.Payload["to"].(entity.Position)
		entityID, _ := e.Payload["entity_id"].(string)
		if entityID == "" {
			entityID = e.SourceID
		}

		// Mode détermine la strate de rendu (under, normal, over)
		var layer Layer = LayerNormal
		modeStr, _ := e.Payload["mode"].(string)

		switch modeStr {
		case "under":
			layer = LayerUnder
		case "over", "earthquake", "swap":
			layer = LayerOver
		case "swap_under":
			layer = LayerNormal
		default:
			layer = LayerNormal
		}

		if r.AnimManager != nil {
			flipDir := entity.FlipRight
			if modeStr == "earthquake" {
				flipDir = r.computeFlipDirection(board.Position{X: from.X, Y: from.Y}, board.Position{X: to.X, Y: to.Y})
			}
			r.AnimManager.StartTileMove(world, world.CurrentGridID, entityID, board.Position{X: from.X, Y: from.Y}, board.Position{X: to.X, Y: to.Y}, 45, layer, modeStr, flipDir)
		}
	})

	// Déclenche l'animation d'attaque (lunge) et l'effet séisme (Stonewarden)
	world.EventBus.SubscribeFunc(event.CreatureAttacked, func(e event.Event) {
		ent, ok := world.Entities.Get(entity.ID(e.SourceID))
		if !ok || ent.GetType() != entity.TypeCreature {
			return
		}

		creature := ent.(*domain.Creature)
		dx, dy := creature.GetLungeDirectionVector()

		var hitTarget *entity.Position
		if pos, ok := e.Payload["hit_target"].(*entity.Position); ok {
			hitTarget = pos
		}

		if r.AnimManager != nil {
			r.AnimManager.StartAttack(world, e.SourceID, dx, dy, hitTarget)
		}

		// Effet de séisme pour le Stonewarden (uniquement si l'attaque touche)
		if creature.Species == "stonewarden" && world.CurrentGridID != "" && hitTarget != nil {
			r.activeQuakeEffects[world.CurrentGridID] = &QuakeEffect{
				GridID:        world.CurrentGridID,
				Progress:      0.0,
				Duration:      0.75,
				Elapsed:       0.0,
				RotationAngle: math.Pi / 2, // 90 degrés
				Clockwise:     true,
			}
		}
	})

	// Enregistre les hits subis par le joueur pour les synchroniser avec l'attaque
	world.EventBus.SubscribeFunc(event.PlayerDamaged, func(e event.Event) {
		if pos, ok := e.Payload["position"].(entity.Position); ok {
			r.pendingHits[e.SourceID] = pos
		}
	})

	// Gère l'animation de propagation organique des ressources
	world.EventBus.SubscribeFunc(event.ResourcePropagated, func(e event.Event) {
		from, hasFrom := e.Payload["from"].(entity.Position)
		to, hasTo := e.Payload["to"].(entity.Position)
		newID, hasNewID := e.Payload["new_entity_id"].(string)

		if !hasFrom || !hasTo || !hasNewID {
			return
		}

		if r.AnimManager != nil {
			r.AnimManager.StartTileMove(
				world,
				world.CurrentGridID,
				newID,
				board.Position{X: from.X, Y: from.Y},
				board.Position{X: to.X, Y: to.Y},
				45,
				LayerNormal,
				"propagate",
				entity.FlipRight,
			)
		}
	})

	// Incrémenter le compteur d'animations actives
	world.EventBus.SubscribeFunc(event.AnimationStarted, func(e event.Event) {
		world.ActiveAnimationCount++
	})

	// Décrémenter le compteur d'animations actives
	world.EventBus.SubscribeFunc(event.AnimationEnded, func(e event.Event) {
		if world.ActiveAnimationCount > 0 {
			world.ActiveAnimationCount--
		}
	})
}

func (r *BoardRenderer) computeFlipDirection(from, to board.Position) entity.FlipDirection {
	dx := to.X - from.X
	dy := to.Y - from.Y

	switch {
	case dx == 0 && dy < 0:
		return entity.FlipTop
	case dx > 0 && dy < 0:
		return entity.FlipTopRight
	case dx > 0 && dy == 0:
		return entity.FlipRight
	case dx > 0 && dy > 0:
		return entity.FlipBottomRight
	case dx == 0 && dy > 0:
		return entity.FlipBottom
	case dx < 0 && dy > 0:
		return entity.FlipBottomLeft
	case dx < 0 && dy == 0:
		return entity.FlipLeft
	case dx < 0 && dy < 0:
		return entity.FlipTopLeft
	default:
		return entity.FlipRight
	}
}

// GetTileSize retourne la taille des tuiles
func (r *BoardRenderer) GetTileSize() int {
	return int(r.tileSize)
}

// GetGridOffset retourne le décalage du plateau
func (r *BoardRenderer) GetGridOffset() (int, int) {
	return int(r.gridOffsetX), int(r.gridOffsetY)
}

// ApplyTransformation applique une transformation D4 à une matrice GeoM d'Ebiten.
func (r *BoardRenderer) ApplyTransformation(geom *ebiten.GeoM, t entity.Transformation) {
	switch t {
	case entity.TransRot90:
		geom.Rotate(math.Pi / 2)
	case entity.TransRot180:
		geom.Rotate(math.Pi)
	case entity.TransRot270:
		geom.Rotate(3 * math.Pi / 2)
	case entity.TransMirrorH:
		geom.Scale(-1, 1)
	case entity.TransMirrorV:
		geom.Scale(1, -1)
	case entity.TransMirrorD1: // Diagonale \
		geom.Rotate(-math.Pi / 2)
		geom.Scale(1, -1)
	case entity.TransMirrorD2: // Diagonale /
		geom.Rotate(math.Pi / 2)
		geom.Scale(1, -1)
	}
}

// =========================================================================
// PIPELINE DE RENDU GÉNÉRAL (STRUCTURE EN COUCHES STRATIFIÉES)
// =========================================================================

func (r *BoardRenderer) Render(screen *ebiten.Image, world *domain.World) {
	// 1. On dessine l'arrière-plan global fixe (Playmat + ses Exits)
	r.renderPlaymat(screen, world)

	r.UpdateAnimations(world)
	r.UpdateEffects(1.0/60.0, world)

	if world.CurrentGridID != "" {
		grid, _ := world.GetGrid(world.CurrentGridID)

		// On prépare les traces pour cette frame
		if r.trackRenderer != nil {
			r.trackRenderer.PrepareFrame(world)
		}

		// NOTE : On ne synchronise plus r.boardRotation avec grid.MainBearing ici.
		// La rotation est gérée logiquement par world.RotateGrid qui déplace les tuiles
		// et met à jour leurs transformations. boardRotation reste à 0 sauf animation.

		// --- 2. COUCHE : FOND DE LA GRILLE (Les cases vides) ---
		// Toujours rendu sur le plateau (Board area)
		r.renderEmptyGrid(screen, world.CurrentGridID, world, false)

		getCenter := func(pos board.Position) (float64, float64) {
			return r.GetTileCenter(pos, grid)
		}

		// --- 3. STRATE : UNDER (Souterraine) ---
		r.renderTracksUnder(screen, world, getCenter)
		r.renderMovementsUnder(screen, world)
		r.renderEffectsUnder(screen, world)

		// --- 4. STRATE : TUILES & NORMAL ---
		// Les traces normales sont sous les tuiles statiques
		r.renderTracksNormal(screen, world, getCenter)
		r.renderGrid(screen, world.CurrentGridID, world, false, false)

		r.renderMovementsNormal(screen, world)
		r.renderEffectsNormal(screen, world, getCenter)

		// --- 5. STRATE : OVER (Au-dessus de la surface) ---
		r.renderTracksOver(screen, world, getCenter)
		r.renderMovementsOver(screen, world)

		// Le scanner glisse au-dessus de tout le monde sur le plateau
		r.renderEffectsOver(screen, world)
	}

	// 6. On dessine l'interface utilisateur tout en haut
	r.renderActionButtons(screen, world)

	// 7. Capture du playmat À LA FIN (pour le fantôme de la prochaine frame)
	//    Le snapshot contient l'état de cette frame, qui sera le "ancien" lors de la prochaine rotation
	//    Le snapshot est plus grand que le playmat (QuakePadding sur chaque côté) pour éviter
	//    les espaces vides quand le shader tourne le ghost de 90°.
	if world.CurrentGridID != "" && r.effectRenderer != nil {
		snapW, snapH := int(ui.QuakeSnapW), int(ui.QuakeSnapH)
		if r.playmatSnapshot == nil || r.playmatSnapshot.Bounds().Dx() != snapW || r.playmatSnapshot.Bounds().Dy() != snapH {
			r.playmatSnapshot = ebiten.NewImage(snapW, snapH)
		}
		r.playmatSnapshot.Clear()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(
			float64(ui.QuakePadding-int(ui.PlaymatX)),
			float64(ui.QuakePadding-int(ui.PlaymatY)),
		)
		r.playmatSnapshot.DrawImage(screen, op)
	}
}

// =========================================================================
// DÉTAILS DES STRATES VISUELLES (TRACES, DÉPLACEMENTS, EFFETS)
// =========================================================================

func (r *BoardRenderer) renderEmptyGrid(screen *ebiten.Image, gridID string, world *domain.World, isLocalToPlaymat bool) {
	grid, ok := world.GetGrid(gridID)
	if !ok {
		return
	}

	isPortalZone := world.DreamPlane != nil && (gridID == world.DreamPlane.StartZoneID || gridID == world.DreamPlane.EndZoneID)

	// Si zone de portail, on affiche toujours une grille 6x6 d'emplacements vides
	renderWidth, renderHeight := grid.Width, grid.Height
	if isPortalZone {
		renderWidth, renderHeight = 6, 6
	}

	for y := 0; y < renderHeight; y++ {
		for x := 0; x < renderWidth; x++ {
			pos := board.Position{X: x, Y: y}

			if isPortalZone && !r.isPortalPosition(pos) {
				continue
			}

			var sx, sy float64
			if isLocalToPlaymat {
				absX, absY := r.calculateTileScreenPos(pos, grid, isPortalZone)
				sx = absX - ui.PlaymatX
				sy = absY - ui.PlaymatY
			} else {
				sx, sy = r.calculateTileScreenPos(pos, grid, isPortalZone)
			}

			r.renderEmptySquareAt(screen, sx, sy)
		}
	}
}

// Fonctions de branchement des calques Under/Normal/Over vers ton gestionnaire
func (r *BoardRenderer) renderTracksUnder(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	if r.trackRenderer != nil {
		r.trackRenderer.RenderUnder(screen, world, getCenter)
	}
}
func (r *BoardRenderer) renderMovementsUnder(screen *ebiten.Image, world *domain.World) {
	r.renderMovingEntities(screen, world, "under")
}
func (r *BoardRenderer) renderEffectsUnder(screen *ebiten.Image, world *domain.World) {
	// Évolutions futures : secousses sismiques souterraines
}

func (r *BoardRenderer) renderTracksNormal(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	if r.trackRenderer != nil {
		r.trackRenderer.RenderNormal(screen, world, getCenter)
	}
}
func (r *BoardRenderer) renderMovementsNormal(screen *ebiten.Image, world *domain.World) {
	r.renderMovingEntities(screen, world, "normal")
}
func (r *BoardRenderer) renderEffectsNormal(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	if r.trackRenderer != nil {
		r.trackRenderer.RenderEffectsNormal(screen, world, getCenter)
	}
}

func (r *BoardRenderer) renderTracksOver(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	if r.trackRenderer != nil {
		r.trackRenderer.RenderOver(screen, world, getCenter)
	}
}
func (r *BoardRenderer) renderMovementsOver(screen *ebiten.Image, world *domain.World) {
	r.renderMovingEntities(screen, world, "over")
}
func (r *BoardRenderer) renderEffectsOver(screen *ebiten.Image, world *domain.World) {
	if world == nil || world.CurrentGridID == "" {
		return
	}

	r.renderScannerEffects(screen, world.CurrentGridID, world)
	r.renderLumiflyEffect(screen, world)

	if r.trackRenderer == nil {
		return
	}

	grid, ok := world.GetGrid(world.CurrentGridID)
	if !ok {
		return
	}

	getCenter := func(pos board.Position) (float64, float64) {
		return r.GetTileCenter(pos, grid)
	}

	r.trackRenderer.RenderAttackThreats(screen, world, getCenter)

	// Vérifie que ThreatVision est actif ET correspond au plateau courant
	// (ex. world.Player.ThreatVisionTurns > 0 && world.Player.ThreatVisionGridID == world.CurrentGridID)
	if world.Player != nil && world.Player.ThreatVisionTurns > 0 {
		r.trackRenderer.RenderPotentialThreats(screen, world, getCenter)
	}
}

// =========================================================================
// ARCHITECTURE DE COMPOSANTS STANDARD MODIFIÉE
// =========================================================================

func (r *BoardRenderer) renderPlaymat(screen *ebiten.Image, world *domain.World) {
	r.drawRectStroke(screen, ui.PlaymatX, ui.PlaymatY, ui.PlaymatW, ui.PlaymatH, 1, color.RGBA{100, 100, 100, 255})

	// Assombrissement du reste de la zone de départ quand la navigation est ouverte
	// (signaux visuels sans texte pour attirer l'attention sur les sorties)
	if world.DreamPlane != nil && world.CurrentGridID == world.DreamPlane.StartZoneID && world.IsNavigationOpen(world.CurrentGridID) {
		r.drawSolidRect(screen, ui.PlaymatX, ui.PlaymatY, ui.PlaymatW, ui.PlaymatH, color.RGBA{0, 0, 0, 80})
	}

	r.renderExitTiles(screen, ui.ExitNorthX, ui.ExitNorthY, board.North, world, false, false)
	r.renderExitTiles(screen, ui.ExitEastX, ui.ExitEastY, board.East, world, false, false)
	r.renderExitTiles(screen, ui.ExitSouthX, ui.ExitSouthY, board.South, world, false, false)
	r.renderExitTiles(screen, ui.ExitWestX, ui.ExitWestY, board.West, world, false, false)
}

func (r *BoardRenderer) renderActionButtons(screen *ebiten.Image, world *domain.World) {
	if r.ActionButtons == nil {
		return
	}
	states := r.ActionButtons.ComputeStates()
	for i := 0; i < 4; i++ {
		if !states[i].Visible {
			continue
		}
		r.renderSingleButton(screen, states[i], world)
	}
}

func (r *BoardRenderer) drawSolidRect(dst *ebiten.Image, x, y, w, h float32, clr color.Color) {
	pixel := r.assets.GetImage("white")
	if pixel == nil || w <= 0 || h <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(h))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	dst.DrawImage(pixel, op)
}

func (r *BoardRenderer) drawRectStroke(dst *ebiten.Image, x, y, w, h, thickness float32, clr color.Color) {
	r.drawSolidRect(dst, x, y, w, thickness, clr)
	r.drawSolidRect(dst, x, y+float32(h-thickness), w, thickness, clr)
	r.drawSolidRect(dst, x, y, thickness, h, clr)
	r.drawSolidRect(dst, x+float32(w-thickness), y, thickness, h, clr)
}

func (r *BoardRenderer) renderSingleButton(screen *ebiten.Image, s actionbuttons.ButtonState, world *domain.World) {
	var bgColor color.Color

	if s.IsAgnosia {
		// Thème monochrome standardisé pour l'Agnosia
		bgColor = color.Black
	} else if s.IsAtaxia {
		// Thème Désert pour l'Ataxia (Whack-a-mole)
		bgColor = color.RGBA{195, 145, 85, 255}
	} else if s.Hovered {
		bgColor = ui.ButtonHoverFill
	} else if s.Active {
		bgColor = color.RGBA{60, 60, 80, 255}
	} else {
		bgColor = color.RGBA{40, 40, 40, 255}
	}

	x, y := float32(s.CurrentX), float32(s.CurrentY)
	w, h := float32(s.Width), float32(s.Height)

	r.drawSolidRect(screen, x, y, w, h, bgColor)

	if s.FillProgress > 0 {
		fillW := w * float32(s.FillProgress)
		var fillColor color.Color
		if s.IsAgnosia {
			// Remplissage progressif de NOIR vers BLANC
			// À 100%, il devient BLANC et masque ainsi le texte/icône blanc (blanc sur blanc)
			gray := uint8(s.FillProgress * 255)
			fillColor = color.RGBA{gray, gray, gray, 255}
		} else if s.IsAtaxia {
			// Remplissage orangé/terracotta pour le désert
			fillColor = color.RGBA{215, 130, 60, 200}
		} else if s.FillMode == actionbuttons.FillModePreview {
			// Prévisualisation : bleu-sarcelle, puis ambre dans les 25 % finales.
			// Palette volontairement distincte du violet/rouge brique du Turn Timer.
			if s.FillAlert {
				fillColor = color.RGBA{245, 158, 11, 210} // #F59E0B
			} else {
				fillColor = color.RGBA{46, 196, 182, 200} // #2EC4B6
			}
		} else if s.FillAlert {
			fillColor = color.RGBA{180, 50, 50, 200}
		} else {
			fillColor = color.RGBA{100, 80, 150, 160}
		}
		r.drawSolidRect(screen, x, y, fillW, h, fillColor)
	}

	var borderColor color.Color
	if s.IsAgnosia {
		borderColor = color.White
	} else if s.IsAtaxia {
		borderColor = color.RGBA{225, 185, 125, 255}
	} else if s.Hovered {
		borderColor = ui.ButtonHoverStroke
	} else if s.Active {
		borderColor = color.RGBA{200, 200, 255, 255}
	} else {
		borderColor = color.RGBA{80, 80, 80, 255}
	}
	strokeWidth := float32(1)
	if s.Hovered {
		strokeWidth = 2
	}
	r.drawRectStroke(screen, x, y, w, h, strokeWidth, borderColor)

	var labelColor color.Color = color.White
	if s.IsAgnosia {
		labelColor = color.White
	} else if !s.Active && !s.IsAtaxia {
		labelColor = color.RGBA{120, 120, 120, 255}
	}

	// Application du TextScale pour l'effet pulsé (Aphasia)
	// Calcul du centrage horizontal
	txtW := textutil.MeasureWidth(s.Label)
	tx := x + (w-float32(txtW))/2
	ty := y + float32(ui.ButtonTextRelativeY) + 15

	if s.TextScale != 1.0 {
		// On dessine le texte sur un buffer réutilisable pour pouvoir le scaler sans allouer d'image
		r.buttonScratch.Clear()
		canvasW := r.buttonScratch.Bounds().Dx()
		// On centre le texte dans le buffer
		textutil.Draw(r.buttonScratch, s.Label, (canvasW-txtW)/2, 15, color.White)

		op := &ebiten.DrawImageOptions{}
		// Point de pivot au centre du bouton
		op.GeoM.Translate(-float64(canvasW)/2, -15)
		op.GeoM.Scale(s.TextScale, s.TextScale)
		op.GeoM.Translate(float64(x)+float64(w)/2, float64(ty))
		op.ColorScale.ScaleWithColor(labelColor)
		screen.DrawImage(r.buttonScratch, op)
	} else {
		textutil.Draw(screen, s.Label, int(tx), int(ty), labelColor)
	}

	if s.IsAgnosia || s.IsAtaxia {
		ix := x + float32(ui.ButtonIconRelativeX)
		iy := y + float32(ui.ButtonIconRelativeY)
		var indicatorColor color.Color
		if s.IsAgnosia {
			indicatorColor = color.White
		} else if s.IsAtaxia {
			indicatorColor = color.RGBA{240, 170, 90, 200}
		}
		r.drawSolidRect(screen, ix, iy, float32(ui.ButtonIconSize), float32(ui.ButtonIconSize), indicatorColor)
	}

	// --- CADRES D'ICÔNES POUR LES TUILES RÉVÉLÉES ---
	// La forme suit le niveau de cumul de chaque tuile (carré -> octogone + pointes),
	// la couleur reste celle du bouton (inchangée).
	leftFrameX := x + float32(ui.ButtonIconLeftRelativeX)
	leftFrameY := y + float32(ui.ButtonIconRelativeY)
	leftLevel := r.revealedEntityCumulLevel(world, firstRevealedID(s.RevealedEntities))
	drawCumulButtonFrame(screen, r.assets.GetCumulFrameSprite(leftLevel), leftFrameX, leftFrameY, float32(ui.ButtonIconSize), borderColor)

	// Cadre de droite (2ème tuile) - se superpose à l'indicateur d'activation
	rightFrameX := x + float32(ui.ButtonIconRelativeX)
	rightFrameY := y + float32(ui.ButtonIconRelativeY)
	rightLevel := r.revealedEntityCumulLevel(world, secondRevealedID(s.RevealedEntities))
	drawCumulButtonFrame(screen, r.assets.GetCumulFrameSprite(rightLevel), rightFrameX, rightFrameY, float32(ui.ButtonIconSize), borderColor)

	// Rendu des icônes — géré par le système d'animation
	animButtonID := r.AnimatingButtonID()
	if animButtonID >= 0 && r.IsButtonAnimating(int(s.ID)) {
		// Ce bouton a une animation active : dessiner les silhouettes animées
		r.renderAnimatedButtonIcons(screen, float64(x), float64(y), int(s.ID), world)
	} else if animButtonID >= 0 {
		// Un autre bouton est en animation : les copies sur ce bouton sont supprimées (cadres vides)
	} else {
		// Pas d'animation : dessin statique normal
		if len(s.RevealedEntities) >= 1 {
			if ent, ok := world.Entities.Get(entity.ID(s.RevealedEntities[0])); ok {
				r.renderButtonIcon(screen, float64(leftFrameX), float64(leftFrameY), ent)
			}
		}
		if len(s.RevealedEntities) >= 2 {
			if ent, ok := world.Entities.Get(entity.ID(s.RevealedEntities[1])); ok {
				r.renderButtonIcon(screen, float64(rightFrameX), float64(rightFrameY), ent)
			}
		}
	}
}

func firstRevealedID(ids []string) string {
	if len(ids) >= 1 {
		return ids[0]
	}
	return ""
}

func secondRevealedID(ids []string) string {
	if len(ids) >= 2 {
		return ids[1]
	}
	return ""
}

func (r *BoardRenderer) revealedEntityCumulLevel(world *domain.World, id string) int {
	if world == nil || id == "" {
		return 0
	}
	ent, ok := world.Entities.Get(entity.ID(id))
	if !ok || ent == nil {
		return 0
	}
	return ent.GetCumulationLevel()
}

// renderButtonIcon dessine l'icône d'une entité dans un cadre de bouton d'action
func (r *BoardRenderer) renderButtonIcon(screen *ebiten.Image, x, y float64, ent entity.Entity) {
	iconSize := float64(ui.ButtonIconSize) * 0.8

	var icon *ebiten.Image
	switch e := ent.(type) {
	case *domain.Creature:
		icon = r.assets.GetCreatureSilhouette(e.Species)
	case *domain.Resource:
		stageName := e.Lifecycle.GetCurrentStageName()
		icon = r.assets.GetResourceSilhouette(e.ResourceType, stageName)
	case *player.LootItem:
		if e.OriginalType == entity.TypeCreature {
			icon = r.assets.GetCreatureSilhouette(e.SourceID)
		} else if e.OriginalType == entity.TypeResource {
			icon = r.assets.GetResourceSilhouette(e.SourceID, "")
		}
	default:
		// Gestion générique pour les autres types (Trap, Artefact, etc.)
		if ent.GetType() == entity.TypeTrap {
			icon = r.assets.GetTrapSilhouette()
		}
	}

	if icon == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}
	w, h := icon.Size()

	// 1. Centrer l'origine
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)

	// 2. Appliquer la transformation de l'entité (orientation)
	r.ApplyTransformation(&op.GeoM, ent.GetFacing().Transform())

	// 3. Scale
	op.GeoM.Scale(iconSize/float64(w), iconSize/float64(h))

	// 4. Positionner dans le cadre
	op.GeoM.Translate(x+float64(ui.ButtonIconSize)/2, y+float64(ui.ButtonIconSize)/2)

	op.ColorScale.ScaleWithColor(color.White)

	screen.DrawImage(icon, op)
}

// renderAnimatedButtonIcons dessine les silhouettes animées d'un bouton d'action
func (r *BoardRenderer) renderAnimatedButtonIcons(screen *ebiten.Image, btnX, btnY float64, buttonID int, world *domain.World) {
	state := r.GetButtonIconAnimState(buttonID)
	if state == nil {
		return
	}

	// Récupérer les entités depuis l'animation
	anim := r.buttonIconAnims[buttonID]
	if anim == nil {
		return
	}

	// Rendu du bouton avec rotation (SKIP/TURN)
	if state.ButtonRotation != 0 {
		r.renderRotatedButton(screen, btnX, btnY, buttonID, state.ButtonRotation, world)
	}

	// Dessiner la silhouette gauche si elle a une entité
	if anim.Entity1 != nil {
		r.renderAnimatedIcon(screen, state.LeftX, state.LeftY, state.LeftAlpha, state.LeftScale, anim.Entity1)
	}

	// Dessiner la silhouette droite si elle a une entité
	if anim.Entity2 != nil {
		r.renderAnimatedIcon(screen, state.RightX, state.RightY, state.RightAlpha, state.RightScale, anim.Entity2)
	}
}

// renderAnimatedIcon dessine une icône animée avec position, alpha et scale customisés
func (r *BoardRenderer) renderAnimatedIcon(screen *ebiten.Image, posX, posY, alpha, scale float64, ent entity.Entity) {
	if alpha <= 0.01 {
		return
	}

	iconSize := float64(ui.ButtonIconSize) * 0.8

	var icon *ebiten.Image
	switch e := ent.(type) {
	case *domain.Creature:
		icon = r.assets.GetCreatureSilhouette(e.Species)
	case *domain.Resource:
		stageName := e.Lifecycle.GetCurrentStageName()
		icon = r.assets.GetResourceSilhouette(e.ResourceType, stageName)
	case *player.LootItem:
		if e.OriginalType == entity.TypeCreature {
			icon = r.assets.GetCreatureSilhouette(e.SourceID)
		} else if e.OriginalType == entity.TypeResource {
			icon = r.assets.GetResourceSilhouette(e.SourceID, "")
		}
	default:
		if ent.GetType() == entity.TypeTrap {
			icon = r.assets.GetTrapSilhouette()
		}
	}

	if icon == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}
	w, h := icon.Size()

	// 1. Centrer l'origine
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)

	// 2. Appliquer la transformation de l'entité (orientation)
	r.ApplyTransformation(&op.GeoM, ent.GetFacing().Transform())

	// 3. Scale avec facteur d'animation
	finalScale := (iconSize / float64(w)) * scale
	op.GeoM.Scale(finalScale, finalScale)

	// 4. Positionner
	op.GeoM.Translate(posX, posY)

	// 5. Alpha pour fondu sortant
	op.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, uint8(alpha * 255)})

	screen.DrawImage(icon, op)
}

// renderRotatedButton redessine le bouton avec une rotation (SKIP/TURN)
func (r *BoardRenderer) renderRotatedButton(screen *ebiten.Image, btnX, btnY float64, buttonID int, rotation float64, world *domain.World) {
	// Taille du buffer avec marge pour la rotation
	btnW := ui.ActionButtonW
	btnH := ui.ActionButtonH
	bufW := int(math.Ceil(math.Sqrt(btnW*btnW+btnH*btnH))) + 4
	bufH := bufW

	// Lazy init du buffer de rotation
	if r.buttonRotateBuffer == nil || r.buttonRotateBuffer.Bounds().Dx() != bufW || r.buttonRotateBuffer.Bounds().Dy() != bufH {
		r.buttonRotateBuffer = ebiten.NewImage(bufW, bufH)
	}
	r.buttonRotateBuffer.Clear()

	// Dessiner le bouton dans le buffer (centré)
	offX := float64(bufW)/2 - btnW/2
	offY := float64(bufH)/2 - btnH/2

	bgColor := color.RGBA{60, 60, 80, 255}
	vector.FillRect(r.buttonRotateBuffer, float32(offX), float32(offY), float32(btnW), float32(btnH), bgColor, true)

	borderColor := color.RGBA{200, 200, 255, 255}
	vector.StrokeRect(r.buttonRotateBuffer, float32(offX), float32(offY), float32(btnW), float32(btnH), 1, borderColor, true)

	// Label du bouton (traduit via i18n)
	var label string
	if buttonID >= 0 && buttonID < 4 {
		switch actionbuttons.ButtonID(buttonID) {
		case actionbuttons.BtnMatch:
			label = i18n.T("btn.match")
		case actionbuttons.BtnSkip:
			label = i18n.T("btn.skip")
		case actionbuttons.BtnEndTurn:
			label = i18n.T("btn.turn")
		case actionbuttons.BtnMerge:
			label = i18n.T("btn.merge")
		}
		txtW := textutil.MeasureWidth(label)
		tx := offX + (btnW-float64(txtW))/2
		ty := offY + float64(ui.ButtonTextRelativeY) + 15
		textutil.Draw(r.buttonRotateBuffer, label, int(tx), int(ty), color.White)
	}

	// Dessiner le buffer avec rotation sur l'écran
	op := &ebiten.DrawImageOptions{}
	// Pivot au centre du buffer
	op.GeoM.Translate(-float64(bufW)/2, -float64(bufH)/2)
	op.GeoM.Rotate(rotation)
	// Positionner au centre du bouton à l'écran
	op.GeoM.Translate(btnX+btnW/2, btnY+btnH/2)

	screen.DrawImage(r.buttonRotateBuffer, op)
}

func (r *BoardRenderer) renderExitTiles(screen *ebiten.Image, rx, ry float64, dir entity.Direction, world *domain.World, forceReveal bool, isLocalToPlaymat bool) {
	isOpen := world.IsNavigationOpen(world.CurrentGridID)
	hasExit := false
	if world.DreamPlane != nil {
		_, hasExit = world.DreamPlane.GetConnectedZone(world.CurrentGridID, dir)
	}
	if !hasExit {
		return
	}

	var ex, ey float64
	if isLocalToPlaymat {
		ex = rx
		ey = ry
	} else {
		ex = ui.PlaymatX + rx
		ey = ui.PlaymatY + ry
	}

	grid, _ := world.GetGrid(world.CurrentGridID)
	numTiles := 2
	isVertical := (dir == entity.DirEast || dir == entity.DirWest)

	themeName := "default"
	if grid != nil {
		themeName = string(grid.Biome)
	}
	theme := r.assets.GetTheme(themeName)

	for i := 0; i < numTiles; i++ {
		tx, ty := ex, ey
		if isVertical {
			ty += float64(i) * r.tileSize
		} else {
			tx += float64(i) * r.tileSize
		}

		var tileState entity.TileState = entity.Hidden | entity.Blocked
		if grid != nil {
			tileState = grid.ExitsState[dir][i]
		}

		if forceReveal {
			tileState |= entity.Revealed
			tileState &= ^entity.Hidden
		}

		if !hasExit || !isOpen {
			tileState |= entity.Blocked
		} else {
			tileState &= ^entity.Blocked
		}

		var tileImg *ebiten.Image
		if tileState&entity.Blocked != 0 {
			if tileState&entity.Revealed != 0 {
				tileImg = r.assets.GetImage("tile_blocked_" + themeName)
			} else {
				tileImg = r.assets.GetImage("tile_sealed_" + themeName)
			}
		} else if tileState&entity.Revealed != 0 {
			// Variante de couleur pulsante quand la voie est ouverte
			if isOpen {
				tileImg = r.navExitPulseImage(themeName)
			} else {
				tileImg = r.assets.GetImage("tile_exit_" + themeName)
			}
		} else {
			tileImg = r.assets.GetImage("tile_hidden_" + themeName)
		}

		entityID := fmt.Sprintf("exit_%s_%d", board.DirectionToName(dir), i)

		// --- GESTION DES ANIMATIONS (FLIP) ---
		var animation *FlipAnimation
		for _, anim := range r.flipAnimations {
			if anim.EntityID == entityID && anim.GridID == world.CurrentGridID {
				animation = anim
				break
			}
		}

		if animation != nil && animation.IsActive() {
			r.renderFlippingTile(screen, tx, ty, animation, nil, themeName, theme.HiddenBorder)
			continue
		}

		// --- RENDU AVEC TILT (IDLE GEOMETRY) ---
		margin := (r.tileSize - ui.FaceSize) / 2
		gtx, gty := float32(tx+margin), float32(ty+margin)

		geo := r.generateIdleGeometry(gtx, gty, entityID, theme.HiddenBorder)
		// Pas de rotation globale du plateau pour les éléments du Playmat (sauf si souhaité)
		// r.ApplyBoardRotation(geo.V, cx, cy)

		// Réglage des UV pour l'icône de sortie (flèche)
		// La texture tile_exit est déjà une flèche pointant vers le Nord?
		// Non, les assets générés sont spécifiques.
		// Mais ici on utilise DrawTriangles, donc on doit gérer la rotation de la flèche via UV ou sommets.

		// Réglage des UV pour l'icône de sortie (flèche)
		// Appliqué dès que la tuile de sortie est révélée et non bloquée,
		// quelle que soit la variante de couleur (standard ou pulsante via navExitPulseImage).
		if tileState&entity.Revealed != 0 && tileState&entity.Blocked == 0 {
			var finalTrans entity.Transformation

			switch dir {
			case entity.DirNorth:
				// Flèche vers le haut
				if i == 0 {
					finalTrans = entity.TransMirrorH // tuile gauche : symétrie horizontale
				} else {
					finalTrans = entity.TransIdentity // tuile droite : référence (déjà correcte)
				}
			case entity.DirSouth:
				// Flèche vers le bas = rotation 180° de north
				// Échange des positions/orientations des deux demi-flèches (index 0 <-> index 1)
				if i == 0 {
					finalTrans = entity.TransRot180 // côté gauche (était à droite avant échange)
				} else {
					finalTrans = entity.Compose(entity.TransRot180, entity.TransMirrorH) // côté droit (était à gauche avant échange)
				}
			case entity.DirEast:
				// Flèche vers la droite = rotation +90° (horaire) de north
				// Rotation de 180° sur la demi-flèche du haut (index 0)
				if i == 0 {
					finalTrans = entity.Compose(entity.TransRot180, entity.Compose(entity.TransRot90, entity.TransMirrorH)) // côté haut, roté 180°
				} else {
					finalTrans = entity.TransRot90 // côté bas
				}
			case entity.DirWest:
				// Flèche vers la gauche = rotation -90° (270° horaire) de north
				// Demi-flèche du haut (index 0) : miroir vertical
				// Demi-flèche du bas (index 1) : miroir horizontal
				if i == 0 {
					finalTrans = entity.TransRot270 // côté haut
				} else {
					finalTrans = entity.Compose(entity.TransRot90, entity.TransMirrorH) // côté bas
				}
			}

			uvCoords := GetTransformationGeometry(finalTrans)
			for j := 0; j < 4; j++ {
				geo.V[j].SrcX = uvCoords[j][0] * ui.FaceSize
				geo.V[j].SrcY = uvCoords[j][1] * ui.FaceSize
			}
		}

		// Dessin
		r.drawGeometryPart(screen, geo.V, geo.I[6:12], r.assets.GetImage("tile_hidden_"+themeName)) // Dos
		r.drawGeometryPart(screen, geo.V, geo.I[:6], tileImg)                                       // Face

		// Slices
		id := entityID
		hover, hasHover := r.hoverStates[id]
		bounce, hasBounce := r.bounceStates[id]
		if (hasHover && hover.Progress > 0) || (hasBounce && bounce.ImpactT < 1.0) {
			hDir := entity.FlipTop
			if hasHover {
				hDir = hover.Dir
			} else if hasBounce {
				hDir = bounce.Dir
			}
			r.drawSlices(screen, geo, hDir, r.assets.GetImage("white"))
		}
	}
}

func (r *BoardRenderer) getGridSpacing(gridWidth, gridHeight int) (spacingX, spacingY, padX, padY float64) {
	if gridWidth <= 3 {
		spacingX = (ui.BoardW - float64(gridWidth)*r.tileSize) / float64(gridWidth+1)
		padX = spacingX
	} else if gridWidth > 1 {
		spacingX = (ui.BoardW - float64(gridWidth)*r.tileSize) / float64(gridWidth-1)
		padX = 0
	}

	if gridHeight <= 3 {
		spacingY = (ui.BoardH - float64(gridHeight)*r.tileSize) / float64(gridHeight+1)
		padY = spacingY
	} else if gridHeight > 1 {
		spacingY = (ui.BoardH - float64(gridHeight)*r.tileSize) / float64(gridHeight-1)
		padY = 0
	}
	return spacingX, spacingY, padX, padY
}

func (r *BoardRenderer) calculateTileScreenPos(pos board.Position, grid *board.Grid, isPortalZone bool) (float64, float64) {
	spacingX, spacingY, padX, padY := r.getGridSpacing(grid.Width, grid.Height)
	if isPortalZone {
		spacingX, spacingY, padX, padY = r.getGridSpacing(6, 6)
	}
	sx := r.gridOffsetX + padX + float64(pos.X)*(r.tileSize+spacingX)
	sy := r.gridOffsetY + padY + float64(pos.Y)*(r.tileSize+spacingY)
	return sx, sy
}

// GetTileCenter retourne le centre d'une case en coordonnées écran.
// Note: On ne prend plus en compte boardRotation ici car la rotation est gérée logiquement par le swap d'index.
func (r *BoardRenderer) GetTileCenter(pos board.Position, grid *board.Grid) (float64, float64) {
	isPortalZone := grid.ID == "zone_start" || grid.ID == "zone_end"
	x, y := r.calculateTileScreenPos(pos, grid, isPortalZone)
	cx, cy := x+r.tileSize/2, y+r.tileSize/2

	return cx, cy
}

func (r *BoardRenderer) isPortalPosition(pos board.Position) bool {
	portalPositions := []board.Position{
		{X: 1, Y: 1}, {X: 1, Y: 4}, {X: 4, Y: 1}, {X: 4, Y: 4},
		{X: 2, Y: 2}, {X: 2, Y: 3}, {X: 3, Y: 2}, {X: 3, Y: 3},
	}
	for _, p := range portalPositions {
		if p == pos {
			return true
		}
	}
	return false
}

// renderGrid s'occupe UNIQUEMENT d'empiler les tuiles immobiles
func (r *BoardRenderer) renderGrid(screen *ebiten.Image, gridID string, world *domain.World, forceReveal bool, isLocalToPlaymat bool) {
	grid, ok := world.GetGrid(gridID)
	if !ok {
		return
	}

	isPortalZone := world.DreamPlane != nil && (gridID == world.DreamPlane.StartZoneID || gridID == world.DreamPlane.EndZoneID)

	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			pos := board.Position{X: x, Y: y}

			var sx, sy float64
			if isLocalToPlaymat {
				absX, absY := r.calculateTileScreenPos(pos, grid, isPortalZone)
				sx = absX - ui.PlaymatX
				sy = absY - ui.PlaymatY
			} else {
				sx, sy = r.calculateTileScreenPos(pos, grid, isPortalZone)
			}

			plot, ok := grid.Plots[pos]
			// Si pas de plot physique et pas d'entités, on ne fait rien.
			// Le fond de grille vide a déjà été traité au calque 2 par renderEmptyGrid.
			if !ok || len(plot.EntitiesID) == 0 {
				continue
			}

			// Rendu intelligent de la pile logique
			topID := plot.EntitiesID[len(plot.EntitiesID)-1]
			isAnimating := world.Components.Has(topID, "moving_animation")

			if isAnimating {
				// Si la tuile du dessus bouge, elle est dessinée par renderMovingEntities (strates 1, 2 ou 3).
				// Ici, on dessine ce qu'il y a EN DESSOUS (si présent) pour éviter un trou visuel sur la grille.
				if len(plot.EntitiesID) > 1 {
					underID := plot.EntitiesID[len(plot.EntitiesID)-2]
					r.renderSingleTileIDAt(screen, sx, sy, gridID, underID, world, forceReveal, 1.0)
				}
			} else {
				// EFFET PEEK : Si la tuile du dessus est en train de se retourner (FlipAnimation active),
				// et qu'il y a une tuile en dessous, on dessine d'abord la tuile du dessous en forçant son reveal visuel.
				var topIsFlipping bool
				for _, anim := range r.flipAnimations {
					if anim.EntityID == topID && (gridID == "" || anim.GridID == gridID) && anim.IsActive() {
						topIsFlipping = true
						break
					}
				}

				if topIsFlipping && len(plot.EntitiesID) > 1 {
					underID := plot.EntitiesID[len(plot.EntitiesID)-2]
					// On passe forceReveal à true pour que le joueur puisse entrevoir la tuile inférieure pendant l'animation
					r.renderSingleTileIDAt(screen, sx, sy, gridID, underID, world, true, 1.0)
				}

				// Rendu normal de la tuile au sommet (qui dessinera le flip 3D par-dessus)
				r.renderSingleTileIDAt(screen, sx, sy, gridID, topID, world, forceReveal, 1.0)
			}
		}
	}
}

func (r *BoardRenderer) renderEmptySquareAt(screen *ebiten.Image, x, y float64) {
	tileImg := r.assets.GetImage("square_empty")
	if tileImg == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	screen.DrawImage(tileImg, op)
}

// renderTileAt a été scindée pour plus de clarté
func (r *BoardRenderer) renderTileAt(screen *ebiten.Image, x, y float64, gridID string, plot *board.Plot, world *domain.World, forceReveal bool, alpha float32) {
	if len(plot.EntitiesID) == 0 {
		return
	}
	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	r.renderSingleTileIDAt(screen, x, y, gridID, topID, world, forceReveal, alpha)
}

func (r *BoardRenderer) renderSingleTileIDAt(screen *ebiten.Image, x, y float64, gridID string, entityID string, world *domain.World, forceReveal bool, alpha float32) {
	ent, ok := world.Entities.Get(entity.ID(entityID))
	if !ok {
		return
	}

	// Gestion du décalage d'attaque
	if comp, ok := world.Components.Get(entityID, "attacking_animation"); ok {
		aa := comp.(*component.AttackingAnimation)
		x += aa.OffsetX
		y += aa.OffsetY
	}

	// Gestion de l'angle de rotation (Bounce/NavDirection)
	var rotationAngle float64
	if comp, ok := world.Components.Get(entityID, "rotation_animation"); ok {
		ra := comp.(*component.RotationAnimation)
		t := float64(ra.CurrentTick) / float64(ra.DurationTicks)
		if t > 1 {
			t = 1
		}
		// Interpolation simple de l'angle de rotation relatif (0 -> TargetAngle)
		rotationAngle = (ra.TargetAngle - ra.CurrentAngle) * t
	}

	visualState := ent.GetState()
	if forceReveal || r.debugRevealed[ent.GetID()] {
		visualState |= entity.Revealed
		visualState &= ^entity.Hidden
	}

	grid, _ := world.GetGrid(gridID)
	themeName := "default"
	if grid != nil {
		themeName = string(grid.Biome)
	}

	var animation *FlipAnimation
	for _, anim := range r.flipAnimations {
		// Note: On vérifie l'EntityID car la position logique a déjà changé lors du mouvement
		if anim.EntityID == entityID && (gridID == "" || anim.GridID == gridID) {
			animation = anim
			break
		}
	}

	isFlipping := animation != nil && animation.IsActive() && !forceReveal
	if isFlipping {
		theme := r.assets.GetTheme(themeName)
		r.renderFlippingTile(screen, x, y, animation, ent, themeName, theme.HiddenBorder)
		return
	}

	var tileImg *ebiten.Image
	if visualState&entity.Matched != 0 {
		tileImg = r.assets.GetTileImage("matched", themeName)
	} else if visualState&entity.Revealed != 0 {
		tileImg = r.getEntityRevealedImage(ent, themeName)
	} else {
		tileImg = r.assets.GetTileImage("hidden", themeName)
	}

	// Gestion des Overlays (Blocage / Scellé)
	var overlayImg *ebiten.Image
	if visualState&entity.Blocked != 0 {
		if visualState&entity.Revealed != 0 {
			overlayImg = r.assets.GetImage("tile_blocked")
		} else {
			overlayImg = r.assets.GetImage("tile_sealed")
		}
	}

	margin := (r.tileSize - ui.FaceSize) / 2
	tx, ty := float32(x+margin), float32(y+margin)
	cx, cy := float32(x+r.tileSize/2), float32(y+r.tileSize/2)

	theme := r.assets.GetTheme(themeName)

	geo := r.generateIdleGeometry(tx, ty, entityID, theme.HiddenBorder)
	r.ApplyBoardRotation(geo.V, cx, cy)

	// --- ROTATION DYNAMIQUE (BOUNCE) ---
	if rotationAngle != 0 {
		angleRad := rotationAngle * math.Pi / 180
		cosA, sinA := float32(math.Cos(angleRad)), float32(math.Sin(angleRad))
		for i := range geo.V {
			relX := geo.V[i].DstX - cx
			relY := geo.V[i].DstY - cy
			geo.V[i].DstX = cx + relX*cosA - relY*sinA
			geo.V[i].DstY = cy + relX*sinA + relY*cosA
		}
	}

	// --- CUMUL : Mise à l'échelle et couleur (Uniquement si RÉVÉLÉ) ---
	if (visualState&entity.Revealed != 0 || visualState&entity.Matched != 0) && ent.GetCumulationLevel() > 0 {
		cumulScale := 1.0 + 0.15*float64(ent.GetCumulationLevel())
		for i := range geo.V {
			geo.V[i].DstX = cx + (geo.V[i].DstX-cx)*float32(cumulScale)
			geo.V[i].DstY = cy + (geo.V[i].DstY-cy)*float32(cumulScale)

			// Teinte légèrement dorée/brillante
			geo.V[i].ColorR *= 1.2
			geo.V[i].ColorG *= 1.1
		}
	}

	// Application de l'alpha aux sommets pour la transparence (Ghost)
	if alpha < 1.0 {
		for i := range geo.V {
			geo.V[i].ColorA *= alpha
			geo.V[i].ColorR *= alpha
			geo.V[i].ColorG *= alpha
			geo.V[i].ColorB *= alpha
		}
	}

	if visualState&entity.Matched != 0 {
		const matchedScale = 1.2
		for i := range geo.V {
			geo.V[i].DstX = cx + (geo.V[i].DstX-cx)*matchedScale
			geo.V[i].DstY = cy + (geo.V[i].DstY-cy)*matchedScale
		}
	}

	faceImg := tileImg
	backImg := r.assets.GetImage("tile_hidden")

	// 1. Transformation D4 du Dos (UVs miroirs horizontaux)
	if ent != nil {
		backW, backH := backImg.Size()
		bw, bh := float32(backW), float32(backH)
		backUv := GetTransformationGeometry(ent.GetFacing().Transform())
		for i := 0; i < 4; i++ {
			geo.V[4+i].SrcX = (1.0 - backUv[i][0]) * bw
			geo.V[4+i].SrcY = backUv[i][1] * bh
		}
	}

	// 2. Dessin du Dos
	r.drawGeometryPart(screen, geo.V, geo.I[6:12], backImg)

	// 1b. Silhouette sur le Dos (alpha très faible, pour effets shader/révélation)
	r.renderSilhouetteOnBack(screen, geo, ent)

	// 3. Dessin de la Face (UVs D4 pour toutes les entités)
	w, h := faceImg.Size()
	fw, fh := float32(w), float32(h)
	uvCoords := GetTransformationGeometry(ent.GetFacing().Transform())
	for i := 0; i < 4; i++ {
		geo.V[i].SrcX = uvCoords[i][0] * fw
		geo.V[i].SrcY = uvCoords[i][1] * fh
	}

	r.drawGeometryPart(screen, geo.V, geo.I[:6], faceImg)

	// 3. Dessin de l'Overlay (si présent)
	if overlayImg != nil {
		r.drawGeometryPart(screen, geo.V, geo.I[:6], overlayImg)
	}

	id := string(ent.GetID())
	hover, hasHover := r.hoverStates[id]
	bounce, hasBounce := r.bounceStates[id]
	if (hasHover && hover.Progress > 0) || (hasBounce && bounce.ImpactT < 1.0) {
		hDir := entity.FlipTop
		if hasHover {
			hDir = hover.Dir
		} else if hasBounce {
			hDir = bounce.Dir
		}
		r.drawSlices(screen, geo, hDir, r.assets.GetImage("white"))
	}

	shouldShowContent := visualState&entity.Revealed != 0 || visualState&entity.Matched != 0
	if shouldShowContent {
		// On applique la transformation de l'entité (qui inclut déjà la rotation de la grille via RotateGrid)
		r.renderFlippingEntityTriangles(screen, geo.V[:4], ent, ent.GetFacing().Transform())
	}

	// 2b. Liseré de fusion pré-rendu par-dessus le fond polygonal et la silhouette
	if shouldShowContent && ent.GetCumulationLevel() > 0 {
		drawCumulBorder(screen, r.assets.GetCumulBorderSprite(ent.GetCumulationLevel()), geo.V[:4], alpha)
	}

	// 4. Informations graphiques de la tuile en dernier calque : jamais masquées par le liseré
	if shouldShowContent {
		r.renderBehaviorIndicator(screen, ent, geo.V[:4])
		r.renderAggressionBar(screen, ent, geo.V[:4])
		r.renderResourceStageLabel(screen, ent, geo.V[:4])
	}
}

func (r *BoardRenderer) getEntityRevealedImage(ent entity.Entity, themeName string) *ebiten.Image {
	if ent == nil {
		return r.assets.GetTileImage("revealed", themeName)
	}

	switch ent.GetType() {
	case entity.TypeTrap:
		return r.assets.GetImage("tile_trap_" + themeName)
	case entity.TypeStructure:
		if ent.HasTag("start_portal") || ent.HasTag("finish_portal") || ent.HasTag("portable_portal") || ent.HasTag("portal") {
			return r.assets.GetTileImage("portal", themeName)
		} else if ent.HasTag("dolmen") {
			return r.assets.GetTileImage("dolmen", themeName)
		} else if ent.HasTag("obelisk") {
			return r.assets.GetTileImage("obelisk", themeName)
		}
		return r.assets.GetTileImage("structure", themeName)
	default:
		return r.assets.GetTileImage("revealed", themeName)
	}
}

func (r *BoardRenderer) ScreenToGrid(screenX, screenY int, world *domain.World) (board.Position, string, bool) {
	// 1. Vérification de l'inventaire
	if float64(screenX) >= ui.InventoryX && float64(screenX) <= ui.InventoryX+ui.InventoryW &&
		float64(screenY) >= ui.InventoryY && float64(screenY) <= ui.InventoryY+ui.InventoryH {

		// Isolation tactile : le bouton X recouvre la zone des slots ; il ne doit
		// jamais être résolu comme une case d'inventaire (survol, appui long, drag).
		if ui.IsDeleteLootButtonAt(screenX, screenY) {
			return board.Position{X: -1, Y: -1}, board.InventoryGridID, false
		}

		// Zone des slots (commence à InventoryY + LootSlotBaseY, s'arrête avant les boutons)
		slotZoneY := ui.InventoryY + ui.LootSlotBaseY
		if float64(screenY) >= float64(slotZoneY) && float64(screenY) <= float64(slotZoneY+ui.LootViewportHeight) {
			localY := float64(screenY) - float64(slotZoneY) + float64(world.Player.Inventory.ScrollOffset)
			localX := float64(screenX) - ui.InventoryX - ui.LootSlotBaseX

			// Le padding de fin de liste ne correspond à aucun emplacement.
			if localY >= ui.LootContentHeight(world.Player.Inventory.MaxSize) {
				return board.Position{X: -1, Y: -1}, board.InventoryGridID, true
			}

			rowH := ui.LootSlotSize + ui.LootSlotPadding
			row := int(localY / rowH)
			col := int(localX / rowH)

			if col >= 0 && col < ui.LootSlotsPerRow {
				return board.Position{X: col, Y: row}, board.InventoryGridID, true
			}
		}

		// Dans la zone inventaire mais pas dans les slots -> retourner grille inventaire avec position invalide
		return board.Position{X: -1, Y: -1}, board.InventoryGridID, true
	}

	// 2. Vérification des sorties (Navigation)
	px := float64(screenX) - ui.PlaymatX
	py := float64(screenY) - ui.PlaymatY

	if px >= ui.ExitNorthX && px < ui.ExitNorthX+ui.ExitNorthW && py >= ui.ExitNorthY && py < ui.ExitNorthY+ui.ExitNorthH {
		index := 0
		if px >= ui.ExitNorthX+ui.TileSize {
			index = 1
		}
		return board.Position{X: index, Y: 0}, "exit_north", true
	}
	if px >= ui.ExitEastX && px < ui.ExitEastX+ui.ExitEastW && py >= ui.ExitEastY && py < ui.ExitEastY+ui.ExitEastH {
		index := 0
		if py >= ui.ExitEastY+ui.TileSize {
			index = 1
		}
		return board.Position{X: index, Y: 0}, "exit_east", true
	}
	if px >= ui.ExitSouthX && px < ui.ExitSouthX+ui.ExitSouthW && py >= ui.ExitSouthY && py < ui.ExitSouthY+ui.ExitSouthH {
		index := 0
		if px >= ui.ExitSouthX+ui.TileSize {
			index = 1
		}
		return board.Position{X: index, Y: 0}, "exit_south", true
	}
	if px >= ui.ExitWestX && px < ui.ExitWestX+ui.ExitWestW && py >= ui.ExitWestY && py < ui.ExitWestY+ui.ExitWestH {
		index := 0
		if py >= ui.ExitWestY+ui.TileSize {
			index = 1
		}
		return board.Position{X: index, Y: 0}, "exit_west", true
	}

	// 3. Vérification de la grille de jeu principale
	gridID := world.CurrentGridID
	if gridID == "" {
		return board.Position{}, "", false
	}
	grid, ok := world.GetGrid(gridID)
	if !ok {
		return board.Position{}, "", false
	}

	isPortalZone := world.DreamPlane != nil && (gridID == world.DreamPlane.StartZoneID || gridID == world.DreamPlane.EndZoneID)

	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			pos := board.Position{X: x, Y: y}
			if isPortalZone && !r.isPortalPosition(pos) {
				continue
			}

			sx, sy := r.calculateTileScreenPos(pos, grid, isPortalZone)
			if float64(screenX) >= sx && float64(screenX) < sx+r.tileSize &&
				float64(screenY) >= sy && float64(screenY) < sy+r.tileSize {
				return pos, gridID, true
			}
		}
	}
	return board.Position{}, "", false
}

func (r *BoardRenderer) ScreenToLocalTile(screenX, screenY int, world *domain.World) (localX, localY int, gridID string, ok bool) {
	pos, gID, found := r.ScreenToGrid(screenX, screenY, world)
	if !found {
		return 0, 0, "", false
	}

	// Cas de l'inventaire
	if gID == board.InventoryGridID {
		slotZoneY := float64(ui.InventoryY + ui.LootSlotBaseY)
		rowH := float64(ui.LootSlotSize + ui.LootSlotPadding)
		tileScreenX := ui.InventoryX + ui.LootSlotBaseX + float64(pos.X)*rowH
		tileScreenY := slotZoneY + float64(pos.Y)*rowH - float64(world.Player.Inventory.ScrollOffset)
		return int(float64(screenX) - tileScreenX), int(float64(screenY) - tileScreenY), gID, true
	}

	// Cas des sorties
	if strings.HasPrefix(gID, "exit_") {
		px := float64(screenX) - ui.PlaymatX
		py := float64(screenY) - ui.PlaymatY
		var ex, ey float64
		switch gID {
		case "exit_north":
			ex, ey = ui.ExitNorthX, ui.ExitNorthY
		case "exit_east":
			ex, ey = ui.ExitEastX, ui.ExitEastY
		case "exit_south":
			ex, ey = ui.ExitSouthX, ui.ExitSouthY
		case "exit_west":
			ex, ey = ui.ExitWestX, ui.ExitWestY
		}
		if gID == "exit_north" || gID == "exit_south" {
			ex += float64(pos.X) * r.tileSize
		} else {
			ey += float64(pos.X) * r.tileSize
		}
		return int(px - ex), int(py - ey), gID, true
	}

	// Cas standard
	grid, _ := world.GetGrid(gID)
	isPortalZone := world.DreamPlane != nil && (gID == world.DreamPlane.StartZoneID || gID == world.DreamPlane.EndZoneID)

	tileScreenX, tileScreenY := r.calculateTileScreenPos(pos, grid, isPortalZone)
	localXVal, localYVal := float64(screenX)-tileScreenX, float64(screenY)-tileScreenY

	// NOTE : On ne pivote plus les coordonnées locales ici pour le survol (Hover).
	// On veut que le survol soit purement VISUEL (survoler le haut de la tuile sur l'écran lève le haut).

	return int(localXVal), int(localYVal), gID, true
}

func (r *BoardRenderer) RenderSelectionHighlight(screen *ebiten.Image, pos board.Position, gridID string, highlightColor color.Color, world *domain.World) {
	grid, ok := world.GetGrid(gridID)
	if !ok {
		return
	}

	var x, y float64
	if gridID == board.InventoryGridID {
		// Gestion spécifique pour la grille d'inventaire
		slotZoneY := float64(ui.InventoryY + ui.LootSlotBaseY)
		rowH := ui.LootSlotSize + ui.LootSlotPadding
		x = ui.InventoryX + ui.LootSlotBaseX + float64(pos.X)*rowH
		y = slotZoneY + float64(pos.Y)*rowH - world.Player.Inventory.ScrollOffset

		// Ne dessine pas si en dehors de la zone visible ou au-delà du dernier
		// emplacement réel (pas de liseré dans le padding de fin de liste).
		contentEnd := slotZoneY + ui.LootContentHeight(world.Player.Inventory.MaxSize) - world.Player.Inventory.ScrollOffset
		if y+ui.LootSlotSize <= slotZoneY || y >= slotZoneY+ui.LootViewportHeight || y+r.tileSize > contentEnd {
			return
		}
	} else {
		isPortalZone := world.DreamPlane != nil && (gridID == world.DreamPlane.StartZoneID || gridID == world.DreamPlane.EndZoneID)
		x, y = r.calculateTileScreenPos(pos, grid, isPortalZone)
	}

	// Effet d'immunité (Shadowstalker) - On remplace la couleur par du gris si actif
	finalColor := highlightColor
	if world.Player != nil && world.Player.ImmunityTurns > 0 {
		finalColor = color.RGBA{150, 150, 160, 255} // Gris pierre/éthéré bien visible
	}

	vector.StrokeRect(screen, float32(x), float32(y), float32(r.tileSize), float32(r.tileSize), 3, finalColor, true)
}

// RenderTileActionFrame dessine un cadre coloré autour d'une tuile selon son état d'action
func (r *BoardRenderer) RenderTileActionFrame(screen *ebiten.Image, pos board.Position, gridID string, state ui.TileActionState, world *domain.World) {
	if state == ui.TileActionNone {
		return
	}

	grid, ok := world.GetGrid(gridID)
	if !ok {
		return
	}

	isPortalZone := world.DreamPlane != nil && (gridID == world.DreamPlane.StartZoneID || gridID == world.DreamPlane.EndZoneID)
	x, y := r.calculateTileScreenPos(pos, grid, isPortalZone)

	var frameColor color.Color
	switch state {
	case ui.TileActionInteractive:
		frameColor = color.RGBA{80, 200, 120, 220} // Vert
	case ui.TileActionImpossible:
		frameColor = color.RGBA{220, 60, 60, 200} // Rouge
	case ui.TileActionUnavailable:
		frameColor = color.RGBA{220, 150, 40, 200} // Orange
	}

	// Effet d'immunité : couleur remplacée par gris
	if world.Player != nil && world.Player.ImmunityTurns > 0 {
		frameColor = color.RGBA{150, 150, 160, 200}
	}

	vector.StrokeRect(screen, float32(x), float32(y), float32(r.tileSize), float32(r.tileSize), 3, frameColor, true)
}

// RenderExitTileActionFrameGroup dessine un cadre coloré englobant les 2 tuiles
// d'un plateau de navigation (domino) quand le curseur survole l'une d'elles.
func (r *BoardRenderer) RenderExitTileActionFrameGroup(screen *ebiten.Image, dir entity.Direction, state ui.TileActionState, world *domain.World) {
	if state == ui.TileActionNone {
		return
	}

	var frameColor color.Color
	switch state {
	case ui.TileActionInteractive:
		frameColor = color.RGBA{80, 200, 120, 220} // Vert
	case ui.TileActionImpossible:
		frameColor = color.RGBA{220, 60, 60, 200} // Rouge
	case ui.TileActionUnavailable:
		frameColor = color.RGBA{220, 150, 40, 200} // Orange
	}

	if world.Player != nil && world.Player.ImmunityTurns > 0 {
		frameColor = color.RGBA{150, 150, 160, 200}
	}

	var x, y, w, h float64
	switch dir {
	case entity.DirNorth:
		x = ui.PlaymatX + ui.ExitNorthX
		y = ui.PlaymatY + ui.ExitNorthY
		w = 2 * ui.TileSize
		h = ui.TileSize
	case entity.DirSouth:
		x = ui.PlaymatX + ui.ExitSouthX
		y = ui.PlaymatY + ui.ExitSouthY
		w = 2 * ui.TileSize
		h = ui.TileSize
	case entity.DirEast:
		x = ui.PlaymatX + ui.ExitEastX
		y = ui.PlaymatY + ui.ExitEastY
		w = ui.TileSize
		h = 2 * ui.TileSize
	case entity.DirWest:
		x = ui.PlaymatX + ui.ExitWestX
		y = ui.PlaymatY + ui.ExitWestY
		w = ui.TileSize
		h = 2 * ui.TileSize
	}

	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 3, frameColor, true)
}

// getExitTileScreenPos retourne la position écran d'une tuile de sortie
func (r *BoardRenderer) getExitTileScreenPos(dir entity.Direction, index int) (float64, float64) {
	var ex, ey float64
	switch dir {
	case entity.DirNorth:
		ex = ui.ExitNorthX + float64(index)*r.tileSize
		ey = ui.ExitNorthY
	case entity.DirEast:
		ex = ui.ExitEastX
		ey = ui.ExitEastY + float64(index)*r.tileSize
	case entity.DirSouth:
		ex = ui.ExitSouthX + float64(index)*r.tileSize
		ey = ui.ExitSouthY
	case entity.DirWest:
		ex = ui.ExitWestX
		ey = ui.ExitWestY + float64(index)*r.tileSize
	}
	return ui.PlaymatX + ex, ui.PlaymatY + ey
}

// navExitPulseImage retourne la variante de couleur de la demi-flèche de navigation
// selon le temps de pulsation, pour créer un effet de variation de couleur lorsque
// la voie est ouverte.
func (r *BoardRenderer) navExitPulseImage(themeName string) *ebiten.Image {
	phase := math.Mod(r.navPulseTime, 3.0) // 0.0 à 3.0
	if phase < 1.0 {
		return r.assets.GetImage("tile_exit_green_" + themeName)
	} else if phase < 2.0 {
		return r.assets.GetImage("tile_exit_blue_" + themeName)
	}
	return r.assets.GetImage("tile_exit_amber_" + themeName)
}

// RenderExitTileActionFrame dessine un cadre coloré autour d'une tuile de sortie selon son état d'action
func (r *BoardRenderer) RenderExitTileActionFrame(screen *ebiten.Image, dir entity.Direction, index int, state ui.TileActionState, world *domain.World) {
	if state == ui.TileActionNone {
		return
	}

	x, y := r.getExitTileScreenPos(dir, index)

	var frameColor color.Color
	switch state {
	case ui.TileActionInteractive:
		frameColor = color.RGBA{80, 200, 120, 220} // Vert
	case ui.TileActionImpossible:
		frameColor = color.RGBA{220, 60, 60, 200} // Rouge
	case ui.TileActionUnavailable:
		frameColor = color.RGBA{220, 150, 40, 200} // Orange
	}

	if world.Player != nil && world.Player.ImmunityTurns > 0 {
		frameColor = color.RGBA{150, 150, 160, 200}
	}

	vector.StrokeRect(screen, float32(x), float32(y), float32(r.tileSize), float32(r.tileSize), 3, frameColor, true)
}

func (r *BoardRenderer) RenderPortalPlacementPreview(screen *ebiten.Image, center board.Position, gridID string, world *domain.World) {
	grid, ok := world.GetGrid(gridID)
	if !ok {
		return
	}
	isPortalZone := world.DreamPlane != nil && (gridID == world.DreamPlane.StartZoneID || gridID == world.DreamPlane.EndZoneID)

	if center.X < 1 || center.Y < 1 || center.X > grid.Width-2 || center.Y > grid.Height-2 {
		return
	}

	spacingX, spacingY, _, _ := r.getGridSpacing(grid.Width, grid.Height)
	if isPortalZone {
		spacingX, spacingY, _, _ = r.getGridSpacing(6, 6)
	}

	hasEntities := r.hasEntitiesIn3x3Area(grid, center, world)

	topLeft := board.Position{X: center.X - 1, Y: center.Y - 1}
	x, y := r.calculateTileScreenPos(topLeft, grid, isPortalZone)
	width := 3*r.tileSize + 2*spacingX
	height := 3*r.tileSize + 2*spacingY

	previewColor := color.RGBA{80, 180, 100, 140}
	fillColor := color.RGBA{80, 180, 100, 20}
	if hasEntities {
		previewColor = color.RGBA{180, 150, 30, 140}
		fillColor = color.RGBA{180, 150, 30, 20}
	}
	vector.FillRect(screen, float32(x), float32(y), float32(width), float32(height), fillColor, true)
	vector.StrokeRect(screen, float32(x), float32(y), float32(width), float32(height), 3, previewColor, true)
}

func (r *BoardRenderer) hasEntitiesIn3x3Area(grid *board.Grid, center board.Position, world *domain.World) bool {
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			pos := board.Position{X: center.X - 1 + dx, Y: center.Y - 1 + dy}
			plot, err := grid.Get(pos)
			if err != nil {
				continue
			}
			if len(plot.EntitiesID) > 0 {
				return true
			}
		}
	}
	return false
}

// renderMovingEntities dessine les entités qui ont un composant MovingAnimation actif
func (r *BoardRenderer) renderMovingEntities(screen *ebiten.Image, world *domain.World, layer string) {
	if world.CurrentGridID == "" {
		return
	}

	movingIDs := world.Components.QueryByComponent("moving_animation")

	for _, id := range movingIDs {
		ent, ok := world.Entities.Get(entity.ID(id))
		if !ok || ent.GetGridID() != world.CurrentGridID {
			continue
		}

		// Vérification du layer (Strate)
		entLayer := "normal"
		// Priorise le layer attaché à l'animation (si présent) pour respecter l'intention
		if r.AnimManager != nil {
			if anim, ok := r.AnimManager.animes[id]; ok && anim != nil {
				entLayer = string(anim.Layer)
			}
		}
		if entLayer == "normal" {
			if c, ok := ent.(*domain.Creature); ok && c.MovementProfile != nil {
				entLayer = string(c.MovementProfile.Mode.Type)
			} else if ent.GetType() == entity.TypeResource {
				// Ressources en propagation (toujours normal pour l'instant)
				entLayer = "normal"
			}
		}

		if entLayer != layer {
			continue
		}

		comp, _ := world.Components.Get(id, "moving_animation")
		anim := comp.(*component.MovingAnimation)

		curX := anim.CurrentX
		curY := anim.CurrentY

		if r.AnimManager != nil {
			if transAnim, ok := r.AnimManager.animes[id]; ok {
				if transAnim.Mode == "earthquake" {
					progress := float64(transAnim.Tick) / math.Max(1, float64(transAnim.Duration))
					grid, _ := world.GetGrid(world.CurrentGridID)
					themeName := "default"
					if grid != nil {
						themeName = string(grid.Biome)
					}
					theme := r.assets.GetTheme(themeName)
					r.renderEarthquakeTile360(screen, curX, curY, progress, ent, themeName, theme.HiddenBorder, transAnim.FlipDirection)
					continue
				}
				if transAnim.Mode == "propagate" {
					progress := float64(transAnim.Tick) / math.Max(1, float64(transAnim.Duration))
					grid, _ := world.GetGrid(world.CurrentGridID)
					themeName := "default"
					if grid != nil {
						themeName = string(grid.Biome)
					}

					// 1. Calcul des centres écrans d'origine (parent) et actuel (enfant)
					fromPos := board.Position{X: transAnim.FromGridX, Y: transAnim.FromGridY}
					pX, pY := r.GetTileCenter(fromPos, grid)
					cX := curX + r.tileSize/2
					cY := curY + r.tileSize/2

					// 2. Dessin du filament élastique entre les deux centres
					r.drawElasticFilament(screen, pX, pY, cX, cY, progress, themeName)

					// 3. Dessin de la tuile enfant déformée (effet de traîne visqueuse)
					r.renderPropagatingChildTile(screen, curX, curY, pX, pY, progress, world, id, themeName)
					continue
				}
			}
		}

		// Création d'un plot fictif pour renderTileAt
		fakePlot := &board.Plot{
			Position:   board.Position{X: anim.TargetGridX, Y: anim.TargetGridY},
			EntitiesID: []string{id},
		}

		// On force l'alpha à 1.0 par défaut pour les translations normales
		r.renderTileAt(screen, curX, curY, world.CurrentGridID, fakePlot, world, false, 1.0)
	}
}

func (r *BoardRenderer) renderScannerEffects(screen *ebiten.Image, gridID string, world *domain.World) {
	effect, ok := r.activeScannerEffects[gridID]
	if !ok || r.effectRenderer == nil {
		return
	}

	// 1. Image source pour le shader (buffer pré-alloué)
	srcImg := r.getScannerBuffer()
	srcImg.Fill(color.RGBA{15, 15, 20, 255})

	// 2. Rendu uniquement des positions scannées
	grid, ok := world.GetGrid(gridID)
	if !ok {
		return
	}
	isPortalZone := world.DreamPlane != nil && (gridID == world.DreamPlane.StartZoneID || gridID == world.DreamPlane.EndZoneID)

	for _, pos := range effect.Positions {
		absX, absY := r.calculateTileScreenPos(pos, grid, isPortalZone)
		sx := absX - ui.PlaymatX
		sy := absY - ui.PlaymatY

		plot, ok := grid.Plots[pos]
		if !ok || len(plot.EntitiesID) == 0 {
			continue
		}
		topID := plot.EntitiesID[len(plot.EntitiesID)-1]

		// On force le reveal pour voir ce qu'il y a dessous dans le buffer srcImg
		r.renderSingleTileIDAt(srcImg, sx, sy, gridID, topID, world, true, 1.0)
	}

	// 3. Paramètres de l'animation pour le shader
	// On balaie de gauche à droite sur toute la largeur du playmat
	fullWidth := float32(ui.PlaymatW)
	margin := float32(200.0) // Pour que la vague commence/finisse hors champ

	// Progress va de -margin à fullWidth + margin
	currentX := -margin + float32(effect.Progress)*(fullWidth+2*margin)

	progress := float32(ui.PlaymatX) + currentX
	thickness := float32(120.0)
	erase := progress - thickness*2.5 // Traîne derrière la vague

	revealColor := color.RGBA{100, 200, 255, 255} // Bleu cyan spectral

	// 4. Appel du shader via l'EffectRenderer
	r.effectRenderer.DrawScannerEffect(screen, srcImg, int(ui.PlaymatX), int(ui.PlaymatY), progress, erase, thickness, revealColor)
}

func (r *BoardRenderer) renderLumiflyEffect(screen *ebiten.Image, world *domain.World) {
	if r.lumiflyEffect == nil || world.TurnTimer == nil {
		return
	}

	effect := r.lumiflyEffect
	gridID := world.CurrentGridID
	if effect.GridID != "" && effect.GridID != gridID {
		return
	}

	grid, ok := world.GetGrid(gridID)
	if !ok {
		return
	}

	// L'effet doré persiste tant que le tour n'est pas terminé (timer du monde)
	if !world.TurnTimer.IsExpired() && r.effectRenderer != nil {
		srcImg := r.getLumiflyBuffer()
		srcImg.Fill(color.RGBA{0, 0, 0, 0})

		isPortalZone := world.DreamPlane != nil && (gridID == world.DreamPlane.StartZoneID || gridID == world.DreamPlane.EndZoneID)

		for _, tile := range grid.Plots {
			if len(tile.EntitiesID) == 0 {
				continue
			}
			topID := tile.EntitiesID[len(tile.EntitiesID)-1]
			ent, ok := world.Entities.Get(entity.ID(topID))
			if !ok || ent.GetState()&entity.Revealed != 0 {
				continue
			}

			absX, absY := r.calculateTileScreenPos(tile.Position, grid, isPortalZone)
			sx := absX - ui.PlaymatX
			sy := absY - ui.PlaymatY

			r.renderEntityIconOnly(srcImg, sx, sy, ent)
		}

		step := r.tileSize + float64(r.gridSpacing)
		radius := float32(effect.Radius) * float32(step)

		// Progrès de l'onde initiale (lueur blanche)
		progress := float32(effect.WaveElapsed / effect.WaveDuration)

		glowColor := color.RGBA{255, 220, 100, 255}

		for _, center := range effect.Centers {
			absX, absY := r.calculateTileScreenPos(center, grid, isPortalZone)
			centerX := float32(absX + r.tileSize/2)
			centerY := float32(absY + r.tileSize/2)

			r.effectRenderer.DrawLumiflyEffect(screen, srcImg, int(ui.PlaymatX), int(ui.PlaymatY), centerX, centerY, radius, progress, float32(effect.WaveDuration), glowColor)
		}
	}
}

// renderEntityIconOnly dessine uniquement l'icône de l'entité (sans fond/bordure de tuile) avec rotation
func (r *BoardRenderer) renderEntityIconOnly(screen *ebiten.Image, x, y float64, ent entity.Entity) {
	iconSize := ui.FaceSize * 0.75

	var icon *ebiten.Image
	switch e := ent.(type) {
	case *domain.Creature:
		icon = r.assets.GetCreatureSilhouette(e.Species)
	case *domain.Resource:
		stageName := e.Lifecycle.GetCurrentStageName()
		icon = r.assets.GetResourceSilhouette(e.ResourceType, stageName)
	case *player.LootItem:
		if e.OriginalType == entity.TypeCreature {
			icon = r.assets.GetCreatureSilhouette(e.SourceID)
		} else if e.OriginalType == entity.TypeResource {
			icon = r.assets.GetResourceSilhouette(e.SourceID, "")
		}
	}

	if icon == nil {
		return
	}

	// Centrer l'icône dans la tuile avec prise en compte de la rotation
	op := &ebiten.DrawImageOptions{}
	w, h := icon.Size()

	// 1. Centrer l'origine
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)

	// 2. Appliquer la transformation de l'entité
	r.ApplyTransformation(&op.GeoM, ent.GetFacing().Transform())

	// 3. Scale
	op.GeoM.Scale(iconSize/float64(w), iconSize/float64(h))

	// 4. Positionner (x,y sont déjà relatifs au coin haut-gauche de la tuile dans srcImg)
	op.GeoM.Translate(x+r.tileSize/2, y+r.tileSize/2)

	screen.DrawImage(icon, op)
}

// renderSilhouetteOnBack dessine la silhouette de l'entité sur le dos de la tuile
// avec un alpha très faible. Le shader peut ensuite amplifier cette silhouette.
func (r *BoardRenderer) renderSilhouetteOnBack(screen *ebiten.Image, geo thickGeometry, ent entity.Entity) {
	if ent == nil {
		return
	}

	var silhouette *ebiten.Image
	switch e := ent.(type) {
	case *domain.Creature:
		silhouette = r.assets.GetCreatureSilhouette(e.Species)
	case *domain.Resource:
		stageName := e.Lifecycle.GetCurrentStageName()
		silhouette = r.assets.GetResourceSilhouette(e.ResourceType, stageName)
	case *player.LootItem:
		if e.OriginalType == entity.TypeCreature {
			silhouette = r.assets.GetCreatureSilhouette(e.SourceID)
		} else if e.OriginalType == entity.TypeResource {
			silhouette = r.assets.GetResourceSilhouette(e.SourceID, "")
		}
	default:
		if ent.GetType() == entity.TypeTrap {
			silhouette = r.assets.GetTrapSilhouette()
		}
	}

	if silhouette == nil {
		return
	}

	// Copier les sommets du dos (V[4:8]) pour la silhouette
	vSil := make([]ebiten.Vertex, 4)
	for i := 0; i < 4; i++ {
		vSil[i] = geo.V[4+i]
	}

	// Centrer et réduire à 75%
	cx := (vSil[0].DstX + vSil[1].DstX + vSil[2].DstX + vSil[3].DstX) / 4
	cy := (vSil[0].DstY + vSil[1].DstY + vSil[2].DstY + vSil[3].DstY) / 4
	const silScale = 0.75
	for i := 0; i < 4; i++ {
		vSil[i].DstX = cx + (vSil[i].DstX-cx)*silScale
		vSil[i].DstY = cy + (vSil[i].DstY-cy)*silScale
	}

	// UV coords : transformation de l'entité + miroir horizontal
	sw, sh := silhouette.Size()
	sfw, sfh := float32(sw), float32(sh)
	silUvCoords := GetTransformationGeometry(ent.GetFacing().Transform())
	for i := 0; i < 4; i++ {
		// Miroir horizontal : inverse l'axe U (1.0 - u)
		vSil[i].SrcX = (1.0 - silUvCoords[i][0]) * sfw
		vSil[i].SrcY = silUvCoords[i][1] * sfh
	}

	// Alpha très faible (10%) — silhouette basique
	for i := range vSil {
		vSil[i].ColorA *= 0.1
	}

	indices := []uint16{0, 1, 2, 0, 2, 3}
	r.drawGeometryPart(screen, vSil, indices, silhouette)
}

func (r *BoardRenderer) renderQuakeEffects(screen *ebiten.Image, gridID string, world *domain.World) {
	effect, ok := r.activeQuakeEffects[gridID]
	if !ok || r.effectRenderer == nil {
		return
	}

	snapW, snapH := int(ui.QuakeSnapW), int(ui.QuakeSnapH)

	// Image source : snapshot de la frame précédente (ancienne orientation) — 990×990
	src := r.playmatSnapshot
	if src == nil {
		r.playmatSnapshot = ebiten.NewImage(snapW, snapH)
		src = r.playmatSnapshot
	}

	// Frame buffer 990×990 pour le shader
	if r.quakeFrameBuffer == nil || r.quakeFrameBuffer.Bounds().Dx() != snapW || r.quakeFrameBuffer.Bounds().Dy() != snapH {
		r.quakeFrameBuffer = ebiten.NewImage(snapW, snapH)
	}
	r.quakeFrameBuffer.Clear()

	// Sens de rotation : horaire = angle positif, antihoraire = angle négatif
	angle := effect.RotationAngle
	if !effect.Clockwise {
		angle = -angle
	}

	// Le playmat est placé à x=QuakePadding dans le snapshot. Le pivot demandé
	// est décalé d'une tuile vers la droite depuis le centre du playmat.
	centerX := float32((float64(ui.QuakePadding) + float64(ui.PlaymatW)/2 + ui.TileSize) / float64(snapW))
	centerY := float32((float64(ui.QuakePadding) + float64(ui.PlaymatH)/2) / float64(snapH))
	resolution := []float32{float32(snapW), float32(snapH)}
	ghostSize := []float32{float32(snapW), float32(snapH)}

	// Le shader tourne le ghost 990×990 dans le frame buffer 990×990
	r.effectRenderer.DrawQuakeEffect(
		r.quakeFrameBuffer, src, src,
		0, 0,
		float32(effect.Progress),
		angle,
		1.0,
		[]float32{centerX, centerY},
		resolution,
		ghostSize,
	)

	// Cropper le centre 700×700 du frame buffer (spritesheet style)
	pad := ui.QuakePadding
	centerCrop := r.quakeFrameBuffer.SubImage(image.Rect(pad, pad, pad+int(ui.PlaymatW), pad+int(ui.PlaymatH))).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(ui.PlaymatX), float64(ui.PlaymatY))
	screen.DrawImage(centerCrop, op)
}

// RenderQuakeOverlay ré-affiche l'effet quake au-dessus de tout (après les shaders globaux).
func (r *BoardRenderer) RenderQuakeOverlay(screen *ebiten.Image, world *domain.World) {
	if world.CurrentGridID == "" {
		return
	}
	r.renderQuakeEffects(screen, world.CurrentGridID, world)
}

func (r *BoardRenderer) RenderInventoryLoot(target *ebiten.Image, world *domain.World, selectedIdx int, selection map[int]bool) {
	inv := &world.Player.Inventory
	grid, ok := world.GetGrid(board.InventoryGridID)
	if !ok {
		return
	}

	rowH := ui.LootSlotSize + ui.LootSlotPadding
	theme := r.assets.GetTheme("default")

	for i := 0; i < inv.MaxSize; i++ {
		row := i / ui.LootSlotsPerRow
		col := i % ui.LootSlotsPerRow

		sx := float64(col)*rowH + ui.LootSlotBaseX
		sy := float64(row)*rowH - inv.ScrollOffset + ui.LootGridOffsetY

		// On saute ce qui est hors du viewport du buffer (331px de haut)
		if sy+ui.LootSlotSize < 0 || sy > ui.LootViewportHeight {
			continue
		}

		pos := board.Position{X: col, Y: row}
		plot, err := grid.Get(pos)
		if err != nil || len(plot.EntitiesID) == 0 {
			// Slot vide : on dessine juste le fond
			r.renderEmptySquareAt(target, sx, sy)
			continue
		}

		entityID := plot.EntitiesID[len(plot.EntitiesID)-1]
		ent, ok := world.Entities.Get(entity.ID(entityID))
		if !ok {
			r.renderEmptySquareAt(target, sx, sy)
			continue
		}

		// Rendu du slot avec TILT
		margin := (r.tileSize - ui.FaceSize) / 2
		gtx, gty := float32(sx+margin), float32(sy+margin)

		// Note: On utilise entityID pour récupérer le hover state
		geo := r.generateIdleGeometry(gtx, gty, entityID, theme.HiddenBorder)

		// Détermine l'image de la face selon le type d'objet
		faceImg := r.getEntityRevealedImage(ent, "default")

		// --- GESTION DES ANIMATIONS (FLIP) ---
		var animation *FlipAnimation
		for _, anim := range r.flipAnimations {
			if anim.EntityID == entityID && anim.GridID == board.InventoryGridID {
				animation = anim
				break
			}
		}

		if animation != nil && animation.IsActive() {
			r.renderFlippingTile(target, sx, sy, animation, ent, "default", theme.HiddenBorder)
			continue
		}

		// --- LOGIQUE D'INVENTAIRE CACHÉ (Amnésie / Difficulté Insane) ---
		isHidden := world.Difficulty.ForceHiddenInventory || world.Player.AmnesiaTurns > 0

		// On dessine le dos (toujours pour l'épaisseur/ombre si besoin)
		r.drawGeometryPart(target, geo.V, geo.I[6:12], r.assets.GetImage("tile_hidden_default"))

		if !isHidden {
			// Révélé : Face + Icône
			r.drawGeometryPart(target, geo.V, geo.I[:6], faceImg)

			r.renderFlippingEntityTriangles(target, geo.V[:4], ent, entity.TransIdentity)

			// Liseré de fusion pré-rendu dans l'inventaire
			if ent.GetCumulationLevel() > 0 {
				drawCumulBorder(target, r.assets.GetCumulBorderSprite(ent.GetCumulationLevel()), geo.V[:4], 1)
			}
		}

		// Highlights persistants (Usage / Suppression)
		// On les dessine inclinés par dessus la face
		highlight := selection[i]

		if selectedIdx == i {
			// Bordure bleue de sélection active
			indices := []uint16{0, 1, 2, 0, 2, 3}
			r.drawTiltedFrame(target, geo.V[:4], indices, color.RGBA{0, 180, 255, 200})
		} else if highlight {
			// Bordure rouge de suppression
			indices := []uint16{0, 1, 2, 0, 2, 3}
			r.drawTiltedFrame(target, geo.V[:4], indices, color.RGBA{255, 100, 100, 200})
		}

		// Slices pour le tilt
		hover, hasHover := r.hoverStates[entityID]
		if hasHover && hover.Progress > 0 {
			// Bordure cyan de survol (Tilted)
			indices := []uint16{0, 1, 2, 0, 2, 3}
			r.drawTiltedFrame(target, geo.V[:4], indices, color.RGBA{0, 255, 255, 100})
		}

		bounce, hasBounce := r.bounceStates[entityID]
		if (hasHover && hover.Progress > 0) || (hasBounce && bounce.ImpactT < 1.0) {
			hDir := entity.FlipTop
			if hasHover {
				hDir = hover.Dir
			} else if hasBounce {
				hDir = bounce.Dir
			}
			r.drawSlices(target, geo, hDir, r.assets.GetImage("white"))
		}
	}
}

// drawTiltedFrame dessine un cadre rectangulaire incliné en utilisant les sommets fournis
func (r *BoardRenderer) drawTiltedFrame(target *ebiten.Image, v []ebiten.Vertex, indices []uint16, clr color.Color) {
	cr, cg, cb, ca := clr.RGBA()
	fR, fG, fB, fA := float32(cr)/0xffff, float32(cg)/0xffff, float32(cb)/0xffff, float32(ca)/0xffff

	// Pour l'instant, on dessine une face semi-transparente pour marquer la sélection
	vFrame := make([]ebiten.Vertex, 4)
	copy(vFrame, v)
	for i := range vFrame {
		vFrame[i].ColorR, vFrame[i].ColorG, vFrame[i].ColorB, vFrame[i].ColorA = fR, fG, fB, fA*0.3
		vFrame[i].SrcX, vFrame[i].SrcY = 0, 0
	}
	r.drawGeometryPart(target, vFrame, indices, r.assets.GetImage("white"))

	// Et on ajoute les 4 lignes de bordure
	for i := 0; i < 4; i++ {
		p1 := v[i]
		p2 := v[(i+1)%4]
		vector.StrokeLine(target, p1.DstX, p1.DstY, p2.DstX, p2.DstY, 2, clr, true)
	}
}

// applyTitleTileUVs projette la transformation D4 persistante sur les sommets de
// la tuile de l'écran titre : la face reçoit la transformation, le dos reçoit la
// même transformation miroirée horizontalement (1-u) — exactement la règle de
// renderSingleTileIDAt. Extracted pour être testable sans lecture de pixels.
func (r *BoardRenderer) applyTitleTileUVs(v []ebiten.Vertex, trans entity.Transformation) {
	uvCoords := GetTransformationGeometry(trans)
	for i := 0; i < 4; i++ {
		v[i].SrcX = uvCoords[i][0] * ui.FaceSize
		v[i].SrcY = uvCoords[i][1] * ui.FaceSize
		v[4+i].SrcX = (1.0 - uvCoords[i][0]) * ui.FaceSize
		v[4+i].SrcY = uvCoords[i][1] * ui.FaceSize
	}
}

// RenderTitleScreenTile dessine la tuile interactive de l'écran titre en réutilisant
// la géométrie 3D, l'inclinaison au survol (hover) et les animations de flip du plateau.
// trans est la transformation D4 persistante de la tuile (cf. TitleScreenTile.Transform) :
// elle est appliquée à la face comme en jeu (renderSingleTileIDAt), ce qui conserve
// l'orientation d'une animation de flip à l'autre.
// motion (optionnel) ajoute une translation et une inclinaison 3D au repos, en
// réutilisant exactement la même déformation que le survol (tremblement intermittent).
func (r *BoardRenderer) RenderTitleScreenTile(screen *ebiten.Image, x, y float64, entityID string, isRevealed bool, trans entity.Transformation, frontImg, backImg *ebiten.Image, anim *FlipAnimation, motion ...TileMotion) {
	if frontImg == nil || backImg == nil {
		return
	}

	var m TileMotion
	if len(motion) > 0 {
		m = motion[0]
	}
	tx, ty := float32(x)+m.OffsetX, float32(y)+m.OffsetY
	cx, cy := tx+ui.FaceSize/2, ty+ui.FaceSize/2
	thicknessColor := color.RGBA{100, 180, 255, 180}

	// 1. Si une animation de flip 3D est en cours
	if anim != nil && anim.IsActive() {
		tp := float32(smoothProgress(anim.Progress))
		// TileState = état FINAL (sémantique identique à renderFlippingTile) :
		// si l'état final est Hidden, la tuile était révélée au départ -> on la referme.
		isHiding := anim.TileState&entity.Hidden != 0

		g := r.createGeometry()
		r.initVerts(g.V)

		// Éléments d'élévation et d'écrasement 3D identiques à renderFlippingTile
		elevation := 1.0 + float32(math.Sin(float64(tp)*math.Pi))*0.40
		scaleAnim := 1.0 - 2.0*tp

		for i := 0; i < 4; i++ {
			var vx, vy float32
			switch i {
			case 0:
				vx, vy = tx, ty
			case 1:
				vx, vy = tx+ui.FaceSize, ty
			case 2:
				vx, vy = tx+ui.FaceSize, ty+ui.FaceSize
			case 3:
				vx, vy = tx, ty+ui.FaceSize
			}

			relX := vx - cx
			relY := vy - cy

			switch anim.FlipDirection {
			case entity.FlipLeft, entity.FlipRight:
				vx = cx + relX*scaleAnim
			case entity.FlipTop, entity.FlipBottom:
				vy = cy + relY*scaleAnim
			case entity.FlipTopRight, entity.FlipBottomLeft:
				u := (relX + relY) * 0.5
				v := (relX - relY) * 0.5
				v *= scaleAnim
				vx = cx + u + v
				vy = cy + u - v
			case entity.FlipTopLeft, entity.FlipBottomRight:
				u := (relX - relY) * 0.5
				v := (relX + relY) * 0.5
				v *= scaleAnim
				vx = cx + u + v
				vy = cy - u + v
			default:
				vx = cx + relX*scaleAnim
			}

			g.V[i].DstX = cx + (vx-cx)*elevation
			g.V[i].DstY = cy + (vy-cy)*elevation

			// Modulation asymétrique : bord de clic agrandi, bord opposé réduit au pic.
			s := flipSideScale(anim.FlipDirection, i, float64(tp))
			g.V[i].DstX = cx + (g.V[i].DstX-cx)*s
			g.V[i].DstY = cy + (g.V[i].DstY-cy)*s
		}

		var currentFace, currentBack *ebiten.Image
		if isHiding {
			currentFace = frontImg
			currentBack = backImg
		} else {
			currentFace = backImg
			currentBack = frontImg
		}

		trans := anim.StartTransform
		uvCoords := GetTransformationGeometry(trans)
		for i := 0; i < 4; i++ {
			g.V[i].SrcX = uvCoords[i][0] * ui.FaceSize
			g.V[i].SrcY = uvCoords[i][1] * ui.FaceSize
		}

		r.extrude(g.V, anim.FlipDirection, false, 0, tp, thicknessColor)
		r.ApplyBoardRotation(g.V, cx, cy)

		frontFacing := scaleAnim > 0
		if frontFacing {
			r.drawGeometryPart(screen, g.V, g.I[6:12], currentBack)
			r.drawGeometryPart(screen, g.V, g.I[:6], currentFace)
		} else {
			r.drawGeometryPart(screen, g.V, g.I[:6], currentFace)
			r.drawGeometryPart(screen, g.V, g.I[6:12], currentBack)
		}

		r.drawSlices(screen, g, anim.FlipDirection, r.assets.GetImage("white"))
		return
	}

	// 2. Mode repos avec inclinaison 3D au survol (Hover Tilt Lever) ou tremblement
	var extraTilt []TileTilt
	if m.TiltAmount != 0 {
		extraTilt = []TileTilt{{Dir: m.TiltDir, Amount: m.TiltAmount}}
	}
	geo := r.generateIdleGeometry(tx, ty, entityID, thicknessColor, extraTilt...)

	var faceTileImg, backTileImg *ebiten.Image
	if isRevealed {
		faceTileImg = frontImg
		backTileImg = backImg
	} else {
		faceTileImg = backImg
		backTileImg = frontImg
	}

	// UVs de la transformation D4 persistante (orientation conservée entre les flips)
	r.applyTitleTileUVs(geo.V, trans)

	r.drawGeometryPart(screen, geo.V, geo.I[6:12], backTileImg)
	r.drawGeometryPart(screen, geo.V, geo.I[:6], faceTileImg)

	tiltDir, tiltAmount := r.effectiveIdleTilt(entityID, extraTilt...)
	bounce, hasBounce := r.bounceStates[entityID]
	if tiltAmount != 0 || (hasBounce && bounce.ImpactT < 1.0) {
		hDir := tiltDir
		if tiltAmount == 0 && hasBounce {
			hDir = bounce.Dir
		}
		r.drawSlices(screen, geo, hDir, r.assets.GetImage("white"))
	}
}

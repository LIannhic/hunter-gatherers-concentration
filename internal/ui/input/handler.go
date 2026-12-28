package input

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/actionbuttons"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/usecase"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// TileActionState alias pour ui.TileActionState (évite la duplication)
type TileActionState = ui.TileActionState

const (
	TileActionNone        = ui.TileActionNone
	TileActionInteractive = ui.TileActionInteractive
	TileActionImpossible  = ui.TileActionImpossible
	TileActionUnavailable = ui.TileActionUnavailable
)

type Renderer interface {
	GetTileSize() int
	GetGridOffset() (int, int)
	ScreenToGrid(screenX, screenY int, world *domain.World) (board.Position, string, bool)
	ScreenToLocalTile(screenX, screenY int, world *domain.World) (localX, localY int, gridID string, ok bool)
	RenderSelectionHighlight(screen *ebiten.Image, pos board.Position, gridID string, color color.Color, world *domain.World)
	RenderTileActionFrame(screen *ebiten.Image, pos board.Position, gridID string, state TileActionState, world *domain.World)
	RenderExitTileActionFrame(screen *ebiten.Image, dir entity.Direction, index int, state TileActionState, world *domain.World)
	RenderExitTileActionFrameGroup(screen *ebiten.Image, dir entity.Direction, state TileActionState, world *domain.World)
	RenderPortalPlacementPreview(screen *ebiten.Image, center board.Position, gridID string, world *domain.World)
	NotifyHover(entityID string, dir entity.FlipDirection)
	DecayHoverStates(activeThisFrame map[string]bool)
	GetTileCenter(pos board.Position, grid *board.Grid) (float64, float64)
	StartButtonIconAnim(animType string, isValid bool, entity1ID, entity2ID string, targetButtonID actionbuttons.ButtonID, world *domain.World)
	IsButtonAnimating(buttonID int) bool
}

type Handler struct {
	world       *domain.World
	assocEngine *domain.AssocEngine
	renderer    Renderer

	selectedTile   *board.Position
	selectedGridID string

	portablePortalMode bool
	modalBlocked       bool // true quand une fenêtre modale bloque le plateau
	// Désactive le survol/decay du plateau en mode menu : l'écran titre gère
	// seul son inclinaison 3D (comme la tuile du tutoriel), sans être décimé
	// par DecayHoverStates à chaque frame via UpdatePointer().
	boardHoverEnabled bool

	OnTurnEnd             func()
	OnSpawnRandomCreature func(gridID string) // F9: Spawn une paire de créatures aléatoire
	OnClearBoard          func(gridID string)
	OnSwitchGrid          func(gridID string)
	OnRotateBoard         func(delta float64)                                  // Callback pour la rotation du plateau
	OnResetRotation       func()                                               // Callback pour réinitialiser la rotation
	OnExitToMenu          func()                                               // Callback pour retourner au menu
	OnToggleDetails       func()                                               // Callback pour afficher les détails
	OnToggleInvDetails    func()                                               // Callback pour afficher l'inventaire détaillé
	OnToggleAssetsDetails func()                                               // T: Callback pour afficher l'atlas des assets
	OnToggleHelp          func()                                               // H: Callback pour afficher l'aide
	OnFillInventory       func()                                               // Callback pour remplir l'inventaire (debug)
	OnRevealAll           func(gridID string)                                  // F5: Cheat - révéler tout
	OnHideAll             func(gridID string)                                  // F6: Cheat - cacher tout
	OnUnlockNavigation    func(gridID string)                                  // F7: Cheat - désceller sorties
	OnClearBlocked        func(gridID string)                                  // F8: Cheat - retirer état bloqué
	OnVictory             func()                                               // Callback déclenché lors de l'activation du portail final (zone de fin)
	OnEscape              func()                                               // Callback déclenché lors de l'extraction par le butin portail portable
	OnGameOver            func()                                               // Callback pour Game Over (Arcade)
	OnTriggerQuake        func(gridID string, clockwise bool, angle float32)   // Debug: déclencher l'effet séisme
	OnHoverButton         func(mana, health, sanity, riskHealth, riskMana int) // Feedback de coût/risque au survol
	OnLongPress           func(pos board.Position, gridID string)              // Appui long tactile (mode suppression)
	OnLongPressTooltip    func(x, y int)                                       // Appui long tactile : toggle infobulle (mode utilisation)
	OnLongPressTooltipEnd func()                                              // Relâchement après appui long : fermeture différée de l'infobulle
	IsDeleteMode          func() bool                                          // true si le mode suppression (X) est actif

	// Prévisualisation de grille (arrêt anticipé, commande idempotente)
	IsPreviewActive func() bool // true pendant la phase de prévisualisation
	HidePreview     func()      // Masque immédiatement les tuiles et rend le contrôle au tour

	// Gestionnaire réactif des boutons d'action
	actionButtons *actionbuttons.Manager

	// Tactile & Gestes
	touchStartTime             time.Time
	touchStartScreenX          int
	touchStartScreenY          int
	touchLastScreenX           int
	touchLastScreenY           int
	isDragging                 bool
	isLongPressFired           bool
	pressStartedOnDeleteButton bool // Isolation : l'appui a démarré sur le X de suppression
	hasPointerPosition         bool // Un appui valide a été suivi (evite les actions fantômes à (0,0))
	suppressGesture            bool // Ignore le geste en cours (fermeture d'une modale par clic hors fenêtre)

	// Détection d'une souris réellement active (vs curseur figé en émulation tactile)
	frameCount         int
	lastTouchFrame     int
	lastMouseMoveFrame int
	lastCursorX        int
	lastCursorY        int

	// Gestion du tour de jeu memory
	revealedEntities          []string // Entity IDs des tuiles révélées ce tour
	confirmedRevealedEntities []string // Entity IDs dont l'animation de reveal est terminée
	revealedGridIDs           []string // GridID associé à chaque tuile révélée (pour cross-zone)
	isProcessing              bool     // Évite les clics pendant l'animation / verrouille la grille quand 2 tuiles sont retournées
	footstepTrackIDs          []string // FIFO des empreintes de pas (max 2 visibles)
	navFootprintTrackIDs      []string // IDs des empreintes de navigation (arrivée/départ)
	isMovedThisTurn           bool     // true si le joueur a cliqué sur une tuile ce tour

	isTransitioning bool // Bloque les entrées pendant le changement de zone
	transitionTimer int  // Frames restantes pour le blocage
	// Indique qu'un Skip a été demandé et qu'on attend la fin des animations
	skipPending bool

	// Victory timer (V0.2 : Déclenché par le déploiement du portail portable)
	victoryTimer *domain.TurnTimer

	// Direction par laquelle le joueur est entré dans la zone actuelle
	entranceDir entity.Direction
}

func NewHandler(world *domain.World, assocEng *domain.AssocEngine) *Handler {
	h := &Handler{
		world:              world,
		assocEngine:        assocEng,
		boardHoverEnabled:  true,
		entranceDir:        -1,    // Aucune entrée par défaut
		lastTouchFrame:     -1000, // Aucun touch au démarrage
		lastMouseMoveFrame: -1000, // Aucun mouvement de souris au démarrage
		lastCursorX:        -1,
		lastCursorY:        -1,
	}

	// Bloque l'input pendant les animations (start/end)
	if world != nil && world.EventBus != nil {
		world.EventBus.SubscribeFunc(event.AnimationStarted, func(e event.Event) {
			h.isProcessing = true
		})
		world.EventBus.SubscribeFunc(event.AnimationEnded, func(e event.Event) {
			h.isProcessing = false
			// Si c'est une animation de flip, on confirme la révélation de l'entité
			if animType, ok := e.Payload["animation_type"].(string); ok && animType == "flip" {
				// On vérifie si l'entité est dans la liste des révélées
				for _, eid := range h.revealedEntities {
					if eid == e.SourceID {
						// On l'ajoute aux confirmées si pas déjà présente
						alreadyConfirmed := false
						for _, ceid := range h.confirmedRevealedEntities {
							if ceid == eid {
								alreadyConfirmed = true
								break
							}
						}
						if !alreadyConfirmed {
							h.confirmedRevealedEntities = append(h.confirmedRevealedEntities, eid)
						}
						break
					}
				}
			}

			// Si un skip était en attente, on reset le timer maintenant
			if h.skipPending {
				if h.world != nil && h.world.TurnTimer != nil {
					h.world.TurnTimer.Reset()
				}
				h.skipPending = false
			}
		})

		// NOUVEAU : Auto-skip forcé par l'Engine (Expiration du Timer)
		world.EventBus.SubscribeFunc(event.Type("turn_timer_expired"), func(e event.Event) {
			h.ResetTimerSkip()
		})

		// Restauration de la logique de scellage
		world.EventBus.SubscribeFunc(event.GridEntered, func(e event.Event) {
			gridID := e.Payload["grid_id"].(string)
			arrivalDir, ok := e.Payload["arrival_dir"].(entity.Direction)
			if !ok || arrivalDir < 0 {
				h.entranceDir = -1
				return
			}

			// L'entrée est la direction OPPOSÉE
			h.entranceDir = world.DreamPlane.OppositeDirection(arrivalDir)

			// Empreinte de navigation arrivée : orteils vers le plateau de jeu (côté intérieur)
			h.spawnNavFootprint(gridID, h.entranceDir, false)

			// Si la zone n'est pas "ouverte", on lance l'animation de scellage (Révélé -> Caché)
			if !world.IsNavigationOpen(gridID) {
				fmt.Printf("[NAVIGATION] Scellage de l'entrée %v...\n", h.entranceDir)
				h.triggerSealingAnimation(gridID, h.entranceDir, true)
			}
		})

		world.EventBus.SubscribeFunc(event.NavigationOpened, func(e event.Event) {
			gridID := e.Payload["grid_id"].(string)
			grid, _ := h.world.GetGrid(gridID)
			if grid == nil {
				return
			}

			// On déscelle les sorties qui sont dans un état "ouvert" (Matched ou Revealed)
			var openedDirs []string
			for d := entity.DirNorth; d <= entity.DirWest; d++ {
				states := grid.ExitsState[d]
				// Si une des tuiles de la sortie est déjà "active" (pas cachée et bloquée), on anime
				if states[0]&entity.Matched != 0 || states[0]&entity.Revealed != 0 {
					openedDirs = append(openedDirs, board.DirectionToName(d))
					h.triggerSealingAnimation(gridID, d, false)
				}
			}
			fmt.Printf("[NAVIGATION] Ouverture des plateaux sur %s : %v\n", gridID, openedDirs)
		})

		world.EventBus.SubscribeFunc(event.NavigationClosed, func(e event.Event) {
			gridID := e.Payload["grid_id"].(string)
			grid, _ := h.world.GetGrid(gridID)
			if grid == nil {
				return
			}

			// On scelle les sorties qui étaient "ouvertes"
			for d := entity.DirNorth; d <= entity.DirWest; d++ {
				states := grid.ExitsState[d]
				if states[0]&entity.Matched != 0 || states[0]&entity.Revealed != 0 {
					h.triggerSealingAnimation(gridID, d, true)
				}
			}
		})
	}
	return h
}

func (h *Handler) SetRenderer(r Renderer) {
	h.renderer = r
}

// SetBoardHoverEnabled active ou suspend le survol/decay du plateau piloté par
// le World. Désactivé en mode menu pour laisser l'écran titre gérer seul son
// inclinaison 3D (identique au tutoriel).
func (h *Handler) SetBoardHoverEnabled(enabled bool) {
	h.boardHoverEnabled = enabled
}

func (h *Handler) SetActionButtonsManager(m *actionbuttons.Manager) {
	h.actionButtons = m
}

// TrackPointerFrame met à jour le suivi souris/tactile ; appelé chaque frame
// dans tous les états de l'application (y compris le menu au premier lancement).
func (h *Handler) TrackPointerFrame() {
	h.frameCount++
	cx, cy := ebiten.CursorPosition()
	if cx >= 0 && cy >= 0 && (cx != h.lastCursorX || cy != h.lastCursorY) {
		h.lastCursorX, h.lastCursorY = cx, cy
		h.lastMouseMoveFrame = h.frameCount
	}
	if len(ebiten.TouchIDs()) > 0 || len(inpututil.AppendJustPressedTouchIDs(nil)) > 0 {
		h.lastTouchFrame = h.frameCount
	}
}

// HandleGlobalShortcuts traite les raccourcis valables sur tous les écrans
// (titre, profils, tutoriel, jeu).
func (h *Handler) HandleGlobalShortcuts() {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
}

// SuppressNextGesture neutralise le geste pointeur en cours jusqu'à son
// relâchement. Utilisé lorsqu'un clic hors fenêtre ferme une modale : le
// relâchement ne doit pas déclencher d'action sur le plateau situé derrière.
func (h *Handler) SuppressNextGesture() {
	h.suppressGesture = true
	h.pressStartedOnDeleteButton = false
	h.isDragging = false
	h.isLongPressFired = false
	h.hasPointerPosition = false
	h.ClearPointerStates()
}

func (h *Handler) pointerGestureSuppressed() bool {
	if !h.suppressGesture {
		return false
	}
	isDown := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || len(ebiten.TouchIDs()) > 0
	if isDown {
		return true
	}
	h.suppressGesture = false
	return true // on consomme encore cette frame de relâchement
}

// UpdatePointer traite uniquement les entrées pointeur (survol, appui long),
// sans raccourcis clavier ni double comptage de frame : TrackPointerFrame()
// est appelé une fois par Application.Update().
func (h *Handler) UpdatePointer() error {
	if h.pointerGestureSuppressed() {
		return nil
	}
	h.updateButtonHover()
	h.updateHover()
	return h.handleMouse()
}

func (h *Handler) Update() error {
	h.TrackPointerFrame()

	if h.isTransitioning {
		h.transitionTimer--
		if h.transitionTimer <= 0 {
			h.isTransitioning = false
		}
		return nil
	}

	// Mise à jour du victory timer
	if h.victoryTimer != nil && h.victoryTimer.Running {
		if h.victoryTimer.Update(1.0 / 60.0) {
			if h.OnEscape != nil {
				h.OnEscape()
			}
			h.victoryTimer = nil // Stop after trigger
		}
	}

	if !h.pointerGestureSuppressed() {
		// Feedback de coût au survol des boutons
		h.updateButtonHover()

		// Gestion du survol (Hover) pour les animations avancées
		h.updateHover()

		if err := h.handleMouse(); err != nil {
			return err
		}
	}
	h.handleKeyboard()
	return nil
}

func (h *Handler) GetInteractionPosition() (int, int) {
	tids := ebiten.TouchIDs()
	if len(tids) > 0 {
		return ebiten.TouchPosition(tids[0])
	}
	return ebiten.CursorPosition()
}

// GetReleasePosition retourne la position du doigt/souris à la frame du relâchement.
// Sur Ebiten, TouchIDs() est vide dès que le doigt est relevé : la position doit
// alors être lue via TouchPositionInPreviousTick (last position of a just-released
// touch), avant de replier sur la dernière position suivie du geste.
func (h *Handler) GetReleasePosition() (int, int) {
	cursorX, cursorY := ebiten.CursorPosition()
	return h.resolveReleasePosition(
		inpututil.AppendJustReleasedTouchIDs(nil),
		ebiten.TouchIDs(),
		cursorX, cursorY,
		inpututil.TouchPositionInPreviousTick,
		ebiten.TouchPosition,
	)
}

func validPointerPosition(x, y int) bool {
	return x >= 0 && y >= 0
}

// resolveReleasePosition est isolée de l'état global Ebiten pour être testable.
// Priorité : touch just-relâché > touch actif > dernière position du geste > curseur.
func (h *Handler) resolveReleasePosition(
	releasedIDs []ebiten.TouchID,
	activeIDs []ebiten.TouchID,
	cursorX, cursorY int,
	releasedPos func(ebiten.TouchID) (int, int),
	activePos func(ebiten.TouchID) (int, int),
) (int, int) {
	if len(releasedIDs) > 0 {
		if x, y := releasedPos(releasedIDs[0]); validPointerPosition(x, y) {
			return x, y
		}
	}
	if len(activeIDs) > 0 {
		if x, y := activePos(activeIDs[0]); validPointerPosition(x, y) {
			return x, y
		}
	}
	// Sur tactile, le curseur peut renvoyer (-1,-1) ou (0,0) périmé :
	// la position suivie pendant l'appui est la référence fiable.
	if h.hasPointerPosition && validPointerPosition(h.touchLastScreenX, h.touchLastScreenY) {
		return h.touchLastScreenX, h.touchLastScreenY
	}
	if validPointerPosition(cursorX, cursorY) {
		return cursorX, cursorY
	}
	return h.touchLastScreenX, h.touchLastScreenY
}

// HasMouseHover indique si une souris réelle est active (curseur valide,
// mouvement récent, aucun touch récent). En mode tactile, les infobulles ne
// doivent apparaître que sur appui long, jamais sur la position figée du curseur.
func (h *Handler) HasMouseHover() bool {
	cx, cy := ebiten.CursorPosition()
	return h.hoverAllowed(cx, cy, true)
}

// HasMouseHoverAllowStatic autorise une souris réelle même immobile (menu,
// infobulles de difficulté au premier lancement), tant qu'aucun touch récent
// n'est actif.
func (h *Handler) HasMouseHoverAllowStatic() bool {
	cx, cy := ebiten.CursorPosition()
	return h.hoverAllowed(cx, cy, false)
}

func (h *Handler) hoverAllowed(cursorX, cursorY int, requireMovement bool) bool {
	if cursorX < 0 || cursorY < 0 {
		return false
	}
	if h.frameCount-h.lastTouchFrame <= 30 { // ~0,5 s après le dernier touch
		return false
	}
	if !requireMovement {
		return true
	}
	return h.frameCount-h.lastMouseMoveFrame <= 180 // curseur mû dans les ~3 dernières secondes
}

// IsJustPressed vérifie si un clic ou un touch vient de commencer
func (h *Handler) IsJustPressed() bool {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	tids := inpututil.AppendJustPressedTouchIDs(nil)
	return len(tids) > 0
}

// IsJustReleased vérifie si un clic ou un touch vient d'être relâché
func (h *Handler) IsJustReleased() bool {
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		return true
	}
	rtids := inpututil.AppendJustReleasedTouchIDs(nil)
	return len(rtids) > 0
}

func (h *Handler) updateButtonHover() {
	if h.actionButtons == nil || h.OnHoverButton == nil {
		return
	}

	x, y := ebiten.CursorPosition()
	// SÉCURITÉ MOBILE : Pas de survol si la souris n'est pas détectée
	if x == -1 && y == -1 {
		h.actionButtons.SetHoveredButton(-1)
		return
	}

	states := h.actionButtons.ComputeStates()
	btnID, ok := h.actionButtons.HitTest(x, y, states)
	h.actionButtons.SetHoveredButton(btnID)

	if !ok {
		h.OnHoverButton(0, 0, 0, 0, 0)
		return
	}

	level := 0
	if len(h.revealedEntities) > 0 {
		if e1, ok := h.world.Entities.Get(entity.ID(h.revealedEntities[0])); ok {
			level = e1.GetCumulationLevel()
		}
	}
	effectiveID := h.actionButtons.EffectiveButtonID(btnID, states)
	mana, hp, sanity := actionbuttons.EstimateActionCost(effectiveID, len(h.revealedEntities), level)
	riskHealth, riskMana := 0, 0
	if len(h.revealedEntities) >= 2 && (effectiveID == actionbuttons.BtnMatch || effectiveID == actionbuttons.BtnMerge || effectiveID == actionbuttons.BtnSkip) {
		for _, id := range h.revealedEntities {
			if e, ok := h.world.Entities.Get(entity.ID(id)); ok {
				switch e.GetType() {
				case entity.TypeCreature:
					riskHealth += 5
				case entity.TypeResource:
					riskMana += 5
				}
			}
		}
	}
	h.OnHoverButton(mana, hp, sanity, riskHealth, riskMana)
}

// ClearPointerStates efface survol, inclinaison et coûts potentiels lorsque
// une fenêtre modale bloque les interactions avec l'écran de jeu.
func (h *Handler) ClearPointerStates() {
	if h.actionButtons != nil {
		h.actionButtons.SetHoveredButton(-1)
	}
	if h.renderer != nil {
		h.renderer.DecayHoverStates(make(map[string]bool))
	}
	if h.OnHoverButton != nil {
		h.OnHoverButton(0, 0, 0, 0, 0)
	}
}

func (h *Handler) updateHover() {
	if !h.boardHoverEnabled || h.renderer == nil || h.world == nil {
		return
	}

	activeThisFrame := make(map[string]bool)
	mx, my := h.GetInteractionPosition()

	// SÉCURITÉ MOBILE : Pas de survol si aucun doigt/souris n'est actif
	// Isolation du X : pas de tilt/survol d'un slot d'inventaire sous le bouton.
	if mx == -1 && my == -1 || ui.IsDeleteLootButtonAt(mx, my) {
		h.renderer.DecayHoverStates(activeThisFrame)
		return
	}

	pos, gridID, ok := h.renderer.ScreenToGrid(mx, my, h.world)

	if ok {
		hoverable := h.world.GetHoverableAt(gridID, pos)
		hoverAllowed := false
		if hoverable != nil {
			hoverAllowed = hoverable.IsHoverAllowed()
		}
		// Option B : pour les sorties (navigation), autoriser le survol dès que la navigation
		// est ouverte, même si l'état stocké de la tuile garde encore le flag Blocked.
		if !hoverAllowed && strings.HasPrefix(gridID, "exit_") {
			if h.world.IsNavigationOpen(h.world.CurrentGridID) {
				hoverAllowed = true
			}
		}
		if hoverAllowed {
			id := hoverable.GetHoverID()
			activeThisFrame[id] = true

			localX, localY, _, _ := h.renderer.ScreenToLocalTile(mx, my, h.world)
			tileSize := h.renderer.GetTileSize()
			// Pour les sorties ou l'inventaire, on utilise une taille fixe de 88 si nécessaire
			if gridID == board.InventoryGridID || strings.HasPrefix(gridID, "exit_") {
				tileSize = int(math.Round(ui.TileSize))
			}
			dir := entity.CalculateFlipDirection(tileSize, localX, localY)
			h.renderer.NotifyHover(id, dir)
		}
	}

	h.renderer.DecayHoverStates(activeThisFrame)
}

func (h *Handler) calculateExitFlipDirection(px, py float64, dir entity.Direction) entity.FlipDirection {
	// Détermine la direction de flip vers l'extérieur du plateau ou vers le curseur
	return entity.CalculateFlipDirection(int(88), int(math.Mod(px, 88)), int(math.Mod(py, 88)))
}

func (h *Handler) Draw(screen *ebiten.Image) {
	if h.renderer == nil {
		return
	}
	h.renderHighlights(screen)
}

// getEntityInfo retourne une description texte de l'entité pour la console
func (h *Handler) getEntityInfo(ent entity.Entity) string {
	if ent == nil {
		return "Vide"
	}
	switch e := ent.(type) {
	case *domain.Creature:
		return fmt.Sprintf("Créature:%s", e.Species)
	case *domain.Resource:
		return fmt.Sprintf("Ressource:%s", e.ResourceType)
	default:
		switch ent.GetType() {
		case entity.TypeTrap:
			return "Piège"
		case entity.TypeTrack:
			return "Trace"
		case entity.TypeStructure:
			return "Structure"
		case entity.TypeArtefact:
			return "Artefact"
		case entity.TypeLoot:
			return "Butin"
		default:
			return ent.GetType().String()
		}
	}
}

func (h *Handler) handleMouse() error {
	// 1. Détection du début (Appui)
	if h.IsJustPressed() {
		h.touchStartTime = time.Now()
		h.isLongPressFired = false
		h.isDragging = false
		h.touchStartScreenX, h.touchStartScreenY = h.GetInteractionPosition()
		h.touchLastScreenX, h.touchLastScreenY = h.touchStartScreenX, h.touchStartScreenY
		h.hasPointerPosition = validPointerPosition(h.touchStartScreenX, h.touchStartScreenY)
		// Le bouton X est traité à l'appui par HUD.HandleClick : isoler totalement
		// la suite du geste (drag, appui long, action au relâchement).
		h.pressStartedOnDeleteButton = ui.IsDeleteLootButtonAt(h.touchStartScreenX, h.touchStartScreenY)
		// Un tap très court peut être pressé ET relâché sur la même frame :
		// ne pas perdre le relâchement en retournant immédiatement.
		if h.IsJustReleased() {
			return h.handleRelease()
		}
		return nil
	}

	// 2. Pendant la pression (Drag, Long Press)
	isDown := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || len(ebiten.TouchIDs()) > 0
	if isDown {
		if h.pressStartedOnDeleteButton {
			return nil
		}
		currX, currY := h.GetInteractionPosition()

		// Si on est sur mobile et qu'on récupère (-1, -1) alors que c'est pressé,
		// on ignore cette frame pour éviter de casser les calculs
		if currX == -1 && currY == -1 {
			return nil
		}

		h.touchLastScreenX, h.touchLastScreenY = currX, currY
		h.hasPointerPosition = true

		// Détection du Drag
		dist := math.Hypot(float64(currX-h.touchStartScreenX), float64(currY-h.touchStartScreenY))
		if dist > 30.0 { // Augmenté à 30 pour la sensibilité mobile (éviter les faux drags lors des taps)
			h.isDragging = true
		}

		if h.isDragging {
			// Défilement de l'inventaire
			mx, my := h.GetInteractionPosition()
			_, gridID, ok := h.renderer.ScreenToGrid(mx, my, h.world)
			if ok && gridID == board.InventoryGridID {
				dy := float64(h.touchStartScreenY - currY)
				h.world.Player.Inventory.ScrollOffset += dy
				h.touchStartScreenY = currY // Update pour le prochain delta

				// Bornage du scroll
				inv := &h.world.Player.Inventory
				totalRows := float64((inv.MaxSize + ui.LootSlotsPerRow - 1) / ui.LootSlotsPerRow)
				rowH := ui.LootSlotSize + ui.LootSlotPadding
				totalHeight := totalRows * rowH
				viewportHeight := 331.0
				maxScroll := totalHeight - viewportHeight
				if maxScroll < 0 {
					maxScroll = 0
				}
				if inv.ScrollOffset < 0 {
					inv.ScrollOffset = 0
				}
				if inv.ScrollOffset > maxScroll {
					inv.ScrollOffset = maxScroll
				}
			}
		} else if !h.isLongPressFired {
			// Détection de l'appui long (500ms)
			if time.Since(h.touchStartTime) > 500*time.Millisecond {
				h.isLongPressFired = true
				h.handleLongPress()
			}
		}
		return nil
	}

	// 3. Relâchement (Action finale)
	if h.IsJustReleased() {
		return h.handleRelease()
	}

	return nil
}

// handleRelease exécute l'action finale au relâchement d'un appui (clic gauche ou tactile).
func (h *Handler) handleRelease() error {
	startedOnDelete := h.pressStartedOnDeleteButton
	hadPointer := h.hasPointerPosition
	h.pressStartedOnDeleteButton = false
	h.hasPointerPosition = false
	if startedOnDelete {
		// Action déjà consommée par le bouton X à l'appui.
		h.isDragging = false
		h.isLongPressFired = false
		return nil
	}
	// Un appui long a déclenché l'infobulle : programmer sa fermeture au relâchement.
	if h.isLongPressFired && h.OnLongPressTooltipEnd != nil {
		h.OnLongPressTooltipEnd()
	}
	// Autorise l'action si on n'est pas en drag OU si on est en mode portail portable (drag-to-deploy)
	if (!h.isDragging && !h.isLongPressFired) || h.portablePortalMode {
		execX, execY := h.GetReleasePosition()
		if !hadPointer && execX == 0 && execY == 0 {
			// Aucun geste suivi et curseur à l'origine : évite une action fantôme.
			return nil
		}
		return h.executePrimaryActionAt(execX, execY)
	}
	h.isDragging = false
	h.isLongPressFired = false
	return nil
}

func (h *Handler) handleLongPress() {
	x, y := h.GetInteractionPosition()
	h.handleLongPressAt(x, y)
}

func (h *Handler) handleLongPressAt(x, y int) {
	// Isolation complète du X : aucun appui long (infobulle ou suppression).
	if ui.IsDeleteLootButtonAt(x, y) {
		return
	}

	deleteMode := h.IsDeleteMode != nil && h.IsDeleteMode()
	if deleteMode {
		// Mode suppression : suppression directe de l'objet, sans infobulle.
		pos, gridID, ok := h.renderer.ScreenToGrid(x, y, h.world)
		if !ok || gridID != board.InventoryGridID || pos.X < 0 || pos.Y < 0 {
			return
		}
		if h.OnLongPress != nil {
			h.OnLongPress(pos, gridID)
		}
		return
	}

	// Mode utilisation : infobulle uniquement (pas de suppression).
	if h.OnLongPressTooltip != nil {
		h.OnLongPressTooltip(x, y)
	}
}

func (h *Handler) executePrimaryActionAt(x, y int) error {
	// SÉCURITÉ MOBILE : Si les coordonnées reçues suite au relâchement du doigt sont invalides
	if x == -1 && y == -1 {
		x = h.touchLastScreenX
		y = h.touchLastScreenY
	}

	// Priorité : gestion des clics sur les boutons d'action (même si isProcessing)
	if h.actionButtons != nil {
		states := h.actionButtons.ComputeStates()
		if btnID, ok := h.actionButtons.HitTest(x, y, states); ok {
			// Pendant la prévisualisation, tous les boutons affichent "Cacher"/"Hide" :
			// n'importe lequel interrompt la prévisualisation sans consommer le tour.
			if h.IsPreviewActive != nil && h.IsPreviewActive() {
				if h.HidePreview != nil {
					h.HidePreview()
				}
				return nil
			}
			h.handleActionButtonClick(h.actionButtons.EffectiveButtonID(btnID, states))
			return nil
		}
	}

	// Priorité : mode portail portable (même si isProcessing)
	if h.portablePortalMode {
		if pos, gridID, ok := h.renderer.ScreenToGrid(x, y, h.world); ok {
			if gridID != board.InventoryGridID {
				grid, _ := h.world.GetGrid(gridID)
				if grid != nil && h.isValidPortalPreviewPosition(grid, pos) {
					// Utilisation directe via UsePortablePortalCommand
					fmt.Println("[ACTION] Utilisation du portail portable")
					cmd := &usecase.UsePortablePortalCommand{World: h.world, GridID: gridID, Center: pos}
					if err := cmd.Execute(); err != nil {
						fmt.Printf("[ERROR] Impossible de déployer le portail portable : %v\n", err)
					} else {
						fmt.Println("[SUCCESS] Portail portable déployé. Démarrage du timer de victoire.")
						// NOTE: Le reset de HUD et du mode devra être géré ailleurs ou via un callback générique
						h.portablePortalMode = false
						h.StartVictoryTimer(5.0)
					}
					return nil
				}
			}
		}
	}

	if h.isProcessing {
		// EXCEPTION : On autorise le clic sur un portail déjà révélé pour la victoire
		// (sinon le verrouillage du mode memory bloque la fin de partie)
		if pos, gridID, ok := h.renderer.ScreenToGrid(x, y, h.world); ok {
			grid, _ := h.world.GetGrid(gridID)
			if grid != nil {
				if plot, err := grid.Get(pos); err == nil && len(plot.EntitiesID) > 0 {
					topID := plot.EntitiesID[len(plot.EntitiesID)-1]
					if ent, ok := h.world.Entities.Get(entity.ID(topID)); ok {
						if ent.GetState()&entity.Revealed != 0 {
							isFinish := ent.HasTag("finish_portal")
							isPortable := ent.HasTag("portable_portal")
							if isFinish || isPortable {
								// On traite le clic ici car il est bloqué plus bas
								h.handlePortalClick(ent, gridID, pos)
								return nil
							}
						}
					}
				}
			}
		}

		fmt.Println("[INPUT] Traitement en cours, veuillez patienter...")
		return nil
	}

	// Gestion des clics sur les sorties (navigation zone par zone)
	if dir, index, ok := h.checkExitClickFromCoords(x, y); ok {
		// Vérifie si la sortie existe
		if _, hasExit := h.world.DreamPlane.GetConnectedZone(h.world.CurrentGridID, dir); !hasExit {
			return nil
		}

		// Vérifie si la navigation est ouverte
		if !h.world.IsNavigationOpen(h.world.CurrentGridID) {
			fmt.Println("[NAVIGATION] Sortie scellée. Trouvez plus de paires !")
			return nil
		}

		grid, _ := h.world.GetGrid(h.world.CurrentGridID)

		// État actuel des tuiles de cette sortie
		states := grid.ExitsState[dir]
		currentState := states[index]

		// 1. Si la sortie est déjà appairée, on change de zone
		if currentState&entity.Matched != 0 {
			// Empreinte de navigation départ : orteils vers l'extérieur (sortie)
			h.spawnNavFootprint(h.world.CurrentGridID, dir, true)

			cmd := &usecase.SwitchZoneCommand{World: h.world, Direction: dir}
			if err := cmd.Execute(); err == nil {
				fmt.Printf("[NAVIGATION] Passage vers le %v -> %s\n", dir, h.world.CurrentGridID)
				h.ClearSelection()
				h.isTransitioning = true
				h.transitionTimer = 30
			}
			return nil
		}

		// 2. Sinon, on révèle la tuile si elle est cachée
		if currentState&entity.Hidden != 0 {
			px := float64(x) - ui.PlaymatX
			py := float64(y) - ui.PlaymatY

			// Détermine si c'est le premier clic sur cette paire (les 2 tuiles cachées)
			otherIndex := 1 - index
			otherState := states[otherIndex]
			bothHidden := currentState&entity.Hidden != 0 && otherState&entity.Hidden != 0

			if bothHidden {
				// --- RETOUR SIMULTANÉ : les 2 tuiles de la paire se retournent ensemble ---

				// Révèle les 2 moitiés en même temps
				states[0] = (states[0] & ^entity.Hidden) | entity.Revealed
				states[1] = (states[1] & ^entity.Hidden) | entity.Revealed
				grid.ExitsState[dir] = states

				// Publie 2 événements TileRevealed (un par tuile) pour déclencher
				// 2 animations de flip simultanées côté renderer
				dirName := "north"
				switch dir {
				case board.South:
					dirName = "south"
				case board.East:
					dirName = "east"
				case board.West:
					dirName = "west"
				}

				for i := 0; i < 2; i++ {
					tx := float64(x) - ui.PlaymatX
					ty := float64(y) - ui.PlaymatY
					if dir == entity.DirNorth || dir == entity.DirSouth {
						tx += float64(i) * ui.TileSize
					} else {
						ty += float64(i) * ui.TileSize
					}
					flipDirI := h.calculateExitFlipDirection(tx, ty, dir)
					h.world.EventBus.Publish(event.Event{
						Type:     event.TileRevealed,
						SourceID: "player",
						Payload: map[string]interface{}{
							"position":       entity.Position{},
							"entity_id":      fmt.Sprintf("exit_%s_%d", dirName, i),
							"grid_id":        h.world.CurrentGridID,
							"flip_direction": flipDirI,
							"reason":         "player_action",
						},
					})
				}

				fmt.Printf("[NAVIGATION] Paire de sortie %v révélée en retour simultané\n", dir)

				// Empreinte de navigation départ (orteils vers l'extérieur)
				h.spawnNavFootprint(h.world.CurrentGridID, dir, true)

				// Vérification immédiate de l'association (la paire est toujours valide)
				m1 := &exitMatchable{id: fmt.Sprintf("exit_%s_0", dirName)}
				m2 := &exitMatchable{id: fmt.Sprintf("exit_%s_1", dirName)}

				result, err := h.assocEngine.TryAssociate(m1, m2)
				if err == nil && result.Success {
					states[0] |= entity.Matched
					states[1] |= entity.Matched
					grid.ExitsState[dir] = states
					fmt.Printf("[NAVIGATION] %s (Moteur Domaine - retour simultané)\n", result.Message)
				}

				// Bloque les clics pendant les animations de flip
				h.isProcessing = true
			} else {
				// --- Un seul côté est déjà révélé, on révèle l'autre ---
				flipDir := h.calculateExitFlipDirection(px, py, dir)

				// Révèle la tuile cliquée
				states[index] = (currentState & ^entity.Hidden) | entity.Revealed
				fmt.Printf("[NAVIGATION] Tuile de sortie %v #%d révélée\n", dir, index)
				grid.ExitsState[dir] = states

				// Publie l'événement pour l'animation
				h.world.EventBus.Publish(event.Event{
					Type:     event.TileRevealed,
					SourceID: "player",
					Payload: map[string]interface{}{
						"position":       entity.Position{},
						"entity_id":      fmt.Sprintf("exit_%s_%d", board.DirectionToName(dir), index),
						"grid_id":        h.world.CurrentGridID,
						"flip_direction": flipDir,
						"reason":         "player_action",
					},
				})

				// Empreinte de navigation départ : orteils vers l'extérieur (sortie),
				// visible pendant que le joueur manipule les tuiles de navigation.
				h.spawnNavFootprint(h.world.CurrentGridID, dir, true)

				// 3. Vérification de l'association via le DOMAINE
				if otherState&entity.Revealed != 0 {
					dirName := "north"
					switch dir {
					case board.South:
						dirName = "south"
					case board.East:
						dirName = "east"
					case board.West:
						dirName = "west"
					}

					// On crée des wrappers Matchable pour le moteur d'association
					m1 := &exitMatchable{id: fmt.Sprintf("exit_%s_%d", dirName, index)}
					m2 := &exitMatchable{id: fmt.Sprintf("exit_%s_%d", dirName, otherIndex)}

					result, err := h.assocEngine.TryAssociate(m1, m2)
					if err == nil && result.Success {
						states[0] |= entity.Matched
						states[1] |= entity.Matched
						grid.ExitsState[dir] = states
						fmt.Printf("[NAVIGATION] %s (Moteur Domaine)\n", result.Message)
					}
				}

				// Bloque les clics pendant l'animation de flip
				h.isProcessing = true
			}
		}
		return nil
	}

	pos, gridID, ok := h.renderer.ScreenToGrid(x, y, h.world)
	if !ok {
		return nil
	}

	grid, _ := h.world.GetGrid(gridID)
	plot, err := grid.Get(pos)
	if err != nil || len(plot.EntitiesID) == 0 {
		return nil
	}

	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	ent, hasEntity := h.world.Entities.Get(entity.ID(topID))
	if !hasEntity {
		return nil
	}

	state := ent.GetState()
	if state&entity.Hidden != 0 {
		// Zone de fin : un obélisque déjà basculé dans la séquence ne peut pas être révélé à nouveau
		if h.world.DreamPlane != nil && gridID == h.world.DreamPlane.EndZoneID {
			if ent.GetType() == entity.TypeStructure && ent.HasTag("obelisk") {
				for _, step := range h.world.ObeliskSequence {
					if step.Position == pos {
						// Si les 4 obélisques sont basculés, le clic déclenche la validation de la séquence
						if h.world.ObeliskFlipCount >= 4 {
							success, cost, xpReward := h.world.VerifyObeliskSequence()
							// Reset de la séquence pour une nouvelle tentative
							h.world.ObeliskSequence = make([]domain.StructureSequenceStep, 0)
							h.world.ObeliskFlipCount = 0
							if success {
								fmt.Printf("[OBELISK] ✅ Validation réussie ! +%d XP\n", xpReward)
								if h.OnVictory != nil {
									// Pas de victoire directe, juste un message de succès
								}
							} else {
								fmt.Printf("[OBELISK] ❌ Validation échouée. Coût : %d mana. Nouvelle tentative possible.\n", cost)
							}
							return nil
						}
						fmt.Println("[OBELISK] Cet obélisque a déjà été basculé dans la séquence.")
						return nil
					}
				}
				// Empêcher les obélisques de la zone de fin d'entrer dans revealedEntities
				// (pas de confirmation Match/Merge pour les structures)
				return nil
			}
		}

		// Vérifie si on a déjà révélé 2 tuiles ce tour
		if len(h.revealedEntities) >= 2 {
			fmt.Println("[INPUT] Déjà 2 tuiles révélées ce tour. Veuillez attendre la fin du traitement.")
			return nil
		}

		// Ne permet pas de révéler une tuile bloquée
		if state&entity.Blocked != 0 {
			fmt.Println("[INPUT] Cette tuile est scellée ou bloquée.")
			return nil
		}

		// Calcule la direction de flip basée sur la position du clic dans la tuile
		flipDir := h.calculateFlipDirectionAt(x, y, gridID)

		cmd := &usecase.RevealTileCommand{
			World:         h.world,
			GridID:        gridID,
			Position:      pos,
			FlipDirection: flipDir,
		}
		if err := cmd.Execute(); err == nil {
			h.isMovedThisTurn = true
			// Relecture après mouvement des créatures (shadowstalker swap)
			newPlot, _ := grid.Get(pos)
			entityID := topID
			if len(newPlot.EntitiesID) > 0 {
				entityID = newPlot.EntitiesID[len(newPlot.EntitiesID)-1]
			}
			fmt.Printf("[INPUT] Clic en %v sur %s. Position logique du joueur : %v\n", pos, gridID, h.world.GetPlayerPosition())
			info := h.getEntityInfo(ent)
			num := len(h.revealedEntities) + 1
			fmt.Printf("[SÉLECTION] Choix #%d : Tuile révélée en %v sur %s -> %s\n", num, pos, gridID, info)
			h.revealedEntities = append(h.revealedEntities, entityID)
			h.revealedGridIDs = append(h.revealedGridIDs, gridID)
			// Action volontaire : reset du compte à rebours temps réel
			if h.world.TurnTimer != nil {
				h.world.TurnTimer.Reset()
			}

			// Crée une empreinte de pas sur le bord extérieur de la tuile
			h.spawnFootstepTrack(x, y, pos, gridID)
		}

		// On met à jour le gridID pour la résolution du match
		h.selectedGridID = gridID

		// On sélectionne la tuile pour le match
		h.selectedTile = &pos

		// Si on a révélé 2 tuiles, verrouille la grille et active les boutons Match/Skip
		if len(h.revealedEntities) == 2 {
			h.isProcessing = true
			fmt.Println("[MATCH] 2 tuiles révélées. Grille verrouillée. Choisissez Match ou Skip.")
		}

	} else if state&entity.Revealed != 0 {
		// On délègue à une méthode dédiée pour gérer la victoire et les logs
		if h.handlePortalClick(ent, gridID, pos) {
			return nil
		}

		if ent.GetType() == entity.TypeTrap {
			// Si c'est le seul révélé, on peut le retirer (compte comme un match)
			if len(h.revealedEntities) == 1 && h.revealedEntities[0] == string(ent.GetID()) {
				h.discardRevealedTrap(gridID, pos)
				return nil
			}

			// Sinon (0 révélés ou 2+ déjà révélés) : on ne fait rien sur un piège déjà révélé
			return nil
		}

		// Zone de fin : basculement des obélisques pour tenter de reproduire la séquence des dolmens
		if h.world.DreamPlane != nil && gridID == h.world.DreamPlane.EndZoneID {
			if ent.GetType() == entity.TypeStructure && ent.HasTag("obelisk") {
				// Vérifier que cet obélisque n'a pas déjà été basculé
				alreadyFlipped := false
				for _, step := range h.world.ObeliskSequence {
					if step.Position == pos {
						alreadyFlipped = true
						break
					}
				}
				if !alreadyFlipped {
					// Calculer la direction de flip basée sur la position du clic
					flipDir := h.calculateFlipDirectionAt(x, y, gridID)
					_, _ = h.world.FlipTile(gridID, pos, flipDir, "obelisk_sequence")
					// Enregistrer l'étape dans la séquence du joueur
					h.world.ObeliskSequence = append(h.world.ObeliskSequence, domain.StructureSequenceStep{
						Position: pos,
						FlipDir:  flipDir,
					})
					h.world.ObeliskFlipCount++
					fmt.Printf("[OBELISK] Obélisque basculé en %v (sens %s) - %d/4\n", pos, flipDir, h.world.ObeliskFlipCount)

					// Réinitialiser le timer
					if h.world.TurnTimer != nil {
						h.world.TurnTimer.Reset()
					}

					// Si les 4 obélisques sont basculés, annoncer le coût de validation
					if h.world.ObeliskFlipCount >= 4 {
						cost := 20 + h.world.ObeliskAttemptCount*10
						fmt.Printf("[OBELISK] 4 obélisques basculés. Coût de validation : %d mana\n", cost)
					}
					return nil
				}
			}
		}

		if h.selectedTile != nil && h.selectedGridID == gridID && *h.selectedTile == pos {
			// Déjà sélectionnée : on ne fait rien (le clic gauche ne peut pas désélectionner)
			info := h.getEntityInfo(ent)
			fmt.Printf("[SÉLECTION] Tuile en %v déjà sélectionnée : %s\n", pos, info)
		} else {
			info := h.getEntityInfo(ent)
			fmt.Printf("[SÉLECTION] Tuile en %v sur %s sélectionnée : %s\n", pos, gridID, info)
			h.selectedTile = &pos
			h.selectedGridID = gridID

			// Réinitialise le timer si on clique sur une structure révélée
			// (Dolmen, Obélisque, Portail)
			if ent.GetType() == entity.TypeStructure && h.world.TurnTimer != nil {
				fmt.Println("[ACTION] Structure activée : Timer réinitialisé")
				h.world.TurnTimer.Reset()
			}
		}
	}
	return nil
}

func (h *Handler) checkExitClickFromCoords(x, y int) (entity.Direction, int, bool) {
	// Coordonnées relatives au Playmat
	px := float64(x) - ui.PlaymatX
	py := float64(y) - ui.PlaymatY

	return h.checkExitClick(px, py)
}

func (h *Handler) calculateFlipDirectionAt(x, y int, gridID string) domain.FlipDirection {
	if h.renderer == nil {
		return usecase.DefaultFlipDirection
	}

	// Récupère la position locale du clic dans la tuile
	localX, localY, gID, ok := h.renderer.ScreenToLocalTile(x, y, h.world)
	if !ok || gID != gridID {
		return usecase.DefaultFlipDirection
	}

	tileSize := h.renderer.GetTileSize()
	return entity.CalculateFlipDirection(tileSize, localX, localY)
}

// handleActionButtonClick traite les clics sur les boutons d'action du Playmat.
func (h *Handler) handleActionButtonClick(btnID actionbuttons.ButtonID) {
	// Mode proposition séquence obélisque (zone de fin) : les boutons deviennent Cast/Abort
	if h.world.IsObeliskProposalActive() {
		switch btnID {
		case actionbuttons.BtnMatch, actionbuttons.BtnMerge:
			// Cast : valider la séquence des obélisques
			success, cost, xpReward := h.world.VerifyObeliskSequence()
			// Réinitialiser la séquence après tentative (succès ou échec)
			h.world.ObeliskSequence = make([]domain.StructureSequenceStep, 0)
			h.world.ObeliskFlipCount = 0
			if success {
				fmt.Printf("[OBELISK] ✅ Proposition réussie ! +%d XP\n", xpReward)
			} else {
				fmt.Printf("[OBELISK] ❌ Proposition échouée. Coût : %d mana\n", cost)
			}
			h.ClearSelection()
			h.isProcessing = false
			return
		case actionbuttons.BtnSkip, actionbuttons.BtnEndTurn:
			// Abort : annuler la tentative et réinitialiser la séquence
			fmt.Println("[OBELISK] Proposition annulée par le joueur.")
			h.world.ObeliskSequence = make([]domain.StructureSequenceStep, 0)
			h.world.ObeliskFlipCount = 0
			h.ClearSelection()
			h.isProcessing = false
			return
		}
	}

	switch btnID {
	case actionbuttons.BtnMatch:
		fmt.Println("[ACTION] Bouton Match activé")
		// V0.3 : Si c'est un match de portail, on déclenche la victoire direct
		if h.IsPortalMatch() {
			if h.OnVictory != nil {
				h.OnVictory()
			}
			h.revealedEntities = nil
			h.confirmedRevealedEntities = nil
			h.revealedGridIDs = nil
			h.isProcessing = false
			h.ClearSelection()
			return
		}
		h.processMatchAttempt()
		if h.world.TurnTimer != nil {
			h.world.TurnTimer.Reset()
		}
	case actionbuttons.BtnSkip:
		fmt.Println("[ACTION] Bouton Skip activé")
		h.skipPending = true
		h.isProcessing = true
		h.processSkip(actionbuttons.BtnSkip)
		// Si aucune animation n'est lancée immédiatement, on reset tout de suite
		if h.world.TurnTimer != nil {
			if len(h.world.Components.QueryByComponent("moving_animation")) == 0 {
				h.world.TurnTimer.Reset()
				h.skipPending = false
				h.isProcessing = false
			}
		}
	case actionbuttons.BtnEndTurn:
		fmt.Println("[ACTION] Bouton End Turn activé")
		// Si le portail portable est déployé, ce bouton déclenche l'extraction (fuite)
		if h.victoryTimer != nil && h.victoryTimer.Running {
			if h.OnEscape != nil {
				h.OnEscape()
			}
			h.victoryTimer = nil
			return
		}

		// V0.3 : Si c'est un STAY sur portail
		if h.IsPortalMatch() {
			h.skipPending = true
			h.isProcessing = true
			h.processSkip(actionbuttons.BtnEndTurn)
			return
		}

		h.skipPending = true
		h.isProcessing = true
		h.processSkip(actionbuttons.BtnEndTurn)

		// Si aucune animation n'est lancée immédiatement, on reset tout de suite
		if h.world.TurnTimer != nil {
			if len(h.world.Components.QueryByComponent("moving_animation")) == 0 {
				h.world.TurnTimer.Reset()
				h.skipPending = false
				h.isProcessing = false
			}
		}
	case actionbuttons.BtnMerge:
		fmt.Println("[ACTION] Bouton Merge activé")
		// V0.3 : Si c'est un match de portail, on déclenche la victoire direct
		if h.IsPortalMatch() {
			if h.OnVictory != nil {
				h.OnVictory()
			}
			h.revealedEntities = nil
			h.confirmedRevealedEntities = nil
			h.revealedGridIDs = nil
			h.isProcessing = false
			h.ClearSelection()
			return
		}
		h.processMergeAttempt()
		if h.world.TurnTimer != nil {
			h.world.TurnTimer.Reset()
		}
	case actionbuttons.BtnTakeOff:
		// RETIRER / TAKE OFF : retrait du piège isolé (3 mana + 1 sanité).
		if len(h.revealedEntities) != 1 || len(h.revealedGridIDs) != 1 {
			return
		}
		ent, ok := h.world.Entities.Get(entity.ID(h.revealedEntities[0]))
		if !ok || ent.GetType() != entity.TypeTrap {
			return
		}
		h.discardRevealedTrap(h.revealedGridIDs[0], ent.GetPosition())
	}
}

// discardRevealedTrap applique DiscardTrapCommand (3 mana + 1 sanité) puis
// clôt le tour, que l'action vienne du bouton RETIRER / TAKE OFF ou du second
// clic sur la tuile piège révélée.
func (h *Handler) discardRevealedTrap(gridID string, pos board.Position) {
	fmt.Printf("[ACTION] Retrait du piège en %v (Compte comme un match)\n", pos)
	cmd := &usecase.DiscardTrapCommand{
		World:    h.world,
		GridID:   gridID,
		Position: pos,
		OnSuccess: func() {
			h.revealedEntities = nil
			h.confirmedRevealedEntities = nil
			h.revealedGridIDs = nil
			h.isProcessing = false
			h.ClearSelection()
			h.endTurn()
		},
	}
	if err := cmd.Execute(); err != nil {
		fmt.Printf("[ACTION] Erreur retrait piège : %v\n", err)
	}
}

// endTurn synchronise l'état du joueur sur le plateau puis termine le tour.
// Si le joueur n'a retourné aucune tuile ce tour, sa position sur le plateau de jeu
// redevient indéterminée (nil) : il est présent sur le tapis mais sans position de jeu forcée.
func (h *Handler) endTurn() {
	h.closeTurn(true)
	if h.world.IsArcade {
		h.finishArcadeTurn(h.world.CurrentGridID)
	}
}

// closeTurn termine la partie "UI/état" d'un tour. Le paramètre notify permet
// de différer Engine.Update : en Arcade, il faut d'abord clore l'ancien tour,
// puis spawn les nouvelles paires (qui démarrent leur propre prévisualisation),
// et seulement ensuite notifier le moteur. Sinon endTurn annulerait le preview
// tout juste créé et le refill automatique pourrait se déclencher à vide.
func (h *Handler) closeTurn(notify bool) {
	// Un tour qui se termine clôt toute prévisualisation en cours : sinon les
	// boutons continueraient d'afficher "Cacher" alors que tout est masqué.
	if h.HidePreview != nil {
		h.HidePreview()
	}
	h.hideAllTilesInGrid()
	h.world.SetPlayerOnBoard(h.isMovedThisTurn)
	if !h.isMovedThisTurn {
		h.world.ClearPlayerPosition()
	}
	// Nettoie les empreintes du tour précédent non remplacées ; garde les fraîches de ce tour.
	h.ClearFootsteps()
	if notify && h.OnTurnEnd != nil {
		h.OnTurnEnd()
	}
	h.isMovedThisTurn = false
}

// finishArcadeTurn applique la sécurité de faisabilité des paires en Arcade :
// aucune nouvelle tuile n'apparaît tant qu'une paire légale (match ou fusion,
// pièges exclus) reste jouable ; dès qu'il n'y en a plus, un lot de paires est
// généré (avec résolution prioritaire des survivants cumulés orphelins).
// Si le plateau reste sans paire jouable après ce lot, la partie est terminée.
func (h *Handler) finishArcadeTurn(gridID string) {
	// En Arcade, sans mana le joueur ne peut plus former de paire (Match = 1 mana).
	if h.world.IsArcade && h.world.Player.Stats.Mana <= 0 {
		fmt.Println("[ARCADE] Mana épuisé - Game Over")
		if h.OnGameOver != nil {
			h.OnGameOver()
		}
		return
	}
	if h.world.HasValidPair(gridID) {
		return
	}
	h.world.SpawnPairs(gridID, h.world.SpawnLevel)
	if !h.world.HasValidPair(gridID) {
		fmt.Println("[ARCADE] Plus de paire possible après traitement - Game Over")
		if h.OnGameOver != nil {
			h.OnGameOver()
		}
	}
}

// processSkip recache les tuiles révélées et termine le tour.
// skipButtonID identifie le bouton à animer (SKIP ou END TURN).
func (h *Handler) processSkip(skipButtonID actionbuttons.ButtonID) {
	// Animation d'éjection des silhouettes — uniquement si pas déjà déclenchée
	if !h.renderer.IsButtonAnimating(1) && !h.renderer.IsButtonAnimating(2) {
		if len(h.revealedEntities) >= 2 {
			h.renderer.StartButtonIconAnim("eject", false, h.revealedEntities[0], h.revealedEntities[1], skipButtonID, h.world)
		} else if len(h.revealedEntities) == 1 {
			h.renderer.StartButtonIconAnim("eject", false, h.revealedEntities[0], "", skipButtonID, h.world)
		}
	}

	// Si rien à cacher, on termine le tour directement
	if len(h.revealedEntities) == 0 {
		h.endTurn()
		return
	}

	// --- NOUVEAU : Logique de Skip (Pénalité si Match Valide manqué) ---
	if len(h.revealedEntities) == 2 {
		e1, _ := h.world.Entities.Get(entity.ID(h.revealedEntities[0]))
		e2, _ := h.world.Entities.Get(entity.ID(h.revealedEntities[1]))

		if e1 != nil && e2 != nil {
			// On vérifie si c'était un match valide
			isMatch := false
			res1, isRes1 := e1.(*domain.Resource)
			res2, isRes2 := e2.(*domain.Resource)
			cre1, isCre1 := e1.(*domain.Creature)
			cre2, isCre2 := e2.(*domain.Creature)

			if isRes1 && isRes2 {
				res, err := h.assocEngine.TryAssociate(res1, res2)
				if err == nil && res.Success {
					isMatch = true
				}
			} else if isCre1 && isCre2 && cre1.Species == cre2.Species {
				isMatch = true
			}

			if isMatch {
				creatureCount := 0
				if isCre1 {
					creatureCount++
				}
				if isCre2 {
					creatureCount++
				}

				resourceCount := 0
				if isRes1 {
					resourceCount++
				}
				if isRes2 {
					resourceCount++
				}

				if creatureCount > 0 {
					fmt.Printf("[DEBUG] SKIP d'une paire valide contenant des créatures (%s, %s)\n", h.getEntityInfo(e1), h.getEntityInfo(e2))
					damage := creatureCount * 5
					fmt.Printf("[COMBAT] Skip d'un match VALIDE avec %d créature(s) ! Dégâts : %d\n", creatureCount, damage)
					h.world.Player.TakeDamage(damage, "creature_fail")

					h.world.EventBus.Publish(event.NewPlayerDamagedEvent(
						"system",
						damage,
						"creature_fail",
						"skipped_valid_match",
					))
				}

				if resourceCount > 0 {
					manaLoss := resourceCount * 5
					fmt.Printf("[ALCHIMIE] Skip d'un match VALIDE avec %d ressource(s) ! Mana : -%d\n", resourceCount, manaLoss)
					h.world.Player.ConsumeMana(manaLoss)

					h.world.EventBus.Publish(event.NewPlayerDamagedEvent(
						"system",
						manaLoss,
						"resource_fail",
						"skipped_valid_match",
					))
				}
			}
		}
	}

	// On termine le tour (hideAllTilesInGrid est appelé dans endTurn)
	h.ClearSelection()

	h.endTurn()
}

// hideRevealedTiles remet l'état Hidden sur toutes les tuiles de revealedEntities (toute la pile).
func (h *Handler) hideRevealedTiles() {
	for i, eid := range h.revealedEntities {
		ent, ok := h.world.Entities.Get(entity.ID(eid))
		if !ok {
			continue
		}
		pos := ent.GetPosition()
		gridID := h.revealedGridIDs[i]
		if gridID == "" {
			gridID = h.world.CurrentGridID
		}
		grid, ok := h.world.GetGrid(gridID)
		if !ok {
			continue
		}

		plot, err := grid.Get(pos)
		if err != nil || len(plot.EntitiesID) == 0 {
			continue
		}

		// On cache TOUTE la pile d'entités sur cette parcelle
		for _, id := range plot.EntitiesID {
			if ent, ok := h.world.Entities.Get(entity.ID(id)); ok {
				state := ent.GetState()
				// Ne jamais cacher les structures dolmen et obelisk (gérées par la séquence
				// ou par le joueur dans la zone de fin).
				if ent.GetType() == entity.TypeStructure && (ent.HasTag("dolmen") || ent.HasTag("obelisk")) {
					continue
				}
				if state&entity.Revealed != 0 && state&entity.Blocked == 0 {
					// On ne flip réellement (animation) que l'entité au sommet pour éviter le chaos visuel,
					// mais on change l'état logique de toutes les entités de la pile.
					topID := plot.EntitiesID[len(plot.EntitiesID)-1]

					if id == topID {
						_, _ = h.world.FlipTile(gridID, pos, plot.Tilt.ToFlipDirection(), "system_hide")
					} else {
						ent.SetState(entity.Hidden)
					}
				}
			}
		}
	}
	h.revealedEntities = nil
	h.confirmedRevealedEntities = nil
	h.revealedGridIDs = nil
}

// hideAllTilesInGrid parcourt toute la grille et passe TOUTES les entités de TOUTES les piles en état Hidden.
func (h *Handler) hideAllTilesInGrid() {
	// 1. D'abord on cache spécifiquement les tuiles sélectionnées (peut traverser plusieurs grilles)
	h.hideRevealedTiles()

	// 2. Puis on cache le reste de la grille actuelle (comportement de sécurité standard)
	gridID := h.world.CurrentGridID
	grid, ok := h.world.GetGrid(gridID)
	if !ok {
		return
	}

	for _, plot := range grid.Plots {
		if len(plot.EntitiesID) == 0 {
			continue
		}

		topID := plot.EntitiesID[len(plot.EntitiesID)-1]

		for _, id := range plot.EntitiesID {
			if ent, ok := h.world.Entities.Get(entity.ID(id)); ok {
				state := ent.GetState()
				// Ne jamais cacher les structures dolmen et obelisk.
				if ent.GetType() == entity.TypeStructure && (ent.HasTag("dolmen") || ent.HasTag("obelisk")) {
					continue
				}
				if state&entity.Revealed != 0 && state&entity.Blocked == 0 {
					flipDir := plot.Tilt.ToFlipDirection()

					if id == topID {
						_, _ = h.world.FlipTile(gridID, plot.Position, flipDir, "system_hide")
					} else {
						ent.SetState(entity.Hidden)
					}
				}
			}
		}
	}
}

// processMergeAttempt tente de fusionner les 2 tuiles révélées
func (h *Handler) processMergeAttempt() {
	if !h.world.IsMergeUnlocked() {
		fmt.Println("[MERGE] Fusion verrouillée (3 victoires Aventure requises)")
		h.isProcessing = false
		return
	}
	if len(h.revealedEntities) != 2 {
		h.isProcessing = false
		return
	}

	gridID := h.selectedGridID
	if gridID == "" {
		gridID = h.world.CurrentGridID
	}

	e1, _ := h.world.Entities.Get(entity.ID(h.revealedEntities[0]))
	e2, _ := h.world.Entities.Get(entity.ID(h.revealedEntities[1]))
	if e1 == nil || e2 == nil {
		h.revealedEntities = nil
		h.confirmedRevealedEntities = nil
		h.revealedGridIDs = nil
		h.isProcessing = false
		return
	}
	pos1 := e1.GetPosition()
	pos2 := e2.GetPosition()

	// Pré-calcul du résultat pour l'animation d'icônes
	result, errAssoc := h.assocEngine.TryAssociate(e1, e2)
	isValid := (errAssoc == nil && result.Success)
	h.renderer.StartButtonIconAnim("merge", isValid, h.revealedEntities[0], h.revealedEntities[1], actionbuttons.BtnMerge, h.world)

	cmd := &usecase.MergeTilesCommand{
		World:     h.world,
		AssocEng:  h.assocEngine,
		GridID:    gridID,
		Pos1:      pos1,
		Pos2:      pos2,
		EntityID1: h.revealedEntities[0],
		EntityID2: h.revealedEntities[1],
		OnSuccess: func() {
			fmt.Printf("[MERGE] ✅ Succès !\n")
			h.revealedEntities = nil
			h.confirmedRevealedEntities = nil
			h.revealedGridIDs = nil
			h.isProcessing = false
			h.ClearSelection()
			// Clôt l'ancien tour avant le spawn : le preview des nouvelles tuiles
			// ne doit pas être annulé par endTurn().
			h.closeTurn(false)
			if h.world.IsArcade {
				h.finishArcadeTurn(gridID)
			}
			if h.OnTurnEnd != nil {
				h.OnTurnEnd()
			}
		},
		OnFailure: func() {
			fmt.Printf("[MERGE] ❌ Échec !\n")
			h.revealedEntities = nil
			h.confirmedRevealedEntities = nil
			h.revealedGridIDs = nil
			h.isProcessing = false
			h.ClearSelection()
			h.endTurn()
		},
	}

	if err := cmd.Execute(); err != nil {
		fmt.Printf("[MERGE] %v\n", err)
		h.revealedEntities = nil
		h.confirmedRevealedEntities = nil
		h.revealedGridIDs = nil
		h.isProcessing = false
	}
}

// processMatchAttempt tente d'associer les 2 tuiles révélées
func (h *Handler) processMatchAttempt() {
	if len(h.revealedEntities) != 2 {
		h.isProcessing = false
		return
	}

	// Résoudre les positions depuis les entity IDs
	e1, _ := h.world.Entities.Get(entity.ID(h.revealedEntities[0]))
	e2, _ := h.world.Entities.Get(entity.ID(h.revealedEntities[1]))
	if e1 == nil || e2 == nil {
		h.revealedEntities = nil
		h.confirmedRevealedEntities = nil
		h.revealedGridIDs = nil
		h.isProcessing = false
		return
	}
	pos1 := e1.GetPosition()
	pos2 := e2.GetPosition()

	// Grid IDs par tuile (supporte le cross-zone matching)
	gridID1 := h.revealedGridIDs[0]
	gridID2 := h.revealedGridIDs[1]
	if gridID1 == "" {
		gridID1 = h.world.CurrentGridID
	}
	if gridID2 == "" {
		gridID2 = h.world.CurrentGridID
	}

	// CAS VICTOIRE PAR MATCH : Tout duo de portails révélés (Même grille)
	isP1Portal := e1.HasTag("finish_portal") || e1.HasTag("portable_portal")
	isP2Portal := e2.HasTag("finish_portal") || e2.HasTag("portable_portal")

	if isP1Portal && isP2Portal {
		fmt.Println("[MATCH] ✅ La paire de portails est réunie ! VICTOIRE.")
		if h.OnVictory != nil {
			h.OnVictory()
		}
		h.revealedEntities = nil
		h.confirmedRevealedEntities = nil
		h.revealedGridIDs = nil
		h.isProcessing = false
		h.ClearSelection()
		return
	}

	fmt.Printf("[MATCH] Comparaison de la paire : %s vs %s\n", h.getEntityInfo(e1), h.getEntityInfo(e2))

	// Pré-calcul du résultat pour l'animation d'icônes
	result, errAssoc := h.assocEngine.TryAssociate(e1, e2)
	isValid := (errAssoc == nil && result.Success)
	h.renderer.StartButtonIconAnim("match", isValid, h.revealedEntities[0], h.revealedEntities[1], actionbuttons.BtnMatch, h.world)

	cmd := &usecase.MatchTilesCommand{
		World:     h.world,
		AssocEng:  h.assocEngine,
		GridID:    gridID1,
		GridID2:   gridID2,
		Pos1:      pos1,
		Pos2:      pos2,
		EntityID1: h.revealedEntities[0],
		EntityID2: h.revealedEntities[1],
		OnSuccess: func() {
			fmt.Printf("[MATCH] ✅ Succès ! Paire de %s trouvée.\n", h.getEntityInfo(e1))
			h.revealedEntities = nil
			h.confirmedRevealedEntities = nil
			h.revealedGridIDs = nil
			h.isProcessing = false
			h.ClearSelection()
			// Clôt l'ancien tour avant le spawn : le preview des nouvelles tuiles
			// ne doit pas être annulé par endTurn().
			h.closeTurn(false)
			if h.world.IsArcade {
				h.finishArcadeTurn(gridID1)
			}
			if h.OnTurnEnd != nil {
				h.OnTurnEnd()
			}
		},
		OnFailure: func() {
			fmt.Printf("[MATCH] ❌ Échec ! %s et %s ne correspondent pas.\n", h.getEntityInfo(e1), h.getEntityInfo(e2))
			h.revealedEntities = nil
			h.confirmedRevealedEntities = nil
			h.revealedGridIDs = nil
			h.isProcessing = false
			h.ClearSelection()
			h.endTurn()
		},
	}

	if err := cmd.Execute(); err != nil {
		fmt.Printf("[MATCH] %v\n", err)
		h.revealedEntities = nil
		h.confirmedRevealedEntities = nil
		h.revealedGridIDs = nil
		h.isProcessing = false
	}
}

func (h *Handler) handleKeyboard() {
	// Espace = raccourci "Cacher"/"Hide" pendant la prévisualisation :
	// on interrompt l'aperçu au lieu de déclencher un Skip/End Turn.
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) && h.IsPreviewActive != nil && h.IsPreviewActive() {
		if h.HidePreview != nil {
			h.HidePreview()
		}
		return
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyB) {
		h.world.IsCheated = true
		if h.OnFillInventory != nil {
			h.OnFillInventory()
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		fmt.Println("[ACTION] Touche Espace activée")
		h.skipPending = true
		h.isProcessing = true
		// Space anime le bouton actif : SKIP si 2 tuiles, TURN sinon
		if len(h.revealedEntities) >= 2 {
			h.processSkip(actionbuttons.BtnSkip)
		} else {
			h.processSkip(actionbuttons.BtnEndTurn)
		}

		// Si aucune animation n'est lancée immédiatement, on reset tout de suite
		if h.world.TurnTimer != nil {
			if len(h.world.Components.QueryByComponent("moving_animation")) == 0 {
				h.world.TurnTimer.Reset()
				h.skipPending = false
				h.isProcessing = false
			}
		}
	}

	// Navigation entre zones (Dream Plane)
	h.handleNavigationKeys()

	// Changement de difficulté (Touches F1, F2, F3, F4) — désactivé en Arcade.
	if h.world.IsArcade {
		if inpututil.IsKeyJustPressed(ebiten.KeyF1) || inpututil.IsKeyJustPressed(ebiten.KeyF2) ||
			inpututil.IsKeyJustPressed(ebiten.KeyF3) || inpututil.IsKeyJustPressed(ebiten.KeyF4) {
			fmt.Println("[ARCADE] Difficulté figée à Arcade (F1-F4 ignorés)")
		}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		h.setDifficulty(meta.LevelEasy)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		h.setDifficulty(meta.LevelNormal)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		h.setDifficulty(meta.LevelHard)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF4) {
		h.setDifficulty(meta.LevelInsane)
	}

	// F9 : spawn d'une paire de créatures (les autres spawns se font via la console F12).
	if inpututil.IsKeyJustPressed(ebiten.KeyF9) {
		h.world.IsCheated = true
		if h.OnSpawnRandomCreature != nil {
			h.OnSpawnRandomCreature(h.GetCurrentGridID())
		}
	}

	// F5: Cheat - révéler toutes les tuiles
	if inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		h.world.IsCheated = true
		if h.OnRevealAll != nil {
			h.OnRevealAll(h.GetCurrentGridID())
		}
	}

	// F6: Cheat - cacher toutes les tuiles
	if inpututil.IsKeyJustPressed(ebiten.KeyF6) {
		h.world.IsCheated = true
		if h.OnHideAll != nil {
			h.OnHideAll(h.GetCurrentGridID())
		}
	}

	// F7: Cheat - désceller les sorties
	if inpututil.IsKeyJustPressed(ebiten.KeyF7) {
		h.world.IsCheated = true
		if h.OnUnlockNavigation != nil {
			h.OnUnlockNavigation(h.GetCurrentGridID())
		}
	}

	// F8: Cheat - retirer l'état bloqué des tuiles
	if inpututil.IsKeyJustPressed(ebiten.KeyF10) {
		h.world.IsCheated = true
		if h.world.Engine != nil {
			// On cherche le ComboSystem dans les systèmes de l'engine
			// Note: On pourrait aussi l'exposer directement dans Engine si besoin
			// mais ici on va le chercher pour rester cohérent avec la structure actuelle.
			// En fait, dans engine.go, comboSys est local à NewEngine mais ajouté à e.systems.
			// Cependant, ComboSystem n'est pas exporté, donc on va l'ajouter à l'Engine pour un accès facile.
			h.world.Engine.IncreaseComboCheat()
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		h.world.IsCheated = true
		fmt.Println("[KEY] C : Nettoyage du plateau")
		if h.OnClearBoard != nil {
			h.OnClearBoard(h.GetCurrentGridID())
		}
	}

	for i := 0; i < 9; i++ {
		key := ebiten.Key(i + int(ebiten.Key1))
		if inpututil.IsKeyJustPressed(key) {
			h.world.IsCheated = true
			if i < len(h.world.GridOrder) {
				gridID := h.world.GridOrder[i]
				fmt.Printf("[INPUT] Changement de grille : -> %s\n", gridID)
				if h.OnSwitchGrid != nil {
					h.OnSwitchGrid(gridID)
					h.ClearSelection()
				}
			}
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		fmt.Println("[INPUT] Abandon de la partie")
		if h.OnExitToMenu != nil {
			h.OnExitToMenu()
		} else {
			h.ClearSelection()
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		fmt.Println("[ACTION] Réinitialisation de la rotation")
		rotations := 0
		if grid, ok := h.world.GetCurrentGrid(); ok {
			for int(grid.MainBearing) != 0 {
				_ = h.world.RotateGrid(grid.ID)
				rotations++
			}
		}
		if h.OnTriggerQuake != nil && rotations > 0 {
			angle := float32(rotations) * float32(math.Pi/2)
			h.OnTriggerQuake(h.GetCurrentGridID(), true, angle)
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyKPEqual) {
		fmt.Println("[ACTION] Rotation horaire (+90°)")
		cmd := &usecase.RotateGridCommand{World: h.world, GridID: h.GetCurrentGridID()}
		_ = cmd.Execute()
		if h.OnTriggerQuake != nil {
			h.OnTriggerQuake(h.GetCurrentGridID(), true, float32(math.Pi/2))
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyKPSubtract) {
		fmt.Println("[ACTION] Rotation anti-horaire (-90°)")
		// 3 rotations horaires = 1 rotation anti-horaire
		for i := 0; i < 3; i++ {
			cmd := &usecase.RotateGridCommand{World: h.world, GridID: h.GetCurrentGridID()}
			_ = cmd.Execute()
		}
		if h.OnTriggerQuake != nil {
			h.OnTriggerQuake(h.GetCurrentGridID(), false, float32(math.Pi/2))
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyBackslash) {
		fmt.Println("[KEY] \\ : Retour au menu")
		if h.OnExitToMenu != nil {
			h.OnExitToMenu()
		}
	}
}

func (h *Handler) handleNavigationKeys() {
	var dir entity.Direction
	var pressed bool

	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) || inpututil.IsKeyJustPressed(ebiten.KeyZ) {
		dir = board.North
		pressed = true
	} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		// S est désormais réservé à la navigation Sud (y compris console F12 ouverte).
		dir = board.South
		pressed = true
	} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyA) || inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		dir = board.West
		pressed = true
	} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) || inpututil.IsKeyJustPressed(ebiten.KeyD) {
		dir = board.East
		pressed = true
	}

	if pressed {
		cmd := &usecase.SwitchZoneCommand{World: h.world, Direction: dir}
		if err := cmd.Execute(); err == nil {
			fmt.Printf("[NAVIGATION] Passage à la zone: %s\n", h.world.CurrentGridID)
			h.ClearSelection()
			h.isTransitioning = true
			h.transitionTimer = 30
		}
	}
}

func (h *Handler) setDifficulty(level meta.DifficultyLevel) {
	if h.world.IsArcade {
		fmt.Println("[ARCADE] Difficulté figée à Arcade (changement ignoré)")
		return
	}
	settings := meta.GetSettings(level)
	h.world.Difficulty = settings
	fmt.Printf("[DIFFICULTÉ] Niveau changé pour : %s\n", level)
	// Synchronise la durée du timer temps réel
	if h.world.TurnTimer != nil {
		h.world.TurnTimer.SetMaxTime(settings.TurnTimerDuration)
	}
	h.world.EventBus.PublishImmediate(domain.Event{
		Type:     domain.EventType("difficulty_changed"),
		SourceID: "player",
		Payload: map[string]interface{}{
			"level": string(level),
		},
	})
}

func (h *Handler) tryMatchSelected() {
	if h.selectedTile == nil {
		fmt.Println("[MATCH] Erreur : Aucune tuile sélectionnée")
		return
	}

	grid, ok := h.world.GetGrid(h.selectedGridID)
	if !ok {
		return
	}

	for _, plot := range grid.Plots {
		if plot.Position.X == h.selectedTile.X && plot.Position.Y == h.selectedTile.Y {
			continue
		}

		if len(plot.EntitiesID) == 0 {
			continue
		}

		topID := plot.EntitiesID[len(plot.EntitiesID)-1]
		ent, ok := h.world.Entities.Get(entity.ID(topID))
		if !ok {
			continue
		}

		if ent.GetState() == entity.Revealed {
			id1 := ""
			if tile1, err := grid.Get(*h.selectedTile); err == nil && len(tile1.EntitiesID) > 0 {
				id1 = tile1.EntitiesID[len(tile1.EntitiesID)-1]
			}
			e1, _ := h.world.Entities.Get(entity.ID(id1))

			fmt.Printf("[MATCH] Comparaison manuelle : %s vs %s\\n", h.getEntityInfo(e1), h.getEntityInfo(ent))

			cmd := &usecase.MatchTilesCommand{
				World:     h.world,
				AssocEng:  h.assocEngine,
				GridID:    h.selectedGridID,
				Pos1:      *h.selectedTile,
				Pos2:      plot.Position,
				EntityID1: id1,
				EntityID2: topID,
				OnSuccess: func() {
					fmt.Println("[MATCH] ✅ Succès !")
					h.ClearSelection()
					h.endTurn()
				},
				OnFailure: func() {
					fmt.Println("[MATCH] ❌ Échec !")
					h.ClearSelection()
					h.endTurn()
				},
			}

			if err := cmd.Execute(); err != nil {
				fmt.Printf("[MATCH] Erreur : %v\n", err)
			}
			return
		}
	}
}

func (h *Handler) getHoveredTile() (board.Position, string, bool) {
	if h.renderer == nil {
		return board.Position{}, "", false
	}
	// FIX MOBILE : Remplacer CursorPosition par GetInteractionPosition
	x, y := h.GetInteractionPosition()

	// Si aucun contact/souris, on s'arrête là
	if x == -1 && y == -1 {
		return board.Position{}, "", false
	}
	return h.renderer.ScreenToGrid(x, y, h.world)
}

func (h *Handler) getClickedExit() (entity.Direction, int, bool) {
	// FIX MOBILE : Remplacer CursorPosition par GetInteractionPosition
	x, y := h.GetInteractionPosition()
	if x == -1 && y == -1 {
		return 0, 0, false
	}

	// Coordonnées relatives au Playmat
	px := float64(x) - ui.PlaymatX
	py := float64(y) - ui.PlaymatY

	return h.checkExitClick(px, py)
}

// calculateFlipDirection détermine la direction de flip basée sur la position du clic dans la tuile
func (h *Handler) calculateFlipDirection(gridID string) domain.FlipDirection {
	if h.renderer == nil {
		return usecase.DefaultFlipDirection
	}

	// FIX MOBILE : Récupère la position tactile ou souris (GetInteractionPosition)
	cursorX, cursorY := h.GetInteractionPosition()
	if cursorX == -1 && cursorY == -1 {
		return usecase.DefaultFlipDirection
	}

	localX, localY, gID, ok := h.renderer.ScreenToLocalTile(cursorX, cursorY, h.world)
	if !ok || gID != gridID {
		return usecase.DefaultFlipDirection
	}

	tileSize := h.renderer.GetTileSize()
	return entity.CalculateFlipDirection(tileSize, localX, localY)
}

func (h *Handler) checkExitClick(px, py float64) (entity.Direction, int, bool) {
	if px >= ui.ExitNorthX && px < ui.ExitNorthX+ui.ExitNorthW && py >= ui.ExitNorthY && py < ui.ExitNorthY+ui.ExitNorthH {
		index := 0
		if px >= ui.ExitNorthX+ui.TileSize {
			index = 1
		}
		return board.North, index, true
	}
	if px >= ui.ExitEastX && px < ui.ExitEastX+ui.ExitEastW && py >= ui.ExitEastY && py < ui.ExitEastY+ui.ExitEastH {
		index := 0
		if py >= ui.ExitEastY+ui.TileSize {
			index = 1
		}
		return board.East, index, true
	}
	if px >= ui.ExitSouthX && px < ui.ExitSouthX+ui.ExitSouthW && py >= ui.ExitSouthY && py < ui.ExitSouthY+ui.ExitSouthH {
		index := 0
		if px >= ui.ExitSouthX+ui.TileSize {
			index = 1
		}
		return board.South, index, true
	}
	if px >= ui.ExitWestX && px < ui.ExitWestX+ui.ExitWestW && py >= ui.ExitWestY && py < ui.ExitWestY+ui.ExitWestH {
		index := 0
		if py >= ui.ExitWestY+ui.TileSize {
			index = 1
		}
		return board.West, index, true
	}
	return 0, 0, false
}

// SetModalBlocked inhibe les liserés et aperçus du plateau sous fenêtre modale.
func (h *Handler) SetModalBlocked(blocked bool) {
	h.modalBlocked = blocked
	if blocked {
		h.ClearPointerStates()
	}
}

func (h *Handler) renderHighlights(screen *ebiten.Image) {
	if h.modalBlocked {
		return
	}

	// Portail portable preview (doit s'afficher même sur cases vides)
	if h.portablePortalMode {
		if hovered, gridID, ok := h.getHoveredTile(); ok {
			if gridID == board.InventoryGridID {
				// Ne pas afficher l'aperçu quand on survole l'inventaire
			} else {
				grid, ok := h.world.GetGrid(gridID)
				if ok && h.isValidPortalPreviewPosition(grid, hovered) {
					h.renderer.RenderPortalPlacementPreview(screen, hovered, gridID, h.world)
				}
			}
		}
	}

	// 1. CADRE PERMANENT sur la 1ère tuile révélée ce tour
	if len(h.revealedEntities) == 1 {
		ent, ok := h.world.Entities.Get(entity.ID(h.revealedEntities[0]))
		if ok {
			pos := ent.GetPosition()
			gridID := h.revealedGridIDs[0]
			if gridID == "" {
				gridID = h.world.CurrentGridID
			}
			h.renderer.RenderTileActionFrame(screen, pos, gridID, TileActionInteractive, h.world)
		}
	}

	// 2. CADRE AU SURVOL sur la case survolée
	if hovered, gridID, ok := h.getHoveredTile(); ok && gridID != board.InventoryGridID {
		if strings.HasPrefix(gridID, "exit_") {
			dirStr := strings.TrimPrefix(gridID, "exit_")
			var dir entity.Direction
			switch dirStr {
			case "north":
				dir = entity.DirNorth
			case "east":
				dir = entity.DirEast
			case "south":
				dir = entity.DirSouth
			case "west":
				dir = entity.DirWest
			}
			actionState := h.computeExitTileActionState(dir, hovered.X)
			if actionState != TileActionNone {
				// Bordure englobante sur les 2 tuiles du plateau de navigation
				h.renderer.RenderExitTileActionFrameGroup(screen, dir, actionState, h.world)
			}
		} else {
			actionState := h.computeTileActionState(hovered, gridID)
			if actionState != TileActionNone {
				h.renderer.RenderTileActionFrame(screen, hovered, gridID, actionState, h.world)
			}
		}
	}
}

func (h *Handler) isValidPortalPreviewPosition(grid *board.Grid, center board.Position) bool {
	return center.X >= 1 && center.Y >= 1 && center.X <= grid.Width-2 && center.Y <= grid.Height-2
}

func (h *Handler) GetCurrentGridID() string {
	if h.selectedGridID != "" {
		return h.selectedGridID
	}
	return h.world.CurrentGridID
}

// GetRevealedTiles retourne les tuiles révélées confirmées pendant le tour courant.
func (h *Handler) GetRevealedTiles() int {
	return len(h.confirmedRevealedEntities)
}

func (h *Handler) GetRevealedEntities() []string {
	return h.confirmedRevealedEntities
}

// computeTileActionState évalue l'état d'action d'une tuile pour le cadre coloré
func (h *Handler) computeTileActionState(pos board.Position, gridID string) TileActionState {
	grid, ok := h.world.GetGrid(gridID)
	if !ok {
		return TileActionNone
	}

	plot, err := grid.Get(pos)
	if err != nil || len(plot.EntitiesID) == 0 {
		return TileActionNone
	}

	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	ent, ok := h.world.Entities.Get(entity.ID(topID))
	if !ok {
		return TileActionNone
	}

	// Rouge : traitement en cours (flip d'une autre tuile)
	if h.isProcessing {
		return TileActionImpossible
	}

	state := ent.GetState()

	// Orange : immunité active (Shadowstalker)
	if h.world.Player != nil && h.world.Player.ImmunityTurns > 0 {
		return TileActionUnavailable
	}

	// Orange : créature en mouvement sur cette case
	for _, movingID := range h.world.Components.QueryByComponent("moving_animation") {
		if movingID == topID {
			return TileActionUnavailable
		}
	}

	// Rouge : déjà révélée, appairée ou bloquée
	if state&entity.Revealed != 0 || state&entity.Matched != 0 || state&entity.Blocked != 0 {
		// Exception : piège révélé qu'on peut défausser (1 seul révélé)
		if ent.GetType() == entity.TypeTrap && state&entity.Revealed != 0 && state&entity.Matched == 0 {
			if len(h.revealedEntities) == 1 && h.revealedEntities[0] == string(ent.GetID()) {
				return TileActionInteractive
			}
		}
		return TileActionImpossible
	}

	// Rouge : 2 tuiles déjà révélées ce tour
	if len(h.revealedEntities) >= 2 {
		return TileActionImpossible
	}

	// Rouge : mana insuffisant pour tuile cumulée
	if ent.GetCumulationLevel() > 0 && h.world.Player.Stats.Mana < ent.GetCumulationLevel() {
		return TileActionImpossible
	}

	// Vert : action possible
	return TileActionInteractive
}

// computeExitTileActionState évalue l'état d'action d'une tuile de sortie pour le cadre coloré
func (h *Handler) computeExitTileActionState(dir entity.Direction, index int) TileActionState {
	if h.world.DreamPlane == nil {
		return TileActionNone
	}

	_, hasExit := h.world.DreamPlane.GetConnectedZone(h.world.CurrentGridID, dir)
	if !hasExit {
		return TileActionNone
	}

	if h.isProcessing {
		return TileActionImpossible
	}

	if h.world.Player != nil && h.world.Player.ImmunityTurns > 0 {
		return TileActionUnavailable
	}

	grid, ok := h.world.GetGrid(h.world.CurrentGridID)
	if !ok {
		return TileActionNone
	}

	tileState := grid.ExitsState[dir][index]

	// Orange : tuile révélée en attente de sa paire
	if tileState&entity.Revealed != 0 && tileState&entity.Matched == 0 {
		return TileActionUnavailable
	}

	// Rouge : navigation scellée (pas encore ouverte)
	if !h.world.IsNavigationOpen(h.world.CurrentGridID) {
		return TileActionImpossible
	}

	// Vert : tuile cachée (retournable) ou appairée (navigable)
	return TileActionInteractive
}

func (h *Handler) ClearSelection() {
	h.selectedTile = nil
	h.selectedGridID = ""
}

// AutoDeployPortablePortal déploie immédiatement le portail portable sur la
// zone 3x3 la moins coûteuse de la grille courante (aucune entité si possible)
// et lance le compte à rebours d'extraction.
func (h *Handler) AutoDeployPortablePortal(gridID string) error {
	if gridID == "" {
		gridID = h.world.CurrentGridID
	}
	cmd := &usecase.UsePortablePortalCommand{
		World:  h.world,
		GridID: gridID,
		Center: board.Position{X: -1, Y: -1}, // déploiement automatique optimal
	}
	if err := cmd.Execute(); err != nil {
		return err
	}
	h.portablePortalMode = false
	h.StartVictoryTimer(5.0)
	fmt.Println("[SUCCESS] Portail portable déployé automatiquement. Démarrage du timer de victoire.")
	return nil
}

func (h *Handler) SetPortablePortalMode(active bool) {
	h.portablePortalMode = active
}

func (h *Handler) StartVictoryTimer(duration float64) {
	h.victoryTimer = domain.NewTurnTimer(duration)
	h.victoryTimer.Reset()
}

func (h *Handler) GetVictoryTimerProgress() float64 {
	if h.victoryTimer == nil {
		return 0
	}
	return h.victoryTimer.Progress()
}

func (h *Handler) IsVictoryTimerActive() bool {
	return h.victoryTimer != nil && h.victoryTimer.Running
}

func (h *Handler) IsPortablePortalMode() bool {
	return h.portablePortalMode
}

// IsPortalMatch vérifie si les deux tuiles actuellement révélées sont des portails de fin
func (h *Handler) IsPortalMatch() bool {
	if len(h.revealedEntities) != 2 {
		return false
	}

	e1, _ := h.world.Entities.Get(entity.ID(h.revealedEntities[0]))
	e2, _ := h.world.Entities.Get(entity.ID(h.revealedEntities[1]))

	if e1 == nil || e2 == nil {
		return false
	}

	isP1Portal := e1.HasTag("finish_portal") || e1.HasTag("portable_portal")
	isP2Portal := e2.HasTag("finish_portal") || e2.HasTag("portable_portal")

	return isP1Portal && isP2Portal
}

// handlePortalClick gère les interactions avec les portails révélés.
// Retourne true si l'entrée a été consommée (victoire).
func (h *Handler) handlePortalClick(ent entity.Entity, gridID string, pos board.Position) bool {
	state := ent.GetState()

	// --- LOGS CONSOLE POUR LES PORTAILS ---
	if ent.HasTag("start_portal") {
		fmt.Println("[PORTAIL] Les portails de départ ne peuvent pas être utilisés.")
	} else if ent.HasTag("portable_portal") {
		stateStr := h.formatState(state)
		fmt.Printf("[PORTAIL] Zone: %s, Position: (%d,%d), Etat: %s\n", gridID, pos.X, pos.Y, stateStr)
	} else if ent.HasTag("finish_portal") {
		stateStr := h.formatState(state)
		fmt.Printf("[PORTAIL] Position: (%d,%d), Etat: %s\n", pos.X, pos.Y, stateStr)
	}

	// CAS VICTOIRE : Portail de fin ou Portail portable déployé
	isFinish := ent.HasTag("finish_portal")
	isPortable := ent.HasTag("portable_portal")

	if isFinish || isPortable {
		// On cherche l'autre partie du duo sur N'IMPORTE QUELLE grille
		targetTag := "portable_portal"
		if isPortable {
			targetTag = "finish_portal"
		}

		foundOther := false
		for _, e := range h.world.Entities.GetAllActive() {
			// On vérifie que l'autre portail existe et est RÉVÉLÉ
			if e.HasTag(targetTag) && e.GetState()&entity.Revealed != 0 {
				foundOther = true
				break
			}
		}

		if foundOther {
			fmt.Println("[VICTOIRE] Portail final activé !")
			if h.OnVictory != nil {
				h.OnVictory()
			}
			return true
		}
	}
	return false
}

func (h *Handler) formatState(state entity.TileState) string {
	parts := []string{}
	if state&entity.Hidden != 0 {
		parts = append(parts, "Caché")
	}
	if state&entity.Revealed != 0 {
		parts = append(parts, "Révélé")
	}
	if state&entity.Matched != 0 {
		parts = append(parts, "Appairé")
	}
	if state&entity.Blocked != 0 {
		parts = append(parts, "Bloqué")
	}
	if len(parts) == 0 {
		return "Inconnu"
	}
	return "" + parts[0] // On retourne le premier état majeur pour la lisibilité
}

// ResetTimerSkip est appelé par l'app quand le timer temps réel expire.
// Il simule un Skip sans reset du timer (le reset est fait côté app).
func (h *Handler) ResetTimerSkip() {
	// Animation d'éjection : SKIP si 2+ tuiles révélées, TURN sinon
	if len(h.revealedEntities) >= 2 {
		h.processSkip(actionbuttons.BtnSkip)
		return
	} else if len(h.revealedEntities) == 1 {
		h.renderer.StartButtonIconAnim("eject", false, h.revealedEntities[0], "", actionbuttons.BtnEndTurn, h.world)
		h.isProcessing = false
		h.ClearSelection()
		h.endTurn()
		return
	}

	h.isProcessing = false
	h.ClearSelection()
	h.endTurn()
}

// ResetGameState réinitialise l'état du jeu (pour retour au menu)
func (h *Handler) ResetGameState() {
	h.selectedTile = nil
	h.selectedGridID = ""
	h.revealedEntities = nil
	h.confirmedRevealedEntities = nil
	h.revealedGridIDs = nil
	h.isProcessing = false
	h.victoryTimer = nil
	h.entranceDir = -1
	h.portablePortalMode = false
	h.isMovedThisTurn = false
	h.pressStartedOnDeleteButton = false
	h.hasPointerPosition = false
	h.isDragging = false
	h.isLongPressFired = false
	h.touchLastScreenX, h.touchLastScreenY = 0, 0
	h.ClearAllFootsteps()
	if h.world != nil {
		h.world.SetPlayerOnBoard(false)
		h.world.ActiveAnimationCount = 0
	}
}

// ClearFootsteps nettoie les empreintes de pas en fin de tour.
// Les empreintes du tour précédent qui n'ont pas été remplacées par une nouvelle
// empreinte ce tour sont supprimées. Les empreintes fraîches (créées ce tour) sont conservées.
// Les empreintes de navigation du tour précédent (départ) sont également supprimées :
// elles ne doivent apparaître que pendant le tour de départ, pas dans la nouvelle zone.
func (h *Handler) ClearFootsteps() {
	for i, id := range h.footstepTrackIDs {
		if id == "" {
			continue
		}
		ent, ok := h.world.Entities.Get(entity.ID(id))
		if !ok {
			h.footstepTrackIDs[i] = ""
			continue
		}
		t, ok := ent.(*entity.Track)
		if !ok {
			h.footstepTrackIDs[i] = ""
			continue
		}
		// Si le track a été créé avant le tour courant, c'est une empreinte du tour précédent
		// qui n'a pas été remplacée : on la supprime.
		if t.CreatedTurn < h.world.Turn {
			h.world.RemoveEntity(entity.ID(id))
			h.footstepTrackIDs[i] = ""
		}
	}
	// Nettoie les empreintes de navigation du tour précédent (départ) : elles ne doivent
	// apparaître que pendant le tour de départ, pas dans la nouvelle zone.
	for i := len(h.navFootprintTrackIDs) - 1; i >= 0; i-- {
		id := h.navFootprintTrackIDs[i]
		if id == "" {
			continue
		}
		ent, ok := h.world.Entities.Get(entity.ID(id))
		if !ok {
			h.navFootprintTrackIDs = append(h.navFootprintTrackIDs[:i], h.navFootprintTrackIDs[i+1:]...)
			continue
		}
		t, ok := ent.(*entity.Track)
		if !ok {
			h.navFootprintTrackIDs = append(h.navFootprintTrackIDs[:i], h.navFootprintTrackIDs[i+1:]...)
			continue
		}
		if t.CreatedTurn < h.world.Turn {
			h.world.RemoveEntity(entity.ID(id))
			h.navFootprintTrackIDs = append(h.navFootprintTrackIDs[:i], h.navFootprintTrackIDs[i+1:]...)
		}
	}
}

// ClearAllFootsteps supprime toutes les empreintes de pas (utilisé lors d'une réinitialisation complète).
func (h *Handler) ClearAllFootsteps() {
	for _, id := range h.footstepTrackIDs {
		if id == "" {
			continue
		}
		h.world.RemoveEntity(entity.ID(id))
	}
	h.footstepTrackIDs = h.footstepTrackIDs[:0]
	for _, id := range h.navFootprintTrackIDs {
		if id == "" {
			continue
		}
		h.world.RemoveEntity(entity.ID(id))
	}
	h.navFootprintTrackIDs = h.navFootprintTrackIDs[:0]
}

// triggerSealingAnimation gère l'animation de bascule des tuiles d'entrée
func (h *Handler) triggerSealingAnimation(gridID string, dir entity.Direction, isSealing bool) {
	grid, ok := h.world.GetGrid(gridID)
	if !ok {
		return
	}

	// Direction de flip : vers l'extérieur du plateau
	var flipDir entity.FlipDirection
	switch dir {
	case board.North:
		flipDir = entity.FlipTop
	case board.South:
		flipDir = entity.FlipBottom
	case board.East:
		flipDir = entity.FlipRight
	case board.West:
		flipDir = entity.FlipLeft
	}

	// Animation inverse pour le déscellage
	if !isSealing {
		flipDir = h.invertFlipDirection(flipDir)
	}

	for i := 0; i < 2; i++ {
		entityID := fmt.Sprintf("exit_%s_%d", board.DirectionToName(dir), i)

		// 1. Détermine les états
		var endState entity.TileState
		if isSealing {
			// Révélé -> Caché + Bloqué
			endState = entity.Hidden | entity.Matched | entity.Blocked
		} else {
			// Caché + Bloqué -> Révélé
			endState = entity.Revealed | entity.Matched
		}

		// 2. Mise à jour de la grille (via une copie du tableau car map index n'est pas adressable directement)
		states := grid.ExitsState[dir]
		states[i] = endState
		grid.ExitsState[dir] = states

		// 3. Déclenche l'animation visuelle
		h.world.EventBus.PublishImmediate(event.Event{
			Type:     event.TileRevealed,
			SourceID: "system",
			Payload: map[string]interface{}{
				"position":       entity.Position{}, // Position virtuelle
				"entity_id":      entityID,
				"grid_id":        gridID,
				"flip_direction": flipDir,
				"reason":         "system_action",
			},
		})
	}
}

// invertFlipDirection retourne la direction opposée pour le déscellage
func (h *Handler) invertFlipDirection(d entity.FlipDirection) entity.FlipDirection {
	switch d {
	case entity.FlipTop:
		return entity.FlipBottom
	case entity.FlipBottom:
		return entity.FlipTop
	case entity.FlipLeft:
		return entity.FlipRight
	case entity.FlipRight:
		return entity.FlipLeft
	}
	return d
}

// spawnFootstepTrack crée une empreinte de pas sur le bord extérieur de la tuile cliquée.
// La direction du bord est déterminée par la position du clic par rapport au centre de la tuile.
func (h *Handler) spawnFootstepTrack(clickX, clickY int, tilePos board.Position, gridID string) {
	// On récupère les coordonnées locales LOGIQUES (déjà corrigées par le renderer)
	localX, localY, _, ok := h.renderer.ScreenToLocalTile(clickX, clickY, h.world)
	if !ok {
		return
	}

	tileSize := float64(h.renderer.GetTileSize())

	// Direction du centre vers le clic LOGIQUE
	dirX := float64(localX) - (tileSize / 2)
	dirY := float64(localY) - (tileSize / 2)
	dist := math.Sqrt(dirX*dirX + dirY*dirY)

	if dist < 1.0 {
		dirX, dirY = 0, 1
		dist = 1.0
	}
	dirX /= dist
	dirY /= dist

	// Position sur le bord extérieur de la tuile (rayon = tileSize/2 + petit décalage)
	edgeDist := tileSize/2 + 4
	offsetX := dirX * edgeDist
	offsetY := dirY * edgeDist

	// Angle de rotation : orienté vers le centre de la tuile (opposé à la direction du bord)
	angle := math.Atan2(-dirY, -dirX)

	// Détermine l'index de l'empreinte ce tour (0 = 1re tuile, 1 = 2e tuile)
	// revealedEntities ne contient pas encore cette tuile (ajout après dans le caller)
	index := len(h.revealedEntities)

	// Crée le track d'empreinte de pas
	track := entity.NewTrack("footprints", 3, tilePos, tilePos)
	track.SetGridID(gridID)
	track.OffsetX = offsetX
	track.OffsetY = offsetY
	track.Angle = angle
	track.CreatedTurn = h.world.Turn // Marque le tour de création pour la fraîcheur au rendu

	// Remplacement progressif : supprime l'ancienne empreinte à cet index si elle existe
	if index < len(h.footstepTrackIDs) && h.footstepTrackIDs[index] != "" {
		h.world.RemoveEntity(entity.ID(h.footstepTrackIDs[index]))
	}

	// S'assure que le slice a la bonne taille et stocke à l'index
	for len(h.footstepTrackIDs) <= index {
		h.footstepTrackIDs = append(h.footstepTrackIDs, "")
	}
	h.footstepTrackIDs[index] = string(track.GetID())

	h.world.Entities.Register(track)
}

// navFootprintAngle retourne l'angle (en radians, 0 = orteils vers la droite) pour que
// les orteils de l'empreinte pointent vers la direction donnée.
func navFootprintAngle(dir entity.Direction) float64 {
	var dx, dy float64
	switch dir {
	case entity.DirNorth:
		dx, dy = 0, -1
	case entity.DirSouth:
		dx, dy = 0, 1
	case entity.DirEast:
		dx, dy = 1, 0
	case entity.DirWest:
		dx, dy = -1, 0
	default:
		dx, dy = 1, 0
	}
	return math.Atan2(dy, dx)
}

// clearNavFootprints supprime toutes les empreintes de navigation (nav_footprints) d'une grille.
func (h *Handler) clearNavFootprints(gridID string) {
	tracks := h.world.Entities.GetByType(entity.TypeTrack)
	for _, e := range tracks {
		t, ok := e.(*entity.Track)
		if !ok || t.Kind != "nav_footprints" || t.GetGridID() != gridID {
			continue
		}
		h.world.RemoveEntity(t.GetID())
	}
}

// spawnNavFootprint crée une empreinte de navigation centrée sur le bord intérieur
// du plateau de navigation (entre les 2 tuiles du domino, côté plateau de jeu).
// - isDeparture == false (arrivée) : orteils orientés vers le plateau de jeu (côté intérieur)
// - isDeparture == true (départ)   : orteils orientés vers l'extérieur (sortie/navigation)
func (h *Handler) spawnNavFootprint(gridID string, entranceDir entity.Direction, isDeparture bool) {
	_, ok := h.world.GetGrid(gridID)
	if !ok {
		return
	}

	tileSize := float64(h.renderer.GetTileSize())

	// Position absolue en pixels : centre du bord intérieur du plateau de navigation
	// (milieu des 2 tuiles du domino, côté vers le plateau de jeu).
	var centerX, centerY float64
	var inwardAngle float64

	switch entranceDir {
	case entity.DirNorth:
		// Plateau nord : 2 tuiles horizontalement, bord intérieur vers le bas
		centerX = ui.PlaymatX + ui.ExitNorthX + tileSize      // milieu des 2 tuiles
		centerY = ui.PlaymatY + ui.ExitNorthY + ui.ExitNorthH // bord intérieur (bas)
		inwardAngle = math.Pi / 2                             // orteils vers le bas
	case entity.DirSouth:
		// Plateau sud : bord intérieur vers le haut
		centerX = ui.PlaymatX + ui.ExitSouthX + tileSize
		centerY = ui.PlaymatY + ui.ExitSouthY // bord intérieur (haut)
		inwardAngle = -math.Pi / 2            // orteils vers le haut
	case entity.DirEast:
		// Plateau est : 2 tuiles verticalement, bord intérieur vers la gauche
		centerX = ui.PlaymatX + ui.ExitEastX            // bord intérieur (gauche)
		centerY = ui.PlaymatY + ui.ExitEastY + tileSize // milieu des 2 tuiles
		inwardAngle = math.Pi                           // orteils vers la gauche
	case entity.DirWest:
		// Plateau ouest : bord intérieur vers la droite
		centerX = ui.PlaymatX + ui.ExitWestX + ui.ExitWestW // bord intérieur (droite)
		centerY = ui.PlaymatY + ui.ExitWestY + tileSize     // milieu des 2 tuiles
		inwardAngle = 0                                     // orteils vers la droite
	default:
		return
	}

	// Angle : orteils vers l'intérieur (arrivée) ou vers l'extérieur (départ)
	angle := inwardAngle
	if isDeparture {
		angle += math.Pi // opposé : orteils vers la sortie
	}

	// Évite les doublons : supprime les anciennes empreintes de navigation de cette grille
	h.clearNavFootprints(gridID)

	// FromPos/ToPos à (0,0) : position absolue gérée via OffsetX/OffsetY dans le renderer
	track := entity.NewTrack("nav_footprints", 3, entity.Position{}, entity.Position{})
	track.SetGridID(gridID)
	track.OffsetX = centerX // position absolue X en pixels
	track.OffsetY = centerY // position absolue Y en pixels
	track.Angle = angle
	track.CreatedTurn = h.world.Turn
	h.world.Entities.Register(track)
	h.navFootprintTrackIDs = append(h.navFootprintTrackIDs, string(track.GetID()))
}

// exitMatchable est un wrapper pour soumettre les sorties au moteur d'association
type exitMatchable struct {
	id string
}

func (m *exitMatchable) GetMatchID() string      { return m.id }
func (m *exitMatchable) GetLogicKey() string     { return "" }
func (m *exitMatchable) GetElement() string      { return "" }
func (m *exitMatchable) GetNarrativeTag() string { return "" }
func (m *exitMatchable) GetMatchTypes() []string { return []string{"orientation"} }
func (m *exitMatchable) GetCumulationLevel() int { return 0 }
func (m *exitMatchable) IsCumulated() bool       { return false }
func (m *exitMatchable) GetCategory() string     { return "navigation" }

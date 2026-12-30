// HUD affiche les informations de l'interface
package hud

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/usecase"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	dbg "github.com/LIannhic/hunter-gatherers-concentration/internal/ui/debug"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// BoardRenderer minimal interface for HUD
type BoardRenderer interface {
	RenderInventoryLoot(target *ebiten.Image, world *domain.World, selectedIdx int, selection map[int]bool)
}

// NotificationMessage représente un message défilant
type NotificationMessage struct {
	Text        string
	X           float64
	BoxWidth    float64
	RepeatCount int
	Speed       float64
}

// ComboMessage est le message juicy persistant tant que le combo est actif.
type ComboMessage struct {
	Text        string
	Count       int
	Juiciness   int
	TurnCreated int
}

// OrientationMessage est le libellé court de synergie d'orientation, éphémère,
// affiché à la même hauteur que la ComboZone sans effacer le combo.
type OrientationMessage struct {
	Text  string
	Timer int
}

const comboZoneOrientationFrames = 60

// comboZoneLineY retourne la baseline verticale commune dans le repère de
// ComboZone : centrée dans le cadre avec le décalage historique du combo.
func comboZoneLineY() float64 {
	return float64(ui.ComboZoneH)/2 + float64(ui.ComboTextOffY)
}

// HUD affiche les informations de jeu
type HUD struct {
	world                *domain.World
	assets               *assets.Manager
	renderer             BoardRenderer
	showDetails          bool
	showInventoryDetails bool
	showAssetsDetails    bool
	showHelp             bool
	assetPage            int
	showVictory          bool
	endWindowEscape      bool // true = fenêtre de fin « Fuite » (orange), false = Victoire (vert)
	fullFeedbackTimer    int // Timer pour le retour visuel d'inventaire plein

	inventoryOffscreen *ebiten.Image // Buffer pour le clipping de l'inventaire

	// Pre-allocated overlay buffers for modal windows (avoid per-frame allocation)
	overlayBuffer    *ebiten.Image // Full-screen overlay for modals
	modalWindowCache *ebiten.Image // Cache for modal window background

	// Pre-allocated offscreen buffers for message areas (clipping)
	messageLeftBuffer  *ebiten.Image
	messageRightBuffer *ebiten.Image
	whitePixel         *ebiten.Image // Pixel blanc 1×1 réutilisé pour les rectangles teintés

	// Cached entity counts (reused across frames to avoid map allocation)
	cachedDetailedCounts map[string]int

	// NOUVEAU: Fenêtres de debug et difficulté
	debugWindow   *dbg.DebugWindow
	DiffSelection *DifficultySelection

	// Gestion de la suppression et sélection
	selectedLoots     map[int]bool // Indices sélectionnés pour suppression (mode X)
	selectedLootIndex int          // Item actuellement sélectionné pour usage
	deleteMode        bool         // Mode suppression activé par le bouton X

	// Feedback temps réel du compte à rebours
	getTimerRemaining func() float64 // Temps restant du timer
	getTimerPanic     func() bool    // true si < 3s
	pulseFrame        int            // Compteur de frames pour l'animation de pulse

	// Feedback de coût/risque au survol des boutons, dessiné sur les jauges.
	potentialCostMana   int
	potentialRiskHealth int
	potentialCostSanity int
	potentialRiskMana   int

	// Système de messages défilants
	queueLeft      []string
	queueRight     []string
	activeLeft     *NotificationMessage
	activeRight    *NotificationMessage
	toxicIntensity float64 // Intensité de la toxicité pour le feedback visuel
	lastToxicTurn  int     // Dernier tour où on a reçu des dégâts de poison

	// Combo persistant + libellé d'orientation éphémère (même hauteur)
	comboMsg        *ComboMessage
	orientationMsg  *OrientationMessage
	comboZoneBuffer *ebiten.Image // rendu tamponné pour clipping strict dans ComboZone

	// Navigation des stades dans l'atlas des assets
	resourceStageIndex map[string]int

	// Callback pour le bouton menu du portrait
	OnMenuClick func()

	// Cached sorted keys for grid counts
	cachedGridCountsKeys []string
	cachedGridCountsGrid string
	cachedGridCountsTurn int

	// Cache des messages de butin traduits (clé = messageKey + hash des args)
	// Invalide quand la langue change (événement LanguageChanged).
	lootMessageCache map[string]string
}

// NewHUD crée un nouveau HUD
func NewHUD(world *domain.World) *HUD {
	h := &HUD{
		world:                world,
		showDetails:          false,
		showInventoryDetails: false,
		showAssetsDetails:    false,
		showHelp:             false,
		assetPage:            0,
		showVictory:          false,
		fullFeedbackTimer:    0,
		inventoryOffscreen:   ebiten.NewImage(int(ui.InventoryW), 331),
		// Pre-allocate overlay buffers for modal windows
		overlayBuffer:    ebiten.NewImage(ui.ScreenWidth, ui.ScreenHeight),
		modalWindowCache: ebiten.NewImage(800, 500), // Max modal size
		// Pre-allocate offscreen buffers for message area clipping
		messageLeftBuffer:    ebiten.NewImage(ui.MessageBoxWLeft, ui.MessageBoxHLeft),
		messageRightBuffer:   ebiten.NewImage(ui.MessageBoxWRight, ui.MessageBoxHRight),
		comboZoneBuffer:      ebiten.NewImage(ui.ComboZoneW, ui.ComboZoneH),
		whitePixel:           ebiten.NewImage(1, 1),
		selectedLoots:        make(map[int]bool),
		selectedLootIndex:    -1,
		deleteMode:           false,
		debugWindow:          dbg.NewDebugWindow(world),
		DiffSelection:        NewDifficultySelection(),
		queueLeft:            make([]string, 0),
		queueRight:           make([]string, 0),
		resourceStageIndex:   make(map[string]int),
		cachedDetailedCounts: make(map[string]int),
		lootMessageCache:     make(map[string]string),
	}
	h.whitePixel.Fill(color.White)

	// S'abonne aux événements d'inventaire plein
	world.EventBus.SubscribeFunc("inventory_full", func(e event.Event) {
		h.fullFeedbackTimer = 60 // 1 seconde à 60 fps
	})

	// S'abonne aux messages d'item pour les effets de butin (ancien format, chaîne déjà cuite)
	world.EventBus.SubscribeFunc(event.ItemMessage, func(e event.Event) {
		if msg, ok := e.Payload["message"].(string); ok {
			h.AddMessage(msg, "left")
		}
	})

	// S'abonne aux messages d'item avec clé i18n (nouveau format, génère le texte dynamiquement)
	world.EventBus.SubscribeFunc(event.ItemMessageKeyed, func(e event.Event) {
		key, ok := e.Payload["key"].(string)
		if !ok {
			return
		}
		args, _ := e.Payload["args"].([]any)
		msg := h.getLootMessage(key, args)
		h.AddMessage(msg, "left")
	})

	// Invalide le cache des messages de butin quand la langue change
	world.EventBus.SubscribeFunc(event.LanguageChanged, func(e event.Event) {
		h.lootMessageCache = make(map[string]string)
	})

	// S'abonne aux dégâts pour afficher les confrontations
	world.EventBus.SubscribeFunc(event.PlayerDamaged, func(e event.Event) {
		reason, _ := e.Payload["reason"].(string)
		damage, _ := e.Payload["damage"].(int)
		dmgType, _ := e.Payload["type"].(string)

		if dmgType == "poison" {
			stackCount, _ := e.Payload["stack_count"].(int)
			h.toxicIntensity = float64(stackCount)
			h.lastToxicTurn = h.world.Turn
		}

		msg := ""
		if reason == "confrontation" {
			msg = fmt.Sprintf(i18n.T("hud.confrontation"), damage)
		} else if reason == "invalid_match" {
			msg = i18n.T("hud.invalid_match")
		} else if reason == "skipped_valid_match" {
			msg = i18n.T("hud.skipped_match")
		} else if reason == "toxicity" {
			msg = fmt.Sprintf(i18n.T("hud.toxicity"), damage)
		}
		if msg != "" {
			h.AddMessage(msg, "right")
		}
	})

	// S'abonne au passage de niveau
	world.EventBus.SubscribeFunc(event.LevelUp, func(e event.Event) {
		level, _ := e.Payload["level"].(int)
		h.AddMessage(fmt.Sprintf(i18n.T("hud.level_reached"), level), "left")
	})

	// S'abonne au début d'amnésie pour afficher l'effet à droite
	world.EventBus.SubscribeFunc(event.AmnesiaStarted, func(e event.Event) {
		duration, _ := e.Payload["duration"].(int)
		h.AddMessage(fmt.Sprintf(i18n.T("hud.amnesia"), duration), "right")
	})

	// S'abonne à la synergie d'orientation (libellé court, canal dédié)
	world.EventBus.SubscribeFunc(event.OrientationSynergy, func(e event.Event) {
		class, _ := e.Payload["class"].(string)
		label, _ := e.Payload["label"].(string)
		key := ""
		switch label {
		case "MÊME CAP":
			key = "combo.orientation.same"
		case "OPPOSÉ":
			key = "combo.orientation.opposite"
		case "REFLET":
			key = "combo.orientation.reflection"
		case "REFLET OPPOSÉ":
			key = "combo.orientation.reflection_opposite"
		default:
			switch class {
			case string(system.OrientationIdentical):
				key = "combo.orientation.same"
			case string(system.OrientationOpposite):
				key = "combo.orientation.opposite"
			}
		}
		if key != "" {
			label = i18n.T(key)
		}
		// Éphémère : ne touche pas au combo persistant.
		h.orientationMsg = &OrientationMessage{Text: label, Timer: comboZoneOrientationFrames}
	})

	// S'abonne aux combos juicy
	world.EventBus.SubscribeFunc(event.ComboTriggered, func(e event.Event) {
		txt, _ := e.Payload["text"].(string)
		count, _ := e.Payload["count"].(int)
		juiciness, _ := e.Payload["juiciness"].(int)

		h.comboMsg = &ComboMessage{
			Text:        txt,
			Count:       count,
			Juiciness:   juiciness,
			TurnCreated: h.world.Turn + 1, // +1 car Turn est incrémenté dans le même Engine.Update()
		}
	})

	return h
}

// AddMessage ajoute un message à la file d'attente
func (h *HUD) AddMessage(text string, area string) {
	if area == "left" {
		h.queueLeft = append(h.queueLeft, text)
	} else {
		h.queueRight = append(h.queueRight, text)
	}
}

// getLootMessage génère le texte d'un message de butin à partir de sa clé i18n et ses arguments,
// avec mise en cache. Le cache est invalidé quand la langue change (événement LanguageChanged).
func (h *HUD) getLootMessage(key string, args []any) string {
	cacheKey := key
	for _, a := range args {
		cacheKey += "|" + fmt.Sprintf("%v", a)
	}

	if cached, ok := h.lootMessageCache[cacheKey]; ok {
		return cached
	}

	msg := i18n.Format(key, args...)
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	h.lootMessageCache[cacheKey] = msg
	return msg
}

// Update met à jour l'état interne de l'HUD (animations, timers)
func (h *HUD) Update() {
	if h.fullFeedbackTimer > 0 {
		h.fullFeedbackTimer--
	}

	// Reset de l'intensité toxique si le tour a changé sans nouveau poison
	if h.world.Turn > h.lastToxicTurn {
		h.toxicIntensity *= 0.9 // Décroissance douce
		if h.toxicIntensity < 0.1 {
			h.toxicIntensity = 0
		}
	}

	h.updateMessageArea("left")
	h.updateMessageArea("right")

	// Le combo persiste tant que le tour n'a pas changé.
	if h.comboMsg != nil && h.world != nil && h.world.Turn > h.comboMsg.TurnCreated {
		h.comboMsg = nil
	}

	// Le libellé d'orientation est seul à s'effacer à la fin de son timer.
	if h.orientationMsg != nil {
		h.orientationMsg.Timer--
		if h.orientationMsg.Timer <= 0 {
			h.orientationMsg = nil
		}
	}

	h.pulseFrame++
}

// UpdateMessageAreas met à jour les zones de messages après le ProcessQueue.
// Doit être appelé après Engine.UpdateFrame() pour traiter les événements fraîchement dispatchés.
func (h *HUD) UpdateMessageAreas() {
	h.updateMessageArea("left")
	h.updateMessageArea("right")
}

func (h *HUD) updateMessageArea(area string) {
	var active **NotificationMessage
	var queue *[]string
	var boxWidth float64

	if area == "left" {
		active = &h.activeLeft
		queue = &h.queueLeft
		boxWidth = ui.MessageBoxWLeft
	} else {
		active = &h.activeRight
		queue = &h.queueRight
		boxWidth = ui.MessageBoxWRight
	}

	if *active == nil && len(*queue) > 0 {
		msgText := (*queue)[0]
		*queue = (*queue)[1:]
		*active = &NotificationMessage{
			Text:     msgText,
			X:        boxWidth,
			BoxWidth: boxWidth,
			Speed:    h.world.Debug.MessageSpeed,
		}
	}

	if *active != nil {
		m := *active
		m.X -= m.Speed

		textWidth := float64(len(m.Text) * 7)

		if m.X < -textWidth {
			m.RepeatCount++
			if m.RepeatCount >= 2 {
				*active = nil
			} else {
				m.X = m.BoxWidth
			}
		}
	}
}

// SetTimerCallbacks injecte les accesseurs au compte à rebours temps réel.
func (h *HUD) SetTimerCallbacks(getRemaining func() float64, getPanic func() bool) {
	h.getTimerRemaining = getRemaining
	h.getTimerPanic = getPanic
}

func (h *HUD) SetBoardRenderer(r BoardRenderer) {
	h.renderer = r
}

// SetPotentialCosts reçoit les coûts et risques réels calculés par l'Input handler.
func (h *HUD) SetPotentialCosts(mana, health, sanity, riskHealth, riskMana int) {
	h.potentialCostMana = mana
	h.potentialCostSanity = sanity
	h.potentialRiskHealth = riskHealth
	h.potentialRiskMana = riskMana
}

// gaugeOverlayPixels convertit un coût en hauteur de bandeau sur une jauge.
func gaugeOverlayPixels(value, max int, total float32) float32 {
	if value <= 0 || max <= 0 || total <= 0 {
		return 0
	}
	px := (float32(value) / float32(max)) * total
	if px > total {
		return total
	}
	return px
}

func (h *HUD) SetAssetsManager(am *assets.Manager) {
	h.assets = am
}

func (h *HUD) GetSelectedLootItem() *player.LootItem {
	if h.selectedLootIndex < 0 || h.selectedLootIndex >= len(h.world.Player.Inventory.Items) {
		return nil
	}
	return h.world.Player.Inventory.Items[h.selectedLootIndex]
}

func (h *HUD) GetSelectedLootIndex() int {
	return h.selectedLootIndex
}

func (h *HUD) IsPortablePortalSelected() bool {
	item := h.GetSelectedLootItem()
	return item != nil && item.SourceID == player.PortablePortalItemSourceID
}

func (h *HUD) IsEchoHoundSelected() bool {
	item := h.GetSelectedLootItem()
	return item != nil && item.SourceID == player.EchoHoundItemSourceID
}

func (h *HUD) IsDreamberrySelected() bool {
	item := h.GetSelectedLootItem()
	return item != nil && item.SourceID == player.DreamberryItemSourceID
}

func (h *HUD) ClearActiveLootSelection() {
	h.selectedLootIndex = -1
}

// IsDeleteMode indique si le mode suppression (bouton X) est actif.
func (h *HUD) IsDeleteMode() bool {
	return h.deleteMode
}

// GetSelectedLoots retourne une copie des indices sélectionnés pour suppression.
func (h *HUD) GetSelectedLoots() map[int]bool {
	out := make(map[int]bool, len(h.selectedLoots))
	for idx, sel := range h.selectedLoots {
		out[idx] = sel
	}
	return out
}

// CancelDeleteMode quitte le mode suppression et efface la sélection rouge.
func (h *HUD) CancelDeleteMode() {
	h.deleteMode = false
	h.selectedLoots = make(map[int]bool)
}

// handleDeleteButtonClick implémente le cycle du X :
// 1er appui = entrer en mode suppression, appuis suivants = confirmer la
// suppression de la sélection (ou annuler si rien n'est sélectionné).
// Il n'y a volontairement plus de « supprimer tout ».
func (h *HUD) handleDeleteButtonClick() {
	if !h.deleteMode {
		h.deleteMode = true
		h.selectedLoots = make(map[int]bool)
		h.selectedLootIndex = -1
		return
	}

	if len(h.selectedLoots) > 0 {
		indices := make([]int, 0, len(h.selectedLoots))
		for idx := range h.selectedLoots {
			indices = append(indices, idx)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(indices)))
		for _, idx := range indices {
			if idx < len(h.world.Player.Inventory.Items) && h.world.Player.Inventory.Items[idx].IsDeletable {
				_ = h.world.RemoveLootItem(idx)
			}
		}
	}
	h.CancelDeleteMode()
}

// toggleLootDeletion bascule la sélection rouge d'un slot en mode suppression.
func (h *HUD) toggleLootDeletion(idx int) {
	if idx < 0 || idx >= len(h.world.Player.Inventory.Items) {
		return
	}
	if !h.world.Player.Inventory.Items[idx].IsDeletable {
		return
	}
	if h.selectedLoots[idx] {
		delete(h.selectedLoots, idx)
	} else {
		h.selectedLoots[idx] = true
	}
	h.selectedLootIndex = -1
}

// DeleteSelectedLoot supprime directement un objet (raccourci appui long en mode suppression).
func (h *HUD) DeleteSelectedLoot(idx int) {
	if idx < 0 || idx >= len(h.world.Player.Inventory.Items) || !h.world.Player.Inventory.Items[idx].IsDeletable {
		return
	}
	_ = h.world.RemoveLootItem(idx)
	updated := make(map[int]bool, len(h.selectedLoots))
	for k, sel := range h.selectedLoots {
		switch {
		case k < idx:
			updated[k] = sel
		case k > idx:
			updated[k-1] = sel
		}
	}
	h.selectedLoots = updated
	h.selectedLootIndex = -1
	if len(h.selectedLoots) == 0 {
		h.deleteMode = false
	}
}

// ClearMessages vide les files de messages défilants (gauche et droite).
func (h *HUD) ClearMessages() {
	h.queueLeft = h.queueLeft[:0]
	h.queueRight = h.queueRight[:0]
	h.activeLeft = nil
	h.activeRight = nil
	h.comboMsg = nil
	h.orientationMsg = nil
}

// ToggleDetails bascule l'affichage de la fenêtre de détails
func (h *HUD) ToggleDetails() {
	h.showDetails = !h.showDetails
	if h.showDetails {
		h.showInventoryDetails = false
		h.showAssetsDetails = false
		h.showHelp = false
	}
}

// ToggleInventoryDetails bascule l'affichage de la liste de l'inventaire
func (h *HUD) ToggleInventoryDetails() {
	h.showInventoryDetails = !h.showInventoryDetails
	if h.showInventoryDetails {
		h.showDetails = false
		h.showAssetsDetails = false
		h.showHelp = false
	}
}

// ToggleAssetsDetails bascule l'affichage de l'atlas des assets
func (h *HUD) ToggleAssetsDetails() {
	h.showAssetsDetails = !h.showAssetsDetails
	if h.showAssetsDetails {
		h.showDetails = false
		h.showInventoryDetails = false
		h.showHelp = false
		h.showVictory = false
		if h.debugWindow != nil && h.world != nil {
			h.world.Debug.Visible = false
		}
	}
}

// ToggleHelp bascule l'affichage de l'aide
func (h *HUD) ToggleHelp() {
	h.showHelp = !h.showHelp
	if h.showHelp {
		h.showDetails = false
		h.showInventoryDetails = false
		h.showAssetsDetails = false
		h.showVictory = false
		if h.debugWindow != nil && h.world != nil {
			h.world.Debug.Visible = false
		}
	}
}

func (h *HUD) ToggleDebugWindow() {
	if h.debugWindow != nil && h.world != nil {
		h.world.Debug.Visible = !h.world.Debug.Visible
		if h.world.Debug.Visible {
			h.showDetails = false
			h.showInventoryDetails = false
			h.showAssetsDetails = false
			h.showVictory = false
		}
	}
}

func (h *HUD) ShowVictory() {
	h.showVictory = true
	h.endWindowEscape = false
	h.showDetails = false
	h.showInventoryDetails = false
	h.showAssetsDetails = false
}

// ShowEscape affiche la fenêtre de fin orange dédiée à l'évasion par portail.
func (h *HUD) ShowEscape() {
	h.showVictory = true
	h.endWindowEscape = true
	h.showDetails = false
	h.showInventoryDetails = false
	h.showAssetsDetails = false
}

func (h *HUD) HideVictory() {
	h.showVictory = false
	h.endWindowEscape = false
}

func (h *HUD) HideEndWindow() {
	h.HideVictory()
}

func (h *HUD) IsVictoryVisible() bool {
	return h.showVictory
}

func (h *HUD) IsEndWindowVisible() bool {
	return h.showVictory
}

func (h *HUD) IsEscapeWindowVisible() bool {
	return h.showVictory && h.endWindowEscape
}

// Render dessine le HUD complet
func (h *HUD) Render(screen *ebiten.Image) {
	h.renderPortrait(screen)
	h.renderInventory(screen)
	h.renderGauges(screen)
	h.renderMiniMap(screen)

	h.renderMessageArea(screen, "left")
	h.renderMessageArea(screen, "right")

	h.renderJuicyCombo(screen)

	// Rendu des boutons de portrait APRÈS le combo message pour le z-index
	h.renderPortraitButtons(screen)

	// Fond sombre commun à toutes les fenêtres modales (comme la fenêtre T).
	if h.IsModalOpen() {
		h.drawModalOverlay(screen)
	}

	if h.showDetails {
		h.renderDetailWindow(screen)
	}

	if h.showInventoryDetails {
		h.renderInventoryWindow(screen)
	}

	if h.showAssetsDetails {
		h.renderAssetsWindow(screen)
	}

	if h.showHelp {
		h.renderHelpWindow(screen)
	}

	if h.showVictory {
		if h.endWindowEscape {
			h.renderEscapeWindow(screen)
		} else {
			h.renderVictoryWindow(screen)
		}
	}

	// NOUVEAU: Rendu des fenêtres modales
	if h.debugWindow != nil {
		h.debugWindow.Render(screen)
	}
	if h.DiffSelection != nil {
		h.DiffSelection.Render(screen)
	}
}

func (h *HUD) renderMessageArea(screen *ebiten.Image, area string) {
	var x, y, w, hBox float64
	var active *NotificationMessage
	var buf *ebiten.Image

	if area == "left" {
		x, y, w, hBox = ui.MessageBoxXLeft, ui.MessageBoxYLeft, ui.MessageBoxWLeft, ui.MessageBoxHLeft
		active = h.activeLeft
		buf = h.messageLeftBuffer
	} else {
		x, y, w, hBox = ui.MessageBoxXRight, ui.MessageBoxYRight, ui.MessageBoxWRight, ui.MessageBoxHRight
		active = h.activeRight
		buf = h.messageRightBuffer
	}

	// Draw background + text to offscreen buffer (automatic clipping at buffer edges)
	buf.Fill(color.RGBA{20, 20, 30, 180})
	h.strokeRect(buf, 0, 0, float32(w), float32(hBox), 1, color.RGBA{100, 100, 150, 100})

	if active != nil {
		ty := (hBox / 2) + 5
		// Position relative to buffer origin — anything outside [0, w] is clipped
		textutil.Draw(buf, active.Text, int(active.X), int(ty), color.RGBA{255, 255, 230, 255})
	}

	// Blit buffer to screen at message box position
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	screen.DrawImage(buf, op)
}

// renderJuicyCombo rend dans un tampon aux dimensions exactes de ComboZone :
// clipping strict, rien hors cadre. Le combo reste persistant ; le libellé
// d'orientation éphémère s'affiche à la même hauteur pendant son timer, puis
// le combo réapparaît sans avoir été effacé.
func (h *HUD) renderJuicyCombo(screen *ebiten.Image) {
	buf := h.comboZoneBuffer
	w, hBox := ui.ComboZoneW, ui.ComboZoneH
	buf.Clear()

	h.fillRect(buf, 0, 0, float32(w), float32(hBox), color.RGBA{20, 20, 30, 180})
	h.strokeRect(buf, 0, 0, float32(w), float32(hBox), 1, color.RGBA{100, 100, 150, 100})

	baseX := float64(w) / 2
	lineY := comboZoneLineY() // hauteur commune : centrée comme l'était le combo
	outline := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}}

	if h.orientationMsg != nil {
		// Synergie éphémère, centrée à la même hauteur que le combo.
		tw := textutil.MeasureWidth(h.orientationMsg.Text)
		tx := baseX - float64(tw)/2
		orange := color.RGBA{255, 180, 60, 255}
		for _, d := range outline {
			textutil.Draw(buf, h.orientationMsg.Text, int(tx)+d[0], int(lineY)+d[1], color.RGBA{0, 0, 0, 220})
		}
		textutil.Draw(buf, h.orientationMsg.Text, int(tx), int(lineY), orange)
	} else if h.comboMsg != nil {
		// Combo persistant : mot juicy et multiplicateur espacés de 14 px.
		msg := h.comboMsg
		var bgClr, clr color.RGBA
		switch msg.Juiciness {
		case 1:
			bgClr, clr = color.RGBA{40, 40, 60, 220}, color.RGBA{255, 255, 255, 255}
		case 2:
			bgClr, clr = color.RGBA{60, 60, 20, 220}, color.RGBA{255, 255, 100, 255}
		case 3:
			bgClr, clr = color.RGBA{80, 50, 10, 220}, color.RGBA{255, 200, 50, 255}
		case 4:
			bgClr, clr = color.RGBA{100, 20, 20, 220}, color.RGBA{255, 100, 100, 255}
		case 5:
			bgClr = color.RGBA{60, 20, 80, 220}
			hue := float64(h.pulseFrame%60) / 60.0
			clr = hsvToRgb(hue, 1.0, 1.0)
		default:
			bgClr, clr = color.RGBA{40, 40, 60, 220}, color.RGBA{255, 255, 255, 255}
		}
		h.fillRect(buf, 2, 2, float32(w-4), float32(hBox-4), bgClr)

		shakeX, shakeY := 0.0, 0.0
		if msg.Juiciness >= 3 {
			amp := float64(msg.Juiciness-2) * 2.0
			shakeX = math.Sin(float64(h.pulseFrame)*0.8) * amp
			shakeY = math.Cos(float64(h.pulseFrame)*0.7) * amp
		}
		if msg.Juiciness >= 4 {
			for i := 0; i < 4; i++ {
				angle := float64(i)*math.Pi/2 + float64(h.pulseFrame)*0.1
				dist := 30.0 + math.Sin(float64(h.pulseFrame)*0.2)*5.0
				px := baseX + math.Cos(angle)*dist
				py := lineY + 5 + math.Sin(angle)*dist
				h.fillRect(buf, float32(px-2), float32(py-2), 4, 4, clr)
			}
		}

		wordW := float64(textutil.MeasureWidth(msg.Text))
		gap := 14.0
		countText := ""
		countW := 0.0
		if msg.Count > 1 {
			countText = fmt.Sprintf("x%d", msg.Count)
			countW = float64(textutil.MeasureWidth(countText))
		} else {
			gap = 0
		}
		tx := baseX - (wordW+gap+countW)/2 + shakeX
		ty := lineY + shakeY
		for _, d := range outline {
			textutil.Draw(buf, msg.Text, int(tx)+d[0], int(ty)+d[1], color.RGBA{0, 0, 0, 220})
		}
		textutil.Draw(buf, msg.Text, int(tx), int(ty), clr)
		if countText != "" {
			cx := tx + wordW + gap
			for _, d := range outline {
				textutil.Draw(buf, countText, int(cx)+d[0], int(ty)+d[1], color.RGBA{0, 0, 0, 220})
			}
			textutil.Draw(buf, countText, int(cx), int(ty), color.RGBA{255, 255, 255, 255})
		}
	}

	// Blit unique : tout ce qui dépasse les bornes de ComboZone est clippé.
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(ui.ComboZoneX), float64(ui.ComboZoneY))
	screen.DrawImage(buf, op)
}

// hsvToRgb conversion simple pour l'effet arc-en-ciel
func hsvToRgb(h, s, v float64) color.RGBA {
	i := math.Floor(h * 6)
	f := h*6 - i
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	var r, g, b float64
	switch int(i) % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	case 5:
		r, g, b = v, p, q
	}
	return color.RGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255}
}

// renderAssetsWindow dessine une fenêtre montrant tous les assets chargés
// CloseAllModals ferme toutes les fenêtres modales du HUD et la console F12.
func (h *HUD) CloseAllModals() {
	h.showAssetsDetails = false
	h.showDetails = false
	h.showInventoryDetails = false
	h.showHelp = false
	if h.world != nil {
		h.world.Debug.Visible = false
	}
}

// ToggleModal bascule une fenêtre modale par touche (I, L, T, H, F12) :
// ferme la fenêtre si elle était déjà ouverte, sinon ferme les autres et
// ouvre uniquement celle demandée.
func (h *HUD) ToggleModal(key string) {
	wasOpen := false
	switch key {
	case "I":
		wasOpen = h.showDetails
	case "L":
		wasOpen = h.showInventoryDetails
	case "T":
		wasOpen = h.showAssetsDetails
	case "H":
		wasOpen = h.showHelp
	case "F12":
		wasOpen = h.world != nil && h.world.Debug.Visible
	default:
		return
	}
	h.CloseAllModals()
	if wasOpen {
		return
	}
	switch key {
	case "I":
		h.showDetails = true
	case "L":
		h.showInventoryDetails = true
	case "T":
		h.showAssetsDetails = true
	case "H":
		h.showHelp = true
	case "F12":
		if h.world != nil {
			h.world.Debug.Visible = true
		}
	}
}

// IsModalOpen indique si une fenêtre modale du HUD est ouverte.
func (h *HUD) IsModalOpen() bool {
	return h.showAssetsDetails || h.showDetails || h.showInventoryDetails || h.showHelp
}

// drawModalOverlay dessine le fond sombre plein écran commun aux fenêtres modales.
func (h *HUD) drawModalOverlay(screen *ebiten.Image) {
	h.overlayBuffer.Clear()
	h.overlayBuffer.Fill(color.RGBA{0, 0, 0, 200})
	screen.DrawImage(h.overlayBuffer, nil)
}

func (h *HUD) renderAssetsWindow(screen *ebiten.Image) {
	// Fenêtre centrale
	winW, winH := 800, 500
	x := (ui.ScreenWidth - winW) / 2
	y := (ui.ScreenHeight - winH) / 2

	h.fillRect(screen, float32(x), float32(y), float32(winW), float32(winH), color.RGBA{30, 30, 40, 255})
	h.strokeRect(screen, float32(x), float32(y), float32(winW), float32(winH), 2, color.RGBA{100, 100, 150, 255})

	// Bouton Fermer (Style identique à I et L)
	h.drawCloseButton(screen, winW, winH)

	// Définition des stades par ressource (pour navigation dans l'atlas)
	resourceStages := map[string][]string{
		"resource_dreamberry":      {"bourgeon", "fleur", "fruit", "gâté"},
		"resource_whispering_herb": {"graine", "pousse", "mature"},
		"resource_void_bloom":      {"graine", "éclosion", "pleine"},
		"resource_moss_truffle":    {"bourgeon", "pousse", "mature"},
		"resource_echo_crystal":    {"vibrant", "résonnant"},
		"resource_sand_core":       {"instable", "stable"},
	}

	// Liste des assets à montrer
	allAssets := []struct {
		name string
		key  string
	}{
		{"Dos Tuile Std", "tile_hidden"},
		{"Tuile Révélée", "tile_revealed"},
		{"Tuile Cumul Niv.1", "tile_cumul_1"},
		{"Tuile Cumul Niv.2", "tile_cumul_2"},
		{"Tuile Matchée", "tile_matched"},
		{"Tuile Piège", "tile_trap"},
		{"Tuile Bloquée", "tile_blocked"},
		{"Tuile Scellée", "tile_sealed"},
		{"Portail", "tile_portal"},
		{"Sortie", "tile_exit"},
		{"Case Vide", "square_empty"},
		{"Trace Boue", "mud"},
		{"Trace Griffes", "claws"},
		{"Herbe Cassée", "broken_grass"},
		{"Empreinte Pas", "footprints"},
		{"Rayon Attaque", "intent_beam"},
		{"Lumifly", "creature_lumifly"},
		{"Shadowstalker", "creature_shadowstalker"},
		{"Burrower", "creature_burrower"},
		{"Flutterwing", "creature_flutterwing"},
		{"Fleeing Sprite", "creature_fleeing_sprite"},
		{"Specter", "creature_specter"},
		{"Echo Hound", "creature_echo_hound"},
		{"Moss Monkey", "creature_moss_monkey"},
		{"Stonewarden", "creature_stonewarden"},
		{"Dreamberry", "resource_dreamberry"},
		{"Moonstone", "resource_moonstone"},
		{"Whisper Herb", "resource_whispering_herb"},
		{"Shard", "resource_crystal_shard"},
		{"Moss Truffle", "resource_moss_truffle"},
		{"Void Bloom", "resource_void_bloom"},
		{"Echo Crystal", "resource_echo_crystal"},
		{"Sand Core", "resource_sand_core"},
		{"Shadow Essence", "resource_shadow_essence"},
	}

	itemsPerPage := 15
	maxPage := (len(allAssets) - 1) / itemsPerPage
	if h.assetPage > maxPage {
		h.assetPage = maxPage
	}

	title := fmt.Sprintf("ASSET ATLAS - Page %d/%d", h.assetPage+1, maxPage+1)
	textutil.Draw(screen, title, x+20, y+30, color.RGBA{200, 200, 255, 255})

	// Boutons de pagination
	if h.assetPage > 0 {
		h.drawButton(screen, float32(x+20), float32(y+winH-40), 100, 25, "PREVIOUS", color.RGBA{60, 60, 80, 255})
	}
	if h.assetPage < maxPage {
		h.drawButton(screen, float32(x+winW-120), float32(y+winH-40), 100, 25, "NEXT", color.RGBA{60, 60, 80, 255})
	}

	colWidth := 150
	rowHeight := 140
	itemsPerRow := 5

	startIdx := h.assetPage * itemsPerPage
	endIdx := startIdx + itemsPerPage
	if endIdx > len(allAssets) {
		endIdx = len(allAssets)
	}

	assetsToDraw := allAssets[startIdx:endIdx]

	for i, asset := range assetsToDraw {
		row := i / itemsPerRow
		col := i % itemsPerRow

		ax := x + 30 + col*colWidth
		ay := y + 60 + row*rowHeight

		// Détermine la clé d'image (avec stade si applicable)
		imgKey := asset.key
		stages, hasStages := resourceStages[asset.key]
		stageIdx := h.resourceStageIndex[asset.key]
		if hasStages {
			if stageIdx < 0 || stageIdx >= len(stages) {
				stageIdx = 0
				h.resourceStageIndex[asset.key] = 0
			}
			imgKey = asset.key + "_" + stages[stageIdx]
		}

		// Cadre de l'asset
		h.strokeRect(screen, float32(ax), float32(ay), 88, 88, 1, color.RGBA{60, 60, 80, 255})

		// Dessin de l'asset si disponible
		if h.assets != nil {
			img := h.assets.GetImage(imgKey)
			if img != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(float64(ax), float64(ay))
				sw := 88.0 / float64(img.Bounds().Dx())
				sh := 88.0 / float64(img.Bounds().Dy())
				s := sw
				if sh < s {
					s = sh
				}
				op.GeoM.Scale(s, s)
				screen.DrawImage(img, op)
			}
		}

		// Nom de l'asset
		textutil.Draw(screen, asset.name, ax, ay+105, color.White)

		// Affichage de la clé nettoyée (sans préfixes, en majuscules)
		cleanKey := asset.key
		cleanKey = strings.TrimPrefix(cleanKey, "tile_")
		cleanKey = strings.TrimPrefix(cleanKey, "creature_")
		cleanKey = strings.TrimPrefix(cleanKey, "resource_")
		cleanKey = strings.ToUpper(cleanKey)

		textutil.Draw(screen, "["+cleanKey+"]", ax, ay-10, color.RGBA{150, 150, 150, 255})

		// Flèches de navigation de stade (pour ressources avec stades)
		if hasStages {
			arrowColor := color.RGBA{180, 180, 200, 255}
			stageName := stages[stageIdx]
			stageNameX := ax + (88-len(stageName)*7)/2
			textutil.Draw(screen, stageName, stageNameX, ay+85, arrowColor)

			textutil.Draw(screen, "<", ax+2, ay+85, arrowColor)
			textutil.Draw(screen, ">", ax+78, ay+85, arrowColor)
		}
	}
}

// fillRect dessine un rectangle teinté avec le pixel blanc pré-alloué (batched,
// sans commande vectorielle par frame).
func (h *HUD) fillRect(dst *ebiten.Image, x, y, w, ht float32, clr color.Color) {
	if h.whitePixel == nil || w <= 0 || ht <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(ht))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	dst.DrawImage(h.whitePixel, op)
}

// strokeRect dessine un contour rectangulaire à partir du pixel blanc pré-alloué.
func (h *HUD) strokeRect(dst *ebiten.Image, x, y, w, ht, thickness float32, clr color.Color) {
	h.fillRect(dst, x, y, w, thickness, clr)
	h.fillRect(dst, x, y+ht-thickness, w, thickness, clr)
	h.fillRect(dst, x, y, thickness, ht, clr)
	h.fillRect(dst, x+w-thickness, y, thickness, ht, clr)
}

func (h *HUD) drawButton(screen *ebiten.Image, x, y, w, buttonH float32, label string, bg color.RGBA) {
	mx, my := ebiten.CursorPosition()
	hovered := float32(mx) >= x && float32(mx) <= x+w && float32(my) >= y && float32(my) <= y+buttonH
	fill, stroke := bg, color.RGBA{150, 150, 200, 255}
	if hovered {
		fill, stroke = ui.ButtonHoverFill, ui.ButtonHoverStroke
	}
	h.fillRect(screen, x, y, w, buttonH, fill)
	h.strokeRect(screen, x, y, w, buttonH, 1, stroke)

	// Centrage sommaire du texte
	tw := len(label) * 7
	tx := int(x) + (int(w)-tw)/2
	ty := int(y) + (int(buttonH)+10)/2

	textutil.Draw(screen, label, tx, ty, color.White)
}

// renderEscapeWindow dessine la fenêtre de fin orange de l'évasion par portail.
func (h *HUD) renderEscapeWindow(screen *ebiten.Image) {
	h.fillRect(screen, 0, 0, float32(ui.ScreenWidth), float32(ui.ScreenHeight), color.RGBA{0, 0, 0, 220})

	winW, winH := 600, 420
	x := (ui.ScreenWidth - winW) / 2
	y := (ui.ScreenHeight - winH) / 2

	h.fillRect(screen, float32(x), float32(y), float32(winW), float32(winH), color.RGBA{50, 30, 10, 255})
	h.strokeRect(screen, float32(x), float32(y), float32(winW), float32(winH), 3, color.RGBA{255, 165, 40, 255})

	orange := color.RGBA{255, 180, 60, 255}
	textutil.Draw(screen, i18n.T("escape.title"), x+115, y+45, orange)
	textutil.Draw(screen, i18n.T("escape.sub"), x+100, y+75, color.White)
	textutil.Draw(screen, i18n.T("escape.penalty"), x+100, y+100, color.RGBA{220, 180, 120, 255})

	resourceCount := 0
	creatureCount := 0
	for _, item := range h.world.Player.Inventory.Items {
		switch item.OriginalType {
		case entity.TypeResource:
			resourceCount++
		case entity.TypeCreature:
			creatureCount++
		}
	}

	statsY := y + 135
	textutil.Draw(screen, fmt.Sprintf(i18n.T("victory.resources"), resourceCount), x+100, statsY, color.White)
	textutil.Draw(screen, fmt.Sprintf(i18n.T("victory.creatures"), creatureCount), x+100, statsY+26, color.White)
	textutil.Draw(screen, fmt.Sprintf(i18n.T("victory.combo_bonus"), h.world.Player.Stats.TotalComboBonus), x+100, statsY+52, color.RGBA{150, 200, 255, 255})

	retained := usecase.RetainedRunExperience(h.world.Player.Stats.RunExperience, usecase.OutcomeEscape)
	textutil.Draw(screen, fmt.Sprintf(i18n.T("escape.retained_xp"), retained), x+100, statsY+78, orange)

	finalScore := usecase.FinalScore(h.world.Player.Stats.RunExperience, h.world.Player.Inventory.Items)
	valText := fmt.Sprintf(i18n.T("escape.total_score"), finalScore)
	if h.world.IsCheated {
		valText += i18n.T("victory.cheat_detected")
	}
	textutil.Draw(screen, valText, x+100, statsY+108, color.RGBA{255, 255, 100, 255})

	// Boutons REJOUER / MENU : mêmes rectangles que la fenêtre de victoire.
	btnW, btnH := 160, 40
	bx1 := x + 100
	by := y + 330
	h.fillRect(screen, float32(bx1), float32(by), float32(btnW), float32(btnH), color.RGBA{80, 55, 20, 255})
	h.strokeRect(screen, float32(bx1), float32(by), float32(btnW), float32(btnH), 1, color.White)
	textutil.Draw(screen, i18n.T("victory.replay"), bx1+50, by+25, color.White)

	bx2 := x + 340
	h.fillRect(screen, float32(bx2), float32(by), float32(btnW), float32(btnH), color.RGBA{80, 40, 40, 255})
	h.strokeRect(screen, float32(bx2), float32(by), float32(btnW), float32(btnH), 1, color.White)
	textutil.Draw(screen, i18n.T("victory.menu"), bx2+60, by+25, color.White)

	textutil.Draw(screen, i18n.T("victory.esc_hint"), x+130, y+390, color.RGBA{150, 150, 150, 255})
}

// renderVictoryWindow dessine l'écran de victoire
func (h *HUD) renderVictoryWindow(screen *ebiten.Image) {
	// Overlay plein écran via le buffer pré-alloué
	h.fillRect(screen, 0, 0, float32(ui.ScreenWidth), float32(ui.ScreenHeight), color.RGBA{0, 0, 0, 220})

	winW, winH := 600, 420
	x := (ui.ScreenWidth - winW) / 2
	y := (ui.ScreenHeight - winH) / 2

	h.fillRect(screen, float32(x), float32(y), float32(winW), float32(winH), color.RGBA{20, 40, 20, 255})
	h.strokeRect(screen, float32(x), float32(y), float32(winW), float32(winH), 3, color.RGBA{100, 255, 100, 255})

	textutil.Draw(screen, i18n.T("victory.title"), x+250, y+50, color.RGBA{100, 255, 100, 255})
	textutil.Draw(screen, i18n.T("victory.sub"), x+150, y+80, color.White)
	textutil.Draw(screen, i18n.T("victory.esc_hint"), x+130, y+100, color.RGBA{150, 150, 150, 255})

	// Calcul des gains : l'unique source du score de fin est usecase.FinalScore.
	resourceCount := 0
	creatureCount := 0
	for _, item := range h.world.Player.Inventory.Items {
		switch item.OriginalType {
		case entity.TypeResource:
			resourceCount++
		case entity.TypeCreature:
			creatureCount++
		}
	}

	statsY := y + 150
	textutil.Draw(screen, fmt.Sprintf(i18n.T("victory.resources"), resourceCount), x+100, statsY, color.White)
	textutil.Draw(screen, fmt.Sprintf(i18n.T("victory.creatures"), creatureCount), x+100, statsY+30, color.White)
	textutil.Draw(screen, fmt.Sprintf(i18n.T("victory.combo_bonus"), h.world.Player.Stats.TotalComboBonus), x+100, statsY+60, color.RGBA{150, 200, 255, 255})

	finalScore := usecase.FinalScore(h.world.Player.Stats.RunExperience, h.world.Player.Inventory.Items)
	valText := fmt.Sprintf(i18n.T("victory.total_score"), finalScore)
	if h.world.IsCheated {
		valText += i18n.T("victory.cheat_detected")
	}
	textutil.Draw(screen, valText, x+100, statsY+100, color.RGBA{255, 255, 100, 255})

	unlockHeading, unlockDetails := victoryUnlockMessage(h.world.WorldsCleared)
	textutil.Draw(screen, unlockHeading, x+100, y+270, color.RGBA{180, 255, 180, 255})
	textutil.Draw(screen, unlockDetails, x+100, y+290, color.White)

	// Boutons
	btnW, btnH := 160, 40

	// Bouton REJOUER
	bx1 := x + 100
	by := y + 330
	h.fillRect(screen, float32(bx1), float32(by), float32(btnW), float32(btnH), color.RGBA{40, 80, 40, 255})
	h.strokeRect(screen, float32(bx1), float32(by), float32(btnW), float32(btnH), 1, color.White)
	textutil.Draw(screen, i18n.T("victory.replay"), bx1+50, by+25, color.White)

	// Bouton MENU
	bx2 := x + 340
	h.fillRect(screen, float32(bx2), float32(by), float32(btnW), float32(btnH), color.RGBA{80, 40, 40, 255})
	h.strokeRect(screen, float32(bx2), float32(by), float32(btnW), float32(btnH), 1, color.White)
	textutil.Draw(screen, i18n.T("victory.menu"), bx2+60, by+25, color.White)

	textutil.Draw(screen, i18n.T("victory.esc_hint"), x+130, y+390, color.RGBA{150, 150, 150, 255})
}

func victoryUnlockMessage(victories int) (string, string) {
	active := make([]string, 0, 4)
	if victories >= 1 {
		active = append(active, i18n.T("victory.unlock_specter"))
	}
	if victories >= 2 {
		active = append(active, i18n.T("victory.unlock_moss_monkey"))
	}
	if victories >= 3 {
		active = append(active, i18n.T("victory.unlock_merge"))
	}
	if victories >= 4 {
		active = append(active, i18n.T("victory.unlock_shadowstalker"))
	}

	var newUnlock string
	switch victories {
	case 1:
		newUnlock = i18n.T("victory.unlock_specter")
	case 2:
		newUnlock = i18n.T("victory.unlock_moss_monkey")
	case 3:
		newUnlock = i18n.T("victory.unlock_merge")
	case 4:
		newUnlock = i18n.T("victory.unlock_shadowstalker")
	}

	heading := i18n.T("victory.unlocks")
	if newUnlock != "" {
		heading = fmt.Sprintf(i18n.T("victory.new_unlock"), newUnlock)
	}
	details := i18n.T("victory.unlocks_none")
	if len(active) > 0 {
		details = fmt.Sprintf(i18n.T("victory.unlocks_active"), strings.Join(active, ", "))
	}
	return heading, details
}

func (h *HUD) HandleVictoryClick(mx, my int) string {
	if !h.showVictory {
		return ""
	}

	winW, winH := 600, 420
	x := (ui.ScreenWidth - winW) / 2
	y := (ui.ScreenHeight - winH) / 2

	btnW, btnH := 160, 40
	by := y + 330

	// REJOUER
	bx1 := x + 100
	if mx >= bx1 && mx <= bx1+btnW && my >= by && my <= by+btnH {
		return "replay"
	}

	// MENU
	bx2 := x + 340
	if mx >= bx2 && mx <= bx2+btnW && my >= by && my <= by+btnH {
		return "menu"
	}

	return ""
}

func (h *HUD) HandleGameOverClick(mx, my int) string {
	winW, winH := 600, 400
	x := (ui.ScreenWidth - winW) / 2
	y := (ui.ScreenHeight - winH) / 2

	btnW, btnH := 160, 40
	by := y + 300

	// REJOUER
	bx1 := x + 100
	if mx >= bx1 && mx <= bx1+btnW && my >= by && my <= by+btnH {
		return "replay"
	}

	// MENU
	bx2 := x + 340
	if mx >= bx2 && mx <= bx2+btnW && my >= by && my <= by+btnH {
		return "menu"
	}

	return ""
}

// getGridDetailedCounts retourne le nombre d'entités par type/espèce pour une grille donnée
func (h *HUD) getGridDetailedCounts(gridID string) map[string]int {
	// Reuse cached map instead of allocating a new one each frame
	for k := range h.cachedDetailedCounts {
		delete(h.cachedDetailedCounts, k)
	}

	// Ressources
	for _, e := range h.world.Entities.GetByType(entity.TypeResource) {
		if e.GetGridID() == gridID && e.GetState() != entity.Matched {
			if r, ok := e.(*domain.Resource); ok {
				h.cachedDetailedCounts[r.ResourceType]++
			}
		}
	}
	// Créatures
	for _, e := range h.world.Entities.GetByType(entity.TypeCreature) {
		if e.GetGridID() == gridID && e.GetState() != entity.Matched {
			if c, ok := e.(*domain.Creature); ok {
				h.cachedDetailedCounts[c.Species]++
			}
		}
	}
	// Structures & Portails
	for _, e := range h.world.Entities.GetByType(entity.TypeStructure) {
		if e.GetGridID() == gridID {
			label := "structure"
			if e.HasTag("start_portal") {
				label = "entry_portal"
			} else if e.HasTag("finish_portal") {
				label = "exit_portal"
			} else if e.HasTag("dolmen") {
				label = "dolmen"
			} else if e.HasTag("obelisk") {
				label = "obelisk"
			}
			h.cachedDetailedCounts[label]++
		}
	}
	return h.cachedDetailedCounts
}

// getGridEntityCounts retourne le nombre total de ressources, créatures et structures sur un grid
func (h *HUD) getGridEntityCounts(gridID string) (resCount, creCount, structCount int) {
	for _, e := range h.world.Entities.GetByType(entity.TypeResource) {
		if e.GetGridID() == gridID && e.GetState() != entity.Matched {
			resCount++
		}
	}
	for _, e := range h.world.Entities.GetByType(entity.TypeCreature) {
		if e.GetGridID() == gridID && e.GetState() != entity.Matched {
			creCount++
		}
	}
	for _, e := range h.world.Entities.GetByType(entity.TypeStructure) {
		if e.GetGridID() == gridID {
			structCount++
		}
	}
	return
}

func (h *HUD) renderPortrait(screen *ebiten.Image) {
	// Portrait Holder
	h.strokeRect(screen, ui.PortraitX, ui.PortraitY, ui.PortraitW, ui.PortraitH, 1, color.RGBA{100, 100, 100, 255})

	// Turn and Difficulty (aligned)
	infoX := int(ui.PortraitX) + 60
	infoY := int(ui.PortraitY) + 25
	textutil.Draw(screen, fmt.Sprintf(i18n.T("label.turn"), h.world.Turn), infoX, infoY, color.White)

	diffLabel := i18n.T("profile.difficulty") + ":" + string(h.world.Difficulty.Level)
	dx := infoX + 60
	textutil.Draw(screen, diffLabel, dx, infoY, color.RGBA{255, 200, 100, 255})

	// Niveau du joueur sous DIFFICULTY:XXX
	levelLabel := fmt.Sprintf(i18n.T("label.level"), h.world.Player.Stats.Level)
	textutil.Draw(screen, levelLabel, dx, infoY+18, color.RGBA{255, 220, 100, 255})

	// Ancienne annotation de score à son emplacement d'origine : XP gagnée
	// durant la partie en cours uniquement (XP totale non affichée).
	scoreLabel := fmt.Sprintf(i18n.T("label.score"), h.world.Player.Stats.RunExperience)
	sx := dx - 60
	sy := int(ui.PortraitX) + 45
	textutil.Draw(screen, scoreLabel, sx, sy, color.RGBA{100, 255, 100, 255})

	// Zone de clic pour changer la difficulté (Cartouche)
	// (0,0) est PortraitX, PortraitY. On capture le clic dans HandleClick

	// --- COLUMN LEFT: CONTROLS ---
	y := int(ui.PortraitY) + 85
	textutil.Draw(screen, i18n.T("label.action"), int(ui.PortraitX)+10, y-15, color.RGBA{100, 200, 255, 255})

	controls := []struct {
		key string
		val string
	}{
		{i18n.T("action.click"), ""},
		{i18n.T("action.help"), ""},
		{i18n.T("action.options"), ""},
	}
	for _, c := range controls {
		textutil.Draw(screen, c.key, int(ui.PortraitX)+10, y, color.RGBA{160, 160, 160, 255})
		y += 18
	}

	// --- COLUMN RIGHT: CURRENT GRID DETAILS ---
	rx := int(ui.PortraitX) + 125
	ry := int(ui.PortraitY) + 85
	textutil.Draw(screen, i18n.T("label.in_zone"), rx, ry-15, color.RGBA{100, 200, 255, 255})

	counts := h.getGridDetailedCounts(h.world.CurrentGridID)

	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		label := strings.Title(strings.ReplaceAll(k, "_", " "))
		if len(label) > 12 {
			label = label[:12]
		}
		info := fmt.Sprintf("%s:%d", label, counts[k])
		textutil.Draw(screen, info, rx, ry, color.White)
		ry += 16
		if ry > int(ui.PortraitY)+int(ui.PortraitH)-40 {
			break
		}
	}

	if len(keys) == 0 {
		textutil.Draw(screen, i18n.T("label.empty_zone"), rx, ry, color.RGBA{150, 150, 150, 255})
	}

	// Indicateur d'objectif en bas du cadre portrait : seuil de paires
	// pour ouvrir la navigation et progression courante.
	textutil.Draw(screen, h.objectiveText(), int(ui.PortraitX)+10, int(ui.PortraitY)+int(ui.PortraitH)-12, color.RGBA{255, 220, 100, 255})
}

// objectiveText formate l'objectif affiché en bas du portrait :
// - zone de commencement ou zone vide : changer de zone ;
// - zone de fin : partir du plan ;
// - sinon : seuil et progression de paires à réaliser.
func (h *HUD) objectiveText() string {
	if h.world == nil {
		return ""
	}
	gridID := h.world.CurrentGridID
	if !h.world.IsArcade {
		if plane := h.world.DreamPlane; plane != nil {
			if gridID == plane.EndZoneID {
				return i18n.T("objective.leave_plane")
			}
			if gridID == plane.StartZoneID {
				return i18n.T("objective.change_zone")
			}
		}
		if h.isGridEmptyOfPairables(gridID) {
			return i18n.T("objective.change_zone")
		}
	}
	target, done := h.world.RequiredPairsForNavigation(gridID)
	return fmt.Sprintf(i18n.T("objective.pairs"), target, done, target)
}

// isGridEmptyOfPairables indique si la grille ne contient plus aucune
// créature ni ressource appairable.
func (h *HUD) isGridEmptyOfPairables(gridID string) bool {
	grid, ok := h.world.GetGrid(gridID)
	if !ok {
		return true
	}
	for _, plot := range grid.Plots {
		for _, id := range plot.EntitiesID {
			if ent, ok := h.world.Entities.Get(entity.ID(id)); ok &&
				(ent.GetType() == entity.TypeCreature || ent.GetType() == entity.TypeResource) {
				return false
			}
		}
	}
	return true
}

// PortraitButtonAt identifie les boutons "M" (menu) et "F/W" (plein écran).
func (h *HUD) PortraitButtonAt(x, y int) string {
	if ui.IsFullscreenButtonAt(x, y) {
		return "fullscreen"
	}
	mxIcon := ui.PortraitX + ui.MenuIconRelativeX
	myIcon := ui.PortraitY + ui.MenuIconRelativeY
	if x >= mxIcon && x <= mxIcon+ui.MenuIconSize && y >= myIcon && y <= myIcon+ui.MenuIconSize {
		return "menu"
	}
	return ""
}

func (h *HUD) renderPortraitButtons(screen *ebiten.Image) {
	modalOpen := h.IsModalOpen() || (h.world != nil && h.world.Debug.Visible)
	cx, cy := ebiten.CursorPosition()

	// Menu Icon ("M")
	mxIcon := ui.PortraitX + ui.MenuIconRelativeX
	myIcon := ui.PortraitY + ui.MenuIconRelativeY
	h.fillRect(screen, float32(mxIcon), float32(myIcon), float32(ui.MenuIconSize), float32(ui.MenuIconSize), color.RGBA{150, 150, 150, 255})
	if !modalOpen && cx >= mxIcon && cx <= mxIcon+ui.MenuIconSize && cy >= myIcon && cy <= myIcon+ui.MenuIconSize {
		h.strokeRect(screen, float32(mxIcon), float32(myIcon), float32(ui.MenuIconSize), float32(ui.MenuIconSize), 2, ui.ButtonHoverStroke)
	}
	textutil.Draw(screen, "M", int(mxIcon)+15, int(myIcon)+23, color.Black)

	// Bouton plein écran "F"/"W" (survol inhibé sous modale).
	ui.DrawFullscreenButtonWithHover(screen, !modalOpen)
}

func (h *HUD) renderInventory(screen *ebiten.Image) {
	// Inventory Panel border
	panelClr := color.RGBA{100, 100, 100, 255}
	inv := h.world.Player.Inventory

	// Orange if full
	if inv.IsFull() {
		panelClr = color.RGBA{255, 165, 0, 255} // Orange
	}

	if h.fullFeedbackTimer > 0 {
		if h.fullFeedbackTimer%10 < 5 {
			panelClr = color.RGBA{255, 100, 0, 255} // Flash Orange/Darker Orange
		}
	}
	h.strokeRect(screen, ui.InventoryX, ui.InventoryY, ui.InventoryW, ui.InventoryH, 1, panelClr)
	textutil.Draw(screen, i18n.T("label.inventory"), int(ui.InventoryX)+10, int(ui.InventoryY)+20, color.RGBA{100, 200, 255, 255})

	items := inv.Items

	// 1. Dessiner les slots dans le buffer offscreen via le BoardRenderer pour le TILT
	h.inventoryOffscreen.Fill(color.Transparent)
	if h.renderer != nil {
		h.renderer.RenderInventoryLoot(h.inventoryOffscreen, h.world, h.selectedLootIndex, h.selectedLoots)
	}

	// 2. Afficher le buffer
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(ui.InventoryX, ui.InventoryY+40)
	screen.DrawImage(h.inventoryOffscreen, op)

	// 3. Loot counter et bouton X (mode suppression)
	lcx := ui.InventoryX + ui.LootCounterRelativeX
	lcy := ui.InventoryY + ui.LootCounterRelativeY
	h.fillRect(screen, float32(lcx), float32(lcy), float32(ui.LootCounterSize), float32(ui.LootCounterSize), color.RGBA{50, 50, 50, 255})
	textutil.Draw(screen, fmt.Sprintf("%d", len(items)), int(lcx)+15, int(lcy)+25, color.White)

	xRect := ui.DeleteLootButtonRect()
	btnXClr := color.RGBA{150, 50, 50, 255}
	if h.deleteMode || len(h.selectedLoots) > 0 {
		btnXClr = color.RGBA{255, 50, 50, 255} // Rouge vif : mode suppression actif
	}
	h.fillRect(screen, float32(xRect.X), float32(xRect.Y), float32(ui.DeleteLootSize), float32(ui.DeleteLootSize), btnXClr)
	if h.deleteMode {
		h.strokeRect(screen, float32(xRect.X), float32(xRect.Y), float32(ui.DeleteLootSize), float32(ui.DeleteLootSize), 2, color.RGBA{255, 220, 220, 255})
	}
	textutil.Draw(screen, i18n.T("btn.close"), xRect.X+15, xRect.Y+25, color.White)

	if inv.IsFull() {
		textutil.Draw(screen, i18n.T("label.inventory_full"), int(ui.InventoryX)+ui.InventoryW/2-15, int(ui.InventoryY)+ui.InventoryH-10, color.RGBA{255, 165, 0, 255})
	}
}

// renderGauges dessine les jauges HP/Mana/Sanity
func (h *HUD) renderGauges(screen *ebiten.Image) {
	// Gauges Holder
	h.drawRectStroke(screen, float32(ui.GaugesX), float32(ui.GaugesY), float32(ui.GaugesW), float32(ui.GaugesH), 1, color.RGBA{100, 100, 100, 255})

	p := h.world.Player
	if p == nil {
		return
	}

	// Health gauge
	hpColor := color.RGBA{R: 255, G: 50, B: 50, A: 255}
	if h.toxicIntensity > 0 {
		// Interpolation vers le rose (255, 100, 200)
		factor := h.toxicIntensity / 5.0 // Capé à 5 stacks pour le max feedback
		if factor > 1.0 {
			factor = 1.0
		}
		hpColor.G = uint8(50 + factor*50)
		hpColor.B = uint8(50 + factor*150)
	}
	h.drawVerticalGauge(screen, ui.GaugesX+ui.HealthGaugeRelativeX, ui.GaugesY+ui.HealthGaugeRelativeY, i18n.T("label.hp"), p.Stats.Health, p.Stats.MaxHealth, hpColor, 0, h.potentialRiskHealth, true)

	// Mana gauge
	h.drawVerticalGauge(screen, ui.GaugesX+ui.ManaGaugeRelativeX, ui.GaugesY+ui.ManaGaugeRelativeY, i18n.T("label.mana"), p.Stats.Mana, p.Stats.MaxMana, color.RGBA{R: 50, G: 50, B: 255, A: 255}, h.potentialCostMana, h.potentialRiskMana, true)

	// Sanity gauge (avec pulse si panique)
	var sanityX float64 = ui.GaugesX + ui.SanityGaugeRelativeX
	var sanityY float64 = ui.GaugesY + ui.SanityGaugeRelativeY
	if h.getTimerPanic != nil && h.getTimerPanic() {
		// Phase de panique : la jauge de santé mentale tremble de plus en plus fort
		offset := h.computePanicOffset()
		sanityX += offset
	}
	h.drawVerticalGauge(screen, sanityX, sanityY, i18n.T("label.sanity"), p.Stats.Sanity, p.Stats.MaxSanity, color.RGBA{R: 50, G: 255, B: 50, A: 255}, h.potentialCostSanity, 0, false)
}

// computePanicOffset calcule un décalage oscillant dont l'amplitude augmente
// à mesure que le timer approche de 0 (entre 3s et 0s).
func (h *HUD) computePanicOffset() float64 {
	if h.getTimerRemaining == nil {
		return 0
	}
	remaining := h.getTimerRemaining()
	if remaining <= 0 || remaining >= 3.0 {
		return 0
	}
	// Intensité inversement proportionnelle au temps restant
	intensity := (3.0 - remaining) / 3.0 // 0.0 → 1.0
	maxAmp := 6.0 * intensity            // amplitude max 6 px
	freq := 0.4 + (intensity * 0.6)      // fréquence accélère
	return math.Sin(float64(h.pulseFrame)*freq) * maxAmp
}

func (h *HUD) drawVerticalGauge(screen *ebiten.Image, x, y float64, label string, val, max int, clr color.Color, cost, riskValue int, risk bool) {
	// Gauge Holder background
	h.drawSolidRect(screen, float32(x), float32(y), float32(ui.GaugeW), float32(ui.GaugeH), color.RGBA{30, 30, 30, 255})

	// Les jauges prennent désormais toute la hauteur disponible (ui.GaugeH)
	totalPx := float32(ui.GaugeH)

	var fillHeight float32
	if max > 0 {
		fillHeight = (float32(val) / float32(max)) * totalPx
	}

	// Draw background of the actual gauge (fond gris clair pour la partie vide)
	h.drawSolidRect(screen, float32(x), float32(y), float32(ui.GaugeW), totalPx, color.RGBA{50, 50, 50, 255})

	// Fill from bottom
	h.drawSolidRect(screen, float32(x), float32(y+float64(totalPx-fillHeight)), float32(ui.GaugeW), fillHeight, clr)

	// Les overlays suivent le sommet actuel de la jauge remplie.
	costPx := gaugeOverlayPixels(cost, max, totalPx)
	riskPx := gaugeOverlayPixels(riskValue, max, totalPx)
	overlayY := y + float64(totalPx-fillHeight)
	usedPx := float32(0)
	if costPx > 0 {
		if overlayY+float64(costPx) > y+float64(totalPx) {
			costPx = float32(y + float64(totalPx) - overlayY)
		}
		h.drawSolidRect(screen, float32(x), float32(overlayY), float32(ui.GaugeW), costPx, color.RGBA{255, 255, 255, 255})
		usedPx = costPx
	}
	if riskPx > 0 {
		riskY := overlayY + float64(usedPx)
		if riskY+float64(riskPx) > y+float64(totalPx) {
			riskPx = float32(y + float64(totalPx) - riskY)
		}
		if riskPx > 0 {
			riskAsset := "gauge_risk_low"
			// Alterne les deux assets toutes 90 frames (~1,5 s) afin de rendre
			// l'estimation visible, transparente et nettement clignotante.
			if (h.pulseFrame/90)%2 == 1 {
				riskAsset = "gauge_risk_high"
			}
			h.drawAssetRect(screen, float32(x), float32(riskY), float32(ui.GaugeW), riskPx, riskAsset)
		}
	}

	// Label
	textutil.Draw(screen, label, int(x)+25, int(y)+int(ui.GaugeH)+15, color.White)
}

func (h *HUD) drawAssetRect(dst *ebiten.Image, x, y, w, height float32, asset string) {
	pixel := h.assets.GetImage(asset)
	if pixel == nil || w <= 0 || height <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(height))
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(pixel, op)
}

func (h *HUD) drawSolidRect(dst *ebiten.Image, x, y, w, height float32, clr color.Color) {
	pixel := h.assets.GetImage("white")
	if pixel == nil || w <= 0 || height <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(height))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	dst.DrawImage(pixel, op)
}

func (h *HUD) drawRectStroke(dst *ebiten.Image, x, y, w, height, thickness float32, clr color.Color) {
	h.drawSolidRect(dst, x, y, w, thickness, clr)
	h.drawSolidRect(dst, x, y+height-thickness, w, thickness, clr)
	h.drawSolidRect(dst, x, y, thickness, height, clr)
	h.drawSolidRect(dst, x+w-thickness, y, thickness, height, clr)
}

func (h *HUD) renderMiniMap(screen *ebiten.Image) {
	// Minimap Holder (270x270 at 1000, 440)
	h.drawRectStroke(screen, float32(ui.MinimapX), float32(ui.MinimapY), float32(ui.MinimapW), float32(ui.MinimapH), 1, color.RGBA{100, 100, 100, 255})

	if h.world.DreamPlane == nil {
		return
	}

	plane := h.world.DreamPlane
	currentGridID := h.world.CurrentGridID
	currentCoords, ok := plane.Coords[currentGridID]
	if !ok {
		return
	}

	const (
		cellSize = 30
		nodeSize = 26
		padding  = 2
		halfGrid = 4 // Centre d'une grille 9x9
	)

	// Couleurs
	adjColor := color.RGBA{60, 60, 65, 255}
	visitedColor := color.RGBA{40, 40, 50, 255}
	currentColor := color.RGBA{220, 200, 50, 255}
	lineColor := color.RGBA{70, 70, 80, 255}

	// 1. Dessiner d'abord les connexions (edges) pour qu'elles soient sous les nodes
	for id, coords := range plane.Coords {
		state := plane.DiscoveryStates[id]
		if state == board.StateHidden {
			continue
		}

		localX := halfGrid + (coords.X - currentCoords.X)
		localY := halfGrid + (coords.Y - currentCoords.Y)

		if localX < 0 || localX >= 9 || localY < 0 || localY >= 9 {
			continue
		}

		// Connexions sortantes
		if conns, ok := plane.Connections[id]; ok {
			for _, targetID := range conns {
				targetState := plane.DiscoveryStates[targetID]
				if targetState == board.StateHidden {
					continue
				}

				targetCoords := plane.Coords[targetID]
				targetLocalX := halfGrid + (targetCoords.X - currentCoords.X)
				targetLocalY := halfGrid + (targetCoords.Y - currentCoords.Y)

				if targetLocalX < 0 || targetLocalX >= 9 || targetLocalY < 0 || targetLocalY >= 9 {
					continue
				}

				// On ne dessine l'edge qu'une seule fois (par ID)
				if id < targetID {
					x1 := float32(ui.MinimapX + float64(localX*cellSize) + 15)
					y1 := float32(ui.MinimapY + float64(localY*cellSize) + 15)
					x2 := float32(ui.MinimapX + float64(targetLocalX*cellSize) + 15)
					y2 := float32(ui.MinimapY + float64(targetLocalY*cellSize) + 15)

					vector.StrokeLine(screen, x1, y1, x2, y2, 2, lineColor, true)
				}
			}
		}
	}

	// 2. Dessiner les nodes
	for id, coords := range plane.Coords {
		state := plane.DiscoveryStates[id]
		if state == board.StateHidden {
			continue
		}

		localX := halfGrid + (coords.X - currentCoords.X)
		localY := halfGrid + (coords.Y - currentCoords.Y)

		if localX < 0 || localX >= 9 || localY < 0 || localY >= 9 {
			continue
		}

		nx := float32(ui.MinimapX + float64(localX*cellSize) + padding)
		ny := float32(ui.MinimapY + float64(localY*cellSize) + padding)

		isCurrent := id == currentGridID

		// Fond du node
		var bgColor color.Color
		if isCurrent {
			bgColor = color.RGBA{45, 40, 20, 255}
		} else if state == board.StateVisited {
			bgColor = visitedColor
		} else {
			bgColor = adjColor
		}

		h.drawSolidRect(screen, nx, ny, nodeSize, nodeSize, bgColor)

		// Bordure
		bColor := lineColor
		bWidth := float32(1)
		if isCurrent {
			bColor = currentColor
			bWidth = 2
			// Effet de pulsation (Halo doré)
			pulse := float32(math.Sin(float64(h.pulseFrame)*0.1)*1.5 + 1.5)
			h.drawRectStroke(screen, nx-pulse/2, ny-pulse/2, nodeSize+pulse, nodeSize+pulse, 1, color.RGBA{255, 220, 50, 100})
		}
		h.drawRectStroke(screen, nx, ny, nodeSize, nodeSize, bWidth, bColor)

		// Icône du biome (si Visited ou Current)
		if state == board.StateVisited || isCurrent {
			grid, ok := h.world.GetGrid(id)
			if ok && h.assets != nil {
				icon := h.assets.GetImage("minimap_" + string(grid.Biome))
				if icon != nil {
					op := &ebiten.DrawImageOptions{}
					// Centrer pour la rotation
					op.GeoM.Translate(-nodeSize/2, -nodeSize/2)
					// Rotation basée sur MainBearing
					op.GeoM.Rotate(float64(grid.MainBearing) * (math.Pi / 2))
					// Replacer
					op.GeoM.Translate(nodeSize/2, nodeSize/2)

					op.GeoM.Translate(float64(nx), float64(ny))
					if isCurrent {
						op.ColorScale.ScaleWithColor(color.RGBA{255, 255, 180, 255})
					} else {
						op.ColorScale.ScaleWithColor(color.RGBA{160, 160, 180, 255})
					}
					screen.DrawImage(icon, op)
				}
			}
		}
	}
}

func (h *HUD) renderDetailWindow(screen *ebiten.Image) {
	winW, winH, winX, winY := h.detailModalGeometry()

	// Fond translucide
	h.fillRect(screen, float32(winX), float32(winY), float32(winW), float32(winH), color.RGBA{10, 10, 20, 230})
	h.strokeRect(screen, float32(winX), float32(winY), float32(winW), float32(winH), 2, color.RGBA{100, 100, 150, 255})

	// Titre
	textutil.Draw(screen, i18n.T("stats.title"), winX+20, winY+30, color.RGBA{100, 200, 255, 255})

	// Icone fermer (X)
	h.drawCloseButton(screen, winW, winH)

	// Liste des zones
	dy := winY + 70
	for _, gridID := range h.world.GridOrder {
		resCount, creCount, structCount := h.getGridEntityCounts(gridID)

		info := fmt.Sprintf("%-15s R:%d C:%d S:%d", gridID, resCount, creCount, structCount)
		var clr color.Color = color.White
		if gridID == h.world.CurrentGridID {
			clr = color.RGBA{255, 255, 0, 255}
		}
		textutil.Draw(screen, info, winX+30, dy, clr)
		dy += 20
	}
}

type helpKeyEntry struct {
	key     string
	desc    string
	isCheat bool
}

type helpSection struct {
	title   string
	entries []helpKeyEntry
}

func (h *HUD) buildHelpSections() []helpSection {
	return []helpSection{
		{
			title: i18n.T("help.nav_actions"),
			entries: []helpKeyEntry{
				{key: i18n.T("help.key_wasd"), desc: i18n.T("help.desc_move")},
				{key: i18n.T("help.key_left_click"), desc: i18n.T("help.desc_open")},
				{key: i18n.T("help.key_space"), desc: i18n.T("help.desc_end_turn")},
				{key: i18n.T("help.key_f11"), desc: i18n.T("help.desc_fullscreen")},
			},
		},
		{
			title: i18n.T("help.info_windows"),
			entries: []helpKeyEntry{
				{key: i18n.T("help.key_h"), desc: i18n.T("help.desc_help")},
				{key: i18n.T("help.key_i"), desc: i18n.T("help.desc_zone_stats")},
				{key: i18n.T("help.key_l"), desc: i18n.T("help.desc_inventory")},
				{key: i18n.T("help.key_t"), desc: i18n.T("help.desc_atlas")},
				{key: i18n.T("help.key_f12"), desc: i18n.T("help.desc_options")},
				{key: i18n.T("help.key_esc"), desc: i18n.T("help.desc_menu")},
			},
		},
		{
			title: i18n.T("help.effect_tests"),
			entries: []helpKeyEntry{
				{key: i18n.T("help.key_rotate"), desc: i18n.T("help.desc_rotate")},
			},
		},
		{
			title: i18n.T("help.special_commands"),
			entries: []helpKeyEntry{
				{key: i18n.T("help.key_zone_change"), desc: i18n.T("help.desc_zone_change"), isCheat: true},
				{key: i18n.T("help.key_reset_rot"), desc: i18n.T("help.desc_reset_rot"), isCheat: true},
				{key: i18n.T("help.key_fill_inv"), desc: i18n.T("help.desc_fill_inv"), isCheat: true},
				{key: i18n.T("help.key_difficulty"), desc: i18n.T("help.desc_difficulty"), isCheat: true},
				{key: i18n.T("help.key_reveal_all"), desc: i18n.T("help.desc_reveal_all"), isCheat: true},
				{key: i18n.T("help.key_unseal"), desc: i18n.T("help.desc_unseal"), isCheat: true},
				{key: i18n.T("help.key_toggle_blocked"), desc: i18n.T("help.desc_toggle_blocked"), isCheat: true},
				{key: i18n.T("help.key_spawn_random"), desc: i18n.T("help.desc_spawn_random"), isCheat: true},
				{key: i18n.T("help.key_increment_combo"), desc: i18n.T("help.desc_increment_combo"), isCheat: true},
				{key: i18n.T("help.key_spawn_all"), desc: i18n.T("help.desc_spawn_all"), isCheat: true},
				{key: i18n.T("help.key_clear_board"), desc: i18n.T("help.desc_clear_board"), isCheat: true},
			},
		},
	}
}

func formatHelpKeyLine(entry helpKeyEntry) string {
	desc := entry.desc
	if entry.isCheat {
		desc = i18n.T("help.cheat_prefix") + desc
	}
	return fmt.Sprintf("%-10s: %s", entry.key, desc)
}

func (h *HUD) helpModalGeometry() (winW, winH, winX, winY int) {
	sections := h.buildHelpSections()
	var lines []string
	var heights []int

	for idx, sec := range sections {
		lines = append(lines, sec.title)
		heights = append(heights, 22)

		for _, entry := range sec.entries {
			lines = append(lines, formatHelpKeyLine(entry))
			heights = append(heights, 18)
		}

		if idx < len(sections)-1 {
			lines = append(lines, "")
			heights = append(heights, 10)
		}
	}

	return computeModalGeometry(modalSpec{
		minW:              400,
		minH:              580,
		padX:              30,
		padY:              70,
		lines:             lines,
		lineHeights:       heights,
		defaultLineHeight: 18,
	})
}

func (h *HUD) renderHelpWindow(screen *ebiten.Image) {
	winW, winH, winX, winY := h.helpModalGeometry()

	// Fond translucide (Yellow/Orange theme)
	h.fillRect(screen, float32(winX), float32(winY), float32(winW), float32(winH), color.RGBA{30, 25, 10, 230})
	h.strokeRect(screen, float32(winX), float32(winY), float32(winW), float32(winH), 2, color.RGBA{200, 150, 50, 255})

	// Titre
	textutil.Draw(screen, i18n.T("help.title"), winX+20, winY+30, color.RGBA{255, 200, 50, 255})

	// Icone fermer (X)
	h.drawCloseButton(screen, winW, winH)

	sections := h.buildHelpSections()
	dy := winY + 70

	for idx, sec := range sections {
		textutil.Draw(screen, sec.title, winX+20, dy, color.RGBA{100, 200, 255, 255})
		dy += 22

		for _, entry := range sec.entries {
			clr := color.RGBA{200, 200, 200, 255}
			if entry.isCheat {
				clr = color.RGBA{255, 100, 100, 255}
			}
			textutil.Draw(screen, formatHelpKeyLine(entry), winX+30, dy, clr)
			dy += 18
		}

		if idx < len(sections)-1 {
			dy += 10
		}
	}
}

func (h *HUD) renderInventoryWindow(screen *ebiten.Image) {
	winW, winH, winX, winY := h.inventoryModalGeometry()

	// Fond translucide
	h.fillRect(screen, float32(winX), float32(winY), float32(winW), float32(winH), color.RGBA{10, 20, 10, 230})
	h.strokeRect(screen, float32(winX), float32(winY), float32(winW), float32(winH), 2, color.RGBA{100, 150, 100, 255})

	// Titre
	textutil.Draw(screen, i18n.T("inventory.title"), winX+20, winY+30, color.RGBA{100, 255, 100, 255})

	// Icone fermer (X)
	h.drawCloseButton(screen, winW, winH)

	// Liste des items
	inv := h.world.Player.Inventory
	dy := winY + 70

	if len(inv.Items) == 0 {
		textutil.Draw(screen, i18n.T("inventory.empty"), winX+30, dy, color.RGBA{150, 150, 150, 255})
		return
	}

	// Groupement par nom pour la liste détaillée
	counts := make(map[string]int)
	for _, item := range inv.Items {
		counts[item.Name]++
	}

	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		info := fmt.Sprintf("%-20s x%d", k, counts[k])
		textutil.Draw(screen, info, winX+30, dy, color.White)
		dy += 20
		if dy > winY+winH-20 {
			break
		}
	}
}

// HandleClick gère les clics sur les éléments de l'HUD
func (h *HUD) HandleClick(x, y int) bool {
	// NOUVEAU: Interception par les fenêtres de debug/difficulté
	if h.debugWindow != nil && h.world != nil && h.world.Debug.Visible {
		// Clic hors de la console F12 : ferme uniquement la console.
		if !h.debugWindow.HandleClick(x, y) {
			h.world.Debug.Visible = false
		}
		return true
	}
	if h.DiffSelection != nil && h.DiffSelection.visible {
		if h.DiffSelection.HandleCloseClick(x, y) {
			return true
		}
		if level, ok := h.DiffSelection.HandleClick(x, y); ok {
			if h.world.IsArcade {
				h.DiffSelection.SetVisible(false)
				return true
			}
			// On applique le changement
			h.world.Difficulty = meta.GetSettings(level)

			// Si un callback est enregistré (ex: pour démarrer la partie), on l'appelle
			if h.DiffSelection.OnSelected != nil {
				h.DiffSelection.OnSelected(level)
			}

			h.DiffSelection.SetVisible(false)
			return true
		}
		return true // On consomme le clic pour éviter d'interagir avec le plateau sous la modale
	}

	// Interception par l'Atlas des Assets
	if h.showAssetsDetails {
		winW, winH := 800, 500
		wx := (ui.ScreenWidth - winW) / 2
		wy := (ui.ScreenHeight - winH) / 2
		fx, fy := float32(x), float32(y)

		// Bouton Fermer (X) ou clic en dehors de la fenêtre
		if closeButtonRect(winW, winH).contains(x, y) || !modalBounds(winW, winH).contains(x, y) {
			h.showAssetsDetails = false
			return true
		}

		// Définition des stades par ressource (pour navigation dans l'atlas)
		resourceStages := map[string][]string{
			"resource_dreamberry":      {"bourgeon", "fleur", "fruit", "gâté"},
			"resource_whispering_herb": {"graine", "pousse", "mature"},
			"resource_void_bloom":      {"graine", "éclosion", "pleine"},
			"resource_moss_truffle":    {"bourgeon", "pousse", "mature"},
			"resource_echo_crystal":    {"vibrant", "résonnant"},
			"resource_sand_core":       {"instable", "stable"},
		}

		// Liste des assets à montrer
		allAssets := []struct {
			name string
			key  string
		}{
			{"Std Tile Back", "tile_hidden"},
			{"Revealed Tile", "tile_revealed"},
			{"Merge Tile Lv.1", "tile_cumul_1"},
			{"Merge Tile Lv.2", "tile_cumul_2"},
			{"Matched Tile", "tile_matched"},
			{"Trap Tile", "tile_trap"},
			{"Blocked Tile", "tile_blocked"},
			{"Sealed Tile", "tile_sealed"},
			{"Portal", "tile_portal"},
			{"Exit", "tile_exit"},
			{"Empty Tile", "square_empty"},
			{"Mud Trail", "mud"},
			{"Claw Mark", "claws"},
			{"Broken Grass", "broken_grass"},
			{"Footprints", "footprints"},
			{"Attack Beam", "intent_beam"},
			{"Lumifly", "creature_lumifly"},
			{"Shadowstalker", "creature_shadowstalker"},
			{"Burrower", "creature_burrower"},
			{"Flutterwing", "creature_flutterwing"},
			{"Fleeing Sprite", "creature_fleeing_sprite"},
			{"Specter", "creature_specter"},
			{"Echo Hound", "creature_echo_hound"},
			{"Moss Monkey", "creature_moss_monkey"},
			{"Stonewarden", "creature_stonewarden"},
			{"Dreamberry", "resource_dreamberry"},
			{"Moonstone", "resource_moonstone"},
			{"Whisper Herb", "resource_whispering_herb"},
			{"Shard", "resource_crystal_shard"},
			{"Moss Truffle", "resource_moss_truffle"},
			{"Void Bloom", "resource_void_bloom"},
			{"Echo Crystal", "resource_echo_crystal"},
			{"Sand Core", "resource_sand_core"},
			{"Shadow Essence", "resource_shadow_essence"},
		}

		// Boutons Pagination
		itemsPerPage := 15
		maxPage := (len(allAssets) - 1) / itemsPerPage

		// Bouton Précédent
		if h.assetPage > 0 {
			if fx >= float32(wx+20) && fx <= float32(wx+120) && fy >= float32(wy+winH-40) && fy <= float32(wy+winH-15) {
				h.assetPage--
				return true
			}
		}

		// Bouton Suivant
		if h.assetPage < maxPage {
			if fx >= float32(wx+winW-120) && fx <= float32(wx+winW-20) && fy >= float32(wy+winH-40) && fy <= float32(wy+winH-15) {
				h.assetPage++
				return true
			}
		}

		colWidth := 150
		rowHeight := 140
		itemsPerRow := 5

		startIdx := h.assetPage * itemsPerPage
		endIdx := startIdx + itemsPerPage
		if endIdx > len(allAssets) {
			endIdx = len(allAssets)
		}

		for i := startIdx; i < endIdx; i++ {
			asset := allAssets[i]
			stages, hasStages := resourceStages[asset.key]
			if !hasStages {
				continue
			}

			localIdx := i - startIdx
			row := localIdx / itemsPerRow
			col := localIdx % itemsPerRow

			ax := wx + 30 + col*colWidth
			ay := wy + 60 + row*rowHeight

			// Zone de la flèche gauche
			leftArrowX := ax + 2
			leftArrowY := ay + 78
			if int(fx) >= leftArrowX && int(fx) <= leftArrowX+10 && int(fy) >= leftArrowY-10 && int(fy) <= leftArrowY+5 {
				idx := h.resourceStageIndex[asset.key]
				idx--
				if idx < 0 {
					idx = len(stages) - 1
				}
				h.resourceStageIndex[asset.key] = idx
				return true
			}

			// Zone de la flèche droite
			rightArrowX := ax + 78
			rightArrowY := ay + 78
			if int(fx) >= rightArrowX && int(fx) <= rightArrowX+10 && int(fy) >= rightArrowY-10 && int(fy) <= rightArrowY+5 {
				idx := h.resourceStageIndex[asset.key]
				idx++
				if idx >= len(stages) {
					idx = 0
				}
				h.resourceStageIndex[asset.key] = idx
				return true
			}
		}

		return true // Consomme tout clic dans la fenêtre
	}

	if h.showHelp {
		winW, winH, _, _ := h.helpModalGeometry()
		return h.handleModalCloseOrOutside(x, y, winW, winH, func() {
			h.showHelp = false
		})
	}

	if h.showDetails {
		winW, winH, _, _ := h.detailModalGeometry()
		return h.handleModalCloseOrOutside(x, y, winW, winH, func() {
			h.showDetails = false
		})
	}

	if h.showInventoryDetails {
		winW, winH, _, _ := h.inventoryModalGeometry()
		return h.handleModalCloseOrOutside(x, y, winW, winH, func() {
			h.showInventoryDetails = false
		})
	}

	// Clic sur l'icône Menu (M) dans le portrait
	mxIcon := ui.PortraitX + ui.MenuIconRelativeX
	myIcon := ui.PortraitY + ui.MenuIconRelativeY
	fx, fy := float64(x), float64(y)
	if fx >= float64(mxIcon) && fx <= float64(mxIcon)+ui.MenuIconSize &&
		fy >= float64(myIcon) && fy <= float64(myIcon)+ui.MenuIconSize {
		if h.OnMenuClick != nil {
			h.OnMenuClick()
		}
		return true
	}

	// Clic sur l'icône Fullscreen (F/W), commune à tous les écrans.
	if ui.IsFullscreenButtonAt(x, y) {
		ui.ToggleFullscreen()
		return true
	}

	// Isolation complète du bouton X : testé AVANT la zone des slots, qu'il recouvre.
	if ui.IsDeleteLootButtonAt(x, y) {
		h.handleDeleteButtonClick()
		return true
	}

	// Gestion du clic sur l'inventaire
	if float64(x) >= ui.InventoryX && float64(x) <= ui.InventoryX+ui.InventoryW &&
		float64(y) >= ui.InventoryY && float64(y) <= ui.InventoryY+ui.InventoryH {

		// Détection clic sur les slots (Zone slots commence à InventoryY + 40)
		slotZoneY := float64(ui.InventoryY + 40)
		if float64(y) >= slotZoneY && float64(y) <= slotZoneY+331 {
			localY := float64(y) - slotZoneY + h.world.Player.Inventory.ScrollOffset
			localX := float64(x) - float64(ui.InventoryX) - 5

			rowH := ui.LootSlotSize + ui.LootSlotPadding
			row := int(localY / rowH)
			col := int(localX / rowH)

			if col >= 0 && col < ui.LootSlotsPerRow {
				idx := row*ui.LootSlotsPerRow + col
				if idx >= 0 && idx < len(h.world.Player.Inventory.Items) {
					if h.deleteMode {
						// Mode suppression : bascule de la bordure rouge, jamais d'usage.
						h.toggleLootDeletion(idx)
						return true
					}
					// Mode utilisation : sélection pour USAGE (Bordure bleue)
					h.selectedLootIndex = idx
					return true
				}
			}
		}

		// Clic ailleurs dans l'inventaire (hors X et hors slots) : annule le mode
		wasDeleteMode := h.deleteMode
		h.CancelDeleteMode()
		h.selectedLootIndex = -1
		return wasDeleteMode
	}

	// Clic en dehors de l'inventaire : annule le mode suppression sans déclencher d'action
	wasDeleteMode := h.deleteMode
	h.CancelDeleteMode()
	h.selectedLootIndex = -1
	return wasDeleteMode
}

// HandleScroll gère le scroll sur l'inventaire
func (h *HUD) HandleScroll(x, y int) {
	if float64(x) >= ui.InventoryX && float64(x) <= ui.InventoryX+ui.InventoryW &&
		float64(y) >= ui.InventoryY && float64(y) <= ui.InventoryY+ui.InventoryH {
		_, dy := ebiten.Wheel()
		if dy != 0 {
			inv := &h.world.Player.Inventory
			// Défilement de 20 pixels par cran de molette
			inv.ScrollOffset -= dy * 20

			// Calcul de la hauteur totale du contenu
			totalRows := float64((inv.MaxSize + ui.LootSlotsPerRow - 1) / ui.LootSlotsPerRow)
			rowH := ui.LootSlotSize + ui.LootSlotPadding
			totalHeight := totalRows * rowH
			viewportHeight := 331.0

			// Clamp scroll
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
	}
}

func (h *HUD) detailModalGeometry() (winW, winH, winX, winY int) {
	lines := []string{i18n.T("stats.title")}
	for _, gridID := range h.world.GridOrder {
		resCount, creCount, structCount := h.getGridEntityCounts(gridID)
		lines = append(lines, fmt.Sprintf("%-15s R:%d C:%d S:%d", gridID, resCount, creCount, structCount))
	}

	return computeModalGeometry(modalSpec{
		minW:              320,
		minH:              450,
		padX:              30,
		padY:              70,
		lines:             lines,
		defaultLineHeight: 20,
	})
}

func (h *HUD) inventoryModalGeometry() (winW, winH, winX, winY int) {
	lines := []string{i18n.T("inventory.title")}
	inv := h.world.Player.Inventory

	if len(inv.Items) == 0 {
		lines = append(lines, i18n.T("inventory.empty"))
	} else {
		counts := make(map[string]int)
		for _, item := range inv.Items {
			counts[item.Name]++
		}
		keys := make([]string, 0, len(counts))
		for k := range counts {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			lines = append(lines, fmt.Sprintf("%-20s x%d", k, counts[k]))
		}
	}

	return computeModalGeometry(modalSpec{
		minW:              320,
		minH:              450,
		padX:              30,
		padY:              70,
		lines:             lines,
		defaultLineHeight: 20,
	})
}

// GaugeAt retourne le nom de la jauge sous le curseur, ou "".
func (h *HUD) GaugeAt(x, y int) string {
	tests := []struct {
		name string
		x, y float64
	}{
		{"health", ui.GaugesX + ui.HealthGaugeRelativeX, ui.GaugesY + ui.HealthGaugeRelativeY},
		{"mana", ui.GaugesX + ui.ManaGaugeRelativeX, ui.GaugesY + ui.ManaGaugeRelativeY},
		{"sanity", ui.GaugesX + ui.SanityGaugeRelativeX, ui.GaugesY + ui.SanityGaugeRelativeY},
	}
	for _, t := range tests {
		if float64(x) >= t.x && float64(x) <= t.x+ui.GaugeW &&
			float64(y) >= t.y && float64(y) <= t.y+ui.GaugeH {
			return t.name
		}
	}
	return ""
}

// MinimapContains indique si le point est dans la zone de la minicarte.
func (h *HUD) MinimapContains(x, y int) bool {
	return float64(x) >= ui.MinimapX && float64(x) <= ui.MinimapX+ui.MinimapW &&
		float64(y) >= ui.MinimapY && float64(y) <= ui.MinimapY+ui.MinimapH
}

// MinimapZoneAt retourne l'ID de zone survolé (et true) dans la minicarte.
func (h *HUD) MinimapZoneAt(x, y int) (string, bool) {
	if !h.MinimapContains(x, y) || h.world == nil || h.world.DreamPlane == nil {
		return "", false
	}
	plane := h.world.DreamPlane
	current, ok := plane.Coords[h.world.CurrentGridID]
	if !ok {
		return "", false
	}
	const (
		cellSize = 30
		halfGrid = 4
		nodeSize = 26
	)
	localX := int(float64(x-ui.MinimapX) / cellSize)
	localY := int(float64(y-ui.MinimapY) / cellSize)
	if localX < 0 || localY < 0 {
		return "", false
	}
	for id, coords := range plane.Coords {
		lx := halfGrid + (coords.X - current.X)
		ly := halfGrid + (coords.Y - current.Y)
		if lx != localX || ly != localY {
			continue
		}
		nx := float32(ui.MinimapX + float64(lx*cellSize) + 2)
		ny := float32(ui.MinimapY + float64(ly*cellSize) + 2)
		if float64(x) >= float64(nx) && float64(x) <= float64(nx)+nodeSize &&
			float64(y) >= float64(ny) && float64(y) <= float64(ny)+nodeSize {
			return id, true
		}
	}
	return "", false
}

// InventorySlotAt retourne l'index du butin sous le curseur, ou -1.
func (h *HUD) InventorySlotAt(x, y int) int {
	if h.world == nil || h.world.Player == nil {
		return -1
	}
	if float64(x) < ui.InventoryX || float64(x) > ui.InventoryX+ui.InventoryW ||
		float64(y) < ui.InventoryY+40 || float64(y) > ui.InventoryY+40+331 {
		return -1
	}
	localY := float64(y) - (ui.InventoryY + 40) + h.world.Player.Inventory.ScrollOffset
	localX := float64(x) - ui.InventoryX - 5
	rowH := ui.LootSlotSize + ui.LootSlotPadding
	row := int(localY / rowH)
	col := int(localX / rowH)
	if col < 0 || col >= ui.LootSlotsPerRow || row < 0 {
		return -1
	}
	idx := row*ui.LootSlotsPerRow + col
	if idx < 0 || idx >= len(h.world.Player.Inventory.Items) {
		return -1
	}
	return idx
}

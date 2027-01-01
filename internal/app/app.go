// Package app orchestre les composants de haut niveau.
// C'est le "wiring" (câblage) principal de l'application.
package app

import (
	"fmt"
	"image/color"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/gamejolt"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/loader"
	infraPersistence "github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/persistence"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/actionbuttons"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/debug"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/hud"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/input"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/tooltip"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/tutorial"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/usecase"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Application est le conteneur principal du cycle de vie du jeu.
type Application struct {
	// Domain
	World       *domain.World
	AssocEngine *domain.AssocEngine
	Engine      *domain.Engine

	// Infrastructure
	Assets      *assets.Manager
	Config      *loader.GameConfig
	Persistence *usecase.PersistenceManager

	// ConfigStore & UserConfig : configuration GÉNÉRALE du jeu (distincte des
	// sauvegardes de slots) — ./config.json (desktop) / localStorage (WASM).
	ConfigStore persistence.ConfigStore
	UserConfig  *persistence.UserConfig

	// UI
	Renderer       *renderer.BoardRenderer
	EffectRenderer *renderer.EffectRenderer
	TitleScreen    *renderer.TitleScreen
	SaveMenu       *renderer.SaveMenu
	Input          *input.Handler
	HUD            *hud.HUD
	DebugWindow    *debug.DebugWindow

	// Infobulles (provider, rendu et contexte de résolution)
	TooltipProvider *tooltip.Provider
	TooltipRenderer *tooltip.Renderer
	lastTooltip     tooltip.Target

	// Module Tutoriel
	TutorialScreen   *tutorial.TutorialScreen
	TutorialManager  *tutorial.TutorialManager
	TutorialExercise *tutorial.Exercise

	// External APIs
	GameJolt *gamejolt.Client

	// Soumission unique des scores (concurrence fins de partie / fuite)
	scoreMu             sync.Mutex
	scoreSubmitted      bool
	escapeUsed          bool
	scoreDone           chan struct{}
	runRetentionApplied bool // XP conservée appliquée une seule fois par run

	// Game State
	State domain.GameState

	// Session tracking
	sessionStartTime time.Time
	lastPingTime     time.Time
	runStart                 runStartStats // instantané XP/niveau au début de la partie
	modalWasOpen             bool
	timerRunningBeforeModal  bool
	hasSaves         bool
	randSource       *rand.Rand
	tempDifficulty   meta.DifficultyLevel // Utilisé pour transmettre le choix de difficulté

	// Debug
	debug *DebugStats
}

// NewApplication crée, injecte les dépendances et configure l'application.
func NewApplication() (*Application, error) {
	app := &Application{
		randSource: rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	// 1. Charge la configuration générale
	app.Config = loader.DefaultConfig()

	// 2. Initialise la logique du Domaine
	app.World = domain.NewWorld()
	app.AssocEngine = domain.NewAssocEngine()
	app.Engine = domain.NewEngine(app.World)

	// 3. Crée et interconnecte les grilles de zones
	// Désactivé : le monde est régénéré au démarrage de chaque partie
	// dans StartGameWithSlot() / StartArcadeGame(). Générer ici au
	// lancement de l'application est redondant.
	// app.setupGrids()

	// 4. Couche Infrastructure & Persistance (dossier ./saves sur Desktop, LocalStorage sur Web)
	app.Assets = assets.NewManager()
	var repo persistence.Repository
	if isWasm() {
		repo = infraPersistence.NewWebRepository()
	} else {
		repo = infraPersistence.NewJsonRepository("./saves")
	}
	app.Persistence = usecase.NewPersistenceManager(repo)

	// 4.1 Initialisation GameJolt (WASM uniquement)
	username, token := gamejolt.GetCredentialsFromURL()
	app.GameJolt = gamejolt.NewClient(username, token)
	if app.GameJolt.IsActive() {
		fmt.Printf("[GAMEJOLT] Client active pour l'utilisateur : %s\n", username)
	}

	// 5. Initialisation des composants UI et Rendering
	app.Renderer = renderer.NewBoardRenderer(app.Assets)
	app.EffectRenderer, _ = renderer.NewEffectRenderer()
	app.TitleScreen = renderer.NewTitleScreen()
	app.TitleScreen.SelectRandomTile(app.Assets)
	app.setupUserConfig()
	app.SaveMenu = renderer.NewSaveMenu()
	app.Input = input.NewHandler(app.World, app.AssocEngine)
	app.HUD = hud.NewHUD(app.World)
	app.HUD.SetAssetsManager(app.Assets)
	app.HUD.OnMenuClick = func() {
		app.ReturnToMenu()
	}
	app.DebugWindow = debug.NewDebugWindow(app.World)
	app.TooltipProvider = tooltip.NewProvider()
	app.TooltipRenderer = tooltip.NewRenderer()
	protected := ui.HUDProtectedRects(8)
	blocked := make([]tooltip.Rect, 0, len(protected))
	for _, rect := range protected {
		blocked = append(blocked, tooltip.Rect{X: rect.X, Y: rect.Y, W: rect.W, H: rect.H})
	}
	app.TooltipRenderer.SetBlockedRects(blocked)
	app.Input.OnLongPressTooltip = func(x, y int) {
		target, content := app.resolveTooltip(x, y)
		app.TooltipRenderer.ToggleAt(target, content, x, y)
	}
	// ~0,5 s à 60 fps après le relâchement de l'appui long.
	app.Input.OnLongPressTooltipEnd = func() {
		app.TooltipRenderer.ScheduleClear(30)
	}

	// Inscription du renderer aux événements de scan
	app.Renderer.SubscribeToEvents(app.World)

	// 5.1 Configuration du gestionnaire réactif des boutons d'action
	btnManager := actionbuttons.NewManager(
		func() int { return app.Input.GetRevealedTiles() },
		func() []string { return app.Input.GetRevealedEntities() },
		func() *player.Player { return app.World.Player },
		func() float64 {
			if app.World.TurnTimer != nil {
				return app.World.TurnTimer.Progress()
			}
			return 0
		},
		func() bool {
			if app.World.TurnTimer != nil {
				return app.World.TurnTimer.IsPanic()
			}
			return false
		},
		func() float64 { return app.Input.GetVictoryTimerProgress() },
		func() bool { return app.Input.IsVictoryTimerActive() },
		func() bool { return app.Input.IsPortalMatch() },
		func() bool { return app.World.IsObeliskProposalActive() },
		func() bool { return app.Engine.IsPreviewActive(app.World.CurrentGridID) },
		func() float64 { return app.Engine.PreviewProgress(app.World.CurrentGridID) },
	)
	// Condition stricte du bouton RETIRER / TAKE OFF : exactement une entité
	// révélée confirmée, et c'est un piège.
	btnManager.SetSingleTrapChecker(func() bool {
		ids := app.Input.GetRevealedEntities()
		if len(ids) != 1 {
			return false
		}
		ent, ok := app.World.Entities.Get(domain.ID(ids[0]))
		return ok && ent.GetType() == entity.TypeTrap && ent.GetState()&entity.Revealed != 0
	})
	btnManager.SetMergeUnlockedChecker(func() bool {
		return app.World.IsMergeUnlocked()
	})
	app.Renderer.ActionButtons = btnManager
	app.Input.SetActionButtonsManager(btnManager)

	// Arrêt anticipé de la prévisualisation : clic sur n'importe quel bouton
	// du Playmat ou touche Espace (commande idempotente côté domaine).
	app.Input.IsPreviewActive = func() bool {
		return app.Engine.IsPreviewActive(app.World.CurrentGridID)
	}
	app.Input.HidePreview = func() {
		app.Engine.HidePreview(app.World.CurrentGridID)
	}

	// 5.2 Feedback en temps réel sur le HUD (Pulsation de la jauge de Sanité)
	app.HUD.SetTimerCallbacks(
		func() float64 {
			if app.World.TurnTimer != nil {
				return app.World.TurnTimer.Remaining
			}
			return 0
		},
		func() bool {
			if app.World.TurnTimer != nil {
				return app.World.TurnTimer.IsPanic()
			}
			return false
		},
	)

	// 6. Connexion et liaisons des événements de l'UI
	app.Input.SetRenderer(app.Renderer)
	app.HUD.SetBoardRenderer(app.Renderer)
	app.Input.OnToggleDetails = app.HUD.ToggleDetails
	app.Input.OnToggleInvDetails = app.HUD.ToggleInventoryDetails
	app.Input.OnToggleAssetsDetails = app.HUD.ToggleAssetsDetails
	app.Input.OnToggleHelp = app.HUD.ToggleHelp
	app.Input.OnHoverButton = app.HUD.SetPotentialCosts

	app.Input.IsDeleteMode = app.HUD.IsDeleteMode
	app.Input.OnLongPress = func(pos board.Position, gridID string) {
		if gridID != board.InventoryGridID || !app.HUD.IsDeleteMode() {
			return
		}
		inventoryIdx := pos.Y*ui.LootSlotsPerRow + pos.X
		if inventoryIdx >= 0 && inventoryIdx < len(app.World.Player.Inventory.Items) {
			item := app.World.Player.Inventory.Items[inventoryIdx]
			if item.IsDeletable {
				fmt.Printf("[INPUT] Appui long (mode suppression) : Suppression de %s\n", item.Name)
				app.HUD.DeleteSelectedLoot(inventoryIdx)
			}
		}
	}

	// Remplissage de débogage pour tester l'utilisation des objets
	app.Input.OnFillInventory = func() {
		fmt.Println("[DEBUG] Remplissage de l'inventaire avec divers objets.")
		items := []*player.LootItem{
			player.NewBurrowerItem(2),
			player.NewCrystalShardItem(2),
			player.NewDreamberryItem(2),
			player.NewEchoCrystalItem(2),
			player.NewEchoHoundItem(2),
			player.NewFleeingSpriteItem(2),
			player.NewLumiflyItem(2),
			player.NewFlutterwingItem(2),
			player.NewMoonstoneItem(2),
			player.NewMossMonkeyItem(2),
			player.NewMossTruffleItem(2),
			player.NewSandCoreItem(2),
			player.NewShadowstalkerItem(2),
			player.NewSpecterItem(2),
			player.NewStonewardenItem(2),
			player.NewVoidBloomItem(2),
			player.NewWhisperingHerbItem(2),
		}
		for _, item := range items {
			_ = app.World.AddLootItem(item)
		}
	}

	// 7. Configuration des Callbacks de commandes de jeu
	app.setupCallbacks()

	// 8. Liaison des abonnements événementiels pour les animations visuelles
	app.setupEventSubscriptions()

	// 9. Initialisation du module Tutoriel
	app.TutorialManager = tutorial.NewTutorialManager()
	app.TutorialScreen = tutorial.NewTutorialScreen()
	app.TutorialExercise = tutorial.NewExercise(app.Renderer, app.TutorialManager, app.Assets)
	app.TutorialScreen.SetCallbacks(
		func() { app.enterTutorialOrientation() },
		func() { app.returnToMenuFromTutorial() },
	)
	app.TutorialExercise.SetCallbacks(
		func() { app.backToTutorialMenu() },
	)
	app.TutorialExercise.SetSelectLevelCallback(func(level int) {
		app.selectTutorialLevel(level)
	})

	// Restaure le niveau de tutoriel maximal débloqué depuis la config.
	// Valeur 0 = jamais sauvegardé (premier lancement) : on garde 1.
	if app.UserConfig.TutorialMaxLevel > 0 {
		app.TutorialManager.MaxUnlockedLevel = app.UserConfig.TutorialMaxLevel
		fmt.Printf("[CONFIG] Niveau de tutoriel restauré : %d\n", app.TutorialManager.MaxUnlockedLevel)
	}

	// Sauvegarde le niveau de tutoriel quand il progresse.
	app.TutorialManager.OnMaxUnlockedLevelChanged = func(level int) {
		app.UserConfig.TutorialMaxLevel = level
		if err := app.ConfigStore.Save(app.UserConfig); err != nil {
			fmt.Printf("[CONFIG] Échec de sauvegarde du niveau tutoriel : %v\n", err)
			return
		}
		fmt.Printf("[CONFIG] Niveau tutoriel persistant : %d (config.json)\n", level)
	}

	// 10. Initialisation des métriques de Débogage
	app.debug = NewDebugStats()

	// 11. Fixation de l'état initial : Affichage du Menu Principal
	app.SetState(domain.StateMenu)
	app.checkSaves()
	fmt.Println("[STATE] État initial : MENU")

	return app, nil
}

func (app *Application) checkSaves() {
	metas, _ := app.Persistence.GetSaveSummaries()
	app.hasSaves = len(metas) > 0
	if app.hasSaves {
		app.TitleScreen.ButtonText = "CONTINUE"
	} else {
		app.TitleScreen.ButtonText = "ADVENTURE"
	}
}

// setupUserConfig charge la configuration GÉNÉRALE et la câble à l'écran
// titre : état persisté -> opacité/clics des boutons, callback de révélation
// -> persistance (une seule écriture).
func (app *Application) setupUserConfig() {
	if isWasm() {
		app.ConfigStore = infraPersistence.NewWebConfigStore()
	} else {
		app.ConfigStore = infraPersistence.NewJsonConfigStore("./config.json")
	}

	cfg, err := app.ConfigStore.Load()
	if err != nil || cfg == nil {
		// Fichier absent/corrompu : repli sur les valeurs par défaut sans
		// bloquer le démarrage.
		fmt.Printf("[CONFIG] Config non chargée (%v), valeurs par défaut\n", err)
		cfg = &persistence.UserConfig{}
	}
	app.UserConfig = cfg
	selectedSlot := cfg.SelectedSlot
	if selectedSlot < 1 || selectedSlot > 3 {
		selectedSlot = 1
		app.UserConfig.SelectedSlot = selectedSlot
	}
	app.Persistence.SetCurrentSlot(selectedSlot)

	// Si déjà validé : opacité 1.0 et boutons cliquables dès l'ouverture
	// (SetButtonsRevealed assigne revealFlips ET buttonsRevealed ensemble).
	app.TitleScreen.SetButtonsRevealed(cfg.TitleButtonsRevealed)
	if !cfg.TitleButtonsRevealed {
		fmt.Println("[CONFIG] Boutons non révélés : 4 flips nécessaires")
	}

	// Déclenché UNE SEULE fois, au terme du 4e flip.
	app.TitleScreen.OnButtonsRevealed = func() {
		app.UserConfig.TitleButtonsRevealed = true
		if err := app.ConfigStore.Save(app.UserConfig); err != nil {
			fmt.Printf("[CONFIG] Échec de sauvegarde de la config : %v\n", err)
			return
		}
		fmt.Println("[CONFIG] Boutons de l'écran titre révélés (config.json)")
	}

	// Câble le gestionnaire d'assets pour les drapeaux de langue.
	app.TitleScreen.SetAssetsManager(app.Assets)

	// Applique la langue sauvegardée (si non vide).
	if cfg.Language != "" {
		i18n.Default.SetLanguage(cfg.Language)
		fmt.Printf("[CONFIG] Langue chargée : %s\n", cfg.Language)
	}

	// Met à jour le texte du bouton principal selon la langue chargée.
	if app.hasSaves {
		app.TitleScreen.ButtonText = i18n.T("menu.continue")
	} else {
		app.TitleScreen.ButtonText = i18n.T("menu.adventure")
	}

	// Câble le sélecteur de langue : sauvegarde le choix, applique la langue,
	// publie l'événement et met à jour le texte du bouton principal.
	app.TitleScreen.OnLanguageSelect = func(code string) {
		app.UserConfig.Language = code
		if err := app.ConfigStore.Save(app.UserConfig); err != nil {
			fmt.Printf("[CONFIG] Échec de sauvegarde de la langue : %v\n", err)
			return
		}
		i18n.Default.SetLanguage(code)
		app.World.EventBus.PublishImmediate(event.NewLanguageChangedEvent(code))
		fmt.Printf("[CONFIG] Langue changée : %s\n", code)

		// Met à jour le texte du bouton principal selon la nouvelle langue.
		if app.hasSaves {
			app.TitleScreen.ButtonText = i18n.T("menu.continue")
		} else {
			app.TitleScreen.ButtonText = i18n.T("menu.adventure")
		}
	}
}

// setupGrids orchestre le layout initial via le générateur procédural.
func (app *Application) setupGrids() {
	app.World.GenerateLayout("dream_plane_1")
	fmt.Printf("Generated Dream Plane with %d zones\n", len(app.World.Grids))

	// Définit la zone de commencement comme grille active par défaut
	if app.World.DreamPlane != nil {
		app.World.CurrentGridID = app.World.DreamPlane.StartZoneID
	}
}

// SetState change d'écran et ferme toute infobulle appartenant à l'écran précédent.
func (app *Application) SetState(state domain.GameState) {
	app.State = state
	// En menu, l'écran titre gère seul son inclinaison 3D : le survol piloté
	// par le World ne doit pas en décroître l'état à chaque frame.
	if app.Input != nil {
		app.Input.SetBoardHoverEnabled(state != domain.StateMenu)
	}
	if app.TooltipRenderer != nil {
		app.TooltipRenderer.Clear()
	}
}

// tooltipFlags convertit les statuts du joueur en altérations d'affichage.
// Elles ne modifient jamais la mémoire persistée dans le domaine.
func (app *Application) tooltipFlags() tooltip.Flags {
	flags := tooltip.Flags{}
	if app.World == nil || app.World.Player == nil {
		return flags
	}
	p := app.World.Player
	if se := p.StatusEffects; se != nil {
		flags.Aphasia = se.HasImpairment(player.ImpairmentAphasia)
		flags.Agnosia = se.HasImpairment(player.ImpairmentAgnosia)
		flags.Vertigo = se.HasImpairment(player.ImpairmentVertigo)
	}
	flags.Amnesia = p.AmnesiaTurns > 0
	flags.Invert = p.VisualEffects["invert"] > 0
	return flags
}

// resolveTooltip détermine la cible survolée et construit son contenu via le
// provider. Aucune tuile cachée du plateau n'est jamais passée au provider.
func (app *Application) resolveTooltip(x, y int) (tooltip.Target, tooltip.Content) {
	ctx := tooltip.Context{World: app.World}
	if app.World == nil || app.World.Player == nil || app.TooltipProvider == nil {
		return tooltip.Target{}, tooltip.Content{Empty: true}
	}
	ctx.RevealedCount = app.Input.GetRevealedTiles()
	ctx.SelectedDifficulty = app.World.Difficulty.Level
	if revealed := app.Input.GetRevealedEntities(); len(revealed) > 0 {
		for _, id := range revealed {
			if e, ok := app.World.Entities.Get(domain.ID(id)); ok {
				switch e.GetType() {
				case entity.TypeCreature:
					ctx.RiskCreatureCount++
				case entity.TypeResource:
					ctx.RiskResourceCount++
				}
			}
		}
		if e, ok := app.World.Entities.Get(domain.ID(revealed[0])); ok {
			ctx.CumulationLevel = e.GetCumulationLevel()
		}
	}
	if app.World.TurnTimer != nil {
		ctx.TurnRemaining = app.World.TurnTimer.Remaining
		ctx.TurnMax = app.World.TurnTimer.MaxTime
		ctx.TurnPanic = app.World.TurnTimer.IsPanic()
	}
	if app.Engine != nil {
		ctx.PreviewActive = app.Engine.IsPreviewActive(app.World.CurrentGridID)
		ctx.PreviewProgress = app.Engine.PreviewProgress(app.World.CurrentGridID)
	}

	// La fenêtre de changement de langue masque toutes les infobulles du titre.
	if app.TitleScreen != nil && app.TitleScreen.LanguageWindowOpen() {
		return tooltip.Target{}, tooltip.Content{Empty: true}
	}

	// Une modale bloque les infobulles de l'écran situé derrière elle.
	if app.HUD.IsModalOpen() || app.World.Debug.Visible {
		return tooltip.Target{}, tooltip.Content{Empty: true}
	}
	if app.HUD.DiffSelection.IsVisible() {
		if level := app.HUD.DiffSelection.OptionAt(x, y); level != "" {
			ctx.SelectedDifficulty = level
			t := tooltip.Target{Kind: tooltip.KindDifficulty, ID: string(level)}
			return t, app.TooltipProvider.Build(t, ctx)
		}
		return tooltip.Target{}, tooltip.Content{Empty: true}
	}

	// Bouton F/W présent sur les écrans titre, profils, tutoriel et jeu.
	if app.State != domain.StateGameOver && ui.IsFullscreenButtonAt(x, y) {
		t := tooltip.Target{Kind: tooltip.KindMenuButton, ID: "fullscreen"}
		return t, app.TooltipProvider.Build(t, ctx)
	}

	if app.SaveMenu.IsVisible() {
		return tooltip.Target{}, tooltip.Content{Empty: true}
	}

	// Compartimentation : l'écran titre n'expose que ses propres boutons.
	// Les jauges, boutons contextuels, minicarte et inventaire n'existent
	// qu'en jeu et ne doivent jamais produire d'infobulle en menu.
	if app.State == domain.StateMenu {
		if app.TitleScreen != nil {
			if key := app.TitleScreen.ButtonAt(x, y); key != "" {
				t := tooltip.Target{Kind: tooltip.KindMenuButton, ID: key}
				return t, app.TooltipProvider.Build(t, ctx)
			}
		}
		return tooltip.Target{}, tooltip.Content{Empty: true}
	}
	if app.State != domain.StatePlaying {
		return tooltip.Target{}, tooltip.Content{Empty: true}
	}

	if app.Renderer != nil && app.Renderer.ActionButtons != nil {
		states := app.Renderer.ActionButtons.ComputeStates()
		// Les boutons inactifs ont aussi droit à leur infobulle ; seule la
		// détection des clics reste réservée aux boutons actifs.
		if id, ok := app.Renderer.ActionButtons.HitTestIncludingInactive(x, y, states); ok {
			ctx.Active = states[id].Active
			ctx.ActiveLabel = states[id].Label
			effectiveID := app.Renderer.ActionButtons.EffectiveButtonID(id, states)
			ctx.CostMana, ctx.CostHealth, ctx.CostSanity = actionbuttons.EstimateActionCost(effectiveID, ctx.RevealedCount, ctx.CumulationLevel, app.World.Difficulty.PairManaCost)
			t := tooltip.Target{Kind: tooltip.KindActionButton, ID: effectiveID.Key()}
			return t, app.TooltipProvider.Build(t, ctx)
		}
	}

	// Plateaux de navigation (Nord/Est/Sud/Ouest) : les deux tuiles de chaque
	// plateau partagent le même libellé et le même état d'ouverture.
	if app.Renderer != nil {
		if _, gridID, ok := app.Renderer.ScreenToGrid(x, y, app.World); ok && strings.HasPrefix(gridID, "exit_") {
			t := tooltip.Target{Kind: tooltip.KindExit, ID: strings.TrimPrefix(gridID, "exit_")}
			return t, app.TooltipProvider.Build(t, ctx)
		}
	}

	if key := app.HUD.PortraitButtonAt(x, y); key != "" {
		t := tooltip.Target{Kind: tooltip.KindMenuButton, ID: key}
		return t, app.TooltipProvider.Build(t, ctx)
	}

	if name := app.HUD.GaugeAt(x, y); name != "" {
		t := tooltip.Target{Kind: tooltip.KindGauge, ID: name}
		return t, app.TooltipProvider.Build(t, ctx)
	}
	if zoneID, ok := app.HUD.MinimapZoneAt(x, y); ok {
		t := tooltip.Target{Kind: tooltip.KindMinimap, ID: zoneID}
		return t, app.TooltipProvider.Build(t, ctx)
	}
	if idx := app.HUD.InventorySlotAt(x, y); idx >= 0 {
		item := app.World.Player.Inventory.Items[idx]
		if item != nil {
			t := tooltip.Target{Kind: tooltip.KindLoot, ID: item.SourceID, Index: idx}
			return t, app.TooltipProvider.Build(t, ctx)
		}
	}
	return tooltip.Target{}, tooltip.Content{Empty: true}
}

// setupCallbacks connecte les actions de l'Input Handler aux Use Cases sous-jacents.
func (app *Application) setupCallbacks() {
	// Fin de tour normale
	app.Input.OnTurnEnd = func() {
		fmt.Println("[ACTION] Turn ended")
		// ClearFootsteps est déjà appelé par Handler.endTurn() (remplacement progressif des empreintes).
		app.debug.Action()
		app.Engine.Update()
	}

	// F9 : apparition d'une paire de créatures aléatoire (jamais d'apparition partielle)
	app.Input.OnSpawnRandomCreature = func(gridID string) {
		if gridID == "" {
			gridID = app.World.CurrentGridID
		}
		app.spawnRandomCreaturePair(gridID)
	}

	// Boutons de la console F12 : uniquement des paires (tuile orpheline conservée pour FILTERED)
	app.DebugWindow.OnSpawnPair = func() {
		if app.spawnRandomCreaturePair(app.World.CurrentGridID) {
			app.World.IsCheated = true
		}
	}
	app.DebugWindow.OnSpawnAllPairs = func() {
		if app.spawnAllCreaturePairs(app.World.CurrentGridID) {
			app.World.IsCheated = true
		}
	}
	app.DebugWindow.OnSpawnFiltered = func() {
		fmt.Printf("[ACTION] Spawn filtré sur %s\n", app.World.CurrentGridID)
		app.debug.Action()
		app.spawnFilteredEntities(app.World.CurrentGridID)
		app.World.IsCheated = true
	}

	// Nettoyage complet du plateau de jeu
	app.Input.OnClearBoard = func(gridID string) {
		fmt.Printf("[ACTION] Clear button pressed on grid %s\n", gridID)
		app.debug.Action()

		if gridID == "" {
			gridID = app.World.CurrentGridID
		}

		cmd := &usecase.ClearBoardCommand{
			World:  app.World,
			GridID: gridID,
		}
		cmd.Execute()
	}

	// Navigation et changement de zone (Grille active)
	app.Input.OnSwitchGrid = func(gridID string) {
		fmt.Printf("[ACTION] Switching to grid %s\n", gridID)

		if app.World != nil {
			if g, ok := app.World.GetGrid(gridID); ok && g != nil {
				fmt.Printf("[DEBUG-BIOME] Grid: %s | Biome Type: %s\n", gridID, g.Biome)
			} else {
				fmt.Printf("[DEBUG-BIOME] Impossible de lire le biome pour la grille %s\n", gridID)
			}
		}

		cmd := &usecase.SwitchGridCommand{
			World:  app.World,
			GridID: gridID,
		}
		if err := cmd.Execute(); err != nil {
			fmt.Printf("[ERROR] Failed to switch grid: %v\n", err)
		}
	}

	app.Input.OnRotateBoard = func(delta float64) {
		app.Renderer.RotateBoard(delta)
	}

	app.Input.OnResetRotation = func() {
		app.Renderer.SetBoardRotation(0)
	}

	app.Input.OnExitToMenu = func() {
		app.ReturnToMenu()
	}

	app.Input.OnGameOver = func() {
		fmt.Println("[STATE] GAME OVER - Arcade")
		app.submitScoreAndCloseSession("Défaite")
		app.SetState(domain.StateGameOver)
	}

	app.Input.OnVictory = func() {
		fmt.Println("[STATE] VICTOIRE - Portail de la zone de fin franchi")
		// La progression retenue doit être fixée avant PreservePlayerProgress.
		app.applyRetainedExperienceOnce(usecase.OutcomeVictory)
		if !app.World.IsArcade {
			app.recordAdventureVictory()
		}
		app.submitScoreAndCloseSession(usecase.OutcomeVictory)
		app.HUD.ShowVictory()
	}

	app.Input.OnEscape = func() {
		fmt.Println("[STATE] FUITE - Extraction via le butin portail portable")
		app.submitScoreAndCloseSession(usecase.OutcomeEscape)
		app.HUD.ShowEscape()
	}

	app.setupDebugCallbacks()
}

// setupDebugCallbacks configure les raccourcis et commandes de triche/débogage.
func (app *Application) setupDebugCallbacks() {
	app.Input.OnTriggerQuake = func(gridID string, clockwise bool, angle float32) {
		app.Renderer.TriggerQuakeEffect(gridID, clockwise, angle)
	}

	// F5 : Révéler visuellement toutes les tuiles (debug, sans modifier l'état réel)
	app.Input.OnRevealAll = func(gridID string) {
		fmt.Println("[DEBUG] Révélation visuelle de TOUTES les tuiles (debug)")
		app.Renderer.ClearAnimations()

		debugMap := make(map[entity.ID]bool)
		for _, gID := range app.World.GridOrder {
			if grid, ok := app.World.GetGrid(gID); ok {
				for _, tile := range grid.Plots {
					for _, id := range tile.EntitiesID {
						debugMap[entity.ID(id)] = true
					}
				}
			}
		}
		app.Renderer.SetDebugRevealAll(debugMap)
	}

	// F6 : Masquer visuellement toutes les tuiles (debug, sans modifier l'état réel)
	app.Input.OnHideAll = func(gridID string) {
		fmt.Println("[DEBUG] Masquage visuel de TOUTES les tuiles (debug)")
		app.Renderer.ClearAnimations()
		app.Renderer.ClearDebugReveal()
	}

	// F7 : Désceller les verrous de navigation de la zone actuelle
	app.Input.OnUnlockNavigation = func(gridID string) {
		if gridID == "" {
			gridID = app.World.CurrentGridID
		}
		cmd := &usecase.UnlockNavigationCommand{
			World:  app.World,
			GridID: gridID,
		}
		if err := cmd.Execute(); err == nil {
			fmt.Println("[CHEAT] Sorties déscellées pour la zone actuelle")
		}
	}

	// F8 : Basculer l'état bloqué de toutes les tuiles de la zone
	app.Input.OnClearBlocked = func(gridID string) {
		if gridID == "" {
			gridID = app.World.CurrentGridID
		}

		if grid, ok := app.World.GetGrid(gridID); ok {
			count := 0
			shouldBlock := true
			first := true

			for _, tile := range grid.Plots {
				for _, id := range tile.EntitiesID {
					if ent, ok := app.World.Entities.Get(entity.ID(id)); ok {
						if first {
							shouldBlock = (ent.GetState()&entity.Blocked == 0)
							first = false
						}
						state := ent.GetState()
						if shouldBlock {
							ent.SetState(state | entity.Blocked)
						} else {
							ent.SetState(state & ^entity.Blocked)
						}
						count++
					}
				}
			}
			action := "appliqué à"
			if !shouldBlock {
				action = "retiré de"
			}
			fmt.Printf("[CHEAT] État bloqué %s %d tuile(s) dans la zone %s\n", action, count, gridID)
		}
	}
}

// recordArcadePair comptabilise une paire réussie (match ou fusion, pièges
// exclus) dans la progression Arcade. Les nouvelles tuiles n'apparaissent pas
// sur ce compteur mais uniquement lorsqu'il ne reste plus de paire faisable.
func (app *Application) recordArcadePair() {
	if !app.World.IsArcade {
		return
	}
	app.World.MatchesSinceLastLevel++
	fmt.Printf("[ARCADE] Paire ! %d/%d pour niveau %d\n",
		app.World.MatchesSinceLastLevel, app.World.SpawnLevel, app.World.SpawnLevel+1)

	if app.World.SpawnLevel < 18 && app.World.MatchesSinceLastLevel >= app.World.SpawnLevel {
		app.World.SpawnLevel++
		app.World.MatchesSinceLastLevel = 0
		fmt.Printf("[ARCADE] OBJECTIF ATTEINT -> SpawnLevel passe à %d. Compteur remis à 0.\n", app.World.SpawnLevel)
	}
}

// autoDeployPortablePortalOnZeroMana déclenche le déploiement automatique du
// portail portable en Aventure dès que la mana atteint zéro et qu'un portail
// est disponible. L'item étant consommé, l'action est idempotente.
func (app *Application) autoDeployPortablePortalOnZeroMana() {
	if app.World == nil || app.World.IsArcade || app.World.Player.Stats.Mana > 0 ||
		!app.World.HasPortablePortal() || (app.Input != nil && app.Input.IsVictoryTimerActive()) {
		return
	}
	fmt.Println("[PORTABLE] Mana épuisée en Aventure - déploiement automatique du portail portable")
	if app.HUD != nil {
		app.HUD.ClearActiveLootSelection()
	}
	if app.Input == nil {
		return
	}
	app.Input.SetPortablePortalMode(false)
	if err := app.Input.AutoDeployPortablePortal(app.World.CurrentGridID); err != nil {
		fmt.Printf("[ERROR] Déploiement automatique du portail portable impossible : %v\n", err)
	}
}

// runStartStats mémorise la progression persistée avant le début d'une partie,
// afin d'annuler tout gain d'XP en cas d'abandon ou de défaite.
type runStartStats struct {
	level, experience, totalExperience, maxHealth, maxMana, maxSanity int
}

// syncModalPause suspend le timer de tour et la prévisualisation tant qu'une
// fenêtre modale est ouverte, et les reprend à leur état initial à la fermeture.
func (app *Application) syncModalPause(modalOpen bool) {
	if modalOpen == app.modalWasOpen {
		return
	}
	app.modalWasOpen = modalOpen
	if app.Engine != nil {
		app.Engine.SetPreviewPaused(modalOpen)
	}
	if modalOpen {
		app.timerRunningBeforeModal = app.World.TurnTimer != nil && app.World.TurnTimer.Running
		if app.World.TurnTimer != nil {
			app.World.TurnTimer.Stop()
		}
		return
	}
	if app.timerRunningBeforeModal && app.World.TurnTimer != nil {
		app.World.TurnTimer.Start()
	}
	if app.Input != nil {
		app.Input.SuppressNextGesture()
	}
}

// captureRunStart initialise les compteurs de la partie en cours et mémorise
// l'instantané de progression du profil avant tout gain d'XP.
// Doit être appelé AVANT la génération du monde pour que le garde-fou
// min(Level, worldsCleared) ne dépende pas d'un état résiduel de run.
func (app *Application) captureRunStart() {
	p := &app.World.Player.Stats
	p.Experience = 0
	p.RunExperience = 0
	p.TotalComboBonus = 0
	app.runStart = runStartStats{
		level:           p.Level,
		experience:      0,
		totalExperience: p.TotalExperience,
		maxHealth:       p.MaxHealth,
		maxMana:         p.MaxMana,
		maxSanity:       p.MaxSanity,
	}
	app.scoreMu.Lock()
	app.runRetentionApplied = false
	app.scoreMu.Unlock()
}

// discardRunExperience annule la progression persistée gagnée durant la partie
// (niveau, XP totale, maxima) tout en laissant RunExperience intacte : le score
// de fin de run conserve l'XP complète, seule l'XP retenue (applyRetainedExperienceOnce)
// est ajoutée à la sauvegarde selon l'issue.
func (app *Application) discardRunExperience() {
	if app.World == nil || app.World.IsArcade {
		return
	}
	p := &app.World.Player.Stats
	p.Level = app.runStart.level
	p.Experience = app.runStart.experience
	p.TotalExperience = app.runStart.totalExperience
	p.MaxHealth = app.runStart.maxHealth
	p.MaxMana = app.runStart.maxMana
	p.MaxSanity = app.runStart.maxSanity
}

// applyRetainedExperienceOnce applique une seule fois la part d'XP de run
// conservée pour la sauvegarde/progression selon l'issue résolue.
// RunExperience n'est jamais modifiée : le score de fin reste intact.
func (app *Application) applyRetainedExperienceOnce(outcome string) {
	if app.World == nil || app.World.IsArcade {
		return
	}
	app.scoreMu.Lock()
	if app.runRetentionApplied {
		app.scoreMu.Unlock()
		return
	}
	app.runRetentionApplied = true

	resolved := resolveRunOutcome(outcome, app.escapeUsed)
	retained := usecase.RetainedRunExperience(app.World.Player.Stats.RunExperience, resolved)

	p := &app.World.Player.Stats
	p.Level = app.runStart.level
	p.Experience = app.runStart.experience
	p.TotalExperience = app.runStart.totalExperience
	p.MaxHealth = app.runStart.maxHealth
	p.MaxMana = app.runStart.maxMana
	p.MaxSanity = app.runStart.maxSanity
	app.World.Player.ApplyPersistentExperience(retained)

	// SaveCurrentGame ne met à jour que Meta ; sur Fuite, le profil ajusté
	// (niveau + TotalExperience) doit aussi être persisté pour le prochain run.
	persist := resolved == usecase.OutcomeEscape && app.Persistence != nil && app.saveableDifficulty() != ""
	var clean player.Player
	if persist {
		clean = *app.World.Player
		clean.Stats.RunExperience = 0
		clean.Stats.TotalComboBonus = 0
	}
	app.scoreMu.Unlock()

	if persist {
		if err := app.Persistence.PreservePlayerProgress(&clean); err != nil {
			fmt.Printf("[SAVE] Erreur lors de la conservation du profil après fuite : %v\n", err)
		}
	}
}

// setupEventSubscriptions connecte l'EventBus aux animations graphiques du Renderer.
func (app *Application) setupEventSubscriptions() {
	app.World.EventBus.SubscribeFunc(event.TileMatched, func(e event.Event) {
		// Une paire de pièges ne progresse pas dans l'Arcade.
		if domain.IsTrapMatchEvent(e) {
			return
		}
		// L'XP des appairages est attribuée uniquement par ComboSystem.
		app.recordArcadePair()
	})

	app.World.EventBus.SubscribeFunc(event.TileMerged, func(e event.Event) {
		// Une fusion compte comme une paire au même titre qu'un appairage.
		gridID, _ := e.Payload["grid_id"].(string)
		if gridID == "" {
			return
		}
		if entType, ok := e.Payload["entity_type"].(entity.Type); ok && entType == entity.TypeTrap {
			return
		}
		app.recordArcadePair()
	})

	// Déploiement du portail portable = fuite (pour la légende du score Game Jolt).
	app.World.EventBus.SubscribeFunc(event.Type("portable_portal_deployed"), func(e event.Event) {
		app.scoreMu.Lock()
		app.escapeUsed = true
		app.scoreMu.Unlock()
	})

	app.World.EventBus.SubscribeFunc(event.TileRevealed, func(e event.Event) {
		position, ok1 := e.Payload["position"].(entity.Position)
		entityID, ok3 := e.Payload["entity_id"].(string)
		gridID, ok4 := e.Payload["grid_id"].(string)
		flipDir, ok5 := e.Payload["flip_direction"].(entity.FlipDirection)

		if ok1 && ok3 && ok4 && ok5 {
			var entState entity.TileState
			var startTrans, endTrans entity.Transformation

			if ent, ok := app.World.Entities.Get(entity.ID(entityID)); ok {
				entState = ent.GetState()
				endTrans = ent.GetFacing().Transform()
				applyTrans := flipDir.ToTransformation()
				startTrans = entity.Compose(endTrans, applyTrans)
			} else if strings.HasPrefix(entityID, "exit_") {
				parts := strings.Split(entityID, "_")
				if len(parts) == 3 {
					dirName := parts[1]
					idx := 0
					if parts[2] == "1" {
						idx = 1
					}

					var dir entity.Direction
					switch dirName {
					case "north":
						dir = entity.DirNorth
					case "east":
						dir = entity.DirEast
					case "south":
						dir = entity.DirSouth
					case "west":
						dir = entity.DirWest
					}

					if grid, ok := app.World.GetGrid(gridID); ok {
						entState = grid.ExitsState[dir][idx]
						endTrans = grid.ExitsTransform[dir][idx]
						applyTrans := flipDir.ToTransformation()
						startTrans = entity.Compose(endTrans, applyTrans)
					}
				}
			}

			if entState != 0 {
				app.Renderer.StartFlipAnimation(
					gridID,
					board.Position{X: position.X, Y: position.Y},
					flipDir,
					entityID,
					entState,
					startTrans,
					endTrans,
				)
			}
		}
	})
}

// spawnInitialEntities injecte les dolmens, portails et génère le contenu des autres grilles.
func (app *Application) spawnInitialEntities() {
	fmt.Println("=== Spawning initial entities ===")
	app.World.PopulateInitialStructures()

	for _, gridID := range app.World.GridOrder {
		isPortalZone := app.World.DreamPlane != nil && (gridID == app.World.DreamPlane.StartZoneID || gridID == app.World.DreamPlane.EndZoneID)
		if !isPortalZone {
			app.World.FillGridRandomly(gridID)
		}
	}
}

// Update met à jour la logique de l'application selon son état global (Pattern State).
func (app *Application) Update() error {
	app.debug.Frame()

	if app.EffectRenderer != nil {
		app.EffectRenderer.Update()
	}
	// Suivi pointeur actif dès la première frame, y compris au lancement sans
	// config.json ni sauvegarde (nécessaire aux infobulles de difficulté).
	if app.Input != nil {
		app.Input.TrackPointerFrame()
		app.Input.HandleGlobalShortcuts()
	}

	switch app.State {
	case domain.StateMenu:
		return app.updateMenu()
	case domain.StatePlaying:
		return app.updatePlaying()
	case domain.StateGameOver:
		return app.updateGameOver()
	case domain.StateTutorial:
		return app.updateTutorial()
	}
	return nil
}

// updateMenu orchestre la navigation de l'écran titre et de la sélection de sauvegarde.
func (app *Application) updateMenu() error {
	// Appui long tactile pour les infobulles (options de difficulté) dès le premier lancement.
	_ = app.Input.UpdatePointer()
	// Infobulles du sélecteur de difficulté au survol souris (curseur réel, même immobile).
	if app.TooltipRenderer != nil && app.Input.HasMouseHoverAllowStatic() {
		mx, my := app.Input.GetInteractionPosition()
		target, content := app.resolveTooltip(mx, my)
		app.TooltipRenderer.Update(1.0/60.0, target, content, mx, my)
	}

	// Priorité à la sélection de difficulté si elle est ouverte
	if app.HUD.DiffSelection.IsVisible() {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			app.HUD.DiffSelection.SetVisible(false)
			return nil
		}
		if app.Input.IsJustPressed() {
			x, y := app.Input.GetInteractionPosition()
			app.HUD.HandleClick(x, y)
		}
		return nil
	}

	if app.SaveMenu.IsVisible() {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			app.SaveMenu.SetVisible(false)
			return nil
		}

		if app.Input.IsJustPressed() {
			x, y := app.Input.GetInteractionPosition()
			action := app.SaveMenu.HandleClick(x, y)

			switch action.Type {
			case renderer.ActionBack:
				app.SaveMenu.SetVisible(false)
			case renderer.ActionLoad:
				app.Persistence.SetCurrentSlot(action.Slot)
				app.SaveMenu.SetActiveSlot(action.Slot)
				app.UserConfig.SelectedSlot = action.Slot
				if err := app.ConfigStore.Save(app.UserConfig); err != nil {
					fmt.Printf("[CONFIG] Échec de sauvegarde du profil actif : %v\n", err)
				}
				app.StartGameWithSlot(action.Slot)
			case renderer.ActionNew:
				// Pour un nouveau profil, on demande d'abord la difficulté
				app.Persistence.SetCurrentSlot(action.Slot)
				app.SaveMenu.SetActiveSlot(action.Slot)
				app.UserConfig.SelectedSlot = action.Slot
				if err := app.ConfigStore.Save(app.UserConfig); err != nil {
					fmt.Printf("[CONFIG] Échec de sauvegarde du profil actif : %v\n", err)
				}
				app.HUD.DiffSelection.SetVisible(true)
				app.HUD.DiffSelection.OnSelected = func(level meta.DifficultyLevel) {
					app.tempDifficulty = level
					app.StartGameWithSlot(action.Slot)
				}
			case renderer.ActionChangeDifficulty:
				// Changement de difficulté pour un profil existant
				app.HUD.DiffSelection.SetVisible(true)
				app.HUD.DiffSelection.OnSelected = func(level meta.DifficultyLevel) {
					// On charge le profil avec la nouvelle difficulté
					app.tempDifficulty = level
					app.StartGameWithSlot(action.Slot)
				}
			case renderer.ActionDelete:
				_ = app.Persistence.DeleteSave(action.Slot)
				metas, _ := app.Persistence.GetSaveSummaries()
				app.SaveMenu.UpdateMetas(metas)
				app.checkSaves()
			case renderer.ActionSelectSlot:
				// Change le profil actif (Aventure et Arcade) sans lancer de partie.
				app.Persistence.SetCurrentSlot(action.Slot)
				app.SaveMenu.SetActiveSlot(action.Slot)
				app.UserConfig.SelectedSlot = action.Slot
				if err := app.ConfigStore.Save(app.UserConfig); err != nil {
					fmt.Printf("[CONFIG] Échec de sauvegarde du profil actif : %v\n", err)
				}
				fmt.Printf("[PROFIL] Slot actif : %d (aucune partie lancée)\n", action.Slot)
			}
		}
		return nil
	}

	mx, my := ebiten.CursorPosition()
	app.TitleScreen.Update(mx, my, app.Renderer)

	if app.Input.IsJustPressed() {
		x, y := app.Input.GetInteractionPosition()
		if app.TitleScreen.HandleClick(x, y) {
			return nil
		}
		if app.TitleScreen.IsStartButtonClicked(x, y) {
			selectedSlot := app.Persistence.GetCurrentSlot()
			if selectedSlot < 1 {
				selectedSlot = 1
			}
			selectedExists := false
			metas, _ := app.Persistence.GetSaveSummaries()
			for _, meta := range metas {
				if meta.SlotID == selectedSlot {
					selectedExists = true
					break
				}
			}
			if selectedExists {
				app.StartGameWithSlot(selectedSlot)
				return nil
			}
			app.HUD.DiffSelection.SetVisible(true)
			app.HUD.DiffSelection.OnSelected = func(level meta.DifficultyLevel) {
				app.tempDifficulty = level
				app.StartGameWithSlot(selectedSlot)
			}
		} else if app.TitleScreen.IsArcadeButtonClicked(x, y) {
			app.tempDifficulty = "" // Ne pas reporter un choix menu sur l'Aventure
			app.StartArcadeGame()
		} else if app.hasSaves && app.TitleScreen.IsProfileButtonClicked(x, y) {
			metas, _ := app.Persistence.GetSaveSummaries()
			app.SaveMenu.UpdateMetas(metas)
			app.SaveMenu.SetActiveSlot(app.Persistence.GetCurrentSlot())
			app.SaveMenu.SetVisible(true)
		} else if app.TitleScreen.IsTutorialButtonClicked(x, y) {
			app.enterTutorialMenu()
		}
	}
	return nil
}

// updatePlaying régit le cycle d'exécution du gameplay actif (Timers, inventaire, victoires).
func (app *Application) updatePlaying() error {
	app.HUD.Update()

	// GameJolt Session Ping (toutes les 30 secondes)
	if app.GameJolt.IsActive() && time.Since(app.lastPingTime) > 30*time.Second {
		go func() {
			if err := app.GameJolt.SessionPing(true); err != nil {
				fmt.Printf("[GAMEJOLT] Ping error: %v\n", err)
			}
		}()
		app.lastPingTime = time.Now()
	}

	if app.HUD.IsEndWindowVisible() {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			app.HUD.HideEndWindow()
			app.ReturnToMenu()
			return nil
		}

		if app.Input.IsJustPressed() {
			mx, my := app.Input.GetInteractionPosition()
			action := app.HUD.HandleVictoryClick(mx, my)
			switch action {
			case "replay":
				app.HUD.HideEndWindow()
				if app.World.IsArcade {
					app.StartArcadeGame()
				} else {
					app.StartGameWithSlot(app.Persistence.GetCurrentSlot())
				}
			case "menu":
				app.HUD.HideEndWindow()
				app.ReturnToMenu()
			}
		}
		return nil
	}

	oldLevel := app.World.Player.Stats.Level

	// Raccourcis modaux centralisés : chaque touche ouvre sa fenêtre, ferme les
	// autres, ou ferme la sienne si elle est déjà ouverte.
	for _, k := range []struct {
		key  string
		code ebiten.Key
	}{
		{"I", ebiten.KeyI},
		{"L", ebiten.KeyL},
		{"T", ebiten.KeyT},
		{"H", ebiten.KeyH},
		{"F12", ebiten.KeyF12},
		{"WELCOME", ebiten.KeyF8},
	} {
		if inpututil.IsKeyJustPressed(k.code) {
			app.HUD.ToggleModal(k.key)
		}
	}

	debugVisible := app.World.Debug.Visible
	if debugVisible {
		if app.Input.IsJustPressed() {
			mx, my := app.Input.GetInteractionPosition()
			if app.DebugWindow.HandleClick(mx, my) {
				app.Input.SuppressNextGesture()
				return nil
			}
		}
	}
	modalOpen := app.HUD.IsModalOpen() || debugVisible
	app.syncModalPause(modalOpen)
	if modalOpen {
		// Aucune interaction avec l'écran de jeu derrière une fenêtre modale :
		// ni survol, ni inclinaison, ni liseré, ni clic, ni infobulle.
		app.Input.SetModalBlocked(true)
		app.HUD.SetPotentialCosts(0, 0, 0, 0, 0)
	} else {
		app.Input.SetModalBlocked(false)
	}

	// Calcul du delta-temps (dt) : le temps en jeu est suspendu sous modale.
	dt := 1.0 / 60.0
	if modalOpen {
		dt = 0
	}

	isPortalZone := app.World.DreamPlane != nil && (app.World.CurrentGridID == app.World.DreamPlane.StartZoneID || app.World.CurrentGridID == app.World.DreamPlane.EndZoneID)
	if isPortalZone {
		dt = 0
	}

	if app.Input.IsPortablePortalMode() {
		dt /= 5.0
	}

	if len(app.World.Components.QueryByComponent("moving_animation")) > 0 {
		dt /= 4.0
	}

	app.Engine.UpdateFrame(dt)

	// Infobulles : délai au survol, resolver anti-triche et glitches d'affichage.
	// On utilise un temps de frame fixe : en zone de portail le dt de jeu vaut 0,
	// ce qui empêcherait le délai d'apparition de progresser.
	if app.TooltipRenderer != nil {
		if app.World.Debug.Visible {
			app.TooltipRenderer.Clear()
		} else if app.Input.HasMouseHover() {
			// Survol souris uniquement : en tactile, l'infobulle n'apparaît
			// que via OnLongPressTooltip (ToggleAt), jamais au curseur figé.
			mx, my := app.Input.GetInteractionPosition()
			target, content := app.resolveTooltip(mx, my)
			app.lastTooltip = target
			app.TooltipRenderer.Update(1.0/60.0, target, content, mx, my)
		}
	}

	// Met à jour les animations d'icônes des boutons d'action
	app.Renderer.UpdateButtonIconAnims(dt)

	// Met à jour les messages HUD après le ProcessQueue pour traiter les événements fraîchement dispatchés
	app.HUD.UpdateMessageAreas()

	if !app.World.Player.IsAlive() || app.World.Player.Stats.Sanity <= 0 || app.World.Player.Stats.Mana < 0 ||
		(app.World.IsArcade && app.World.Player.Stats.Mana <= 0) {
		fmt.Println("[STATE] GAME OVER - Statistiques épuisées")

		// Défaite : aucune XP de la partie n'est conservée.
		app.discardRunExperience()
		app.submitScoreAndCloseSession("Défaite")

		// Une session Arcade n'altère jamais le profil Aventure (difficulty, décès...).
		if diff := app.saveableDifficulty(); diff != "" {
			duration := time.Since(app.sessionStartTime).Seconds()
			if err := app.Persistence.HandleDeath(app.World.Hub, app.World.Player, app.World.Knowledge, diff, duration); err != nil {
				fmt.Printf("[SAVE] Erreur lors de la mise à jour du compteur de décès : %v\n", err)
			}
		}
		app.SetState(domain.StateGameOver)
	}

	// En Aventure, une jauge de mana à zéro empêche toute nouvelle paire
	// (Match = 1 mana) : si le joueur possède un portail portable, on le
	// déploie automatiquement sur la zone 3x3 la moins coûteuse pour lui
	// permettre de s'extraire (Fuite) au lieu de rester bloqué.
	app.autoDeployPortablePortalOnZeroMana()

	mx, my := app.Input.GetInteractionPosition()
	if app.Input.IsJustPressed() {
		prevSelectedIdx := app.HUD.GetSelectedLootIndex()

		if app.HUD.HandleClick(mx, my) {
			if modalOpen {
				// Fermeture de modale (clic hors fenêtre ou X) : le relâchement
				// ne doit pas se propager au plateau ni aux boutons du jeu.
				app.Input.SuppressNextGesture()
				_ = app.Input.Update()
				return nil
			}
			newSelectedIdx := app.HUD.GetSelectedLootIndex()

			// Avec du mana, le portail portable se sélectionne comme les autres
			// butins ; un second clic l'active (déploiement automatique optimal).
			// À mana zéro, autoDeployPortablePortalOnZeroMana() le déploie sans clic.
			// Pas de ciblage manuel : le déploiement reste automatique (zone 3x3 optimale).
			app.Input.SetPortablePortalMode(false)
			if newSelectedIdx >= 0 {
				if selectedItem := app.HUD.GetSelectedLootItem(); selectedItem != nil {
					app.DebugWindow.SetKnowledgeSource(selectedItem.SourceID, selectedItem.GetCumulationLevel())
				}
			}

			if prevSelectedIdx == newSelectedIdx && newSelectedIdx != -1 {
				selectedItem := app.HUD.GetSelectedLootItem()

				if selectedItem != nil && selectedItem.SourceID == player.PortablePortalItemSourceID {
					app.Input.SetPortablePortalMode(false)
					if err := app.Input.AutoDeployPortablePortal(app.World.CurrentGridID); err != nil {
						fmt.Printf("[ERROR] Impossible de déployer le portail portable : %v\n", err)
					} else {
						app.HUD.ClearActiveLootSelection()
					}
					_ = app.Input.Update() // Enregistre le début de geste (isolation du X)
					return nil
				}

				if selectedItem != nil {
					inventoryIdx := -1
					for i, item := range app.World.Player.Inventory.Items {
						if item.GetID() == selectedItem.GetID() {
							inventoryIdx = i
							break
						}
					}

					if inventoryIdx >= 0 {
						var cmd interface{ Execute() error }

						switch selectedItem.Name {
						case "echo_hound":
							cmd = &usecase.UseScannerItemCommand{
								World:     app.World,
								GridID:    app.World.CurrentGridID,
								ItemIndex: inventoryIdx,
							}
						case "dreamberry", "moonstone", "crystal_shard", "whispering_herb", "specter", "burrower", "shadowstalker", "stonewarden", "moss_monkey", "lumifly", "fleeing_sprite", "flutterwing", "moss_truffle", "echo_crystal", "void_bloom", "sand_core":
							cmd = &usecase.UseLootItemCommand{
								World:     app.World,
								ItemIndex: inventoryIdx,
							}
						}

						if cmd != nil {
							fmt.Printf("[ACTION] Tentative d'utilisation de %s...\n", selectedItem.Name)
							if err := cmd.Execute(); err != nil {
								fmt.Printf("[ERROR] Échec de l'utilisation de %s : %v\n", selectedItem.Name, err)
								if app.TooltipRenderer != nil {
									app.TooltipRenderer.NotifyError(60) // garde-fou anti-spam
								}
							} else {
								fmt.Printf("[SUCCESS] %s utilisé avec succès.\n", selectedItem.Name)
								app.HUD.ClearActiveLootSelection()
							}
						}
					}
				}
			}
			// Même quand le HUD consomme l'appui, le Handler doit enregistrer le
			// début de geste : cela isole le relâchement (et l'appui long) du X.
			_ = app.Input.Update()
			return nil
		}
	}

	if !modalOpen {
		app.HUD.HandleScroll(mx, my)

		err := app.Input.Update()

		if app.World.Player.Stats.Level > oldLevel {
			fmt.Printf("[PROGRES] LevelUp détecté en fin de frame ! Niveau %d\n", app.World.Player.Stats.Level)
			app.World.EventBus.Publish(event.NewLevelUpEvent(app.World.Player.Stats.Level))
		}

		return err
	}

	return nil
}

// updateGameOver gère les clics et interactions sur l'écran d'échec.
func (app *Application) updateGameOver() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		app.ReturnToMenu()
		return nil
	}

	if app.Input.IsJustPressed() {
		mx, my := app.Input.GetInteractionPosition()
		action := app.HUD.HandleGameOverClick(mx, my)
		switch action {
		case "replay":
			if app.World.IsArcade {
				app.StartArcadeGame()
			} else {
				app.StartGameWithSlot(0)
			}
		case "menu":
			app.ReturnToMenu()
		}
	}
	return nil
}

// StartGameWithSlot démarre ou charge une expédition sur un emplacement donné.
func (app *Application) StartGameWithSlot(slotID int) {
	fmt.Printf("[SAVE] Starting game with slot %d\n", slotID)
	var save *domain.SaveData
	var err error

	if slotID == 0 {
		save, err = app.Persistence.LoadLatestGame()
	} else {
		save, err = app.Persistence.LoadGame(slotID)
		if err != nil {
			fmt.Printf("[SAVE] No save found for slot %d, creating new game\n", slotID)
			save, _ = app.Persistence.CreateNewGame(slotID)
		}
	}

	if save != nil {
		if err := app.Persistence.IncrementSessionCount(save.Meta.SlotID); err != nil {
			fmt.Printf("[SAVE] Error incrementing session count: %v\n", err)
		}
		app.sessionStartTime = time.Now()
		app.World.WorldsCleared = save.Meta.VictoryCount
		app.Persistence.SetCurrentSlot(save.Meta.SlotID)
		app.SaveMenu.SetActiveSlot(save.Meta.SlotID)

		app.World.Hub = meta.NewHub()
		playerID := "player_default"
		if save.Player != nil && save.Player.ID != "" {
			playerID = save.Player.ID
		}
		app.World.Player = player.New(playerID)
		if save.Player != nil {
			level := save.Player.Stats.Level
			if level < 1 {
				level = 1
			}
			app.World.Player.Stats.Level = level
			app.World.Player.Stats.MaxHealth = 100 + 10*(level-1)
			app.World.Player.Stats.MaxMana = 100 + 10*(level-1)
			app.World.Player.Stats.Health = app.World.Player.Stats.MaxHealth
			app.World.Player.Stats.Mana = app.World.Player.Stats.MaxMana
			app.World.Player.Stats.Sanity = app.World.Player.Stats.MaxSanity
			// L'XP totale cumulée est restaurée ; l'XP de niveau et de partie
			// repart de 0 à chaque expédition (captureRunStart).
			app.World.Player.Stats.TotalExperience = save.Player.Stats.TotalExperience
		}
		// La mémoire des butins est restaurée depuis le slot (persistance).
		if save.Knowledge != nil {
			app.World.Knowledge = save.Knowledge
		} else {
			app.World.Knowledge = domain.NewMemory()
		}
		// Connaissance innée conservée quelle que soit la sauvegarde.
		app.World.Knowledge.Force(player.PortablePortalItemSourceID, knowledge.StateMastered, 0)

		// On applique la difficulté choisie si c'est une nouvelle partie,
		// sinon on reprend celle de la sauvegarde
		diffLevel := meta.DifficultyLevel(save.Meta.Difficulty)
		if app.tempDifficulty != "" {
			diffLevel = app.tempDifficulty
			app.tempDifficulty = "" // Reset
		}

		if diffLevel != "" {
			app.World.Difficulty = meta.GetSettings(diffLevel)
			// Persiste immédiatement la difficulté effective : le bouton REJOUER
			// de la fenêtre de victoire relance StartGameWithSlot sans passer par
			// ReturnToMenu, qui était le seul endroit à écrire Meta.Difficulty.
			if app.saveableDifficulty() != "" {
				if err := app.Persistence.SaveCurrentGame(app.World.Hub, app.World.Player, app.World.Knowledge, string(diffLevel), 0); err != nil {
					fmt.Printf("[SAVE] Erreur lors de la persistance de la difficulté : %v\n", err)
				}
			}
		}

		if app.GameJolt != nil && app.GameJolt.IsActive() {
			go func() {
				if err := app.GameJolt.SessionOpen(); err != nil {
					fmt.Printf("[GAMEJOLT] Session open error: %v\n", err)
				} else {
					// Ping immédiat pour passer en statut "active"
					_ = app.GameJolt.SessionPing(true)
				}
			}()
			app.lastPingTime = time.Now()
		}

		// Snapshot de progression avant la génération : le garde-fou
		// min(Level, worldsCleared) doit voir le niveau restauré du profil.
		app.captureRunStart()
		app.World.GenerateLayout("dream_plane_1")
		app.StartGame()
	}
}

// recordAdventureVictory comptabilise une victoire Aventure pour le profil actif
// et persiste le compteur qui pilote les déblocages (Aventure et Arcade).
func (app *Application) recordAdventureVictory() {
	app.World.WorldsCleared++
	slot := app.Persistence.GetCurrentSlot()
	if err := app.Persistence.IncrementVictoryCount(slot); err != nil {
		fmt.Printf("[SAVE] Erreur lors de l'incrémentation des victoires (slot %d) : %v\n", slot, err)
	}
	if err := app.Persistence.PreservePlayerProgress(app.World.Player); err != nil {
		fmt.Printf("[SAVE] Erreur lors de la conservation du joueur (slot %d) : %v\n", slot, err)
	}
	fmt.Printf("[UNLOCK] Victoires Aventure du profil %d : %d\n", slot, app.World.WorldsCleared)
}

// loadActiveSlotVictories lit le nombre de victoires Aventure du profil actif
// pour appliquer les mêmes déblocages en Aventure qu'en Arcade.
func (app *Application) loadActiveSlotVictories() int {
	slot := app.Persistence.GetCurrentSlot()
	var save *domain.SaveData
	var err error
	if slot > 0 {
		save, err = app.Persistence.LoadGame(slot)
	} else {
		save, err = app.Persistence.LoadLatestGame()
	}
	if err != nil || save == nil {
		return 0
	}
	fmt.Printf("[PROFIL] Slot %d : %d victoires Aventure\n", slot, save.Meta.VictoryCount)
	return save.Meta.VictoryCount
}

// saveableDifficulty retourne la difficulté à enregistrer dans le profil
// Aventure, ou "" en Arcade (session isolée sans écriture de profil).
func (app *Application) saveableDifficulty() string {
	if app.World == nil || app.World.IsArcade {
		return ""
	}
	return string(app.World.Difficulty.Level)
}

// StartArcadeGame instancie une session Arcade isolée et accélérée.
func (app *Application) StartArcadeGame() {
	fmt.Println("[ARCADE] Starting arcade session")
	app.sessionStartTime = time.Now()
	app.tempDifficulty = "" // Isolation : Arcade ne modifie pas la difficulté Aventure en attente

	if app.GameJolt.IsActive() {
		go func() {
			if err := app.GameJolt.SessionOpen(); err == nil {
				// Ping immédiat pour passer en statut "active"
				_ = app.GameJolt.SessionPing(true)
			}
		}()
		app.lastPingTime = time.Now()
	}

	app.World.Hub = meta.NewHub()
	app.World.Player = player.New("arcade_player")
	app.World.Difficulty = meta.GetSettings(meta.LevelArcade)

	// L'Arcade respecte les déblocages du profil actif (gagnés en Aventure).
	app.World.WorldsCleared = app.loadActiveSlotVictories()

	app.captureRunStart()
	app.World.GenerateArcadeLayout("arcade_plane")
	app.StartGame()
}

// StartGame configure l'état d'initialisation commun à tout type de lancement de partie.
func (app *Application) StartGame() {
	oldState := app.State
	app.SetState(domain.StatePlaying)
	app.SaveMenu.SetVisible(false)
	app.HUD.DiffSelection.SetVisible(false)

	app.World.EventBus.Publish(domain.NewPhaseChangedEvent(oldState, app.State))
	fmt.Printf("[STATE] Transition: %s -> %s\n", oldState, app.State)

	app.Input.ResetGameState()
	app.HUD.ClearMessages()
	app.World.RevealedBySpecies = make(map[string]int)
	app.World.IsCheated = false
	app.scoreMu.Lock()
	app.scoreSubmitted = false
	app.escapeUsed = false
	app.scoreDone = make(chan struct{})
	app.scoreMu.Unlock()

	app.World.Turn = 0
	app.World.MaxTurns = app.World.Player.Stats.MaxSanity
	// L'instantané runStart a déjà été capturé avant la génération du monde.

	// Initialisation propre de l'inventaire via le World
	app.World.Player.Inventory.Items = make([]*player.LootItem, 0, app.World.Player.Inventory.MaxSize)
	if !app.World.IsArcade {
		_ = app.World.AddLootItem(player.NewPortablePortalItem(0))
	}
	app.World.Player.Inventory.ScrollOffset = 0

	app.Engine.Reset()
	fmt.Println("[ENGINE] Ready")

	// En Arcade, la paire initiale est spawnée avant StartGame : Engine.Reset()
	// vient d'effacer son état de prévisualisation, on le rejoue donc ici.
	if app.World.IsArcade && len(app.World.LastSpawnedTiles) > 0 {
		app.Engine.PreviewSpawnedTiles(app.World.CurrentGridID, app.World.LastSpawnedTiles)
	}

	if app.World.TurnTimer != nil {
		app.World.TurnTimer.SetMaxTime(app.World.Difficulty.TurnTimerDuration)
		app.World.TurnTimer.Reset()
		fmt.Printf("[TIMER] Compte à rebours démarré : %.1fs\n", app.World.Difficulty.TurnTimerDuration)
	}

	if app.World.Entities.Count() == 0 {
		fmt.Println("=== Spawning initial entities ===")
		app.spawnInitialEntities()
		fmt.Printf("=== Total entities: %d ===\n", app.World.Entities.Count())
	}

	if app.World.CurrentGridID != "" {
		app.World.SetCurrentGrid(app.World.CurrentGridID)
	}

	// Première partie : fenêtre de bienvenue affichée une seule fois
	// (F8 permet de la réafficher à tout moment).
	if app.UserConfig != nil && !app.UserConfig.WelcomeShown {
		app.HUD.ShowWelcome()
		app.UserConfig.WelcomeShown = true
		if app.ConfigStore != nil {
			if err := app.ConfigStore.Save(app.UserConfig); err != nil {
				fmt.Printf("[CONFIG] Échec de sauvegarde de la config : %v\n", err)
			}
		}
	}
}

// ReturnToMenu quitte la session active, sauvegarde l'état persistant et vide la mémoire temporaire.
func (app *Application) ReturnToMenu() {
	app.HUD.HideEndWindow()

	// Abandon : l'XP gagnée pendant la partie est annulée, l'XP totale
	// accumulée précédemment est conservée.
	if app.State == domain.StatePlaying {
		app.discardRunExperience()
	}

	// Soumission systématique (y compris abandon) ; idempotente si une victoire
	// ou une défaite avait déjà soumis. Attente bornée pour laisser ScoreAdd
	// se terminer avant la transition vers le menu.
	app.submitScoreAndCloseSession("Abandon")
	app.scoreMu.Lock()
	done := app.scoreDone
	app.scoreMu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			fmt.Println("[GAMEJOLT] Attente de soumission expirée (2s)")
		}
	}

	if app.World.TurnTimer != nil {
		app.World.TurnTimer.Stop()
	}

	if diff := app.saveableDifficulty(); diff != "" && app.State == domain.StatePlaying {
		duration := time.Since(app.sessionStartTime).Seconds()
		if err := app.Persistence.SaveCurrentGame(app.World.Hub, app.World.Player, app.World.Knowledge, diff, duration); err != nil {
			fmt.Printf("[SAVE] Erreur lors de la sauvegarde auto : %v\n", err)
		}
	}

	// Après une session Arcade, restaurer (sans écriture) la difficulté du
	// profil Aventure pour que le menu reflète l'Aventure et non Arcade.
	if app.World.IsArcade {
		app.tempDifficulty = ""
		slot := app.Persistence.GetCurrentSlot()
		var save *domain.SaveData
		var err error
		if slot > 0 {
			save, err = app.Persistence.LoadGame(slot)
		} else {
			save, err = app.Persistence.LoadLatestGame()
		}
		if err == nil && save != nil {
			if level := meta.DifficultyLevel(save.Meta.Difficulty); level != "" && level != meta.LevelArcade {
				app.World.Difficulty = meta.GetSettings(level)
			}
		}
	}

	oldState := app.State
	app.SetState(domain.StateMenu)
	app.checkSaves()
	app.TitleScreen.SelectRandomTile(app.Assets)

	app.World.EventBus.Publish(domain.NewPhaseChangedEvent(oldState, app.State))
	fmt.Printf("[STATE] Transition: %s -> %s\n", oldState, app.State)

	app.Input.ResetGameState()
	app.Renderer.SetBoardRotation(0)

	for _, gridID := range app.World.GridOrder {
		cmd := &usecase.ClearBoardCommand{World: app.World, GridID: gridID}
		cmd.Execute()
	}

	app.World.Player.Inventory.Items = make([]*player.LootItem, 0, app.World.Player.Inventory.MaxSize)
	fmt.Println("[MENU] Retour au menu principal")
}

// calculateFinalScore délègue à l'unique calcul du score de fin de run :
// RunExperience (intacte) + valeur des butins restants.
func (app *Application) calculateFinalScore() int {
	return usecase.FinalScore(app.World.Player.Stats.RunExperience, app.World.Player.Inventory.Items)
}

const maxGameJoltScoreLen = 50

// resolveRunOutcome détermine l'issue à afficher dans le score Game Jolt.
// Les issues explicites (« Victoire » pour le portail de la zone de fin,
// « Fuite » pour l'extraction par le butin portail portable) priment.
// Pour une fin implicite (défaite/abandon) après déploiement du butin portable,
// l'issue est « Fuite ».
func resolveRunOutcome(requested string, escapeUsed bool) string {
	if requested == "Victoire" || requested == "Fuite" {
		return requested
	}
	if escapeUsed {
		return "Fuite"
	}
	return requested
}

// formatGameJoltScore construit la chaîne soumise à Game Jolt :
// "<score> XP | <difficulté> | <issue>" (+ suffixe anti-triche).
func formatGameJoltScore(finalScore int, difficulty, outcome string, cheated bool) string {
	if cheated {
		finalScore = 0
	}
	scoreStr := fmt.Sprintf("%d XP | %s | %s", finalScore, difficulty, outcome)
	if cheated {
		scoreStr += " (triche)"
	}
	return scoreStr
}

// beginSubmission réserve de façon atomique l'unique soumission de la partie.
// Retourne false et le canal de la soumission en cours si une fin de partie a
// déjà déclenché l'envoi.
func (app *Application) beginSubmission() (bool, chan struct{}) {
	app.scoreMu.Lock()
	defer app.scoreMu.Unlock()
	if app.scoreSubmitted {
		return false, app.scoreDone
	}
	app.scoreSubmitted = true
	done := make(chan struct{})
	app.scoreDone = done
	return true, done
}

// submitScoreAndCloseSession soumet le score exactement une fois par partie,
// quelle que soit l'issue (victoire, défaite, fuite ou abandon), puis ferme la
// session. Les erreurs ScoreAdd sont loggées sans empêcher SessionClose.
func (app *Application) submitScoreAndCloseSession(outcome string) {
	// Applique l'XP conservée une seule fois par run, y compris hors Game Jolt,
	// avant toute lecture du score final et toute sauvegarde de profil.
	app.applyRetainedExperienceOnce(outcome)

	if app.GameJolt == nil || !app.GameJolt.IsActive() {
		return
	}

	first, done := app.beginSubmission()
	if !first {
		if done != nil {
			<-done // Attend la soumission déjà en cours.
		}
		return
	}

	app.scoreMu.Lock()
	escapeUsed := app.escapeUsed
	finalScore := app.calculateFinalScore()
	cheated := app.World.IsCheated
	if cheated {
		fmt.Println("[GAMEJOLT] Triche détectée : Score invalidé (0 XP soumis)")
		finalScore = 0
	}
	difficulty := string(app.World.Difficulty.Level)
	if app.World.IsArcade {
		difficulty = "Arcade"
	}
	resolvedOutcome := resolveRunOutcome(outcome, escapeUsed)
	scoreStr := formatGameJoltScore(finalScore, difficulty, resolvedOutcome, cheated)
	if len(scoreStr) > maxGameJoltScoreLen {
		fmt.Printf("[GAMEJOLT] Attention : chaîne de score longue (%d > %d) : %q\n",
			len(scoreStr), maxGameJoltScoreLen, scoreStr)
	}
	tableID := gamejolt.TableIDMain
	if app.World.IsArcade {
		tableID = gamejolt.TableIDArcade
	}
	app.scoreMu.Unlock()

	fmt.Printf("[GAMEJOLT] Submission du score final (%s) : %s\n", tableID, scoreStr)

	go func() {
		defer close(done)
		if err := app.GameJolt.ScoreAdd(scoreStr, finalScore, tableID); err != nil {
			fmt.Printf("[GAMEJOLT] Score submission error: %v\n", err)
		}
		if err := app.GameJolt.SessionClose(); err != nil {
			fmt.Printf("[GAMEJOLT] Session close error: %v\n", err)
		}
	}()
}

// Draw distribue l'appel d'affichage graphique Ebitengine vers l'écran adéquat.
func (app *Application) Draw(screen *ebiten.Image) {
	switch app.State {
	case domain.StateMenu:
		app.drawMenu(screen)
	case domain.StatePlaying:
		app.drawPlaying(screen)
	case domain.StateGameOver:
		app.drawGameOver(screen)
	case domain.StateTutorial:
		app.drawTutorial(screen)
	}
}

// drawMenu affiche l'écran d'accueil principal.
func (app *Application) drawMenu(screen *ebiten.Image) {
	app.TitleScreen.Render(screen, app.hasSaves, app.Renderer)

	if app.hasSaves {
		// Même alpha que les boutons : masqué tant qu'ils ne sont pas révélés.
		// color.NRGBA (alpha direct) : color.RGBA serait lu comme de l'alpha
		// prémultiplié par Ebitengine et l'alpha n'aurait aucun effet visuel.
		a := uint8(app.TitleScreen.ButtonAlpha()*255 + 0.5)
		if a > 0 {
			textutil.Draw(screen, i18n.T("menu.change_profile"), 640-textutil.MeasureWidth(i18n.T("menu.change_profile"))/2, 425, color.NRGBA{R: 150, G: 150, B: 255, A: a})
		}
	}

	if app.SaveMenu.IsVisible() {
		app.SaveMenu.Render(screen)
	}

	if app.HUD.DiffSelection.IsVisible() {
		app.HUD.DiffSelection.Render(screen)
	}

	// Fenêtre de sélection de langue (au premier plan, au-dessus de tout le reste).
	app.TitleScreen.DrawLanguageWindow(screen)

	if app.TooltipRenderer != nil {
		app.TooltipRenderer.Draw(screen, app.tooltipFlags())
	}
}

// drawPlaying gère le rendu complet de l'arène de jeu, des calques d'inputs et du HUD.
func (app *Application) drawPlaying(screen *ebiten.Image) {
	screen.Fill(color.Black)

	app.Renderer.Render(screen, app.World)
	app.Input.Draw(screen)

	// Quake AVANT tous les shaders (comme scanner/lumifly)
	app.Renderer.RenderQuakeOverlay(screen, app.World)

	// Application des shaders d'attaque AVANT le HUD (pas d'impact sur les fenêtres UI)
	if app.EffectRenderer != nil && app.World.Player != nil {
		ratio := float32(app.World.Player.Stats.Sanity) / float32(app.World.Player.Stats.MaxSanity)

		mx, my := ebiten.CursorPosition()
		sw := float32(screen.Bounds().Dx())
		sh := float32(screen.Bounds().Dy())

		isOverPlaymat := float64(mx) >= ui.PlaymatX && float64(mx) < ui.PlaymatX+ui.PlaymatW &&
			float64(my) >= ui.PlaymatY && float64(my) < ui.PlaymatY+ui.PlaymatH

		attackParams := renderer.GlobalEffectParams{
			SanityRatio: ratio,
			UseBlur:     (app.World.Player.VisualEffects["blur"] > 0 || app.World.Debug.ActiveShaders["blur"]) && !app.World.Debug.DisabledEffects["blur"],
			UseBubble:   (app.World.Player.VisualEffects["bubble"] > 0 || app.World.Debug.ActiveShaders["bubble"]) && isOverPlaymat && !app.World.Debug.DisabledEffects["bubble"],
			UseVertige:  (app.World.Player.VisualEffects["vertige"] > 0 || app.World.Debug.ActiveShaders["vertige"]) && !app.World.Debug.DisabledEffects["vertige"],
			UseInvert:   (app.World.Player.VisualEffects["invert"] > 0 || app.World.Debug.ActiveShaders["invert"]) && !app.World.Debug.DisabledEffects["invert"],
			MousePos:    []float32{float32(mx) / sw, float32(my) / sh},
			ScreenSize:  []float32{sw, sh},
		}

		app.EffectRenderer.ProcessCreatureAttackEffects(screen, attackParams)
	}

	// HUD APRÈS les shaders d'attaque (pas d'impact visuel des attaques sur l'UI)
	app.HUD.Render(screen)

	// Shaders biome APRÈS le HUD (comportement original : affectent tout y compris les panneaux)
	if app.EffectRenderer != nil && app.World.Player != nil {
		ratio := float32(app.World.Player.Stats.Sanity) / float32(app.World.Player.Stats.MaxSanity)

		grid, _ := app.World.GetCurrentGrid()
		biome := ""
		if grid != nil {
			biome = string(grid.Biome)
		}

		sw := float32(screen.Bounds().Dx())
		sh := float32(screen.Bounds().Dy())

		// Recherche d'un portail portable déployé pour l'effet de vortex
		var portalPos []float32
		if grid != nil && app.Input.IsVictoryTimerActive() {
			for _, e := range app.World.Entities.GetAllActive() {
				if e.GetGridID() == grid.ID && e.HasTag("portable_portal") {
					px, py := app.Renderer.GetTileCenter(board.Position(e.GetPosition()), grid)
					portalPos = []float32{float32(px) / sw, float32(py) / sh}
					break
				}
			}
		}

		biomeParams := renderer.GlobalEffectParams{
			SanityRatio:     ratio,
			Biome:           biome,
			UseRain:         (app.World.Player.VisualEffects["rain"] > 0 || app.World.Debug.ActiveShaders["rain"]) && !app.World.Debug.DisabledShaders["rain"],
			UseWave:         app.World.Debug.ActiveShaders["wave"] && !app.World.Debug.DisabledShaders["wave"],
			UseHeat:         app.World.Debug.ActiveShaders["heat"] && !app.World.Debug.DisabledShaders["heat"],
			UseCave:         app.World.Debug.ActiveShaders["cave"] && !app.World.Debug.DisabledShaders["cave"],
			UseVortex:       app.World.Debug.ActiveShaders["vortex"], // Effet de tuile butin (portail portable), pas un shader d'environnement
			DisabledShaders: app.World.Debug.DisabledShaders,
			PortalPos:       portalPos,
			ScreenSize:      []float32{sw, sh},
		}

		app.EffectRenderer.ProcessBiomeEffects(screen, biomeParams)
	}

	// DebugWindow APRÈS les shaders biome (pas traité par les shaders = meilleure performance avec F12)
	if app.World.Debug.Visible {
		app.DebugWindow.Render(screen)
	}

	// Tooltip au z-index maximal : ni shaders, ni debounce ne doivent le masquer.
	if app.TooltipRenderer != nil {
		app.TooltipRenderer.Draw(screen, app.tooltipFlags())
	}

	if app.World.Entities.Count() == 0 {
		textutil.Draw(screen, i18n.T("msg.spawn_entities"), 200, 300, color.RGBA{255, 255, 0, 255})
	}
}

// drawGameOver dessine la fenêtre modale de défaite.
func (app *Application) drawGameOver(screen *ebiten.Image) {
	screen.Fill(color.Black)

	winW, winH := 600, 400
	x := (ui.ScreenWidth - winW) / 2
	y := (ui.ScreenHeight - winH) / 2

	vector.DrawFilledRect(screen, float32(x), float32(y), float32(winW), float32(winH), color.RGBA{40, 20, 20, 255}, true)
	vector.StrokeRect(screen, float32(x), float32(y), float32(winW), float32(winH), 3, color.RGBA{255, 100, 100, 255}, true)

	textutil.Draw(screen, i18n.T("msg.game_over"), x+250, y+50, color.RGBA{255, 100, 100, 255})
	textutil.Draw(screen, i18n.T("msg.game_over_sub"), x+120, y+100, color.White)

	finalScore := app.calculateFinalScore()
	scoreText := fmt.Sprintf(i18n.T("victory.total_score"), finalScore)
	if app.World.IsCheated {
		scoreText += i18n.T("victory.cheat_detected")
	}
	textutil.Draw(screen, scoreText, x+230, y+150, color.RGBA{255, 200, 50, 255})

	comboText := fmt.Sprintf(i18n.T("victory.combo_bonus"), app.World.Player.Stats.TotalComboBonus)
	textutil.Draw(screen, comboText, x+180, y+185, color.RGBA{150, 200, 255, 255})

	btnW, btnH := 160, 40

	// Bouton REJOUER
	bx1 := x + 100
	by := y + 300
	vector.DrawFilledRect(screen, float32(bx1), float32(by), float32(btnW), float32(btnH), color.RGBA{80, 40, 40, 255}, true)
	vector.StrokeRect(screen, float32(bx1), float32(by), float32(btnW), float32(btnH), 1, color.White, true)
	textutil.Draw(screen, i18n.T("victory.replay"), bx1+50, by+25, color.White)

	// Bouton MENU
	bx2 := x + 340
	vector.DrawFilledRect(screen, float32(bx2), float32(by), float32(btnW), float32(btnH), color.RGBA{40, 40, 40, 255}, true)
	vector.StrokeRect(screen, float32(bx2), float32(by), float32(btnW), float32(btnH), 1, color.White, true)
	textutil.Draw(screen, i18n.T("victory.menu"), bx2+60, by+25, color.White)
}

// allCreatureSpecies liste les espèces créatures filtrables dans la console F12.
var allCreatureSpecies = []string{
	"lumifly", "shadowstalker", "burrower", "specter", "echo_hound",
	"fleeing_sprite", "moss_monkey", "stonewarden", "flutterwing",
}

// allowedCreatureSpecies retourne les espèces créatures autorisées par le filtre F12.
func (app *Application) allowedCreatureSpecies() []string {
	out := make([]string, 0, len(allCreatureSpecies))
	for _, s := range allCreatureSpecies {
		if app.World.Debug.AllowedCreatures[s] && app.World.IsCreatureAllowed(s) {
			out = append(out, s)
		}
	}
	return out
}

// findEmptyPositions réserve exactement needed cases libres distinctes et non
// obstruées, ou retourne nil s'il n'y en a pas assez : aucune apparition partielle.
func (app *Application) findEmptyPositions(gridID string, needed int) []entity.Position {
	if needed <= 0 {
		return nil
	}
	grid, ok := app.World.GetGrid(gridID)
	if !ok {
		return nil
	}

	var emptyPositions []entity.Position
	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			pos := board.Position{X: x, Y: y}
			tile, _ := grid.Get(pos)
			if len(tile.EntitiesID) == 0 && !tile.Modifier.Obstructed {
				emptyPositions = append(emptyPositions, entity.Position{X: x, Y: y})
			}
		}
	}
	if len(emptyPositions) < needed {
		return nil
	}
	rand.Shuffle(len(emptyPositions), func(i, j int) {
		emptyPositions[i], emptyPositions[j] = emptyPositions[j], emptyPositions[i]
	})
	return emptyPositions[:needed]
}

// spawnRandomCreaturePair apparie 2 créatures de la même espèce aléatoire
// parmi les espèces autorisées. Ne crée rien si moins de 2 cases sont libres.
func (app *Application) spawnRandomCreaturePair(gridID string) bool {
	species := app.allowedCreatureSpecies()
	if len(species) == 0 {
		fmt.Println("[DEBUG] Aucune créature autorisée dans les paramètres de debug.")
		return false
	}
	positions := app.findEmptyPositions(gridID, 2)
	if positions == nil {
		fmt.Println("[DEBUG] Moins de 2 cases libres : aucune paire créée.")
		return false
	}
	chosen := species[app.randSource.Intn(len(species))]
	for _, pos := range positions {
		if _, err := app.World.SpawnCreature(gridID, chosen, pos); err != nil {
			fmt.Printf("[ERROR] Failed to spawn %s: %v\n", chosen, err)
			return false
		}
	}
	fmt.Printf("[SPAWN PAIR] %s x2 à %v\n", chosen, positions)
	app.debug.Spawn()
	return true
}

// spawnAllCreaturePairs apparie chaque espèce créature autorisée (2 exemplaires
// par espèce). Réserve toutes les cases avant toute création : aucune apparition
// partielle si la grille est trop pleine.
func (app *Application) spawnAllCreaturePairs(gridID string) bool {
	species := app.allowedCreatureSpecies()
	if len(species) == 0 {
		fmt.Println("[DEBUG] Aucune créature autorisée dans les paramètres de debug.")
		return false
	}
	positions := app.findEmptyPositions(gridID, 2*len(species))
	if positions == nil {
		fmt.Println("[DEBUG] Places insuffisantes pour toutes les paires : aucune apparition.")
		return false
	}
	for i, name := range species {
		for _, pos := range positions[i*2 : i*2+2] {
			if _, err := app.World.SpawnCreature(gridID, name, pos); err != nil {
				fmt.Printf("[ERROR] Failed to spawn %s: %v\n", name, err)
			}
		}
	}
	fmt.Printf("[SPAWN ALL PAIRS] %d paires créées\n", len(species))
	app.debug.Action()
	return true
}

func (app *Application) spawnFilteredEntities(gridID string) {
	// 1. Liste les entités autorisées
	allowed := []string{}
	for e, ok := range app.World.Debug.AllowedCreatures {
		if ok {
			allowed = append(allowed, e)
		}
	}

	if len(allowed) == 0 {
		fmt.Println("[DEBUG] Aucune entité autorisée dans les paramètres de debug.")
		return
	}

	// 2. Trouve toutes les positions vides
	grid, ok := app.World.GetGrid(gridID)
	if !ok {
		return
	}

	var emptyPositions []entity.Position
	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			pos := board.Position{X: x, Y: y}
			tile, _ := grid.Get(pos)
			if len(tile.EntitiesID) == 0 && !tile.Modifier.Obstructed {
				emptyPositions = append(emptyPositions, entity.Position{X: x, Y: y})
			}
		}
	}

	if len(emptyPositions) == 0 {
		fmt.Println("[DEBUG] Aucune position libre sur la grille.")
		return
	}

	// Mélange les positions
	rand.Shuffle(len(emptyPositions), func(i, j int) {
		emptyPositions[i], emptyPositions[j] = emptyPositions[j], emptyPositions[i]
	})

	creatures := map[string]bool{
		"lumifly": true, "shadowstalker": true, "burrower": true, "specter": true,
		"echo_hound": true, "fleeing_sprite": true, "moss_monkey": true, "stonewarden": true, "flutterwing": true,
	}
	resources := map[string]bool{
		"dreamberry": true, "moonstone": true, "whispering_herb": true, "crystal_shard": true,
		"moss_truffle": true, "void_bloom": true, "echo_crystal": true, "sand_core": true,
	}

	// Seules les entités appairables (créatures, ressources, pièges) peuvent être
	// spawnées : les structures/portails ont un GetMatchID() vide et ne forment
	// jamais de paire dans un jeu de Memory.
	pairable := make([]string, 0, len(allowed))
	for _, etype := range allowed {
		if creatures[etype] || resources[etype] || etype == "trap" {
			pairable = append(pairable, etype)
		}
	}
	if len(pairable) == 0 {
		fmt.Println("[DEBUG] Aucune entité appairable autorisée (structures/portails exclus).")
		return
	}

	// Remplit autant que possible avec des paires
	posIdx := 0
	for posIdx < len(emptyPositions)-1 {
		etype := pairable[app.randSource.Intn(len(pairable))]

		if creatures[etype] {
			_, _ = app.World.SpawnCreature(gridID, etype, emptyPositions[posIdx])
			_, _ = app.World.SpawnCreature(gridID, etype, emptyPositions[posIdx+1])
		} else if resources[etype] {
			_, _ = app.World.SpawnResource(gridID, etype, emptyPositions[posIdx])
			_, _ = app.World.SpawnResource(gridID, etype, emptyPositions[posIdx+1])
		} else {
			_, _ = app.World.SpawnTrap(gridID, emptyPositions[posIdx])
			_, _ = app.World.SpawnTrap(gridID, emptyPositions[posIdx+1])
		}
		posIdx += 2
	}

	// Tuile orpheline si le nombre de cases libres est impair.
	if posIdx < len(emptyPositions) {
		_, _ = app.World.SpawnTrap(gridID, emptyPositions[posIdx])
	}
}

// Layout retourne la dimension d'affichage réclamée par Ebitengine en fonction du contexte applicatif.
func (app *Application) Layout(outsideWidth, outsideHeight int) (int, int) {
	if app.State == domain.StateMenu {
		return app.TitleScreen.Layout()
	}

	if app.State == domain.StatePlaying {
		return ui.ScreenWidth, ui.ScreenHeight
	}

	if app.State == domain.StateTutorial {
		return ui.ScreenWidth, ui.ScreenHeight
	}

	return 1280, 720
}

// --- Module Tutoriel ---

// resetTutorialManager ramène le gestionnaire à un état propre pour un niveau
// donné (utilisé à l'ouverture, au retour menu et à la sélection directe).
func (app *Application) resetTutorialManager(level int) {
	m := app.TutorialManager
	m.State = tutorial.StateWaiting
	m.Level = level
	m.ConsecutiveSuccess = 0
	m.IsAttacking = false
	m.AttackTimer = 0
	m.AttackTick = 0
	m.InExercise = false
	m.ApplyLevelRules()
}

// enterTutorialMenu ouvre l'écran de sélection d'exercices du tutoriel.
func (app *Application) enterTutorialMenu() {
	app.SetState(domain.StateTutorial)
	app.resetTutorialManager(1)
	app.TutorialManager.PickNewInstruction()
}

// enterTutorialOrientation lance l'exercice principal Orientation & Bascule.
func (app *Application) enterTutorialOrientation() {
	app.TutorialManager.InExercise = true
	app.TutorialExercise.Start()
}

// selectTutorialLevel sélectionne directement un niveau depuis les boutons latéraux.
func (app *Application) selectTutorialLevel(level int) {
	if !app.TutorialManager.IsLevelUnlocked(level) {
		return
	}
	app.resetTutorialManager(level)
	app.TutorialManager.PickNewInstruction()
	app.TutorialManager.InExercise = true
	app.TutorialExercise.Start()
	fmt.Printf("[TUTORIAL] Sélection directe du niveau %d\n", level)
}

// backToTutorialMenu revient à l'écran de sélection du tutoriel depuis l'exercice.
func (app *Application) backToTutorialMenu() {
	app.TutorialManager.Reset()
	// On reste dans l'état StateTutorial ; drawTutorial affichera l'écran
	// de sélection car InExercise est faux.
}

// returnToMenuFromTutorial revient au menu principal depuis le tutoriel.
func (app *Application) returnToMenuFromTutorial() {
	app.SetState(domain.StateMenu)
	app.resetTutorialManager(1)
}

// updateTutorial fait progresser le tutoriel (exercice central) chaque frame.
func (app *Application) updateTutorial() error {
	mx, my := ebiten.CursorPosition()

	// Infobulle du bouton F/W (commun à l'écran de sélection et à l'exercice).
	if app.TooltipRenderer != nil && app.Input != nil && app.Input.HasMouseHoverAllowStatic() {
		px, py := app.Input.GetInteractionPosition()
		target, content := app.resolveTooltip(px, py)
		app.TooltipRenderer.Update(1.0/60.0, target, content, px, py)
	}

	if !app.TutorialManager.InExercise {
		// Écran de sélection d'exercices.
		app.TutorialScreen.Update(mx, my)
		if app.Input.IsJustPressed() {
			x, y := app.Input.GetInteractionPosition()
			app.TutorialScreen.HandleClick(x, y)
		}
		return nil
	}

	// Exercice central en cours.
	app.TutorialExercise.Update(1.0 / 60.0)

	if app.Input.IsJustPressed() {
		x, y := app.Input.GetInteractionPosition()
		if app.TutorialExercise.HandleClick(x, y) {
			return nil
		}
	}

	// Les transitions de tour (fin de feedback succès/erreur, fin d'attaque)
	// sont gérées uniquement par Exercise.Update().

	return nil
}

// drawTutorial affiche l'écran du tutoriel (écran de sélection ou exercice).
func (app *Application) drawTutorial(screen *ebiten.Image) {
	if !app.TutorialManager.InExercise {
		app.TutorialScreen.Render(screen)
	} else {
		app.TutorialExercise.Render(screen, app.Assets)
	}
	if app.TooltipRenderer != nil {
		app.TooltipRenderer.Draw(screen, app.tooltipFlags())
	}
}

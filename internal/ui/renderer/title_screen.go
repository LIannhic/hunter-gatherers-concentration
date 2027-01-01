// Package renderer - Écran titre du jeu
package renderer

import (
	"image/color"
	"math"
	"math/rand"
	"time"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TitleScreenTile représente la tuile interactive transparente sur l'écran titre
type TitleScreenTile struct {
	rect       Rect
	EntityType string // "creature", "resource", "trap", "structure"
	EntityName string // Ex: "lumifly", "dreamberry", "portal"
	IsRevealed bool
	Anim       *FlipAnimation
	FrontImage *ebiten.Image
	BackImage  *ebiten.Image

	// Transformation D4 persistante entre les flips (identique à entity.GetTransformation
	// sur le plateau : chaque clic compose sa dessus via FlipDirection.ToTransformation).
	Transform entity.Transformation

	// --- Tremblement intermittent au repos (curseur hors de la tuile) ---
	shakeWait   float64 // Secondes restantes avant la prochaine rafale
	shakeActive bool
	shakeTime   float64 // Secondes écoulées dans la rafale en cours
	shakeDir    entity.FlipDirection
}

// TitleScreen gère l'affichage de l'écran titre
type TitleScreen struct {
	width              int
	height             int
	buttonRect         Rect
	arcadeButtonRect   Rect
	profileButtonRect  Rect
	tutorialButtonRect Rect
	ButtonText         string // Texte dynamique du bouton

	// Tuile interactive de l'écran titre
	tile *TitleScreenTile

	lastPickedName string
	randSource     *rand.Rand

	// Référence au gestionnaire d'assets (pour les drapeaux de langue).
	assets *assets.Manager

	// --- Apparition progressive des boutons (premier lancement) ---
	//
	// revealFlips compte les flips de la tuile terminés vers la révélation
	// des boutons (0..titleRevealFlips). En session uniquement : la relance
	// avant le 4e flip repart à 0 (seul un booléen est persisté, cf. UserConfig).
	revealFlips int
	// buttonsRevealed reflète l'état persisté : true -> opacité 1.0 et
	// boutons cliquables dès l'ouverture.
	buttonsRevealed bool
	// OnButtonsRevealed est appelé UNE SEULE fois, au passage à
	// titleRevealFlips. Câblé par app.go pour persister la config.
	OnButtonsRevealed func()

	// --- Sélecteur de langue ---
	// languageButtonRect définit le rectangle du bouton drapeau (taille = asset).
	// Positionné à part, légèrement excentré (bas à droite).
	languageButtonRect Rect
	// languageWindowOpen indique si la fenêtre de sélection de langue est affichée.
	languageWindowOpen bool
	// OnLanguageSelect est appelé quand l'utilisateur clique sur un drapeau
	// dans la fenêtre de sélection. Câblé par app.go.
	OnLanguageSelect func(code string)
}

// titleRevealFlips est le nombre de flips complets requis pour révéler
// définitivement les boutons (4 basculements).
const titleRevealFlips = 4

// titleRevealGain est le gain net d'opacité par flip (+0.25 atteint en fin
// d'animation, cf. titleRevealCurve).
const titleRevealGain = 0.25

// titleRevealStart est l'opacité de départ au premier lancement : 0% (totalement invisible).
const titleRevealStart = 0.0

// titleRevealMidGain est le surplus d'opacité atteint à 75% du flip au-dessus
// de la base. Inférieur au gain net (+0.25), la courbe reste croissante et ne
// dépasse jamais 1.0.
const titleRevealMidGain = 0.10

// titleRevealMidAt est le point de bascule de pente (75% du flip) : montée
// rapide jusqu'à base+titleRevealMidGain, puis plus douce jusqu'au base suivant.
const titleRevealMidAt = 0.75

// Paramètres du tremblement intermittent de la tuile au repos (curseur ailleurs).
// L'inclinaison réutilise le levier 3D du survol (amplitude 8 px * 0.35 ≈ 2.8 px)
// et la translation reste ≤ 1 px : déplacement total discret de 2 à 3 px.
const (
	titleShakeIntervalMin  = 3.0
	titleShakeIntervalMax  = 5.0
	titleShakeDuration     = 0.45
	titleShakeTiltAmount   = 0.35
	titleShakeOffsetMax    = 1.0
	titleShakeOscillations = 3.0
)

// Rect représente un rectangle
type Rect struct {
	X, Y, W, H int
}

func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

// NewTitleScreen crée un nouvel écran titre
func NewTitleScreen() *TitleScreen {
	tileSize := int(ui.FaceSize) // 80px
	ts := &TitleScreen{
		width:  1280,
		height: 720,
		buttonRect: Rect{
			X: 540,
			Y: 320,
			W: 200,
			H: 50,
		},
		profileButtonRect: Rect{
			X: 540,
			Y: 380,
			W: 200,
			H: 50,
		},
		arcadeButtonRect: Rect{
			X: 540,
			Y: 440,
			W: 200,
			H: 50,
		},
		// Bouton Tutoriel : positionné directement sous ARCADE.
		tutorialButtonRect: Rect{
			X: 540,
			Y: 500,
			W: 200,
			H: 50,
		},
		// Bouton drapeau : taille = asset (48px), position excentrée (bas à droite).
		languageButtonRect: Rect{
			X: 1100,
			Y: 620,
			W: 48,
			H: 48,
		},
		ButtonText: "ADVENTURE", // Default text
		randSource: rand.New(rand.NewSource(time.Now().UnixNano())),
		assets:     nil, // Configuré par app.go via SetAssetsManager
	}

	ts.tile = &TitleScreenTile{
		rect: Rect{
			X: 1280/2 - tileSize/2, // Centré horizontalement (X: 600)
			Y: 215,                 // Entre sous-titre (Y=190) et boutons (Y=300)
			W: tileSize,
			H: tileSize,
		},
	}
	ts.tile.shakeWait = ts.nextShakeWait()

	return ts
}

// GetTileRect retourne la zone de collision de la tuile interactive
func (t *TitleScreen) GetTileRect() Rect {
	if t.tile == nil {
		return Rect{}
	}
	return t.tile.rect
}

// poolEntry décrit une entité tirable au hasard sur l'écran titre.
type poolEntry struct {
	entityType string
	name       string
}

// titleScreenPool est la liste des entités tirables sur l'écran titre.
//
// NB : le piège est volontairement EXCLU de ce tirage (voir le test
// TestTitleScreenTilePoolExcludesTrap).
var titleScreenPool = []poolEntry{
	// Créatures
	{"creature", "lumifly"},
	{"creature", "shadowstalker"},
	{"creature", "fleeing_sprite"},
	{"creature", "flutterwing"},
	{"creature", "stonewarden"},
	{"creature", "moss_monkey"},
	{"creature", "specter"},
	{"creature", "burrower"},
	{"creature", "echo_hound"},

	// Ressources
	{"resource", "dreamberry"},
	{"resource", "moonstone"},
	{"resource", "whispering_herb"},
	{"resource", "crystal_shard"},
	{"resource", "moss_truffle"},
	{"resource", "void_bloom"},
	{"resource", "sand_core"},
	{"resource", "echo_crystal"},

	// Structure
	{"structure", "portal"},
}

// SelectRandomTile choisit une entité au hasard et génère SA texture,
// utilisée à la fois comme face et comme dos.
//
// Les deux faces sont IDENTIQUES (même pointeur) : sinon le basculement de
// texture annulerait le miroir UV et un flip gauche/droite ne changerait rien.
func (t *TitleScreen) SelectRandomTile(assetsManager *assets.Manager) {
	if t.tile == nil {
		return
	}

	pool := titleScreenPool

	// Filtrage pour éviter de tirer la même entité deux fois de suite
	idx := t.randSource.Intn(len(pool))
	if pool[idx].name == t.lastPickedName && len(pool) > 1 {
		idx = (idx + 1) % len(pool)
	}

	entry := pool[idx]
	t.lastPickedName = entry.name
	t.tile.EntityType = entry.entityType
	t.tile.EntityName = entry.name
	t.tile.IsRevealed = false
	t.tile.Anim = nil
	t.tile.Transform = entity.TransIdentity // Reset de l'orientation à la sélection d'une nouvelle tuile
	t.stopShake()

	// Texture unique partagée par le recto et le verso : icône non miroirée
	// (asset tel que livré, référentiel TEX), reflet ancré en haut-gauche TEX.
	tileSize := int(ui.FaceSize) // 80x80
	baseBg := assetsManager.GetTileImage("revealed", "default")
	if baseBg == nil {
		baseBg = ebiten.NewImage(tileSize, tileSize)
		baseBg.Fill(color.RGBA{45, 55, 75, 255})
	}

	img := ebiten.NewImage(tileSize, tileSize)
	img.DrawImage(baseBg, nil)

	icon := t.getIconForEntity(assetsManager, entry.entityType, entry.name)
	if icon != nil {
		iw, ih := icon.Size()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-float64(iw)/2, -float64(ih)/2)
		scale := (ui.FaceSize * 0.72) / float64(iw)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(tileSize)/2, float64(tileSize)/2)
		img.DrawImage(icon, op)
	}

	// Reflet spéculaire en angle droit, ancré en haut-gauche TEX (10,10).
	drawTitleGlare(img)

	// Dos et face : la même image.
	t.tile.FrontImage = img
	t.tile.BackImage = img
}

// titleGlareSegments retourne les deux segments (x0, y0, x1, y1) du reflet
// spéculaire en angle droit, ancré en haut-gauche TEX (10,10).
//
// Le reflet est cuit dans l'unique texture partagée par le recto et le verso
// (cf. SelectRandomTile) : il subit donc la transformation D4 et suit la
// déformation pendant le flip.
func titleGlareSegments() [2][4]float32 {
	const (
		anchor float32 = 10
		length float32 = 20
	)

	return [2][4]float32{
		{anchor, anchor, anchor + length, anchor}, // branche horizontale
		{anchor, anchor, anchor, anchor + length}, // branche verticale
	}
}

// drawTitleGlare dessine le reflet spéculaire (angle droit) sur une texture.
func drawTitleGlare(img *ebiten.Image) {
	for _, s := range titleGlareSegments() {
		vector.StrokeLine(img, s[0], s[1], s[2], s[3], 2, color.RGBA{255, 255, 255, 120}, true)
	}
}

func (t *TitleScreen) getIconForEntity(assetsManager *assets.Manager, entityType, name string) *ebiten.Image {
	if assetsManager == nil {
		return nil
	}
	switch entityType {
	case "creature":
		return assetsManager.GetCreatureIcon(name)
	case "resource":
		return assetsManager.GetResourceIcon(name, "")
	case "trap":
		return assetsManager.GetImage("tile_trap_default")
	case "structure":
		return assetsManager.GetTileImage("portal", "default")
	}
	return nil
}

// nextShakeWait tire le délai avant la prochaine rafale de tremblement.
func (t *TitleScreen) nextShakeWait() float64 {
	return titleShakeIntervalMin + t.randSource.Float64()*(titleShakeIntervalMax-titleShakeIntervalMin)
}

// pickShakeDir tire la direction d'inclinaison d'une rafale de tremblement.
func (t *TitleScreen) pickShakeDir() entity.FlipDirection {
	dirs := [...]entity.FlipDirection{
		entity.FlipLeft, entity.FlipRight, entity.FlipTop, entity.FlipBottom,
		entity.FlipTopLeft, entity.FlipTopRight, entity.FlipBottomLeft, entity.FlipBottomRight,
	}
	return dirs[t.randSource.Intn(len(dirs))]
}

// stopShake interrompt immédiatement toute rafale et réinitialise le délai.
func (t *TitleScreen) stopShake() {
	if t.tile == nil {
		return
	}
	t.tile.shakeActive = false
	t.tile.shakeTime = 0
	t.tile.shakeWait = t.nextShakeWait()
}

// ShakeMotion retourne la translation et l'inclinaison 3D du tremblement en cours.
// Le mouvement est nul hors rafale ; l'inclinaison est signée pour balancer la
// tuile de part et d'autre en déformant ses coins (identique au levier du survol).
func (t *TitleScreen) ShakeMotion() TileMotion {
	if t.tile == nil || !t.tile.shakeActive {
		return TileMotion{}
	}
	p := t.tile.shakeTime / titleShakeDuration
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	wobble := math.Sin(2*math.Pi*titleShakeOscillations*p) * (1.0 - p)

	var ox, oy float32
	switch t.tile.shakeDir {
	case entity.FlipLeft, entity.FlipRight:
		ox = float32(wobble * titleShakeOffsetMax)
	case entity.FlipTop, entity.FlipBottom:
		oy = float32(wobble * titleShakeOffsetMax)
	default:
		diag := float32(wobble * titleShakeOffsetMax * 0.707)
		ox, oy = diag, diag
	}
	return TileMotion{
		OffsetX:    ox,
		OffsetY:    oy,
		TiltDir:    t.tile.shakeDir,
		TiltAmount: float32(wobble * titleShakeTiltAmount),
	}
}

// Update met à jour le survol (3D tilt lever), le tremblement intermittent
// hors survol et l'animation de flip.
func (t *TitleScreen) Update(mouseX, mouseY int, renderer *BoardRenderer) {
	if t.tile == nil {
		return
	}

	mouseOnTile := t.tile.rect.Contains(mouseX, mouseY)
	activeMap := make(map[string]bool)
	if mouseOnTile {
		activeMap["title_screen_tile"] = true
		localX := mouseX - t.tile.rect.X
		localY := mouseY - t.tile.rect.Y
		dir := entity.CalculateFlipDirection(t.tile.rect.W, localX, localY)
		if renderer != nil {
			renderer.NotifyHover("title_screen_tile", dir)
		}
	}

	if renderer != nil {
		renderer.DecayHoverStates(activeMap)
	}

	// Tremblement intermittent : uniquement hors survol, au repos et hors fenêtre de langue.
	flipping := t.tile.Anim != nil && t.tile.Anim.IsActive()
	if mouseOnTile || flipping || t.languageWindowOpen {
		t.stopShake()
	} else if t.tile.shakeActive {
		t.tile.shakeTime += 1.0 / 60.0
		if t.tile.shakeTime >= titleShakeDuration {
			t.stopShake()
		}
	} else {
		t.tile.shakeWait -= 1.0 / 60.0
		if t.tile.shakeWait <= 0 {
			t.tile.shakeActive = true
			t.tile.shakeTime = 0
			t.tile.shakeDir = t.pickShakeDir()
		}
	}

	if t.tile.Anim != nil && t.tile.Anim.IsActive() {
		// Avance au même rythme que les flips du plateau (flipDuration)
		t.tile.Anim.Progress += 1.0 / (60.0 * flipDuration)
		if t.tile.Anim.Progress >= 1.0 {
			// Persistance de la transformation, comme ent.SetTransformation(anim.EndTransform)
			// en jeu (board_renderer.go UpdateAnimations) : l'orientation se conserve
			// d'un flip à l'autre.
			t.tile.Transform = t.tile.Anim.EndTransform
			t.tile.Anim = nil
			t.tile.IsRevealed = !t.tile.IsRevealed
			t.onFlipCompleted()
		}
	}
}

// onFlipCompleted fait progresser la révélation des boutons après un flip
// complet de la tuile. Le déclenchement du callback n'a lieu qu'une seule fois
// (passage à titleRevealFlips), pour ne persister qu'un booléen minimal.
func (t *TitleScreen) onFlipCompleted() {
	if t.buttonsRevealed {
		return
	}
	if t.revealFlips < titleRevealFlips {
		t.revealFlips++
	}
	if t.revealFlips >= titleRevealFlips && !t.buttonsRevealed {
		t.buttonsRevealed = true
		if t.OnButtonsRevealed != nil {
			t.OnButtonsRevealed()
		}
	}
}

// SetButtonsRevealed restaure l'état persisté au démarrage. Quand true, les
// deux états sont assignés ENSEMBLE : revealFlips pour les clics et
// buttonsRevealed pour l'opacité — sans cela, les boutons seraient affichés
// à 1.0 mais non cliquables au 2e lancement.
func (t *TitleScreen) SetButtonsRevealed(v bool) {
	if v {
		t.revealFlips = titleRevealFlips
		t.buttonsRevealed = true
	}
}

// SetAssetsManager configure le gestionnaire d'assets (nécessaire pour les
// drapeaux de langue). Câblé par app.go.
func (t *TitleScreen) SetAssetsManager(m *assets.Manager) {
	t.assets = m
}

// titleRevealCurve calcule l'opacité pendant une animation de flip.
//
// Deux segments joués pendant l'animation (aucun saut à la fin) :
// montée rapide de base vers base+titleRevealMidGain sur [0 ; titleRevealMidAt],
// puis montée plus douce vers target (le base suivant) sur la fin.
//
// Exemple (1er flip) : 1% -> 11% à 75% du flip -> 25% à la fin, puis 25% stable.
func titleRevealCurve(base, target, progress float64) float64 {
	if progress <= titleRevealMidAt {
		return base + titleRevealMidGain*(progress/titleRevealMidAt)
	}
	mid := base + titleRevealMidGain
	rest := (progress - titleRevealMidAt) / (1.0 - titleRevealMidAt)
	return mid + (target-mid)*rest
}

// ButtonAlpha retourne l'opacité effective (0.0..1.0) des boutons.
//
// Base = revealFlips × 0.25 (plancher 1% au départ), cible = base suivant,
// courbe jouée entièrement pendant l'animation (cf. titleRevealCurve) :
// 1% -> 11% -> 25%, 25% -> 35% -> 50%, 50% -> 60% -> 75%, 75% -> 85% -> 100%.
func (t *TitleScreen) ButtonAlpha() float64 {
	if t.buttonsRevealed {
		return 1.0
	}

	base := float64(t.revealFlips) * titleRevealGain
	if base < titleRevealStart {
		base = titleRevealStart // Valeur de départ au 1er lancement : 1%
	}
	// Cible = base suivant : la courbe finit exactement sur la valeur que
	// ButtonAlpha() retournera après l'incrément de revealFlips.
	target := float64(t.revealFlips+1) * titleRevealGain
	if target > 1.0 {
		target = 1.0
	}

	alpha := base
	if t.tile != nil && t.tile.Anim != nil && t.tile.Anim.IsActive() {
		alpha = titleRevealCurve(base, target, t.tile.Anim.Progress)
	}
	if alpha > 1.0 {
		return 1.0 // Sécurité : la courbe (midGain 0.10 < gain 0.25) ne dépasse pas 1.0
	}
	return alpha
}

// buttonsInteractive indique si les boutons sont cliquables : seulement une
// fois le 4e flip TERMINÉ. Pendant la queue du 4e flip, l'opacité approche
// déjà 1.0 mais le clic reste ignoré jusqu'à la fin de l'animation.
func (t *TitleScreen) buttonsInteractive() bool {
	return t.revealFlips >= titleRevealFlips
}

// HandleClick gère le déclenchement du flip 3D du jeu lors d'un clic.
// Gère aussi le bouton drapeau de langue et la fenêtre de sélection.
func (t *TitleScreen) HandleClick(x, y int) bool {
	if ui.IsFullscreenButtonAt(x, y) {
		ui.ToggleFullscreen()
		return true
	}
	if t.tile == nil {
		return false
	}

	// Si la fenêtre de sélection de langue est ouverte, gérer les clics sur les drapeaux.
	if t.languageWindowOpen {
		if t.handleLanguageWindowClick(x, y) {
			return true
		}
		// Clic en dehors de la fenêtre : fermer.
		t.languageWindowOpen = false
		return true
	}

	// Clic sur le bouton drapeau de langue (seulement si les boutons sont interactifs).
	if t.buttonsInteractive() && t.languageButtonRect.Contains(x, y) {
		t.languageWindowOpen = true
		return true
	}

	if t.tile.rect.Contains(x, y) {
		if t.tile.Anim == nil {
			localX := x - t.tile.rect.X
			localY := y - t.tile.rect.Y
			dir := entity.CalculateFlipDirection(t.tile.rect.W, localX, localY)

			// TileState = état FINAL de la tuile (sémantique identique au plateau)
			// Actuellement révélée -> le flip la recache ; actuellement cachée -> le flip la révèle.
			tileState := entity.Revealed
			if t.tile.IsRevealed {
				tileState = entity.Hidden
			}

			// Transformation D4 persistante, comme World.FlipTile : la tuile
			// démarre depuis son orientation d'avant-clic (les miroirs étant
			// des involutions) et se termine sur la composition.
			applyTrans := dir.ToTransformation()
			endTrans := entity.Compose(t.tile.Transform, applyTrans)
			startTrans := entity.Compose(endTrans, applyTrans)

			t.tile.Anim = &FlipAnimation{
				EntityID:       "title_screen_tile",
				GridID:         "title_screen",
				Progress:       0.0,
				Speed:          1.0 / (60.0 * flipDuration), // Durée identique à flipDuration du plateau
				FlipDirection:  dir,
				TileState:      tileState,
				StartTransform: startTrans,
				EndTransform:   endTrans,
			}
		}
		return true
	}
	return false
}

// handleLanguageWindowClick détecte si un drapeau a été cliqué dans la fenêtre
// de sélection de langue, ou si le bouton de fermeture a été cliqué.
// Retourne true si un événement a été traité.
func (t *TitleScreen) handleLanguageWindowClick(x, y int) bool {
	langs := i18n.Default.AvailableLanguages()
	if len(langs) == 0 {
		return false
	}

	// Calculer la position de la fenêtre (même logique que drawLanguageWindow).
	const windowW = 260
	const windowH = 120
	windowX := t.width/2 - windowW/2
	windowY := t.height/2 - windowH/2

	// Vérifier que le clic est dans la fenêtre.
	if x < windowX || x > windowX+windowW || y < windowY || y > windowY+windowH {
		return false
	}

	// Bouton de fermeture (carré rouge en haut à droite).
	btnX, btnY, btnW, btnH := t.closeButtonRect(windowW, windowH)
	if x >= btnX && x <= btnX+btnW && y >= btnY && y <= btnY+btnH {
		t.languageWindowOpen = false
		return true
	}

	// Calculer la position de chaque drapeau.
	flagSize := 48
	flagSpacing := 20
	flagStartX := windowX + (windowW-(len(langs)*flagSize+(len(langs)-1)*flagSpacing))/2
	flagY := windowY + 55

	for i, lang := range langs {
		flagX := flagStartX + i*(flagSize+flagSpacing)
		if x >= flagX && x <= flagX+flagSize && y >= flagY && y <= flagY+flagSize {
			// Drapeau cliqué.
			if t.OnLanguageSelect != nil {
				t.OnLanguageSelect(lang)
			}
			t.languageWindowOpen = false
			return true
		}
	}
	return false
}

// IsLanguageButtonClicked vérifie si le bouton drapeau de langue a été cliqué.
// Le clic n'est accepté qu'une fois les boutons révélés (4e flip terminé).
func (t *TitleScreen) IsLanguageButtonClicked(x, y int) bool {
	return t.buttonsInteractive() && t.languageButtonRect.Contains(x, y)
}

// LanguageWindowOpen retourne l'état de la fenêtre de sélection de langue.
func (t *TitleScreen) LanguageWindowOpen() bool {
	return t.languageWindowOpen
}

// closeButtonRect retourne le rectangle du bouton de fermeture en haut à droite
// d'une fenêtre de largeur winW et hauteur winH, centrée sur l'écran titre.
func (t *TitleScreen) closeButtonRect(winW, winH int) (x, y, w, h int) {
	return t.width/2 - winW/2 + winW - 30,
		t.height/2 - winH/2 + 10,
		20, 20
}

// drawCloseButton dessine le bouton fermer en haut à droite d'une fenêtre (carré rouge avec X blanc).
func (t *TitleScreen) drawCloseButton(screen *ebiten.Image, winW, winH int) {
	btnX, btnY, btnW, btnH := t.closeButtonRect(winW, winH)
	vector.DrawFilledRect(screen, float32(btnX), float32(btnY), float32(btnW), float32(btnH), color.RGBA{150, 50, 50, 255}, true)
	mx, my := ebiten.CursorPosition()
	if mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH {
		vector.StrokeRect(screen, float32(btnX), float32(btnY), float32(btnW), float32(btnH), 2, ui.ButtonHoverStroke, true)
	}
	textutil.Draw(screen, i18n.T("btn.close"), btnX+6, btnY+15, color.White)
}

// Render dessine l'écran titre
func (t *TitleScreen) Render(screen *ebiten.Image, hasSaves bool, renderer *BoardRenderer) {
	// Fond noir
	screen.Fill(color.Black)

	// Titre du jeu
	title := i18n.T("menu.title")
	titleX := t.width/2 - textutil.MeasureWidth(title)/2
	textutil.Draw(screen, title, titleX, 150, color.RGBA{200, 180, 100, 255})

	// Sous-titre
	subtitle := i18n.T("menu.subtitle")
	subX := t.width/2 - textutil.MeasureWidth(subtitle)/2
	textutil.Draw(screen, subtitle, subX, 190, color.RGBA{150, 150, 255, 255})

	// Rendu de la tuile via le moteur 3D du plateau de jeu
	if renderer != nil && t.tile != nil {
		renderer.RenderTitleScreenTile(screen, float64(t.tile.rect.X), float64(t.tile.rect.Y), "title_screen_tile", t.tile.IsRevealed, t.tile.Transform, t.tile.FrontImage, t.tile.BackImage, t.tile.Anim, t.ShakeMotion())
	}

	// Bouton principal
	t.drawButton(screen)

	// Bouton Profil (si existant)
	if hasSaves {
		t.drawProfileButton(screen)
	}

	// Bouton Arcade
	t.drawArcadeButton(screen)

	// Bouton Tutoriel
	t.drawTutorialButton(screen)

	// Bouton drapeau de langue (seulement si les boutons sont interactifs).
	if t.buttonsInteractive() {
		t.drawLanguageButton(screen)
	}

	// Bouton plein écran F/W commun à tous les écrans.
	ui.DrawFullscreenButton(screen)

	// Instructions
	hint := i18n.T("menu.hint")
	hintX := t.width/2 - textutil.MeasureWidth(hint)/2
	textutil.Draw(screen, hint, hintX, 580, color.RGBA{100, 100, 100, 255})
}

// drawLanguageButton dessine le bouton drapeau de langue (taille = asset, pas de texte).
// L'opacité est constante (pas de clignotement lié à l'animation des boutons).
func (t *TitleScreen) drawLanguageButton(screen *ebiten.Image) {
	// Récupère le drapeau de la langue courante.
	lang := i18n.Default.GetLanguage()
	flagImg := t.assets.GetFlagImage(lang, t.languageButtonRect.W)
	if flagImg == nil {
		// Pas d'asset : dessine un carré vide.
		vector.FillRect(
			screen,
			float32(t.languageButtonRect.X),
			float32(t.languageButtonRect.Y),
			float32(t.languageButtonRect.W),
			float32(t.languageButtonRect.H),
			color.RGBA{100, 100, 100, 255},
			true,
		)
		return
	}

	// Dessine le drapeau centré dans le rectangle du bouton.
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(t.languageButtonRect.X), float64(t.languageButtonRect.Y))
	screen.DrawImage(flagImg, op)

	// Bordure du bouton (or au survol, comme tous les boutons du jeu).
	langStroke := color.RGBA{200, 180, 100, 255}
	if t.hoveredButtonKey() == "language" {
		langStroke = ui.ButtonHoverStroke
	}
	vector.StrokeRect(
		screen,
		float32(t.languageButtonRect.X),
		float32(t.languageButtonRect.Y),
		float32(t.languageButtonRect.W),
		float32(t.languageButtonRect.H),
		2,
		langStroke,
		true,
	)
}

// DrawLanguageWindow dessine la fenêtre modale de sélection de langue.
// Elle doit être appelée après tout le reste du rendu pour être au premier plan.
func (t *TitleScreen) DrawLanguageWindow(screen *ebiten.Image) {
	if !t.languageWindowOpen {
		return
	}
	t.drawLanguageWindow(screen)
}

// drawLanguageWindow dessine la fenêtre modale de sélection de langue.
func (t *TitleScreen) drawLanguageWindow(screen *ebiten.Image) {
	const windowW = 260
	const windowH = 120
	windowX := t.width/2 - windowW/2
	windowY := t.height/2 - windowH/2

	// Fond sombre de la fenêtre (charte graphique des autres fenêtres modales).
	vector.FillRect(
		screen,
		float32(windowX),
		float32(windowY),
		float32(windowW),
		float32(windowH),
		color.RGBA{20, 20, 20, 240},
		true,
	)

	// Bordure de la fenêtre.
	vector.StrokeRect(
		screen,
		float32(windowX),
		float32(windowY),
		float32(windowW),
		float32(windowH),
		2,
		color.RGBA{200, 180, 100, 255},
		true,
	)

	// Titre de la fenêtre à gauche avec marge (charte des autres fenêtres).
	title := i18n.T("language.title")
	textutil.Draw(screen, title, windowX+15, windowY+25, color.RGBA{255, 255, 255, 255})

	// Bouton de fermeture (carré rouge en haut à droite).
	t.drawCloseButton(screen, windowW, windowH)

	// Afficher les drapeaux des langues disponibles côte à côte (sans noms).
	langs := i18n.Default.AvailableLanguages()
	if len(langs) == 0 {
		return
	}

	flagSize := 48
	flagSpacing := 20
	flagStartX := windowX + (windowW-(len(langs)*flagSize+(len(langs)-1)*flagSpacing))/2
	flagY := windowY + 55

	for i, lang := range langs {
		flagX := flagStartX + i*(flagSize+flagSpacing)
		flagImg := t.assets.GetFlagImage(lang, flagSize)
		if flagImg == nil {
			continue
		}

		// Dessine le drapeau.
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(flagX), float64(flagY))
		screen.DrawImage(flagImg, op)
	}
}

// buttonAlphaByte convertit ButtonAlpha() (0.0..1.0) en composante alpha
// 0..255 pour les couleurs des boutons.
func (t *TitleScreen) buttonAlphaByte() uint8 {
	return uint8(t.ButtonAlpha()*255 + 0.5)
}

// strokeAlpha retourne l'opacité (0.0..1.0) des BORDURES des boutons.
//
// Même courbe que le fond (titleRevealCurve) mais sans plancher : la bordure
// part de 0%, monte jusqu'au gain du flip en cours (25/50/75%), puis RETOMBE
// À 0% en fin d'animation — sauf le 4e flip, qui la monte à 100% et la y
// maintient (révélation définitive, idem au 2e lancement).
func (t *TitleScreen) strokeAlpha() float64 {
	if t.buttonsRevealed {
		return 1.0
	}
	if t.tile == nil || t.tile.Anim == nil || !t.tile.Anim.IsActive() {
		return 0.0 // Au repos : bordure invisible (sauf après révélation)
	}
	// Cible = gain net du flip en cours, identique à celle du fond
	target := float64(t.revealFlips+1) * titleRevealGain
	if target > 1.0 {
		target = 1.0
	}
	return titleRevealCurve(0, target, t.tile.Anim.Progress)
}

// strokeAlphaByte convertit strokeAlpha() (0.0..1.0) en composante alpha
// 0..255 pour la bordure des boutons.
func (t *TitleScreen) strokeAlphaByte() uint8 {
	return uint8(t.strokeAlpha()*255 + 0.5)
}

// adventureColors, arcadeColors et profileColors retournent le fond, la
// bordure et le texte des trois boutons : fond/texte en fillA, bordure en
// strokeA (sa propre logique, cf. strokeAlpha).
//
// color.NRGBA (alpha DIRECT) et non color.RGBA : Ebitengine travaille en
// alpha prémultiplié et color.RGBA.RGBA() ne multiplie pas par l'alpha — le
// RGB resterait à pleine valeur quel que soit a (voir le test
// TestTitleScreenButtonColorsPremultiplied).
func adventureColors(fillA, strokeA uint8) (fill, stroke, text color.Color) {
	return color.NRGBA{R: 30, G: 50, B: 30, A: fillA},
		color.NRGBA{R: 100, G: 180, B: 100, A: strokeA},
		color.NRGBA{R: 255, G: 255, B: 255, A: fillA}
}

// arcadeColors retourne les couleurs du bouton ARCADE (teinte rougeâtre).
func arcadeColors(fillA, strokeA uint8) (fill, stroke, text color.Color) {
	return color.NRGBA{R: 50, G: 30, B: 30, A: fillA},
		color.NRGBA{R: 180, G: 100, B: 100, A: strokeA},
		color.NRGBA{R: 255, G: 255, B: 255, A: fillA}
}

// profileColors retourne les couleurs du bouton PROFILES (teinte bleutée).
func profileColors(fillA, strokeA uint8) (fill, stroke, text color.Color) {
	return color.NRGBA{R: 40, G: 40, B: 60, A: fillA},
		color.NRGBA{R: 100, G: 100, B: 180, A: strokeA},
		color.NRGBA{R: 255, G: 255, B: 255, A: fillA}
}

// hoverButtonColors surcharge les couleurs d'un bouton titre survolé avec la
// palette de survol or, en color.NRGBA (alpha direct) pour le fondu.
func hoverButtonColors(fillA, strokeA uint8) (fill, stroke, text color.Color) {
	return color.NRGBA{R: ui.ButtonHoverFill.R, G: ui.ButtonHoverFill.G, B: ui.ButtonHoverFill.B, A: fillA},
		color.NRGBA{R: ui.ButtonHoverStroke.R, G: ui.ButtonHoverStroke.G, B: ui.ButtonHoverStroke.B, A: strokeA},
		color.NRGBA{R: 255, G: 255, B: 255, A: fillA}
}

// hoveredButtonKey retourne la clé du bouton survolé sur l'écran titre.
func (t *TitleScreen) hoveredButtonKey() string {
	return t.ButtonAt(ebiten.CursorPosition())
}

// drawButton dessine le bouton principal
func (t *TitleScreen) drawButton(screen *ebiten.Image) {
	fillA := t.buttonAlphaByte()
	strokeA := t.strokeAlphaByte()
	if fillA == 0 && strokeA == 0 {
		return // Garde-fou : le plancher de 1% (titleRevealStart) rend cet état quasiment jamais atteint
	}

	fill, stroke, text := adventureColors(fillA, strokeA)
	if t.hoveredButtonKey() == "start" {
		fill, stroke, text = hoverButtonColors(fillA, strokeA)
	}

	// Fond du bouton
	vector.FillRect(
		screen,
		float32(t.buttonRect.X),
		float32(t.buttonRect.Y),
		float32(t.buttonRect.W),
		float32(t.buttonRect.H),
		fill,
		true,
	)

	// Bordure du bouton
	vector.StrokeRect(
		screen,
		float32(t.buttonRect.X),
		float32(t.buttonRect.Y),
		float32(t.buttonRect.W),
		float32(t.buttonRect.H),
		2,
		stroke,
		true,
	)

	// Texte du bouton
	btnText := t.ButtonText
	if btnText == "" {
		btnText = i18n.T("menu.adventure")
	}
	btnX := t.buttonRect.X + t.buttonRect.W/2 - textutil.MeasureWidth(btnText)/2
	btnY := t.buttonRect.Y + t.buttonRect.H/2 + 4
	textutil.Draw(screen, btnText, btnX, btnY, text)
}

// ButtonAt retourne la clé du bouton de l'écran titre sous le curseur.
// Aucun bouton (ni son infobulle) n'est actif pendant la fenêtre de langue.
func (t *TitleScreen) ButtonAt(x, y int) string {
	if !t.buttonsInteractive() || t.languageWindowOpen {
		return ""
	}
	switch {
	case t.IsStartButtonClicked(x, y):
		return "start"
	case t.IsArcadeButtonClicked(x, y):
		return "arcade"
	case t.IsProfileButtonClicked(x, y):
		return "profile"
	case t.IsTutorialButtonClicked(x, y):
		return "tutorial"
	case t.IsLanguageButtonClicked(x, y):
		return "language"
	case ui.IsFullscreenButtonAt(x, y):
		return "fullscreen"
	}
	return ""
}

// IsStartButtonClicked vérifie si le bouton démarrer a été cliqué.
// Le clic n'est accepté qu'une fois les boutons révélés (4e flip terminé).
func (t *TitleScreen) IsStartButtonClicked(x, y int) bool {
	return t.buttonsInteractive() && t.buttonRect.Contains(x, y)
}

// IsArcadeButtonClicked vérifie si le bouton Arcade a été cliqué.
// Le clic n'est accepté qu'une fois les boutons révélés (4e flip terminé).
func (t *TitleScreen) IsArcadeButtonClicked(x, y int) bool {
	return t.buttonsInteractive() && t.arcadeButtonRect.Contains(x, y)
}

// IsProfileButtonClicked vérifie si le bouton profil a été cliqué.
// Le clic n'est accepté qu'une fois les boutons révélés (4e flip terminé).
func (t *TitleScreen) IsProfileButtonClicked(x, y int) bool {
	return t.buttonsInteractive() && t.profileButtonRect.Contains(x, y)
}

// drawArcadeButton dessine le bouton Arcade
func (t *TitleScreen) drawArcadeButton(screen *ebiten.Image) {
	fillA := t.buttonAlphaByte()
	strokeA := t.strokeAlphaByte()
	if fillA == 0 && strokeA == 0 {
		return
	}

	fill, stroke, text := arcadeColors(fillA, strokeA)
	if t.hoveredButtonKey() == "arcade" {
		fill, stroke, text = hoverButtonColors(fillA, strokeA)
	}

	// Fond du bouton
	vector.FillRect(
		screen,
		float32(t.arcadeButtonRect.X),
		float32(t.arcadeButtonRect.Y),
		float32(t.arcadeButtonRect.W),
		float32(t.arcadeButtonRect.H),
		fill,
		true,
	)

	// Bordure du bouton
	vector.StrokeRect(
		screen,
		float32(t.arcadeButtonRect.X),
		float32(t.arcadeButtonRect.Y),
		float32(t.arcadeButtonRect.W),
		float32(t.arcadeButtonRect.H),
		2,
		stroke,
		true,
	)

	// Texte du bouton
	btnText := i18n.T("menu.arcade")
	btnX := t.arcadeButtonRect.X + t.arcadeButtonRect.W/2 - textutil.MeasureWidth(btnText)/2
	btnY := t.arcadeButtonRect.Y + t.arcadeButtonRect.H/2 + 4
	textutil.Draw(screen, btnText, btnX, btnY, text)
}

// drawProfileButton dessine le bouton de changement de profil
func (t *TitleScreen) drawProfileButton(screen *ebiten.Image) {
	fillA := t.buttonAlphaByte()
	strokeA := t.strokeAlphaByte()
	if fillA == 0 && strokeA == 0 {
		return
	}

	fill, stroke, text := profileColors(fillA, strokeA)
	if t.hoveredButtonKey() == "profile" {
		fill, stroke, text = hoverButtonColors(fillA, strokeA)
	}

	// Fond du bouton
	vector.FillRect(
		screen,
		float32(t.profileButtonRect.X),
		float32(t.profileButtonRect.Y),
		float32(t.profileButtonRect.W),
		float32(t.profileButtonRect.H),
		fill,
		true,
	)

	// Bordure du bouton
	vector.StrokeRect(
		screen,
		float32(t.profileButtonRect.X),
		float32(t.profileButtonRect.Y),
		float32(t.profileButtonRect.W),
		float32(t.profileButtonRect.H),
		2,
		stroke,
		true,
	)

	// Texte du bouton
	btnText := i18n.T("menu.profiles")
	btnX := t.profileButtonRect.X + t.profileButtonRect.W/2 - textutil.MeasureWidth(btnText)/2
	btnY := t.profileButtonRect.Y + t.profileButtonRect.H/2 + 4
	textutil.Draw(screen, btnText, btnX, btnY, text)
}

// IsTutorialButtonClicked vérifie si le bouton Tutoriel a été cliqué.
// Le clic n'est accepté qu'une fois les boutons révélés (4e flip terminé).
func (t *TitleScreen) IsTutorialButtonClicked(x, y int) bool {
	return t.buttonsInteractive() && t.tutorialButtonRect.Contains(x, y)
}

// drawTutorialButton dessine le bouton Tutoriel (teinte violette/neutre).
func (t *TitleScreen) drawTutorialButton(screen *ebiten.Image) {
	fillA := t.buttonAlphaByte()
	strokeA := t.strokeAlphaByte()
	if fillA == 0 && strokeA == 0 {
		return
	}

	// Teinte violette/neutre pour le Tutoriel, distincte d'Aventure/Arcade/Profils.
	fill, stroke, text := color.Color(color.NRGBA{R: 60, G: 40, B: 80, A: fillA}),
		color.Color(color.NRGBA{R: 180, G: 140, B: 220, A: strokeA}),
		color.Color(color.NRGBA{R: 255, G: 255, B: 255, A: fillA})
	if t.hoveredButtonKey() == "tutorial" {
		fill, stroke, text = hoverButtonColors(fillA, strokeA)
	}

	vector.FillRect(
		screen,
		float32(t.tutorialButtonRect.X),
		float32(t.tutorialButtonRect.Y),
		float32(t.tutorialButtonRect.W),
		float32(t.tutorialButtonRect.H),
		fill,
		true,
	)

	vector.StrokeRect(
		screen,
		float32(t.tutorialButtonRect.X),
		float32(t.tutorialButtonRect.Y),
		float32(t.tutorialButtonRect.W),
		float32(t.tutorialButtonRect.H),
		2,
		stroke,
		true,
	)

	btnText := i18n.T("menu.tutorial")
	btnX := t.tutorialButtonRect.X + t.tutorialButtonRect.W/2 - textutil.MeasureWidth(btnText)/2
	btnY := t.tutorialButtonRect.Y + t.tutorialButtonRect.H/2 + 4
	textutil.Draw(screen, btnText, btnX, btnY, text)
}

// Layout retourne la taille de l'écran titre
func (t *TitleScreen) Layout() (int, int) {
	return t.width, t.height
}

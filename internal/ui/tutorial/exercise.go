package tutorial

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// flipDuration est la durée d'un flip en secondes (identique au plateau de jeu).
	flipDuration = 0.75

	// Paramètres de l'animation de lunge (identiques à AnimationManager.StartAttack).
	attackLungeDuration  = 25.0 / 60.0
	attackLungeAmplitude = 15.0
	attackLungeThreshold = 0.2
)

// Exercise gère l'exercice central sur tuile unique : consigne aléatoire,
// bascule de tuile, validation de l'orientation demandée.
type Exercise struct {
	renderer       *renderer.BoardRenderer
	effectRenderer *renderer.EffectRenderer
	manager        *TutorialManager

	// Position centrale de la tuile sur l'écran
	centerX, centerY float64
	tileSize         float64

	// Images de la tuile
	frontImg  *ebiten.Image // face révélée (lumifly droit)
	noBackImg *ebiten.Image // revers niveau 1 sans dos (lumifly en miroir horizontal Scale(-1, 1))
	backImg   *ebiten.Image // dos distinct niveau 2+

	// Assets niveau 4 (zone de menace et zone d'impact)
	beamWhiteImg *ebiten.Image // intent_beam_white
	beamRedImg   *ebiten.Image // intent_beam

	// Animation de bascule en cours
	anim       *renderer.FlipAnimation
	animTimer  float64
	animActive bool

	// État de validation
	awaitingFlip           bool       // vrai quand le joueur doit cliquer pour choisir l'orientation
	tileRevealed           bool       // vrai quand la face avant (frontImg) est affichée
	pendingResult          Direction4 // orientation attendue après le flip joueur (-1 = aucun)
	pendingHideOrientation Direction4 // orientation résultante après le flip initial vers le dos

	tileTransform entity.Transformation

	// Messages de feedback
	feedbackMessage1 string // "Succès" / "Échec"
	feedbackMessage2 string // "Hit!" / "Missed!" (uniquement pendant une attaque active)
	feedbackTimer    float64
	feedbackColor    color.Color // couleur ligne 1
	hitMissColor     color.Color // couleur indépendante ligne 2 (rouge = Hit, vert = Missed)

	// Indications (couronne)
	crownLayout [indicatorSideCount]IndicatorRect

	// Bouton Retour en espace écran
	backBtn Rect

	// Boutons de sélection de niveau (côté droit)
	levelButtons []Rect

	// Callbacks vers l'application
	onBack        func()    // revenir à l'écran de sélection / menu
	onSelectLevel func(int) // sélectionner un niveau directement
}

// NewExercise crée un exercice central sur tuile unique.
func NewExercise(r *renderer.BoardRenderer, m *TutorialManager, assetsManager *assets.Manager) *Exercise {
	effRenderer, err := renderer.NewEffectRenderer()
	if err != nil {
		effRenderer = nil
	}

	e := &Exercise{
		renderer:       r,
		effectRenderer: effRenderer,
		manager:        m,
		centerX:        float64(ui.ScreenWidth / 2),
		centerY:        395.0,
		tileSize:       ui.FaceSize,
		frontImg:       makeTitleTileFace(assetsManager),
		noBackImg:      makeTitleTileNoBack(assetsManager),
		backImg:        makeTitleTileBack(assetsManager),
		beamWhiteImg:   resolveTrackSprite(assetsManager, "intent_beam_white", int(ui.FaceSize)),
		beamRedImg:     resolveTrackSprite(assetsManager, "intent_beam", int(ui.FaceSize)),
		feedbackColor:  color.RGBA{255, 220, 100, 255},
		hitMissColor:   color.RGBA{100, 255, 100, 255},
		pendingResult:  -1,
	}

	const btnW, btnH = 200.0, 44.0
	cx := float64(ui.ScreenWidth / 2)
	// Bouton Retour en bas de l'écran.
	e.backBtn = Rect{X: cx - btnW/2, Y: float64(ui.ScreenHeight) - 80, W: btnW, H: btnH}

	e.resetCrown()
	return e
}

// SetCallbacks configure le callback de retour vers l'application.
func (e *Exercise) SetCallbacks(onBack func()) {
	e.onBack = onBack
}

// SetSelectLevelCallback configure le callback de sélection directe de niveau.
func (e *Exercise) SetSelectLevelCallback(onSelectLevel func(int)) {
	e.onSelectLevel = onSelectLevel
}

// Reset réinitialise proprement l'état visuel et d'animation de l'exercice.
func (e *Exercise) Reset() {
	e.anim = nil
	e.animActive = false
	e.animTimer = 0
	e.awaitingFlip = false
	e.tileRevealed = false
	e.pendingResult = -1
	e.feedbackMessage1 = ""
	e.feedbackMessage2 = ""
	e.feedbackTimer = 0
	e.tileTransform = entity.TransIdentity
}

// resetCrown recalcule la couronne d'indications autour de la tuile.
func (e *Exercise) resetCrown() {
	e.crownLayout = CrownLayout(e.centerX, e.centerY, e.tileSize, crownGap)
}

// activeBackImg retourne l'image de dos adaptée au palier courant :
// sans dos au niveau 1 (lumifly en miroir horizontal), dos distinct au niveau 2+.
func (e *Exercise) activeBackImg() *ebiten.Image {
	if e.manager != nil && !e.manager.HasBack {
		return e.noBackImg
	}
	return e.backImg
}

// Start commence un nouveau tour.
// Niveau 1 : sans dos distinct, orientation de départ variée. Le joueur clique
// sur une indication (ou sur la tuile) pour obtenir l'orientation demandée.
// Niveau 2+ : la tuile bascule d'abord vers son dos distinct, puis le joueur
// clique pour révéler et obtenir l'orientation demandée.
func (e *Exercise) Start() {
	e.anim = nil
	e.animActive = false
	e.awaitingFlip = false
	e.feedbackMessage1 = ""
	e.feedbackMessage2 = ""
	e.feedbackTimer = 0
	e.pendingResult = -1

	if e.manager.Level >= 2 && e.manager.HasBack {
		e.tileTransform = orientationToTransform(e.manager.CurrentOrientation)

		candidates := make([]entity.FlipDirection, 0, 4)
		for i := 0; i < 4; i++ {
			fd := entity.FlipDirection(i)
			if ZoneResult(e.manager.CurrentOrientation, IndicatorSide(fd)) != e.manager.CurrentInstruction {
				candidates = append(candidates, fd)
			}
		}
		startDir := entity.FlipTop
		if len(candidates) > 0 {
			startDir = candidates[e.manager.rng.Intn(len(candidates))]
		}

		e.tileRevealed = true
		e.pendingHideOrientation = ZoneResult(e.manager.CurrentOrientation, IndicatorSide(startDir))
		e.manager.State = StateFlippingToHidden
		e.manager.ShowIndicators = false
		e.launchFlip(startDir, entity.Hidden)
	} else {
		// Niveau 1 : sans dos, orientation de départ variée.
		e.manager.CurrentOrientation = e.manager.variedStartOrientation(e.manager.CurrentInstruction)
		e.tileTransform = orientationToTransform(e.manager.CurrentOrientation)
		e.tileRevealed = false
		e.manager.State = StatePlayerTurn
		e.awaitingFlip = true
		e.manager.SyncIndicatorsForTurn()
		fmt.Printf("[TUTORIAL] Niveau %d - Nouveau tour, tuile prête à être retournée\n", e.manager.Level)
	}
}

// launchFlip lance une animation de bascule 3D vers l'état cible.
func (e *Exercise) launchFlip(flipDir entity.FlipDirection, targetState entity.TileState) {
	if e.animActive {
		return
	}

	applyTrans := flipDir.ToTransformation()
	endTrans := entity.Compose(e.currentTransform(), applyTrans)
	startTrans := entity.Compose(endTrans, applyTrans) // involution : retourne à l'état avant le flip

	e.anim = &renderer.FlipAnimation{
		GridID:         "tutorial",
		Position:       entity.Position{X: 0, Y: 0},
		FlipDirection:  flipDir,
		StartTransform: startTrans,
		EndTransform:   endTrans,
		Progress:       0,
		Speed:          1.0 / (60.0 * flipDuration),
		EntityID:       "tutorial_tile",
		TileState:      targetState,
	}
	e.animActive = true
}

// currentTransform retourne la transformation D4 courante de la tuile.
func (e *Exercise) currentTransform() entity.Transformation {
	if e.animActive && e.anim != nil {
		return e.anim.EndTransform
	}
	return e.tileTransform
}

// Update fait progresser l'animation, le survol, les effets et les timers de feedback.
func (e *Exercise) Update(dt float64) {
	prevState := e.manager.State
	prevIsAttacking := e.manager.IsAttacking
	e.manager.Update(dt)
	e.animTimer += dt

	if e.effectRenderer != nil {
		e.effectRenderer.Update()
	}

	// Survol 3D sur la tuile centrale
	if e.renderer != nil {
		mx, my := ebiten.CursorPosition()
		activeMap := make(map[string]bool)
		tileRect := e.tileRect()
		if e.manager.State == StatePlayerTurn && tileRect.Contains(mx, my) {
			activeMap["tutorial_tile"] = true
			dir := entity.CalculateFlipDirection(int(e.tileSize), mx-int(tileRect.X), my-int(tileRect.Y))
			e.renderer.NotifyHover("tutorial_tile", dir)
		}
		e.renderer.DecayHoverStates(activeMap)
	}

	if e.animActive && e.anim != nil {
		e.anim.Progress += e.anim.Speed * dt * 60
		if e.anim.Progress >= 1.0 {
			e.anim.Progress = 1.0
			e.animActive = false
			e.onFlipEnded()
		}
	}

	if e.feedbackTimer > 0 {
		e.feedbackTimer -= dt
		if e.feedbackTimer <= 0 {
			e.feedbackTimer = 0
			e.feedbackMessage1 = ""
			e.feedbackMessage2 = ""
		}
	}

	// Synchroniser feedbackMessage2 uniquement pendant une attaque active
	if e.manager.HasActiveAttackLevel() && e.manager.IsAttacking {
		e.setAttackFeedbackFromManager()
	} else {
		e.feedbackMessage2 = ""
	}

	// Transition unique vers le tour suivant : fin du feedback (succès/erreur)
	// ou fin de l'attaque directionnelle (25 ticks). Un seul appel à Start()
	// même quand les deux conditions se produisent sur la même frame.
	if (prevState == StateSuccess && e.manager.State != StateSuccess) ||
		(prevState == StateError && e.manager.State != StateError) ||
		(prevIsAttacking && !e.manager.IsAttacking) {
		e.Start()
	}
}

// onFlipEnded est appelé quand une animation de flip se termine.
func (e *Exercise) onFlipEnded() {
	// Flip déclenché par le joueur : on applique la nouvelle orientation et on valide.
	if e.pendingResult >= 0 {
		result := e.pendingResult
		e.pendingResult = -1
		if e.anim != nil {
			e.tileRevealed = (e.anim.TileState & entity.Revealed) != 0
			e.tileTransform = e.anim.EndTransform
		}
		e.manager.CurrentOrientation = result

		if result == e.manager.CurrentInstruction {
			e.onValidatedSuccess()
		} else {
			e.onValidatedError(result)
		}
		return
	}

	switch e.manager.State {
	case StateFlippingToHidden:
		// La tuile vient de se cacher : on met à jour l'orientation résultante et
		// on réaffiche les indications uniquement si les règles du niveau l'autorisent.
		e.tileRevealed = false
		if e.anim != nil {
			e.tileTransform = e.anim.EndTransform
		}
		e.manager.CurrentOrientation = e.pendingHideOrientation
		e.manager.State = StatePlayerTurn
		e.awaitingFlip = true
		e.manager.SyncIndicatorsForTurn()

	case StatePlayerTurn, StateSuccess, StateError:
		e.awaitingFlip = false
	}
}

func (e *Exercise) setAttackFeedbackFromManager() {
	if e.manager == nil || !e.manager.IsAttacking {
		e.feedbackMessage2 = ""
		return
	}
	if e.manager.HitPlayer {
		e.feedbackMessage2 = i18n.T("tutorial.msg.hit")
		e.hitMissColor = color.RGBA{255, 80, 80, 255} // rouge
	} else {
		e.feedbackMessage2 = i18n.T("tutorial.msg.miss")
		e.hitMissColor = color.RGBA{100, 255, 100, 255} // vert
	}
}

func (e *Exercise) onValidatedSuccess() {
	e.awaitingFlip = false
	e.feedbackMessage1 = i18n.T("tutorial.msg.success")
	e.feedbackColor = color.RGBA{100, 255, 100, 255}
	// Ne remplir feedbackMessage2 que si l'attaque est déjà active
	if e.manager.IsAttacking {
		e.setAttackFeedbackFromManager()
	}
	e.feedbackTimer = feedbackDuration

	fmt.Printf("[TUTORIAL] Niveau %d - Orientation validée (cible: %s)\n", e.manager.Level, e.manager.InstructionLabel())
	e.manager.RegisterSuccess()
}

func (e *Exercise) onValidatedError(result Direction4) {
	e.awaitingFlip = false
	e.manager.State = StateError
	e.manager.CurrentOrientation = result

	e.feedbackMessage1 = i18n.T("tutorial.msg.error")
	e.feedbackColor = color.RGBA{255, 80, 80, 255}
	if e.manager.IsAttacking {
		e.setAttackFeedbackFromManager()
	}
	e.feedbackTimer = feedbackDuration

	fmt.Printf("[TUTORIAL] Niveau %d - Erreur : orientation obtenue %s, cible %s\n", e.manager.Level, Direction4Name(result), e.manager.InstructionLabel())
	e.manager.RegisterError()
}

// HandleClick traite un clic sur la tuile, le bouton Retour ou un bouton de
// sélection de niveau. Les flèches de la couronne sont informatives : le flip
// se choisit en cliquant sur la tuile, comme sur le plateau de jeu.
func (e *Exercise) HandleClick(mx, my int) bool {
	if ui.IsFullscreenButtonAt(mx, my) {
		ui.ToggleFullscreen()
		return true
	}
	// Clic sur le bouton Retour (revenir à l'écran de sélection / menu).
	if e.backBtn.Contains(mx, my) {
		if e.manager.IsAttacking {
			e.manager.EndAttack()
		}
		e.Reset()
		e.manager.Reset()
		if e.onBack != nil {
			e.onBack()
		}
		return true
	}

	// Clic sur un bouton de sélection de niveau (côté droit)
	for i, btn := range e.levelButtons {
		if btn.Contains(mx, my) {
			level := i + 1
			if e.manager.IsLevelUnlocked(level) {
				if e.onSelectLevel != nil {
					e.onSelectLevel(level)
				}
				return true
			}
		}
	}

	if e.manager.State != StatePlayerTurn || !e.awaitingFlip || e.animActive {
		return false
	}

	// Clic sur la tuile elle-même uniquement (aligné sur le gameplay du plateau).
	tileRect := e.tileRect()
	if tileRect.Contains(mx, my) {
		localX := mx - int(tileRect.X)
		localY := my - int(tileRect.Y)
		flipDir := entity.CalculateFlipDirection(int(e.tileSize), localX, localY)

		e.manager.SetAnchor(flipDirectionToBorderPosition(flipDir))
		fmt.Printf("[TUTORIAL] Niveau %d - Clic tuile : ancrage %s, flip %s\n", e.manager.Level, e.manager.Anchor, flipDir)

		side := FlipToSide(e.crownLayout, flipDir)
		if side >= indicatorSideCount {
			return true
		}

		e.triggerPlayerFlip(side)
		return true
	}

	return false
}

// triggerPlayerFlip masque immédiatement les indications et lance l'animation de flip.
// L'ancre du joueur est définie dans HandleClick à partir du côté de la tuile cliqué.
func (e *Exercise) triggerPlayerFlip(side IndicatorSide) {
	flip := ZoneFlip(e.manager.CurrentOrientation, side)
	result := ZoneResult(e.manager.CurrentOrientation, side)

	e.pendingResult = result
	e.awaitingFlip = false
	e.manager.ShowIndicators = false // masquer immédiatement pendant l'animation
	fmt.Printf("[TUTORIAL] Niveau %d - Clic indication %d : flip %s, résultat %s\n", e.manager.Level, side, flip, Direction4Name(result))

	targetState := entity.Revealed
	if e.tileRevealed {
		targetState = entity.Hidden
	}
	e.launchFlip(flip, targetState)
}

// flipDirectionToBorderPosition mappe une direction de flip vers l'ancrage du joueur
// (identique à flipToPlayerState dans usecase/commands.go).
func flipDirectionToBorderPosition(f entity.FlipDirection) player.BorderPosition {
	switch f {
	case entity.FlipTop:
		return player.BorderTop
	case entity.FlipTopRight:
		return player.BorderTopRight
	case entity.FlipRight:
		return player.BorderRight
	case entity.FlipBottomRight:
		return player.BorderBottomRight
	case entity.FlipBottom:
		return player.BorderBottom
	case entity.FlipBottomLeft:
		return player.BorderBottomLeft
	case entity.FlipLeft:
		return player.BorderLeft
	case entity.FlipTopLeft:
		return player.BorderTopLeft
	default:
		return player.BorderTop
	}
}

// tileRect retourne le rectangle de la tuile centrale.
func (e *Exercise) tileRect() Rect {
	return Rect{
		X: e.centerX - e.tileSize/2,
		Y: e.centerY - e.tileSize/2,
		W: e.tileSize,
		H: e.tileSize,
	}
}

// Render dessine l'exercice : fond, zone de menace / impact (niveau 4),
// tuile centrale (avec lunge d'attaque), couronne, shaders (Bulle, Flou),
// en-têtes, consigne, feedback et bouton Retour.
func (e *Exercise) Render(screen *ebiten.Image, assetsManager *assets.Manager) {
	screen.Fill(color.Black)

	// Zone de menace (niveaux avec attaque : cases menacées + marqueurs blancs)
	if e.manager.HasActiveAttackLevel() && !e.animActive && (e.tileRevealed || e.manager.IsAttacking) {
		e.renderAttackThreatZones(screen)
	}

	// Décalage de lunge pendant l'animation d'attaque du niveau 4
	lungeX, lungeY := e.attackLungeOffset()

	// Tuile centrale (révélée ou cachée, avec animation de flip si en cours)
	if e.renderer != nil {
		e.renderer.RenderTitleScreenTile(
			screen,
			e.centerX-e.tileSize/2+lungeX, e.centerY-e.tileSize/2+lungeY,
			"tutorial_tile",
			e.tileRevealed,
			e.currentTransform(),
			e.frontImg,
			e.activeBackImg(),
			e.anim,
		)
	}

	// Zone d'impact rouge au-dessus de la tuile pendant l'attaque
	if e.manager.HasActiveAttackLevel() && e.manager.IsAttacking {
		e.renderAttackImpactZone(screen)
	}

	// Couronne d'indications (masquée pendant le flip, textes recalculés et toujours droits)
	showCrown := e.manager.ShowIndicators && !e.animActive
	CrownRender(e.centerX, e.centerY, e.tileSize, screen, assetsManager,
		showCrown, e.manager.CurrentOrientation, e.crownLayout)

	// Effets shaders (Bulle, Flou) appliqués avant l'UI texte/boutons
	e.renderShaderEffects(screen)

	// En-têtes, niveau, effets actifs et consigne (espace écran, toujours droits)
	e.renderLevelIndicator(screen)

	// Message de feedback (réussite / erreur) — affiché hors couronne
	e.renderFeedback(screen)

	// Bouton Retour (en espace écran)
	e.renderBackButton(screen)

	// Boutons de sélection de niveau (côté droit)
	e.renderLevelButtons(screen)

	// Bouton plein écran F/W commun à tous les écrans.
	ui.DrawFullscreenButton(screen)
}

// resolveTrackSprite récupère un sprite de trace depuis le gestionnaire d'assets
// (ou le génère en repli si absent).
func resolveTrackSprite(assetsManager *assets.Manager, kind string, size int) *ebiten.Image {
	if assetsManager != nil {
		if img := assetsManager.GetImage(kind); img != nil {
			return img
		}
	}
	return assets.GenerateTrackAsset(kind, size)
}

// direction8GridVector retourne le vecteur grille (-1/0/1) pour un index 0..7.
func direction8GridVector(d8 int) (int, int) {
	switch ((d8 % 8) + 8) % 8 {
	case 0: // N
		return 0, -1
	case 1: // NE
		return 1, -1
	case 2: // E
		return 1, 0
	case 3: // SE
		return 1, 1
	case 4: // S
		return 0, 1
	case 5: // SW
		return -1, 1
	case 6: // W
		return -1, 0
	case 7: // NW
		return -1, -1
	}
	return 0, -1
}

func smoothstep01(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

// attackLungeOffset calcule le décalage visuel (lunge) de l'animation d'attaque
// (identique à AnimationManager.Update : 20% aller brusque, 80% retour lissé).
// Si le joueur est touché, le lunge va vers son ancrage ; sinon, dans la
// direction d'orientation de la tuile.
func (e *Exercise) attackLungeOffset() (float64, float64) {
	if e.manager == nil || !e.manager.HasActiveAttackLevel() || !e.manager.IsAttacking {
		return 0, 0
	}
	t := float64(e.manager.AttackTick) / 25.0
	if t < 0 || t >= 1.0 {
		return 0, 0
	}

	var amp float64
	if t < attackLungeThreshold {
		amp = (t / attackLungeThreshold) * attackLungeAmplitude
	} else {
		it := (t - attackLungeThreshold) / (1.0 - attackLungeThreshold)
		amp = (1.0 - smoothstep01(it)) * attackLungeAmplitude
	}

	var vx, vy int
	if e.manager.HitPlayer {
		// Lunge vers l'ancre du joueur
		vx, vy = direction8GridVector(AnchorToDirection8(e.manager.Anchor))
	} else {
		// Lunge dans la direction d'orientation de la tuile
		vx, vy = direction8GridVector(direction4To8(e.manager.CurrentOrientation))
	}
	return float64(vx) * amp, float64(vy) * amp
}

// attackThreatDirections retourne les directions du cône de menace qui doivent
// afficher un intent_beam_white. Quand l'attaque touche le joueur, la direction
// de l'impact est retirée : le intent_beam rouge la remplace au bord de la tuile
// (comme dans le jeu principal). Une attaque manquée garde les 3 marqueurs blancs.
func (e *Exercise) attackThreatDirections() []int {
	d8 := direction4To8(e.manager.CurrentOrientation)
	cone := [3]int{d8, (d8 + 1) % 8, (d8 + 7) % 8}

	hitDir := -1
	if e.manager.HitPlayer && e.manager.AnchorSet {
		hitDir = AnchorToDirection8(e.manager.Anchor)
	}

	dirs := make([]int, 0, 3)
	for _, dirIdx := range cone {
		if dirIdx == hitDir {
			continue
		}
		dirs = append(dirs, dirIdx)
	}
	return dirs
}

// renderAttackThreatZones dessine la zone de menace du Lumifly (avant,
// avant-droite, avant-gauche) avec l'asset intent_beam_white.
func (e *Exercise) renderAttackThreatZones(screen *ebiten.Image) {
	// Espacement calqué sur une grille 4x4 du plateau principal : le marker
	// est au milieu entre la tuile et la case menacée virtuelle, soit ~17 px
	// au-delà du bord de la tuile (au lieu de 9 px auparavant).
	spacing := (ui.BoardW - 4*ui.TileSize) / 5
	step := e.tileSize + spacing

	beamAlpha := float32(0.6)
	if e.manager.IsAttacking {
		beamAlpha = 0.4 // zones de menace plus discrètes pendant l'attaque
	}

	for _, dirIdx := range e.attackThreatDirections() {
		vx, vy := direction8GridVector(dirIdx)
		fvX, fvY := float64(vx), float64(vy)

		// Rayon blanc de menace (intent_beam_white) entre la tuile et la case menacée
		if e.beamWhiteImg != nil {
			bw, bh := e.beamWhiteImg.Bounds().Dx(), e.beamWhiteImg.Bounds().Dy()
			if bw > 0 && bh > 0 {
				midX := e.centerX + fvX*step*0.5
				midY := e.centerY + fvY*step*0.5
				angle := math.Atan2(fvY, fvX)

				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(-float64(bw)/2, -float64(bh)/2)
				op.GeoM.Rotate(angle)
				op.GeoM.Translate(midX, midY)
				op.ColorScale.ScaleAlpha(beamAlpha)
				screen.DrawImage(e.beamWhiteImg, op)
			}
		}
	}
}

// renderAttackImpactZone dessine l'asset de zone d'impact rouge (touché) au
// bord extérieur de la tuile dans la direction de l'ancrage du joueur. Ne
// s'affiche que si le joueur est touché.
func (e *Exercise) renderAttackImpactZone(screen *ebiten.Image) {
	if e.manager.IsAttacking == false || !e.manager.HitPlayer {
		return
	}

	// Détermine la direction de l'impact : vers l'ancrage du joueur si défini,
	// sinon vers la direction d'orientation de la tuile.
	var vx, vy int
	if e.manager.AnchorSet {
		vx, vy = direction8GridVector(AnchorToDirection8(e.manager.Anchor))
	} else {
		vx, vy = direction8GridVector(direction4To8(e.manager.CurrentOrientation))
	}
	fvX, fvY := float64(vx), float64(vy)

	edgeX := e.centerX + fvX*(e.tileSize/2)
	edgeY := e.centerY + fvY*(e.tileSize/2)
	angle := math.Atan2(fvY, fvX)

	// Impact rouge si le joueur est touché
	img := e.beamRedImg
	if img == nil {
		return
	}
	rw, rh := img.Bounds().Dx(), img.Bounds().Dy()
	if rw <= 0 || rh <= 0 {
		return
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(rw)/2, -float64(rh)/2)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(edgeX, edgeY)
	screen.DrawImage(img, op)
}

// renderShaderEffects applique Bulle et Flou via EffectRenderer (ou repli vectoriel).
func (e *Exercise) renderShaderEffects(screen *ebiten.Image) {
	useBubble := e.manager.HasEffect(EffectBubble)
	useBlur := e.manager.HasEffect(EffectBlur)
	useInvert := e.manager.HasEffect(EffectInvert)

	if !useBubble && !useBlur && !useInvert {
		return
	}

	if e.effectRenderer != nil {
		sw := float32(screen.Bounds().Dx())
		sh := float32(screen.Bounds().Dy())
		mx, my := ebiten.CursorPosition()
		if mx == 0 && my == 0 {
			mx, my = int(e.centerX), int(e.centerY)
		}
		params := renderer.GlobalEffectParams{
			SanityRatio: 0.40,
			UseBubble:   useBubble,
			UseBlur:     useBlur,
			UseInvert:   useInvert,
			MousePos:    []float32{float32(mx) / sw, float32(my) / sh},
			ScreenSize:  []float32{sw, sh},
		}
		e.effectRenderer.ProcessCreatureAttackEffects(screen, params)
		return
	}

	// Repli visuel si aucun shader n'est disponible
	cx, cy := float32(e.centerX), float32(e.centerY)
	if useBubble {
		for i := 0; i < 3; i++ {
			r := float32(e.tileSize/2 + 12 + float64(i)*18)
			vector.StrokeCircle(screen, cx, cy, r, 2, color.RGBA{100, 200, 255, uint8(80 - i*20)}, true)
		}
	}
	if useBlur {
		vector.StrokeCircle(screen, cx, cy, float32(e.tileSize/2+40), 3, color.RGBA{200, 200, 200, 60}, true)
	}
	if useInvert {
		// Repli sans shader : halo inversé autour de la tuile.
		vector.StrokeCircle(screen, cx, cy, float32(e.tileSize/2+26), 8, color.RGBA{255, 180, 255, 70}, true)
	}
}

// renderLevelIndicator affiche les en-têtes, le niveau et la consigne en espace écran.
func (e *Exercise) renderLevelIndicator(screen *ebiten.Image) {
	// En-tête principal : "Tutoriel"
	title := i18n.T("tutorial.title")
	tx := float64(ui.ScreenWidth)/2 - float64(textutil.MeasureWidth(title))/2
	textutil.Draw(screen, title, int(tx), 35, color.RGBA{200, 180, 100, 255})

	// Sous-titre : "Retournement et orientation"
	sub := i18n.T("tutorial.subtitle")
	sx := float64(ui.ScreenWidth)/2 - float64(textutil.MeasureWidth(sub))/2
	textutil.Draw(screen, sub, int(sx), 62, color.RGBA{150, 150, 255, 255})

	// Indicateur de niveau (ex: "Niveau 1" / "Level 1") + effets actifs éventuels
	levelLabel := fmt.Sprintf(i18n.T("tutorial.level"), e.manager.Level)
	if len(e.manager.ActiveEffects) > 0 {
		effNames := make([]string, 0, len(e.manager.ActiveEffects))
		for _, eff := range e.manager.ActiveEffects {
			if lbl := EffectLabel(eff); lbl != "" {
				effNames = append(effNames, lbl)
			}
		}
		if len(effNames) > 0 {
			levelLabel = fmt.Sprintf("%s (%s)", levelLabel, strings.Join(effNames, " + "))
		}
	}
	if e.manager.HasActiveAttackLevel() {
		levelLabel = fmt.Sprintf("%s (%s)", levelLabel, i18n.T("tutorial.level.attack"))
	}
	lx := float64(ui.ScreenWidth)/2 - float64(textutil.MeasureWidth(levelLabel))/2
	textutil.Draw(screen, levelLabel, int(lx), 89, color.RGBA{200, 180, 100, 255})

	// Consigne complète hors couronne : "Retourne la tuile pour que l'orientation soit <texte>."
	instr := fmt.Sprintf(i18n.T("tutorial.instruction.flip_to"), e.manager.InstructionLabel())
	if e.manager.HasActiveAttackLevel() {
		instr += "  (" + i18n.T("tutorial.instruction.dont_touch") + ")"
	}
	ix := float64(ui.ScreenWidth)/2 - float64(textutil.MeasureWidth(instr))/2
	textutil.Draw(screen, instr, int(ix), 122, color.RGBA{230, 230, 255, 255})
}

// renderFeedback affiche le message de réussite / erreur en espace écran, hors couronne.
// Affiche deux lignes : message1 (Succès/Échec) et message2 (Hit!/Missed! au niveau 4).
func (e *Exercise) renderFeedback(screen *ebiten.Image) {
	msg1 := e.feedbackMessage1
	msg2 := e.feedbackMessage2

	if msg1 == "" && msg2 == "" {
		return
	}

	// Afficher les deux lignes l'une au-dessus de l'autre
	y1 := 140.0 // message1 plus haut
	y2 := 164.0 // message2 plus bas

	if msg1 != "" {
		tw1 := textutil.MeasureWidth(msg1)
		x1 := float64(ui.ScreenWidth)/2 - float64(tw1)/2

		// Fond sombre derrière le texte
		vector.DrawFilledRect(screen, float32(x1-12), float32(y1-14), float32(float64(tw1)+24), 26,
			color.RGBA{0, 0, 0, 200}, true)

		textutil.Draw(screen, msg1, int(x1), int(y1+4), e.feedbackColor)
	}

	if msg2 != "" {
		tw2 := textutil.MeasureWidth(msg2)
		x2 := float64(ui.ScreenWidth)/2 - float64(tw2)/2

		// Fond sombre derrière le texte
		vector.DrawFilledRect(screen, float32(x2-12), float32(y2-14), float32(float64(tw2)+24), 26,
			color.RGBA{0, 0, 0, 200}, true)

		textutil.Draw(screen, msg2, int(x2), int(y2+4), e.hitMissColor)
	}
}

// renderBackButton dessine le bouton "Retour".
func (e *Exercise) renderBackButton(screen *ebiten.Image) {
	label := i18n.T("tutorial.back_to_menu")
	cx, cy := ebiten.CursorPosition()
	fill, stroke := color.RGBA{80, 60, 80, 255}, color.RGBA{180, 140, 220, 255}
	if e.backBtn.Contains(cx, cy) {
		fill, stroke = ui.ButtonHoverFill, ui.ButtonHoverStroke
	}
	e.drawScreenButton(screen, e.backBtn, label, fill, stroke)
}

// renderLevelButtons dessine les boutons de sélection de niveau sur le côté droit.
func (e *Exercise) renderLevelButtons(screen *ebiten.Image) {
	maxLevel := e.manager.MaxUnlockedLevel
	if maxLevel < 1 {
		return
	}

	const btnW, btnH = 100.0, 40.0
	const btnGap = 10.0
	startX := float64(ui.ScreenWidth) - btnW - 20
	startY := 120.0

	e.levelButtons = e.levelButtons[:0]

	for level := 1; level <= maxLevel; level++ {
		btn := Rect{
			X: startX,
			Y: startY + float64(level-1)*(btnH+btnGap),
			W: btnW,
			H: btnH,
		}
		e.levelButtons = append(e.levelButtons, btn)

		// Style : mis en évidence si c'est le niveau courant, palette or au survol
		cx, cy := ebiten.CursorPosition()
		hovered := btn.Contains(cx, cy)
		selected := level == e.manager.Level
		fill := color.RGBA{40, 40, 60, 255}
		stroke := color.RGBA{100, 100, 180, 255}
		textC := color.RGBA{255, 255, 255, 255}

		if selected {
			fill = color.RGBA{60, 120, 60, 255}
			stroke = color.RGBA{100, 255, 100, 255}
		}
		if hovered {
			fill, stroke = ui.ButtonHoverFill, ui.ButtonHoverStroke
		}

		label := fmt.Sprintf("N%d", level)
		vector.DrawFilledRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), fill, true)
		vector.StrokeRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), 2, stroke, true)

		lx := btn.X + btn.W/2 - float64(textutil.MeasureWidth(label))/2
		ly := btn.Y + btn.H/2 + 6
		textutil.Draw(screen, label, int(lx), int(ly), textC)
	}
}

// drawScreenButton dessine un bouton en espace écran avec fond, bordure et texte.
func (e *Exercise) drawScreenButton(screen *ebiten.Image, r Rect, label string, fill, stroke color.Color) {
	vector.DrawFilledRect(screen, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), fill, true)
	vector.StrokeRect(screen, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), 2, stroke, true)

	lx := r.X + r.W/2 - float64(textutil.MeasureWidth(label))/2
	ly := r.Y + r.H/2 + 6
	textutil.Draw(screen, label, int(lx), int(ly), color.White)
}

// drawScaledBase dessine un fond de tuile redimensionné exactement à size x size.
func drawScaledBase(dst *ebiten.Image, base *ebiten.Image, size int, fallback color.Color) {
	if base == nil {
		dst.Fill(fallback)
		return
	}
	bw, bh := base.Bounds().Dx(), base.Bounds().Dy()
	op := &ebiten.DrawImageOptions{}
	if bw > 0 && bh > 0 {
		op.GeoM.Scale(float64(size)/float64(bw), float64(size)/float64(bh))
	}
	dst.DrawImage(base, op)
}

// drawLumiflyCentered dessine l'asset lumifly (orienté vers le haut par défaut)
// centré sur son propre centre puis placé au centre de la tuile, avec option
// de miroir horizontal (Scale(-1, 1)) sans carré de fond ni décalage.
func drawLumiflyCentered(dst *ebiten.Image, assetsManager *assets.Manager, size int, mirrorH bool) {
	if assetsManager == nil {
		return
	}
	icon := assetsManager.GetCreatureSilhouette("lumifly")
	if icon == nil {
		icon = assetsManager.GetCreatureIcon("lumifly")
	}
	if icon == nil {
		return
	}

	iw, ih := icon.Bounds().Dx(), icon.Bounds().Dy()
	if iw <= 0 || ih <= 0 {
		return
	}

	op := &ebiten.DrawImageOptions{}
	// 1) Centrer l'icône sur son propre centre.
	op.GeoM.Translate(-float64(iw)/2, -float64(ih)/2)
	// 2) Miroir horizontal éventuel : conserve le haut vers le haut, inverse gauche/droite.
	if mirrorH {
		op.GeoM.Scale(-1, 1)
	}
	// 3) Mise à l'échelle pour s'adapter proprement à la tuile.
	scale := (float64(size) * 0.72) / float64(iw)
	op.GeoM.Scale(scale, scale)
	// 4) Positionnement au centre de la tuile.
	op.GeoM.Translate(float64(size)/2, float64(size)/2)

	dst.DrawImage(icon, op)
}

// makeTitleTileFace génère la face révélée de la tuile tutoriel (fond révélé +
// lumifly droit centré + reflet spéculaire).
func makeTitleTileFace(assetsManager *assets.Manager) *ebiten.Image {
	size := int(ui.FaceSize)
	img := ebiten.NewImage(size, size)

	var base *ebiten.Image
	if assetsManager != nil {
		base = assetsManager.GetTileImage("revealed", "default")
	}
	drawScaledBase(img, base, size, color.RGBA{60, 60, 80, 255})
	drawLumiflyCentered(img, assetsManager, size, false)
	drawTitleGlare(img)

	return img
}

// makeTitleTileNoBack génère le revers du niveau 1 (sans dos distinct) : même
// fond révélé, lumifly avec miroir horizontal et reflet symétrique sur la face opposée.
func makeTitleTileNoBack(assetsManager *assets.Manager) *ebiten.Image {
	size := int(ui.FaceSize)
	img := ebiten.NewImage(size, size)

	var base *ebiten.Image
	if assetsManager != nil {
		base = assetsManager.GetTileImage("revealed", "default")
	}
	drawScaledBase(img, base, size, color.RGBA{60, 60, 80, 255})
	drawLumiflyCentered(img, assetsManager, size, true)
	drawTitleGlare(img)

	return img
}

// drawTitleGlare dessine le reflet spéculaire (angle droit) sur une texture.
// Si mirrorH est vrai, il est placé symétriquement du côté opposé (coin supérieur droit).
func drawTitleGlare(img *ebiten.Image) {
	anchor := float32(10)
	length := float32(20)
	glareColor := color.RGBA{255, 255, 255, 120}

	vector.StrokeLine(img, anchor, anchor, anchor+length, anchor, 2, glareColor, true)
	vector.StrokeLine(img, anchor, anchor, anchor, anchor+length, 2, glareColor, true)
}

// makeTitleTileBack génère le dos distinct utilisé à partir du niveau 2.
func makeTitleTileBack(assetsManager *assets.Manager) *ebiten.Image {
	size := int(ui.FaceSize)
	img := ebiten.NewImage(size, size)

	var base *ebiten.Image
	if assetsManager != nil {
		base = assetsManager.GetTileImage("hidden", "default")
	}
	drawScaledBase(img, base, size, color.RGBA{40, 40, 60, 255})

	return img
}

// orientationToTransform convertit une Direction4 cardinale en rotation D4 de base.
func orientationToTransform(d Direction4) entity.Transformation {
	switch d {
	case DirUp:
		return entity.TransIdentity
	case DirRight:
		return entity.TransRot90
	case DirDown:
		return entity.TransRot180
	case DirLeft:
		return entity.TransRot270
	default:
		return entity.TransIdentity
	}
}

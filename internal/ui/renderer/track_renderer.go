package renderer

import (
	"math"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/hajimehoshi/ebiten/v2"
)

// AttackIntent représente une intention d'attaque canalisée vers le curseur.
type AttackIntent struct {
	SourcePos entity.Position
	TargetX   float64
	TargetY   float64
	Intensity float64
	IsActive  bool
}

type TrackRenderer struct {
	spriteCache map[string]*ebiten.Image // Cache des assets générés
	tileSize    float64

	// Cache de frame pour éviter les allocations et itérations multiples
	lastWorld        *domain.World
	lastTurn         int
	lastGridID       string
	lastTrackVersion uint64
	underTracks      []*entity.Track
	normalTracks     []*entity.Track
	overTracks       []*entity.Track
}

func NewTrackRenderer(tileSize float64) *TrackRenderer {
	return &TrackRenderer{
		spriteCache:  make(map[string]*ebiten.Image),
		tileSize:     tileSize,
		lastTurn:     -1,
		underTracks:  make([]*entity.Track, 0),
		normalTracks: make([]*entity.Track, 0),
		overTracks:   make([]*entity.Track, 0),
	}
}

// PrepareFrame pré-filtre les traces par couche pour la frame actuelle
func (tr *TrackRenderer) PrepareFrame(world *domain.World) {
	if world == nil || world.Entities == nil {
		return
	}

	// On recalcule si le monde, le tour, la grille ou les traces enregistrées ont changé
	trackVersion := world.Entities.GetTypeVersion(entity.TypeTrack)
	if tr.lastWorld == world && tr.lastTurn == world.Turn && tr.lastGridID == world.CurrentGridID && tr.lastTrackVersion == trackVersion {
		return
	}

	tr.underTracks = tr.underTracks[:0]
	tr.normalTracks = tr.normalTracks[:0]
	tr.overTracks = tr.overTracks[:0]

	tracks := world.Entities.GetByType(entity.TypeTrack)
	for _, e := range tracks {
		t, ok := e.(*entity.Track)
		if !ok || (t.Kind != "nav_footprints" && t.GetGridID() != world.CurrentGridID) {
			continue
		}

		// Classification par couche (Strate)
		if t.Kind == "claws" || t.Kind == "intent_beam" {
			// Griffes et intentions sont toujours Over
			tr.overTracks = append(tr.overTracks, t)
		} else if t.Kind == "mud" || t.Kind == "broken_grass" {
			// Boue et herbe sont toujours Under
			tr.underTracks = append(tr.underTracks, t)
		} else if t.Kind == "nav_footprints" {
			// Empreintes de navigation : affichées uniquement sur la grille courante,
			// et uniquement le tour de leur création.
			// Aucune persistence entre les tours ni entre les zones (pas d'empreinte
			// d'ancien grid visible après un changement de zone).
			if t.GetGridID() == world.CurrentGridID && t.CreatedTurn == world.Turn {
				tr.overTracks = append(tr.overTracks, t)
			}
		} else if t.FromPos == t.ToPos {
			// Traces statiques (ex: footprints à l'origine) vont en Under
			tr.underTracks = append(tr.underTracks, t)
		} else {
			// Traces de mouvement (ex: footprints entre les cases) vont en Normal
			tr.normalTracks = append(tr.normalTracks, t)
		}
	}

	tr.lastWorld = world
	tr.lastTurn = world.Turn
	tr.lastGridID = world.CurrentGridID
	tr.lastTrackVersion = trackVersion
}

// getOrCreateSprite retourne le sprite d'une trace, en le générant si nécessaire
func (tr *TrackRenderer) getOrCreateSprite(kind string) *ebiten.Image {
	if sprite, exists := tr.spriteCache[kind]; exists {
		return sprite
	}

	// Génère l'asset et le met en cache
	sprite := assets.GenerateTrackAsset(kind, int(tr.tileSize))
	tr.spriteCache[kind] = sprite
	return sprite
}

// =========================================================================
// INTERFACES DU PIPELINE DE RENDU (STRATES)
// =========================================================================

// RenderUnder gère les indices enfouis ou sous les cases (ex: boue profonde, galeries)
func (tr *TrackRenderer) RenderUnder(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	for _, t := range tr.underTracks {
		tr.Draw(screen, t, getCenter)
	}
}

// RenderNormal affiche les traces situées dans les interstices (les translations)
func (tr *TrackRenderer) RenderNormal(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	for _, t := range tr.normalTracks {
		tr.Draw(screen, t, getCenter)
	}
}

// RenderEffectsNormal dessine les lignes de visée et les lasers d'intention d'attaque
func (tr *TrackRenderer) RenderEffectsNormal(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	// À implémenter : effets d'attaque si nécessaire
}

// RenderOver affiche les indices ou effets aériens (ex: marques de griffes volantes, nuages)
func (tr *TrackRenderer) RenderOver(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	for _, t := range tr.overTracks {
		tr.Draw(screen, t, getCenter)
	}
}

// RenderAttackThreats dessine des marqueurs blancs sur les cases menacées pendant une attaque
func (tr *TrackRenderer) RenderAttackThreats(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	attackingIDs := world.Components.QueryByComponent("attacking_animation")
	if len(attackingIDs) == 0 {
		return
	}

	whiteSprite := tr.getOrCreateSprite("intent_beam_white")
	redSprite := tr.getOrCreateSprite("intent_beam")

	// Détermine la direction du bord du joueur (de la créature vers le joueur)
	var playerOutwardDir entity.Direction
	hasPlayerHit := false
	if world.Player != nil {
		playerAnchor := world.Player.GetAnchor()
		playerOutwardDir = playerAnchor.GetOutwardDirection()
		hasPlayerHit = true
	}

	for _, id := range attackingIDs {
		ent, ok := world.Entities.Get(entity.ID(id))
		if !ok || ent.GetType() != entity.TypeCreature {
			continue
		}

		comp, _ := world.Components.Get(id, "attacking_animation")
		aa := comp.(*component.AttackingAnimation)

		creature := ent.(*domain.Creature)
		threats := creature.GetActiveThreatDirections()
		startPos := creature.GetPosition()
		startX, startY := getCenter(startPos)

		for _, dir := range threats {
			targetPos := startPos.Add(dir.ToVector())

			// On dessine l'indicateur même si la case est hors de la grille (sur le tapis)
			endX, endY := getCenter(targetPos)

			// Calcul de la position "entre les cases" (milieu)
			midX := startX + (endX-startX)*0.5
			midY := startY + (endY-startY)*0.5
			angle := math.Atan2(endY-startY, endX-startX)

			op := &ebiten.DrawImageOptions{}

			// Le joueur est sur un bord de la même tuile que la créature.
			// Le demi-cercle rouge s'affiche si la direction de menace correspond au bord du joueur.
			sprite := whiteSprite
			if hasPlayerHit && aa.HitTarget != nil && dir == playerOutwardDir {
				sprite = redSprite
				// Position au bord extérieur de la tuile (pas au milieu)
				edgeRatio := 0.5
				if endX != startX || endY != startY {
					dist := math.Sqrt((endX-startX)*(endX-startX) + (endY-startY)*(endY-startY))
					if dist > 0 {
						edgeRatio = (tr.tileSize / 2) / dist
					}
				}
				midX = startX + (endX-startX)*edgeRatio
				midY = startY + (endY-startY)*edgeRatio
			}

			if sprite == nil {
				continue
			}

			w, h := sprite.Bounds().Dx(), sprite.Bounds().Dy()

			// Centrage et Rotation
			op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
			op.GeoM.Rotate(angle)
			op.GeoM.Translate(midX, midY)

			// L'opacité reste à 1.0 pendant toute l'animation d'attaque pour assurer
			// une continuité visuelle fluide. Le fade n'est plus appliqué ici car
			// la trace persistante au sol prend le relais après l'animation.
			op.ColorScale.ScaleAlpha(1.0)

			screen.DrawImage(sprite, op)
		}
	}
}

// RenderPotentialThreats dessine des marqueurs blancs sur les cases menacées par toutes les créatures
func (tr *TrackRenderer) RenderPotentialThreats(screen *ebiten.Image, world *domain.World, getCenter func(board.Position) (float64, float64)) {
	if world == nil || world.CurrentGridID == "" || world.Entities == nil {
		return
	}

	whiteSprite := tr.getOrCreateSprite("intent_beam_white")
	if whiteSprite == nil {
		return
	}

	attackingIDs := world.Components.QueryByComponent("attacking_animation")
	attackingSet := make(map[string]struct{}, len(attackingIDs))
	for _, id := range attackingIDs {
		attackingSet[id] = struct{}{}
	}

	w, h := whiteSprite.Bounds().Dx(), whiteSprite.Bounds().Dy()
	halfW, halfH := float64(w)/2, float64(h)/2
	var op ebiten.DrawImageOptions

	creatures := world.Entities.GetByType(entity.TypeCreature)
	for _, ent := range creatures {
		if ent.GetGridID() != world.CurrentGridID {
			continue
		}
		c, ok := ent.(*domain.Creature)
		if !ok {
			continue
		}
		if _, isAttacking := attackingSet[string(c.GetID())]; isAttacking {
			continue
		}

		threats := c.GetActiveThreatDirections()
		if len(threats) == 0 {
			continue
		}

		startPos := c.GetPosition()
		startX, startY := getCenter(startPos)

		for _, dir := range threats {
			targetPos := startPos.Add(dir.ToVector())
			endX, endY := getCenter(targetPos)

			midX := startX + (endX-startX)*0.5
			midY := startY + (endY-startY)*0.5
			angle := math.Atan2(endY-startY, endX-startX)

			op.GeoM.Reset()
			op.ColorScale.Reset()
			op.GeoM.Translate(-halfW, -halfH)
			op.GeoM.Rotate(angle)
			op.GeoM.Translate(midX, midY)
			op.ColorScale.ScaleAlpha(0.6)

			screen.DrawImage(whiteSprite, &op)
		}
	}
}

// =========================================================================
// MOTEUR DE RENDU TECHNIQUE (GÉOMÉTRIE ET MATRICES)
// =========================================================================

// Draw effectue le rendu d'une trace en calculant sa position (Sur, Sous, ou Entre)
func (tr *TrackRenderer) Draw(screen *ebiten.Image, t *entity.Track, getCenter func(board.Position) (float64, float64)) {
	sprite := tr.getOrCreateSprite(t.Kind)
	if sprite == nil {
		return // Sécurité si le sprite ne peut pas être généré
	}

	op := &ebiten.DrawImageOptions{}
	w, h := sprite.Bounds().Dx(), sprite.Bounds().Dy()

	// 1. Coordonnées en pixels des centres des cases de départ et d'arrivée via le callback dynamique
	startX, startY := getCenter(t.FromPos)
	endX, endY := getCenter(t.ToPos)

	var drawX, drawY float64
	var angle float64
	hasRotation := false

	// 2. Calcul du point d'ancrage selon la nature géométrique de l'indice
	if t.Kind == "broken_grass" {
		// Herbes brisées: à l'origine
		drawX = startX
		drawY = startY
	} else if t.Kind == "claws" {
		// Griffes: à la destination
		drawX = endX
		drawY = endY
	} else if t.Kind == "mud" {
		// Boue: entre les cases
		drawX = startX + (endX-startX)*0.5
		drawY = startY + (endY-startY)*0.5
		angle = math.Atan2(endY-startY, endX-startX)
		hasRotation = true
	} else if t.Kind == "nav_footprints" {
		// Empreinte de navigation : OffsetX/OffsetY sont la position absolue en pixels
		// sur le plateau de navigation (centrée entre les 2 tuiles du domino, côté intérieur).
		drawX = t.OffsetX
		drawY = t.OffsetY
		angle = t.Angle
		hasRotation = true
	} else if t.Kind == "footprints" && (t.OffsetX != 0 || t.OffsetY != 0) {
		// Empreintes de pas (joueur) sur le bord extérieur de la tuile
		drawX = startX + t.OffsetX
		drawY = startY + t.OffsetY
		angle = t.Angle
		hasRotation = true
	} else if t.FromPos == t.ToPos {
		// --- INDICE STATIQUE ---
		drawX = startX
		drawY = startY
	} else {
		// --- INDICE ENTRE LES CASES (Interstice générique) ---
		drawX = startX + (endX-startX)*0.5
		drawY = startY + (endY-startY)*0.5
		angle = math.Atan2(endY-startY, endX-startX)
		hasRotation = true
	}

	// Fraîcheur : les empreintes de pas (joueur/navigation) créées le tour précédent
	// sont plus transparentes que celles créées ce tour.
	alpha := 1.0
	if tr.lastWorld != nil && (t.Kind == "footprints" || t.Kind == "nav_footprints") {
		if tr.lastWorld.Turn-t.CreatedTurn >= 1 {
			alpha = 0.5 // Tour précédent : empreinte résiduelle plus discrète
		}
	}

	// 3. Centrage, Rotation (si besoin) et translation finale unifiés
	// IMPORTANT : Toujours centrer avant de pivoter
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	if hasRotation {
		op.GeoM.Rotate(angle)
	}
	op.GeoM.Translate(drawX, drawY)

	op.ColorScale.ScaleAlpha(float32(alpha))

	screen.DrawImage(sprite, op)
}

// DrawAttackIntent étire et pivote une lueur d'attaque vers le curseur cible à 360°
func (tr *TrackRenderer) DrawAttackIntent(screen *ebiten.Image, intent *AttackIntent, tileSize, spacing float64) {
	if !intent.IsActive {
		return
	}

	sprite := tr.getOrCreateSprite("intent_beam")
	if sprite == nil {
		return
	}

	// 1. Centre de la case de départ de la créature
	startX := float64(intent.SourcePos.X)*(tileSize+spacing) + (tileSize / 2)
	startY := float64(intent.SourcePos.Y)*(tileSize+spacing) + (tileSize / 2)

	// 2. Calcul du point milieu (pour comportement cohérent avec les intentions de menace)
	midX := startX + (intent.TargetX-startX)*0.5
	midY := startY + (intent.TargetY-startY)*0.5
	angle := math.Atan2(intent.TargetY-startY, intent.TargetX-startX)

	op := &ebiten.DrawImageOptions{}
	w, h := sprite.Bounds().Dx(), sprite.Bounds().Dy()

	// 3. Application de la matrice géométrique
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(midX, midY)

	screen.DrawImage(sprite, op)
}

// DrawPlayerPosition dessine une empreinte de pas sur le bord extérieur de la tuile
// où se trouve actuellement le joueur. Direction déterminée par l'ancre du joueur.
// Ne dessine rien si la position du joueur est indéterminée (0 tuile retournée ce tour).
func (tr *TrackRenderer) DrawPlayerPosition(screen *ebiten.Image, world *domain.World, getTileCenter func(board.Position) (float64, float64)) {
	if world == nil || world.CurrentGridID == "" || world.Player == nil || !world.Player.IsAlive() || !world.HasPlayerPosition() {
		return
	}

	sprite := tr.getOrCreateSprite("footprints")
	if sprite == nil {
		return
	}

	playerPos := world.GetPlayerPosition()
	anchor := world.Player.GetAnchor()

	// Direction sortante de l'ancre (du centre de la tuile vers le bord du joueur)
	outward := anchor.GetOutwardDirection()
	dirX, dirY := directionToXY(outward)

	// Centre de la tuile du joueur
	centerX, centerY := getTileCenter(*playerPos)

	// Position sur le bord extérieur
	edgeDist := tr.tileSize/2 + 4
	drawX := centerX + dirX*edgeDist
	drawY := centerY + dirY*edgeDist

	// Angle orienté vers le centre de la tuile
	angle := math.Atan2(-dirY, -dirX)

	// Dessine l'empreinte opaque
	op := &ebiten.DrawImageOptions{}
	w, h := sprite.Bounds().Dx(), sprite.Bounds().Dy()
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(drawX, drawY)

	screen.DrawImage(sprite, op)
}

// directionToXY convertit une direction cardinale en vecteur (dx, dy).
func directionToXY(dir entity.Direction) (float64, float64) {
	switch dir {
	case entity.DirNorth:
		return 0, -1
	case entity.DirSouth:
		return 0, 1
	case entity.DirEast:
		return 1, 0
	case entity.DirWest:
		return -1, 0
	case entity.DirNorthEast:
		d := math.Sqrt(2) / 2
		return d, -d
	case entity.DirSouthEast:
		d := math.Sqrt(2) / 2
		return d, d
	case entity.DirSouthWest:
		d := math.Sqrt(2) / 2
		return -d, d
	case entity.DirNorthWest:
		d := math.Sqrt(2) / 2
		return -d, -d
	default:
		return 0, -1
	}
}

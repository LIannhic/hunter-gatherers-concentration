package renderer

import (
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// flipFrames retourne le nombre d'Updates nécessaires pour terminer un flip,
// dérivé de flipDuration (valeur par défaut ou ralentie en debug) : les tests
// ne doivent jamais être codés en dur sur une durée particulière.
func flipFrames() int {
	return int(math.Ceil(flipDuration*60.0)) + 5
}

// runFlip simule la fin d'un flip jusqu'à completion.
func runFlip(ts *TitleScreen, r *BoardRenderer) {
	for i := 0; i < flipFrames(); i++ {
		ts.Update(0, 0, r)
	}
}

func TestTitleScreenTile(t *testing.T) {
	ts := NewTitleScreen()
	if ts == nil {
		t.Fatalf("NewTitleScreen() returned nil")
	}

	assetsManager := assets.NewManager()
	boardRenderer := NewBoardRenderer(assetsManager)
	ts.SelectRandomTile(assetsManager)

	if ts.tile == nil {
		t.Fatalf("Expected tile to be initialized after SelectRandomTile")
	}

	initialName := ts.tile.EntityName
	if initialName == "" {
		t.Errorf("Expected tile EntityName to be non-empty")
	}

	// Verification: l'entité change lors des tirages successifs
	changed := false
	for i := 0; i < 10; i++ {
		ts.SelectRandomTile(assetsManager)
		if ts.tile.EntityName != initialName {
			changed = true
			break
		}
	}
	if !changed {
		t.Errorf("Expected tile entity to change after multiple SelectRandomTile calls")
	}

	// Test de la zone de clic de la tuile
	tileRect := ts.GetTileRect()
	if !tileRect.Contains(tileRect.X+5, tileRect.Y+5) {
		t.Errorf("Expected tileRect.Contains to return true for interior point")
	}

	// Un clic à l'extérieur retourne false
	if ts.HandleClick(0, 0) {
		t.Errorf("Expected HandleClick(0,0) to return false")
	}

	// Un clic à l'intérieur déclenche le retournement
	initialState := ts.tile.IsRevealed
	if !ts.HandleClick(tileRect.X+10, tileRect.Y+10) {
		t.Errorf("Expected HandleClick inside tile to return true")
	}

	if ts.tile.Anim == nil || !ts.tile.Anim.IsActive() {
		t.Errorf("Expected tile animation to be active after click")
	}

	// Simulation des frames pour terminer le retournement (durée dérivée de flipDuration)
	for i := 0; i < flipFrames(); i++ {
		ts.Update(tileRect.X+10, tileRect.Y+10, boardRenderer)
	}

	if ts.tile.Anim != nil {
		t.Errorf("Expected tile animation to finish after updates")
	}

	if ts.tile.IsRevealed == initialState {
		t.Errorf("Expected IsRevealed state to toggle after flip completed")
	}

	// Bascule indéfinie : deuxième clic
	if !ts.HandleClick(tileRect.X+10, tileRect.Y+10) {
		t.Errorf("Expected second HandleClick to start second flip")
	}
	for i := 0; i < flipFrames(); i++ {
		ts.Update(tileRect.X+10, tileRect.Y+10, boardRenderer)
	}
	if ts.tile.IsRevealed != initialState {
		t.Errorf("Expected IsRevealed state to toggle back after second flip")
	}
}

// TestTitleScreenTileHoverAndRender vérifie le moteur de survol 3D
// (tilt + tranches) et le rendu complet délégué à BoardRenderer,
// à la fois au repos et pendant une animation de flip.
func TestTitleScreenTileHoverAndRender(t *testing.T) {
	ts := NewTitleScreen()
	assetsManager := assets.NewManager()
	boardRenderer := NewBoardRenderer(assetsManager)
	ts.SelectRandomTile(assetsManager)

	tileRect := ts.GetTileRect()
	screen := ebiten.NewImage(1280, 720)
	const tileID = "title_screen_tile"

	// --- Rendu au repos, sans survol : aucun état de survol ---
	ts.Render(screen, false, boardRenderer)
	if _, ok := boardRenderer.hoverStates[tileID]; ok {
		t.Errorf("Expected no hover state before hovering the tile")
	}

	// --- Survol du coin haut-gauche : inclinaison 3D + direction ---
	ts.Update(tileRect.X+2, tileRect.Y+2, boardRenderer)
	state, ok := boardRenderer.hoverStates[tileID]
	if !ok {
		t.Fatalf("Expected hover state after hovering the tile")
	}
	if state.Dir != entity.FlipTopLeft {
		t.Errorf("Expected hover direction FlipTopLeft for top-left corner, got %v", state.Dir)
	}
	if state.Progress <= 0 {
		t.Errorf("Expected positive hover progress, got %v", state.Progress)
	}
	ts.Render(screen, false, boardRenderer)

	// --- Départ de la souris : décroissance (decay) puis disparition ---
	for i := 0; i < 15; i++ {
		ts.Update(5, 5, boardRenderer)
	}
	if _, ok := boardRenderer.hoverStates[tileID]; ok {
		t.Errorf("Expected hover state to decay after leaving the tile")
	}

	// --- Clic dans le coin bas-droite : flip 3D dans la direction correspondante ---
	if !ts.HandleClick(tileRect.X+tileRect.W-2, tileRect.Y+tileRect.H-2) {
		t.Fatalf("Expected HandleClick inside tile to return true")
	}
	if ts.tile.Anim == nil || !ts.tile.Anim.IsActive() {
		t.Fatalf("Expected active flip animation after click")
	}
	if ts.tile.Anim.FlipDirection != entity.FlipBottomRight {
		t.Errorf("Expected flip direction FlipBottomRight for bottom-right corner, got %v", ts.tile.Anim.FlipDirection)
	}
	// TileState porte l'état FINAL (sémantique du plateau) : tuile cachée -> revealed
	if ts.tile.Anim.TileState&entity.Hidden != 0 {
		t.Errorf("Expected final TileState to be Revealed when flipping a hidden tile")
	}

	// Rendu en plein milieu de l'animation (branche flip de RenderTitleScreenTile)
	ts.Render(screen, false, boardRenderer)

	// --- Fin de l'animation : l'état bascule vers l'état final ---
	expectedRevealed := ts.tile.Anim.TileState&entity.Revealed != 0
	for i := 0; i < flipFrames(); i++ {
		ts.Update(tileRect.X+10, tileRect.Y+10, boardRenderer)
	}
	if ts.tile.Anim != nil {
		t.Errorf("Expected flip animation to finish after %d updates", flipFrames())
	}
	if ts.tile.IsRevealed != expectedRevealed {
		t.Errorf("Expected IsRevealed to toggle to %v after flip completion", expectedRevealed)
	}
	ts.Render(screen, false, boardRenderer)
}

// TestTitleScreenTileTransformPersistence vérifie que la transformation D4 est
// calculée et PERSISTÉE entre les animations, exactement comme World.FlipTile
// + ent.SetTransformation(anim.EndTransform) en jeu.
func TestTitleScreenTileTransformPersistence(t *testing.T) {
	assetsManager := assets.NewManager()
	boardRenderer := NewBoardRenderer(assetsManager)

	// Orientation finale attendue pour un asset orienté vers le HAUT par défaut :
	//   haut/bas        -> miroir horizontal -> vers le BAS
	//   gauche/droite   -> miroir vertical   -> vers le HAUT (miroir G/D)
	//   haut-gauche / bas-droite   -> miroir diagonal / -> vers la DROITE
	//   haut-droite / bas-gauche   -> miroir diagonal \ -> vers la GAUCHE
	cases := []struct {
		name     string
		localX   int
		localY   int
		dir      entity.FlipDirection
		expected entity.Transformation
	}{
		{"haut", 40, 5, entity.FlipTop, entity.TransMirrorV},
		{"bas", 40, 75, entity.FlipBottom, entity.TransMirrorV},
		{"gauche", 5, 40, entity.FlipLeft, entity.TransMirrorH},
		{"droite", 75, 40, entity.FlipRight, entity.TransMirrorH},
		{"haut-gauche", 5, 5, entity.FlipTopLeft, entity.TransMirrorD2},
		{"haut-droite", 75, 5, entity.FlipTopRight, entity.TransMirrorD1},
		{"bas-gauche", 5, 75, entity.FlipBottomLeft, entity.TransMirrorD1},
		{"bas-droite", 75, 75, entity.FlipBottomRight, entity.TransMirrorD2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := NewTitleScreen()
			ts.SelectRandomTile(assetsManager)
			rect := ts.GetTileRect()

			if ts.tile.Transform != entity.TransIdentity {
				t.Fatalf("Expected identity transform at start, got %v", ts.tile.Transform)
			}

			if !ts.HandleClick(rect.X+tc.localX, rect.Y+tc.localY) {
				t.Fatalf("Expected HandleClick to hit the tile")
			}
			if ts.tile.Anim == nil {
				t.Fatalf("Expected a flip animation after click")
			}
			if ts.tile.Anim.FlipDirection != tc.dir {
				t.Errorf("Expected flip direction %v, got %v", tc.dir, ts.tile.Anim.FlipDirection)
			}
			// Le flip démarre depuis l'orientation d'avant-clic (identité ici)
			if ts.tile.Anim.StartTransform != entity.TransIdentity {
				t.Errorf("Expected StartTransform %v, got %v", entity.TransIdentity, ts.tile.Anim.StartTransform)
			}
			if ts.tile.Anim.EndTransform != tc.expected {
				t.Errorf("Expected EndTransform %v, got %v", tc.expected, ts.tile.Anim.EndTransform)
			}

			runFlip(ts, boardRenderer)

			if ts.tile.Anim != nil {
				t.Fatalf("Expected flip animation to finish")
			}
			if ts.tile.Transform != tc.expected {
				t.Errorf("Expected persisted transform %v, got %v", tc.expected, ts.tile.Transform)
			}
		})
	}

	t.Run("conservation entre plusieurs flips", func(t *testing.T) {
		ts := NewTitleScreen()
		ts.SelectRandomTile(assetsManager)
		rect := ts.GetTileRect()

		// 1er clic (haut) -> miroir vertical
		ts.HandleClick(rect.X+40, rect.Y+5)
		runFlip(ts, boardRenderer)
		if ts.tile.Transform != entity.TransMirrorV {
			t.Fatalf("Expected TransMirrorV after first flip, got %v", ts.tile.Transform)
		}

		// 2e clic identique -> involution, retour à l'identité ;
		// le flip doit DÉMARRER depuis l'orientation courante.
		prev := ts.tile.Transform
		ts.HandleClick(rect.X+40, rect.Y+5)
		if ts.tile.Anim.StartTransform != prev {
			t.Errorf("Expected flip to start from previous transform %v, got %v", prev, ts.tile.Anim.StartTransform)
		}
		runFlip(ts, boardRenderer)
		if ts.tile.Transform != entity.TransIdentity {
			t.Errorf("Expected identity transform after two identical flips, got %v", ts.tile.Transform)
		}

		// 3e clic (droite) puis 4e clic (haut) -> composition persistée
		ts.HandleClick(rect.X+75, rect.Y+40)
		runFlip(ts, boardRenderer)
		if ts.tile.Transform != entity.TransMirrorH {
			t.Fatalf("Expected TransMirrorH after right click, got %v", ts.tile.Transform)
		}
		ts.HandleClick(rect.X+40, rect.Y+5)
		runFlip(ts, boardRenderer)
		if ts.tile.Transform != entity.TransRot180 {
			t.Errorf("Expected TransRot180 after composing MirrorH then MirrorV, got %v", ts.tile.Transform)
		}
	})
}

// TestTitleScreenTileUVTransformation vérifie que les UVs de la tuile de l'écran
// titre appliquent bien la transformation D4 persistante (et non une texture
// toujours orientée vers le haut), y compris le miroir horizontal du dos.
// Note : ebiten.Image.At panique avant le démarrage du jeu
// ("ReadPixels cannot be called before the game starts"), on assert donc sur les
// coordonnées UV produites par le code de rendu.
func TestTitleScreenTileUVTransformation(t *testing.T) {
	r := NewBoardRenderer(assets.NewManager())
	size := float32(ui.FaceSize)

	// Le coin texture (0,0) est le "haut" de l'asset (orienté vers le haut par
	// défaut). On vérifie dans quel sommet d'écran (0=TL, 1=TR, 2=BR, 3=BL)
	// il atterrit selon la transformation.
	cases := []struct {
		name  string
		trans entity.Transformation
		want  int
	}{
		{"identité -> haut en haut-gauche", entity.TransIdentity, 0},
		{"haut/bas -> haut vers le bas", entity.TransMirrorV, 3},
		{"gauche/droite -> haut en haut (miroir G/D)", entity.TransMirrorH, 1},
		{"haut-gauche/bas-droite -> haut vers la droite", entity.TransMirrorD2, 2},
		{"haut-droite/bas-gauche -> haut vers la gauche", entity.TransMirrorD1, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			geo := r.createGeometry()
			r.initVerts(geo.V)
			r.applyTitleTileUVs(geo.V, tc.trans)

			// 1. Le haut de la texture doit être échantillonné par le sommet attendu
			if geo.V[tc.want].SrcX != 0 || geo.V[tc.want].SrcY != 0 {
				t.Errorf("Expected texture top-left at vertex %d, got (%v, %v)",
					tc.want, geo.V[tc.want].SrcX, geo.V[tc.want].SrcY)
			}

			// 2. Aucun autre sommet de la face ne doit pointer vers le coin (0,0)
			for i := 0; i < 4; i++ {
				if i != tc.want && geo.V[i].SrcX == 0 && geo.V[i].SrcY == 0 {
					t.Errorf("Vertex %d also samples the texture top-left with transform %v", i, tc.trans)
				}
			}

			// 3. Le dos = même transformation miroirée horizontalement (1-u)
			for i := 0; i < 4; i++ {
				wantU := size - geo.V[i].SrcX
				if geo.V[4+i].SrcX != wantU || geo.V[4+i].SrcY != geo.V[i].SrcY {
					t.Errorf("Back vertex %d: got (%v, %v), expected mirrored (%v, %v)",
						i, geo.V[4+i].SrcX, geo.V[4+i].SrcY, wantU, geo.V[i].SrcY)
				}
			}
		})
	}
}

// TestTitleScreenTileSpecReflet exécute la fiche de spécification du reflet
// spéculaire : cuit dans l'unique texture partagée par le recto et le verso,
// ancré en haut-gauche TEX, et soumis à la transformation D4 (coin écran
// d'atterrissage selon T).
//
// Sommets d'écran : 0 = haut-gauche, 1 = haut-droite, 2 = bas-droite, 3 = bas-gauche.
func TestTitleScreenTileSpecReflet(t *testing.T) {
	r := NewBoardRenderer(assets.NewManager())
	size := float32(ui.FaceSize)

	vertexAtUV := func(geo thickGeometry, u, v float32) int {
		for i := 0; i < 4; i++ {
			if geo.V[i].SrcX == u && geo.V[i].SrcY == v {
				return i
			}
		}
		return -1
	}

	t.Run("ancrage TEX haut-gauche", func(t *testing.T) {
		baked := titleGlareSegments()

		// Ancre produite : (10,10) -> (30,10) et (10,10) -> (10,30)
		if baked[0] != [4]float32{10, 10, 30, 10} {
			t.Errorf("horizontal segment expected [10 10 30 10], got %v", baked[0])
		}
		if baked[1] != [4]float32{10, 10, 10, 30} {
			t.Errorf("vertical segment expected [10 10 10 30], got %v", baked[1])
		}

		// Tous les points restent dans les bornes de la texture
		for _, s := range baked {
			for j := 0; j < 4; j += 2 {
				if s[j] < 0 || s[j] > size || s[j+1] < 0 || s[j+1] > size {
					t.Errorf("Segment point out of texture bounds: %v", s)
				}
			}
		}
	})

	t.Run("coin écran selon la transformation", func(t *testing.T) {
		// glareCorner = sommet recevant TEX(0,0), c'est-à-dire la position du
		// reflet réellement cuit. Table de la spécification, asset orienté vers
		// le haut, reflet de départ en haut-gauche :
		//   haut/bas -> bas-gauche ◣ | G/D -> haut-droite ◥
		//   haut-gauche/bas-droite -> bas-droite ◢ | haut-droite/bas-gauche -> haut-gauche ◤
		cases := []struct {
			name        string
			trans       entity.Transformation
			glareCorner int
		}{
			{"identité", entity.TransIdentity, 0},
			{"MirrorV (clic haut/bas)", entity.TransMirrorV, 3},
			{"MirrorH (clic gauche/droite)", entity.TransMirrorH, 1},
			{"MirrorD2 (haut-gauche/bas-droite)", entity.TransMirrorD2, 2},
			{"MirrorD1 (haut-droite/bas-gauche)", entity.TransMirrorD1, 0},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				geo := r.createGeometry()
				r.initVerts(geo.V)
				r.applyTitleTileUVs(geo.V, tc.trans)

				if got := vertexAtUV(geo, 0, 0); got != tc.glareCorner {
					t.Errorf("Glare quadrant: expected vertex %d, got %d (trans %v)", tc.glareCorner, got, tc.trans)
				}
			})
		}
	})

	t.Run("les deux faces portent le reflet", func(t *testing.T) {
		ts := NewTitleScreen()
		ts.SelectRandomTile(assets.NewManager())

		if ts.tile.FrontImage == nil || ts.tile.BackImage == nil {
			t.Fatalf("Expected both faces to be generated: the glare cannot be baked")
		}
		// Dos et face sont la SEULE image : sans cela, le miroir de texture
		// annulerait le miroir UV et un flip horizontal ne changerait rien.
		if ts.tile.FrontImage != ts.tile.BackImage {
			t.Errorf("Expected recto and verso to be the SAME image")
		}

		w, h := ts.tile.FrontImage.Size()
		if float32(w) != size || float32(h) != size {
			t.Errorf("Texture size expected %vx%v, got %dx%d", size, size, w, h)
		}

		if titleGlareSegments()[0] != [4]float32{10, 10, 30, 10} {
			t.Errorf("Expected the baked glare to be the top-left TEX anchor, got %v", titleGlareSegments()[0])
		}
	})
}

// TestTitleScreenTilePoolExcludesTrap vérifie que le piège est exclu du
// tirage de l'écran titre : absent de la liste, et jamais sélectionné.
func TestTitleScreenTilePoolExcludesTrap(t *testing.T) {
	// 1. La liste de tirage ne contient aucune entrée piège
	if len(titleScreenPool) == 0 {
		t.Fatalf("Expected a non-empty title screen pool")
	}
	for _, e := range titleScreenPool {
		if e.entityType == "trap" || e.name == "trap" {
			t.Errorf("Pool must not contain the trap entry, got {%q, %q}", e.entityType, e.name)
		}
	}

	// 2. Aucun tirage successif ne tombe sur le piège
	assetsManager := assets.NewManager()
	ts := NewTitleScreen()
	for i := 0; i < 500; i++ {
		ts.SelectRandomTile(assetsManager)
		if ts.tile.EntityType == "trap" || ts.tile.EntityName == "trap" {
			t.Fatalf("Draw #%d selected the trap: type=%q name=%q", i, ts.tile.EntityType, ts.tile.EntityName)
		}
	}
}

// startFlip déclenche un flip de la tuile principale (clic dans son rect).
func startFlip(t *testing.T, ts *TitleScreen) {
	t.Helper()
	rect := ts.GetTileRect()
	if !ts.HandleClick(rect.X+10, rect.Y+10) {
		t.Fatalf("HandleClick sur la tuile a échoué")
	}
	if ts.tile.Anim == nil {
		t.Fatalf("Animation de flip non démarrée")
	}
}

// --- Apparition progressive des boutons (premier lancement) ---

// TestTitleScreenButtonsRevealCurve vérifie la courbe d'opacité sur les
// 4 flips : base = revealFlips * 0.25, montée jusqu'à +0.10 à 75% de
// l'animation puis montée jusqu'au base suivant, TOUTE la courbe jouée
// pendant l'animation (cf. titleRevealCurve), sans dépassement de 1.0.
func TestTitleScreenButtonsRevealCurve(t *testing.T) {
	ts := NewTitleScreen()
	am := assets.NewManager()
	r := NewBoardRenderer(am)
	ts.SelectRandomTile(am)

	// 1er lancement, avant tout flip : quasi invisible (1%) et non cliquable
	if a := ts.ButtonAlpha(); a != titleRevealStart {
		t.Errorf("Avant tout flip : alpha attendu %v (1%%), obtenu %v", titleRevealStart, a)
	}
	if ts.IsStartButtonClicked(640, 345) {
		t.Error("Avant tout flip : le bouton ADVENTURE ne doit pas être cliquable")
	}
	if ts.IsArcadeButtonClicked(640, 465) {
		t.Error("Avant tout flip : le bouton ARCADE ne doit pas être cliquable")
	}
	if ts.IsProfileButtonClicked(640, 405) {
		t.Error("Avant tout flip : le bouton PROFILES ne doit pas être cliquable")
	}

	expectedAfter := []float64{0.25, 0.50, 0.75, 1.0}
	for i, want := range expectedAfter {
		startFlip(t, ts)
		// Même base/cible que ButtonAlpha() : plancher de départ à 1%
		base := float64(i) * titleRevealGain
		if base < titleRevealStart {
			base = titleRevealStart
		}
		target := want

		// À mi-parcours : la courbe à deux segments est jouée intégralement
		for k := 0; k < flipFrames()/2; k++ {
			ts.Update(0, 0, r)
		}
		if ts.tile.Anim != nil && ts.tile.Anim.IsActive() {
			got := ts.ButtonAlpha()
			wantMid := titleRevealCurve(base, target, ts.tile.Anim.Progress)
			if math.Abs(got-wantMid) > 1e-9 {
				t.Errorf("Flip %d en cours : alpha attendu %v (titleRevealCurve(%v, %v, %v)), obtenu %v",
					i+1, wantMid, base, target, ts.tile.Anim.Progress, got)
			}
		}

		// Fin du flip : base suivante
		runFlip(ts, r)
		if ts.tile.Anim != nil {
			t.Fatalf("Flip %d : l'animation devrait être terminée", i+1)
		}
		if a := ts.ButtonAlpha(); math.Abs(a-want) > 1e-9 {
			t.Errorf("Après flip %d : alpha attendu %v, obtenu %v", i+1, want, a)
		}
	}
}

// TestTitleScreenButtonsRevealContinuity vérifie l'absence de saut à la
// fin de chaque flip : la valeur à la dernière frame de l'animation doit
// coïncider (écart ≤ 0.05, ici ~0) avec la valeur juste après la fin du
// flip, quand revealFlips est incrémenté (Règle 2bis).
func TestTitleScreenButtonsRevealContinuity(t *testing.T) {
	ts := NewTitleScreen()
	am := assets.NewManager()
	r := NewBoardRenderer(am)
	ts.SelectRandomTile(am)

	for flip := 1; flip <= titleRevealFlips; flip++ {
		startFlip(t, ts)

		// Dernière frame de l'animation (Progress < 1)
		for ts.tile.Anim != nil && ts.tile.Anim.Progress < 1.0-1.0/(60.0*flipDuration) {
			ts.Update(0, 0, r)
		}
		if ts.tile.Anim == nil {
			t.Fatalf("Flip %d : l'animation se serait terminée trop tôt", flip)
		}
		before := ts.ButtonAlpha()

		// Fin du flip : revealFlips++, nouvelle base
		ts.Update(0, 0, r)
		if ts.tile.Anim != nil {
			t.Fatalf("Flip %d : l'animation devrait être terminée", flip)
		}
		after := ts.ButtonAlpha()

		if math.Abs(after-before) > 0.05 {
			t.Errorf("Flip %d : saut d'opacité de %v à la fin de l'animation (avant %v, après %v)",
				flip, after-before, before, after)
		}
	}
}

// TestTitleScreenButtonsFourthFlipEnd vérifie le comportement du 4e flip :
// l'opacité progresse de 75% à exactement 1.0 en fin d'animation, sans
// jamais l'atteindre ni le dépasser avant la fin (courbe croissante, cf.
// titleRevealCurve), et les boutons ne deviennent cliquables qu'une fois le
// flip TERMINÉ (décision : clic seulement après la fin du 4e flip).
func TestTitleScreenButtonsFourthFlipEnd(t *testing.T) {
	ts := NewTitleScreen()
	am := assets.NewManager()
	r := NewBoardRenderer(am)
	ts.SelectRandomTile(am)

	// 3 flips complets -> base 0.75
	for i := 0; i < 3; i++ {
		startFlip(t, ts)
		runFlip(ts, r)
	}
	if a := ts.ButtonAlpha(); math.Abs(a-0.75) > 1e-9 {
		t.Fatalf("Après 3 flips : alpha attendu 0.75, obtenu %v", a)
	}

	// 4e flip : on avance frame par frame en surveillant l'alpha et les clics
	startFlip(t, ts)
	maxSeen := 0.0
	frames := 0
	for ts.tile.Anim != nil {
		ts.Update(0, 0, r)
		if ts.tile.Anim == nil {
			break // Flip terminé : ne plus observer l'état "pendant l'animation"
		}
		frames++
		if a := ts.ButtonAlpha(); a > maxSeen {
			maxSeen = a
		}
		if ts.IsStartButtonClicked(640, 345) {
			t.Fatalf("Pendant le 4e flip (frame %d) : le bouton ne doit pas être cliquable", frames)
		}
	}
	if frames == 0 {
		t.Fatal("Le 4e flip se serait terminé sans animation observée")
	}

	// Jamais au-delà de 1.0, et pas même atteint avant la fin du flip
	// (l'ancienne courbe à +0.30 dépassait à 1.05 et devait être clampée)
	if maxSeen >= 1.0 {
		t.Errorf("Pendant le 4e flip : alpha ne doit pas atteindre 1.0 avant la fin (max %v)", maxSeen)
	}

	// Terminé le flip : 1.0 exact et boutons cliquables
	if a := ts.ButtonAlpha(); a != 1.0 {
		t.Errorf("Après le 4e flip : alpha attendu 1.0, obtenu %v", a)
	}
	if !ts.IsStartButtonClicked(640, 345) {
		t.Error("Après le 4e flip : le bouton ADVENTURE doit être cliquable")
	}
	if !ts.IsArcadeButtonClicked(640, 465) {
		t.Error("Après le 4e flip : le bouton ARCADE doit être cliquable")
	}
	if !ts.IsProfileButtonClicked(640, 405) {
		t.Error("Après le 4e flip : le bouton PROFILES doit être cliquable")
	}
}

// TestTitleScreenButtonsLayout vérifie le décalage vers le bas des boutons de
// l'écran titre et la cohérence des zones de clic/survol avec ButtonAt.
func TestTitleScreenButtonsLayout(t *testing.T) {
	ts := NewTitleScreen()
	ts.SetButtonsRevealed(true)

	cases := []struct {
		key   string
		rect  Rect
		wantY int
	}{
		{"start", ts.buttonRect, 320},
		{"profile", ts.profileButtonRect, 380},
		{"arcade", ts.arcadeButtonRect, 440},
		{"tutorial", ts.tutorialButtonRect, 500},
	}
	for _, tc := range cases {
		if tc.rect.Y != tc.wantY {
			t.Errorf("%s : Y=%d, attendu %d", tc.key, tc.rect.Y, tc.wantY)
		}
		cx, cy := tc.rect.X+tc.rect.W/2, tc.rect.Y+tc.rect.H/2
		if got := ts.ButtonAt(cx, cy); got != tc.key {
			t.Errorf("ButtonAt(%d,%d) = %q, attendu %q", cx, cy, got, tc.key)
		}
	}
}

// TestTitleScreenTutorialButton vérifie que le bouton TUTORIEL suit la même
// règle de déverrouillage que les autres boutons (invisible et non cliquable
// avant le 4e flip, cliquable ensuite) et que sa zone de clic est distincte.
func TestTitleScreenTutorialButton(t *testing.T) {
	ts := NewTitleScreen()
	am := assets.NewManager()
	r := NewBoardRenderer(am)
	ts.SelectRandomTile(am)

	const x, y = 640, 525 // centre de tutorialButtonRect (540,500,200,50)
	if ts.IsTutorialButtonClicked(x, y) {
		t.Error("Avant les 4 flips : le bouton TUTORIEL ne doit pas être cliquable")
	}
	if ts.IsTutorialButtonClicked(539, y) {
		t.Error("Un clic hors de la zone du bouton TUTORIEL ne doit pas être accepté")
	}

	for i := 0; i < titleRevealFlips; i++ {
		startFlip(t, ts)
		runFlip(ts, r)
	}

	if !ts.IsTutorialButtonClicked(x, y) {
		t.Error("Après le 4e flip : le bouton TUTORIEL doit être cliquable")
	}
	if ts.IsTutorialButtonClicked(539, y) {
		t.Error("La bordure gauche du bouton TUTORIEL doit rester exclue")
	}
}

// TestTitleScreenButtonColorsPremultiplied vérifie que les couleurs des
// boutons sont en alpha DIRECT (color.NRGBA) et non color.RGBA : Ebitengine
// travaille en alpha prémultiplié et color.RGBA.RGBA() ne multiplie pas par
// l'alpha, ce qui rendrait le fade totalement invisible à l'écran (le RGB
// resterait à pleine valeur, y compris pour un alpha à 0).
func TestTitleScreenButtonColorsPremultiplied(t *testing.T) {
	palettes := []struct {
		name string
		fn   func(fillA, strokeA uint8) (color.Color, color.Color, color.Color)
	}{
		{"ADVENTURE", adventureColors},
		{"ARCADE", arcadeColors},
		{"PROFILES", profileColors},
	}

	for _, p := range palettes {
		for _, fillA := range []uint8{0, 3, 128, 255} {
			// La bordure a sa propre logique (cf. strokeAlpha) : on teste
			// quelques valeurs distinctes du fond, dont 0 (repos) et 255
			// (révélation définitive du 4e flip).
			for _, strokeA := range []uint8{0, 7, 64, 255} {
				fill, stroke, text := p.fn(fillA, strokeA)
				for _, c := range []color.Color{fill, stroke, text} {
					if _, ok := c.(color.NRGBA); !ok {
						t.Errorf("%s fillA=%d strokeA=%d : couleur de type %T, attendu color.NRGBA", p.name, fillA, strokeA, c)
						continue
					}
					r, g, b, al := c.RGBA()
					// Chaque composante a son propre alpha : on le compare à
					// la composante de couleur correspondante.
					expectedA := fillA
					if c == stroke {
						expectedA = strokeA
					}
					if al != uint32(expectedA)*0x101 {
						t.Errorf("%s fillA=%d strokeA=%d : alpha obtenu %d, attendu %d", p.name, fillA, strokeA, al, uint32(expectedA)*0x101)
					}
					// Alpha prémultiplié : les canaux RGB ne peuvent pas dépasser l'alpha
					if al > 0 && (r > al || g > al || b > al) {
						t.Errorf("%s fillA=%d strokeA=%d : RGBA() non prémultiplié (r=%d g=%d b=%d > a=%d) — color.RGBA utilisé ?",
							p.name, fillA, strokeA, r, g, b, al)
					}
				}
			}
		}
	}
}

// TestTitleScreenButtonsSecondLaunch vérifie la restauration de l'état
// persisté : SetButtonsRevealed(true) doit assigner revealFlips ET
// buttonsRevealed ensemble (opacité 1.0 ET cliquable dès l'ouverture, sans
// aucun flip).
func TestTitleScreenButtonsSecondLaunch(t *testing.T) {
	ts := NewTitleScreen()

	// Faux (premier lancement) : ne change rien à l'état par défaut (1%)
	ts.SetButtonsRevealed(false)
	if a := ts.ButtonAlpha(); a != titleRevealStart {
		t.Errorf("SetButtonsRevealed(false) : alpha attendu %v (1%%), obtenu %v", titleRevealStart, a)
	}
	if ts.IsStartButtonClicked(640, 345) {
		t.Error("SetButtonsRevealed(false) : le bouton ne doit pas être cliquable")
	}

	// Vrai (2e lancement) : pleinement opérationnel sans flip
	ts.SetButtonsRevealed(true)
	if a := ts.ButtonAlpha(); a != 1.0 {
		t.Errorf("SetButtonsRevealed(true) : alpha attendu 1.0, obtenu %v", a)
	}
	if !ts.IsStartButtonClicked(640, 345) {
		t.Error("SetButtonsRevealed(true) : le bouton ADVENTURE doit être cliquable dès l'ouverture")
	}
	if !ts.IsArcadeButtonClicked(640, 465) {
		t.Error("SetButtonsRevealed(true) : le bouton ARCADE doit être cliquable dès l'ouverture")
	}
	if !ts.IsProfileButtonClicked(640, 405) {
		t.Error("SetButtonsRevealed(true) : le bouton PROFILES doit être cliquable dès l'ouverture")
	}

	// Les flips suivants ne déclenchent pas à nouveau le callback
	calls := 0
	ts.OnButtonsRevealed = func() { calls++ }
	startFlip(t, ts)
	runFlip(ts, NewBoardRenderer(assets.NewManager()))
	if calls != 0 {
		t.Errorf("SetButtonsRevealed(true) puis un flip : callback attendu 0 fois, obtenu %d", calls)
	}
}

// TestTitleScreenButtonsRevealCallback vérifie que OnButtonsRevealed est
// déclenché exactement une fois, au terme du 4e flip, et jamais aux flips
// suivants.
func TestTitleScreenButtonsRevealCallback(t *testing.T) {
	ts := NewTitleScreen()
	am := assets.NewManager()
	r := NewBoardRenderer(am)
	ts.SelectRandomTile(am)

	calls := 0
	ts.OnButtonsRevealed = func() { calls++ }

	for i := 0; i < 3; i++ {
		startFlip(t, ts)
		runFlip(ts, r)
		if calls != 0 {
			t.Fatalf("Après %d flips : callback attendu 0 fois, obtenu %d", i+1, calls)
		}
	}

	// 4e flip -> déclenchement unique
	startFlip(t, ts)
	runFlip(ts, r)
	if calls != 1 {
		t.Errorf("Après le 4e flip : callback attendu 1 fois, obtenu %d", calls)
	}

	// 5e flip -> plus de déclenchement
	startFlip(t, ts)
	runFlip(ts, r)
	if calls != 1 {
		t.Errorf("Après le 5e flip : callback attendu toujours 1 fois, obtenu %d", calls)
	}
}

// TestTitleScreenStrokeAlpha vérifie la courbe de la BORDURE, distincte de
// celle du fond : base 0 (jamais de plancher), montée jusqu'au gain net du
// flip en cours, puis retombée à 0 en fin d'animation — sauf le 4e flip où
// elle monte à 100% et s'y maintient.
func TestTitleScreenStrokeAlpha(t *testing.T) {
	ts := NewTitleScreen()
	am := assets.NewManager()
	r := NewBoardRenderer(am)
	ts.SelectRandomTile(am)

	// Au repos (aucun flip) : bordure invisible, même si le fond est à 1%
	if a := ts.strokeAlpha(); a != 0.0 {
		t.Errorf("Au repos : strokeAlpha attendu 0.0, obtenu %v", a)
	}

	// --- Flip 1 : 0% -> 25% -> 0% ---
	startFlip(t, ts)

	// Au début de l'animation : la bordure est encore à 0
	if a := ts.strokeAlpha(); a != 0.0 {
		t.Errorf("Début du flip 1 : strokeAlpha attendu 0.0, obtenu %v", a)
	}
	// Fin du flip (progression ~1) : montée à 25% (gain du flip 1)
	ts.tile.Anim.Progress = 0.999
	if a := ts.strokeAlpha(); a <= 0.20 || a > 0.25 {
		t.Errorf("Fin du flip 1 : strokeAlpha attendu ≈0.25, obtenu %v", a)
	}
	runFlip(ts, r)

	// Terminé : la bordure RETOMBE À 0% (contrairement au fond, qui reste
	// au palier atteint : 25%)
	if a := ts.strokeAlpha(); a != 0.0 {
		t.Errorf("Après le flip 1 : strokeAlpha attendu 0.0, obtenu %v", a)
	}
	if a := ts.ButtonAlpha(); a != titleRevealGain {
		t.Errorf("Après le flip 1 : le fond doit rester à %v (25%%), obtenu %v", titleRevealGain, a)
	}

	// --- Flip 2 : 0% -> 50% -> 0% ---
	startFlip(t, ts)
	ts.tile.Anim.Progress = 0.999
	if a := ts.strokeAlpha(); a <= 0.45 || a > 0.50 {
		t.Errorf("Fin du flip 2 : strokeAlpha attendu ≈0.50, obtenu %v", a)
	}
	runFlip(ts, r)
	if a := ts.strokeAlpha(); a != 0.0 {
		t.Errorf("Après le flip 2 : strokeAlpha attendu 0.0, obtenu %v", a)
	}

	// --- Flip 3 : 0% -> 75% -> 0% ---
	startFlip(t, ts)
	ts.tile.Anim.Progress = 0.999
	if a := ts.strokeAlpha(); a <= 0.70 || a > 0.75 {
		t.Errorf("Fin du flip 3 : strokeAlpha attendu ≈0.75, obtenu %v", a)
	}
	runFlip(ts, r)
	if a := ts.strokeAlpha(); a != 0.0 {
		t.Errorf("Après le flip 3 : strokeAlpha attendu 0.0, obtenu %v", a)
	}

	// --- Flip 4 : 0% -> 100% et PERSISTE ---
	startFlip(t, ts)
	ts.tile.Anim.Progress = 0.999
	if a := ts.strokeAlpha(); a <= 0.95 {
		t.Errorf("Fin du flip 4 : strokeAlpha attendu ≈1.0, obtenu %v", a)
	}
	runFlip(ts, r)
	if a := ts.strokeAlpha(); a != 1.0 {
		t.Errorf("Après le 4e flip : strokeAlpha attendu 1.0 (révélation définitive), obtenu %v", a)
	}

	// --- Repos après révélation : la bordure reste à 100% ---
	ts.tile = &TitleScreenTile{} // tuile au repos, sans animation (Anim == nil)
	if a := ts.strokeAlpha(); a != 1.0 {
		t.Errorf("Après révélation, au repos : strokeAlpha attendu 1.0, obtenu %v", a)
	}

	// --- 2e lancement (persisté) : bordure immédiatement à 100% ---
	ts2 := NewTitleScreen()
	ts2.SetButtonsRevealed(true)
	if a := ts2.strokeAlpha(); a != 1.0 {
		t.Errorf("2e lancement : strokeAlpha attendu 1.0, obtenu %v", a)
	}
}

// TestTitleScreenTileLeverTiltDeformsVertices vérifie que l'inclinaison 3D
// déforme réellement les coins de la tuile et que le tremblement réutilise
// exactement cette même géométrie de levier (comme en jeu et en tutoriel).
func TestTitleScreenTileLeverTiltDeformsVertices(t *testing.T) {
	r := NewBoardRenderer(assets.NewManager())
	const tx, ty float32 = 600, 215
	const id = "tilt_geometry_test"
	clr := color.RGBA{100, 180, 255, 180}

	flat := r.generateIdleGeometry(tx, ty, id, clr)

	// Le survol (levier 3D) déforme les 4 coins de la face.
	r.NotifyHover(id, entity.FlipTopLeft)
	r.hoverStates[id].Progress = 1.0
	hovered := r.generateIdleGeometry(tx, ty, id, clr)
	maxHover := 0.0
	for i := 0; i < 4; i++ {
		d := math.Hypot(float64(hovered.V[i].DstX-flat.V[i].DstX), float64(hovered.V[i].DstY-flat.V[i].DstY))
		if d > maxHover {
			maxHover = d
		}
	}
	if maxHover < 4.0 {
		t.Fatalf("Le survol doit déformer la tuile d'au moins 4 px, max obtenu %.2f px", maxHover)
	}

	delete(r.hoverStates, id)
	tilted := r.generateIdleGeometry(tx, ty, id, clr, TileTilt{Dir: entity.FlipTopLeft, Amount: titleShakeTiltAmount})
	negative := r.generateIdleGeometry(tx, ty, id, clr, TileTilt{Dir: entity.FlipTopLeft, Amount: -titleShakeTiltAmount})

	maxTilt := 0.0
	for i := 0; i < 4; i++ {
		// Déformation proportionnelle au levier du survol
		wantX := flat.V[i].DstX + (hovered.V[i].DstX-flat.V[i].DstX)*titleShakeTiltAmount
		wantY := flat.V[i].DstY + (hovered.V[i].DstY-flat.V[i].DstY)*titleShakeTiltAmount
		if math.Abs(float64(tilted.V[i].DstX-wantX)) > 1e-4 || math.Abs(float64(tilted.V[i].DstY-wantY)) > 1e-4 {
			t.Errorf("Coin %d : déformation inclinée (%v,%v) attendue (%v,%v)", i, tilted.V[i].DstX, tilted.V[i].DstY, wantX, wantY)
		}
		// Inclinaison signée : balancement symétrique autour de la position au repos
		if math.Abs(float64(tilted.V[i].DstX+negative.V[i].DstX-2*flat.V[i].DstX)) > 1e-4 ||
			math.Abs(float64(tilted.V[i].DstY+negative.V[i].DstY-2*flat.V[i].DstY)) > 1e-4 {
			t.Errorf("Coin %d : l'inclinaison négative ne balance pas symétriquement", i)
		}
		d := math.Hypot(float64(tilted.V[i].DstX-flat.V[i].DstX), float64(tilted.V[i].DstY-flat.V[i].DstY))
		if d > maxTilt {
			maxTilt = d
		}
	}
	if maxTilt < 1.0 || maxTilt > 5.0 {
		t.Errorf("Amplitude du tremblement attendue (1 à 5 px), obtenue %.2f px", maxTilt)
	}

	// Le survol réel reste prioritaire sur l'inclinaison additionnelle.
	r.NotifyHover(id, entity.FlipBottomRight)
	r.hoverStates[id].Progress = 1.0
	both := r.generateIdleGeometry(tx, ty, id, clr, TileTilt{Dir: entity.FlipTopLeft, Amount: -1.0})
	hoverOnly := r.generateIdleGeometry(tx, ty, id, clr)
	for i := 0; i < 4; i++ {
		if both.V[i].DstX != hoverOnly.V[i].DstX || both.V[i].DstY != hoverOnly.V[i].DstY {
			t.Errorf("Coin %d : le survol doit primer sur le tremblement", i)
		}
	}
}

// TestTitleScreenIdleShake vérifie le tremblement intermittent de la tuile de
// l'écran titre : discret, déformant, uniquement quand le curseur est ailleurs,
// au repos et hors fenêtre de langue, avec arrêt immédiat au survol.
func TestTitleScreenIdleShake(t *testing.T) {
	am := assets.NewManager()
	r := NewBoardRenderer(am)
	ts := NewTitleScreen()
	ts.randSource = rand.New(rand.NewSource(42))
	ts.SelectRandomTile(am)

	rect := ts.GetTileRect()
	const outsideX, outsideY = 5, 5
	screen := ebiten.NewImage(1280, 720)

	// 1. Au repos, aucun tremblement avant le délai (3 à 5 s).
	if ts.ShakeMotion() != (TileMotion{}) {
		t.Error("Aucun tremblement ne doit être actif à l'ouverture")
	}
	if w := ts.tile.shakeWait; w < titleShakeIntervalMin || w > titleShakeIntervalMax {
		t.Errorf("Délai initial attendu entre %v et %v s, obtenu %v", titleShakeIntervalMin, titleShakeIntervalMax, w)
	}
	for i := 0; i < 60; i++ {
		ts.Update(outsideX, outsideY, r)
	}
	if ts.tile.shakeActive || ts.ShakeMotion() != (TileMotion{}) {
		t.Error("Aucun tremblement avant la fin du délai")
	}

	// 2. Curseur sur la tuile : aucun tremblement, même au terme du délai.
	ts.tile.shakeWait = 1.0 / 60.0
	for i := 0; i < 10; i++ {
		ts.Update(rect.X+10, rect.Y+10, r)
	}
	if ts.tile.shakeActive || ts.ShakeMotion() != (TileMotion{}) {
		t.Error("Le curseur sur la tuile doit empêcher le tremblement")
	}
	if w := ts.tile.shakeWait; w < titleShakeIntervalMin || w > titleShakeIntervalMax {
		t.Errorf("Le survol doit réinitialiser le délai entre %v et %v s, obtenu %v", titleShakeIntervalMin, titleShakeIntervalMax, w)
	}

	// 3. Curseur ailleurs : rafale oscillante, amortie, bornée et déformante.
	ts.tile.shakeWait = 1.0 / 60.0
	ts.Update(outsideX, outsideY, r)
	if !ts.tile.shakeActive {
		t.Fatal("Le tremblement doit se déclencher après le délai")
	}
	var sawPositive, sawNegative bool
	maxAmp := 0.0
	frames := 0
	for ts.tile.shakeActive {
		m := ts.ShakeMotion()
		if m.TiltAmount > 0 {
			sawPositive = true
		}
		if m.TiltAmount < 0 {
			sawNegative = true
		}
		if amp := math.Abs(float64(m.TiltAmount)) * 8.0; amp > maxAmp {
			maxAmp = amp
		}
		if math.Abs(float64(m.OffsetX)) > titleShakeOffsetMax+1e-6 || math.Abs(float64(m.OffsetY)) > titleShakeOffsetMax+1e-6 {
			t.Errorf("Translation hors limite : (%v, %v)", m.OffsetX, m.OffsetY)
		}
		ts.Render(screen, false, r)
		frames++
		if frames > 100 {
			t.Fatal("La rafale de tremblement ne se termine pas")
		}
		ts.Update(outsideX, outsideY, r)
	}
	if !sawPositive || !sawNegative {
		t.Error("L'inclinaison doit balancer dans les deux sens")
	}
	if maxAmp > 3.0 {
		t.Errorf("Déformation maximale attendue ≤ 3 px, obtenue %.2f px", maxAmp)
	}
	if ts.ShakeMotion() != (TileMotion{}) {
		t.Error("Le tremblement doit s'arrêter au terme de la rafale")
	}
	if w := ts.tile.shakeWait; w < titleShakeIntervalMin || w > titleShakeIntervalMax {
		t.Errorf("Nouveau délai attendu entre %v et %v s, obtenu %v", titleShakeIntervalMin, titleShakeIntervalMax, w)
	}

	// 4. Arrêt immédiat dès que le curseur revient sur la tuile.
	ts.tile.shakeWait = 1.0 / 60.0
	ts.Update(outsideX, outsideY, r)
	if !ts.tile.shakeActive {
		t.Fatal("Rafale attendue avant le test d'interruption")
	}
	ts.Update(rect.X+10, rect.Y+10, r)
	if ts.tile.shakeActive || ts.ShakeMotion() != (TileMotion{}) {
		t.Error("Le survol doit interrompre immédiatement le tremblement")
	}
	if w := ts.tile.shakeWait; w < titleShakeIntervalMin || w > titleShakeIntervalMax {
		t.Errorf("L'interruption doit réinitialiser le délai, obtenu %v", w)
	}

	// 5. Aucun tremblement pendant un flip, ni fenêtre de langue ouverte.
	startFlip(t, ts)
	ts.tile.shakeWait = 0
	for i := 0; i < 10 && ts.tile.Anim != nil; i++ {
		ts.Update(outsideX, outsideY, r)
		if ts.tile.shakeActive {
			t.Error("Aucun tremblement ne doit démarrer pendant un flip")
		}
	}
	ts.languageWindowOpen = true
	runFlip(ts, r)
	ts.tile.shakeWait = 0
	for i := 0; i < 10; i++ {
		ts.Update(outsideX, outsideY, r)
	}
	if ts.tile.shakeActive {
		t.Error("Aucun tremblement ne doit démarrer quand la fenêtre de langue est ouverte")
	}
}

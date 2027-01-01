package tutorial

import (
	"math"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/renderer"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestDirection4MappingRoundTrip(t *testing.T) {
	cases := []struct {
		dir Direction4
		idx int
	}{
		{DirUp, 0},
		{DirRight, 2},
		{DirDown, 4},
		{DirLeft, 6},
	}

	for _, tc := range cases {
		if got := direction4To8(tc.dir); got != tc.idx {
			t.Errorf("direction4To8(%v) = %d, want %d", tc.dir, got, tc.idx)
		}
		if got := direction8To4(tc.idx); got != tc.dir {
			t.Errorf("direction8To4(%d) = %v, want %v", tc.idx, got, tc.dir)
		}
		// Vérifie la gestion des indices négatifs / > 8
		if got := direction8To4(tc.idx - 8); got != tc.dir {
			t.Errorf("direction8To4(%d) = %v, want %v", tc.idx-8, got, tc.dir)
		}
	}
}

func TestZoneResultAllOrientations(t *testing.T) {
	// Table explicite pour les 4 orientations × 8 zones.
	expected := map[Direction4][8]Direction4{
		DirUp: {
			DirDown,  // N  (pointé)       -> 180°
			DirLeft,  // NE (angle horaire)-> 90° anti-horaire
			DirUp,    // E  (adjacent)     -> conservé
			DirRight, // SE (opp. CCW)     -> 90° horaire
			DirDown,  // S  (opposé)       -> 180°
			DirLeft,  // SW (opp. CW)      -> 90° anti-horaire
			DirUp,    // W  (adjacent)     -> conservé
			DirRight, // NW (angle CCW)    -> 90° horaire
		},
		DirRight: {
			DirRight, // N  (adjacent)
			DirDown,  // NE (angle CCW)    -> 90° horaire
			DirLeft,  // E  (pointé)       -> 180°
			DirUp,    // SE (angle CW)     -> 90° anti-horaire
			DirRight, // S  (adjacent)
			DirDown,  // SW (opp. CCW)     -> 90° horaire
			DirLeft,  // W  (opposé)       -> 180°
			DirUp,    // NW (opp. CW)      -> 90° anti-horaire
		},
		DirDown: {
			DirUp,    // N  (opposé)       -> 180°
			DirRight, // NE (opp. CW)      -> 90° anti-horaire
			DirDown,  // E  (adjacent)
			DirLeft,  // SE (angle CCW)    -> 90° horaire
			DirUp,    // S  (pointé)       -> 180°
			DirRight, // SW (angle CW)     -> 90° anti-horaire
			DirDown,  // W  (adjacent)
			DirLeft,  // NW (opp. CCW)     -> 90° horaire
		},
		DirLeft: {
			DirLeft,  // N  (adjacent)
			DirUp,    // NE (opp. CCW)     -> 90° horaire
			DirRight, // E  (opposé)       -> 180°
			DirDown,  // SE (opp. CW)      -> 90° anti-horaire
			DirLeft,  // S  (adjacent)
			DirUp,    // SW (angle CCW)    -> 90° horaire
			DirRight, // W  (pointé)       -> 180°
			DirDown,  // NW (angle CW)     -> 90° anti-horaire
		},
	}

	for dir, wantArr := range expected {
		for side := IndicatorSide(0); side < indicatorSideCount; side++ {
			got := ZoneResult(dir, side)
			if got != wantArr[side] {
				t.Errorf("ZoneResult(%v, side=%d) = %v, want %v", dir, side, got, wantArr[side])
			}
		}
	}
}

func TestCrownLayoutNoOverlap(t *testing.T) {
	i18n.Default.SetLanguage("fr")
	m := NewTutorialManager()
	am := assets.NewManager()
	r := renderer.NewBoardRenderer(am)
	ex := NewExercise(r, m, am)

	layout := CrownLayout(ex.centerX, ex.centerY, ex.tileSize, crownGap)
	tile := ex.tileRect()

	overlaps := func(a, b Rect) bool {
		return a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y
	}

	var iconBoxes [indicatorSideCount]Rect
	var labelBoxes [indicatorSideCount]Rect

	for i := 0; i < int(indicatorSideCount); i++ {
		ir := layout[i]
		iconBoxes[i] = Rect{X: ir.IconX, Y: ir.IconY, W: crownIconSize, H: crownIconSize}

		if overlaps(iconBoxes[i], tile) {
			t.Errorf("Icon %d overlaps central tile: icon=%+v tile=%+v", i, iconBoxes[i], tile)
		}

		label := ResultingLabel(ir.Side, DirUp)
		tw := float64(textutil.MeasureWidth(label))
		var lx float64
		switch ir.Side {
		case IndicatorSideTop, IndicatorSideBottom:
			lx = ex.centerX - tw/2
		case IndicatorSideTopRight, IndicatorSideRight, IndicatorSideBottomRight:
			lx = ir.IconX + crownIconSize + crownLabelGap
		case IndicatorSideTopLeft, IndicatorSideLeft, IndicatorSideBottomLeft:
			lx = ir.IconX - crownLabelGap - tw
		}
		labelBoxes[i] = Rect{X: lx, Y: ir.LabelY, W: tw, H: 20}

		if overlaps(labelBoxes[i], tile) {
			t.Errorf("Label %d (%q) overlaps central tile", i, label)
		}
		if overlaps(labelBoxes[i], ex.backBtn) {
			t.Errorf("Label %d (%q) overlaps bottom buttons", i, label)
		}
		if labelBoxes[i].Y < 180 {
			t.Errorf("Label %d (%q) too close to top instruction/feedback (Y=%v)", i, label, labelBoxes[i].Y)
		}
	}

	for i := 0; i < int(indicatorSideCount); i++ {
		for j := 0; j < int(indicatorSideCount); j++ {
			if overlaps(labelBoxes[i], iconBoxes[j]) {
				t.Errorf("Label %d overlaps icon %d", i, j)
			}
			if i != j && overlaps(labelBoxes[i], labelBoxes[j]) {
				t.Errorf("Label %d overlaps label %d", i, j)
			}
			if i != j && overlaps(iconBoxes[i], iconBoxes[j]) {
				t.Errorf("Icon %d overlaps icon %d", i, j)
			}
		}
	}
}

func TestSideFromClick(t *testing.T) {
	cx, cy, tileSize := 640.0, 395.0, 80.0

	// Centre de la tuile : ne doit PAS renvoyer un côté de couronne
	if got := SideFromClick(int(cx), int(cy), cx, cy, tileSize); got != indicatorSideCount {
		t.Errorf("Click on tile center returned %v, want %v", got, indicatorSideCount)
	}
	if got := SideFromClick(int(cx+10), int(cy-10), cx, cy, tileSize); got != indicatorSideCount {
		t.Errorf("Click inside tile returned %v, want %v", got, indicatorSideCount)
	}

	// Clic sur le centre de chacune des 8 icônes
	layout := CrownLayout(cx, cy, tileSize, crownGap)
	for i := 0; i < int(indicatorSideCount); i++ {
		mx := int(layout[i].IconX + crownIconSize/2)
		my := int(layout[i].IconY + crownIconSize/2)
		if got := SideFromClick(mx, my, cx, cy, tileSize); got != layout[i].Side {
			t.Errorf("Click on icon %d (%d,%d) returned %v, want %v", i, mx, my, got, layout[i].Side)
		}
	}

	// Clic dans les 8 secteurs autour de la tuile (y compris quand les icônes sont masquées)
	sectors := []struct {
		dx, dy int
		want   IndicatorSide
	}{
		{0, -100, IndicatorSideTop},
		{100, -100, IndicatorSideTopRight},
		{100, 0, IndicatorSideRight},
		{100, 100, IndicatorSideBottomRight},
		{0, 100, IndicatorSideBottom},
		{-100, 100, IndicatorSideBottomLeft},
		{-100, 0, IndicatorSideLeft},
		{-100, -100, IndicatorSideTopLeft},
	}
	for _, s := range sectors {
		if got := SideFromClick(int(cx)+s.dx, int(cy)+s.dy, cx, cy, tileSize); got != s.want {
			t.Errorf("Sector (%d,%d) returned %v, want %v", s.dx, s.dy, got, s.want)
		}
	}
}

func TestTutorialManagerProgression(t *testing.T) {
	m := NewTutorialManager()

	// Jamais de répétition immédiate de la même consigne
	prev := m.CurrentInstruction
	for i := 0; i < 50; i++ {
		m.PickNewInstruction()
		if m.CurrentInstruction == prev {
			t.Fatalf("Instruction repeated immediately: %v", prev)
		}
		prev = m.CurrentInstruction
	}

	checkEffects := func(want ...Effect) {
		t.Helper()
		if len(m.ActiveEffects) != len(want) {
			t.Fatalf("Level %d: effects = %v, want %v", m.Level, m.ActiveEffects, want)
		}
		for i, e := range want {
			if m.ActiveEffects[i] != e {
				t.Errorf("Level %d: effects = %v, want %v", m.Level, m.ActiveEffects, want)
			}
		}
	}
	advanceTo := func(level int) {
		t.Helper()
		for m.Level < level {
			m.NextLevel()
		}
		if m.Level != level {
			t.Fatalf("Expected level %d, got %d", level, m.Level)
		}
	}
	// 3 succès débloquent le niveau suivant sans interrompre les exercices.
	winThree := func(wantUnlocked int) {
		t.Helper()
		for i := 0; i < 3; i++ {
			m.RegisterSuccess()
		}
		if m.MaxUnlockedLevel != wantUnlocked {
			t.Errorf("Level %d: MaxUnlockedLevel = %d, want %d", m.Level, m.MaxUnlockedLevel, wantUnlocked)
		}
		if m.State != StateSuccess || m.SuccessTimer <= 0 {
			t.Errorf("Level %d: exercises should continue after threshold (state=%v timer=%v)", m.Level, m.State, m.SuccessTimer)
		}
	}

	// Niveau 1 : sans dos, indications visibles.
	if m.HasBack || !m.ShowIndicators {
		t.Fatalf("Level 1 unexpected state: HasBack=%v ShowIndicators=%v", m.HasBack, m.ShowIndicators)
	}
	checkEffects()
	winThree(2)

	// Niveau 2 : dos introduit, indications visibles.
	advanceTo(2)
	if !m.HasBack || !m.ShowIndicators {
		t.Fatalf("Level 2 unexpected state: HasBack=%v ShowIndicators=%v", m.HasBack, m.ShowIndicators)
	}
	checkEffects()
	winThree(3)

	// Niveau 3 : couronne masquée au lancement, réaffichée sur erreur.
	advanceTo(3)
	if !m.HasBack || m.ShowIndicators {
		t.Fatalf("Level 3 initial unexpected state: HasBack=%v ShowIndicators=%v", m.HasBack, m.ShowIndicators)
	}
	m.RegisterError()
	if !m.ShowIndicators {
		t.Errorf("Level 3: expected indicators to reappear after error")
	}
	winThree(4)
	if m.ShowIndicators {
		t.Errorf("Level 3: expected indicators to hide again after success")
	}

	// Niveau 4 : attaque seule, couronne masquée au lancement puis visible sur erreur.
	advanceTo(4)
	checkEffects()
	if !m.HasActiveAttackLevel() {
		t.Fatalf("Level 4: expected attack")
	}
	if m.ShowIndicators {
		t.Errorf("Level 4: crown should be hidden at launch")
	}
	m.RegisterError()
	if !m.ShowIndicators {
		t.Errorf("Level 4: crown should reappear after error (attack level included)")
	}
	m.EndAttack()
	m.RegisterSuccess()
	if !m.IsAttacking {
		t.Errorf("Level 4: expected IsAttacking=true after 1 success")
	}
	winThree(5)
	if !m.IsAttacking {
		t.Errorf("Level 4: attack should still run after threshold")
	}
	m.EndAttack()
	if m.IsAttacking {
		t.Errorf("Level 4: EndAttack should stop the attack")
	}

	// Niveau 5 : Invert seul (pas d'attaque).
	advanceTo(5)
	checkEffects(EffectInvert)
	if m.HasActiveAttackLevel() {
		t.Errorf("Level 5: no attack expected")
	}
	winThree(6)

	// Niveau 6 : Invert + attaque.
	advanceTo(6)
	checkEffects(EffectInvert)
	if !m.HasActiveAttackLevel() {
		t.Errorf("Level 6: attack expected")
	}
	winThree(7)
	m.EndAttack()

	// Niveau 7 : Bulle seule.
	advanceTo(7)
	checkEffects(EffectBubble)
	if m.HasActiveAttackLevel() {
		t.Errorf("Level 7: no attack expected")
	}
	winThree(8)

	// Niveau 8 : Bulle + attaque.
	advanceTo(8)
	checkEffects(EffectBubble)
	if !m.HasActiveAttackLevel() {
		t.Errorf("Level 8: attack expected")
	}
	winThree(9)
	m.EndAttack()

	// Niveau 9 : Flou seul.
	advanceTo(9)
	checkEffects(EffectBlur)
	if m.HasActiveAttackLevel() {
		t.Errorf("Level 9: no attack expected")
	}
	winThree(10)

	// Niveau 10 : Flou + attaque ; débloque le niveau 11.
	advanceTo(10)
	checkEffects(EffectBlur)
	if !m.HasActiveAttackLevel() {
		t.Errorf("Level 10: attack expected")
	}
	winThree(11)
	m.EndAttack()

	// Niveau 11 : tous les effets, sans attaque, couronne masquée puis révélée sur erreur.
	advanceTo(11)
	checkEffects(EffectBubble, EffectBlur, EffectInvert)
	if m.HasActiveAttackLevel() {
		t.Errorf("Level 11: no attack expected")
	}
	if m.ShowIndicators {
		t.Errorf("Level 11: crown should be hidden at launch")
	}
	m.RegisterError()
	if !m.ShowIndicators {
		t.Errorf("Level 11: crown should reappear after error")
	}
	winThree(12)

	// Niveau 12 : tous les effets + attaque, palier maximal.
	advanceTo(12)
	checkEffects(EffectBubble, EffectBlur, EffectInvert)
	if !m.HasActiveAttackLevel() {
		t.Errorf("Level 12: attack expected")
	}
	winThree(12)
	m.EndAttack()
	m.NextLevel()
	if m.Level != 12 {
		t.Errorf("Level should stay at 12, got %d", m.Level)
	}

	// Verrouillage des paliers : 12 débloqué, 13 ignoré, 0 invalide.
	m.UnlockLevel(13)
	if m.MaxUnlockedLevel != 12 {
		t.Errorf("MaxUnlockedLevel = %d, want 12 (no level above 12)", m.MaxUnlockedLevel)
	}
	if !m.IsLevelUnlocked(12) || m.IsLevelUnlocked(13) || m.IsLevelUnlocked(0) {
		t.Errorf("IsLevelUnlocked should accept 1..12 only: 12=%v 13=%v 0=%v",
			m.IsLevelUnlocked(12), m.IsLevelUnlocked(13), m.IsLevelUnlocked(0))
	}

	// Reset : retour propre à StateWaiting niveau 1 sans effets.
	m.Reset()
	if m.Level != 1 || m.State != StateWaiting || len(m.ActiveEffects) != 0 || m.IsAttacking {
		t.Errorf("Reset did not restore clean initial state: %+v", m)
	}
}

// tileClickPointForFlip retourne un point local (dans la tuile) qui, via
// entity.CalculateFlipDirection, produit le FlipDirection attendu.
func tileClickPointForFlip(size int, f entity.FlipDirection) (int, int) {
	lo, hi := size*10/100, size*90/100
	switch f {
	case entity.FlipTopLeft:
		return lo, lo
	case entity.FlipTop:
		return size / 2, lo
	case entity.FlipTopRight:
		return hi, lo
	case entity.FlipRight:
		return hi, size / 2
	case entity.FlipBottomRight:
		return hi, hi
	case entity.FlipBottom:
		return size / 2, hi
	case entity.FlipBottomLeft:
		return lo, hi
	case entity.FlipLeft:
		return lo, size / 2
	default:
		return size / 2, size / 2
	}
}

func TestExerciseClickCycleAndRender(t *testing.T) {
	i18n.Default.SetLanguage("fr")
	m := NewTutorialManager()
	am := assets.NewManager()
	r := renderer.NewBoardRenderer(am)
	ex := NewExercise(r, m, am)

	backCalled := false
	ex.SetCallbacks(func() { backCalled = true })

	ex.Start()
	if m.State != StatePlayerTurn || !m.ShowIndicators {
		t.Fatalf("Expected StatePlayerTurn and ShowIndicators=true at start")
	}

	// Trouve une zone produisant l'orientation attendue
	var targetSide IndicatorSide
	for s := IndicatorSide(0); s < indicatorSideCount; s++ {
		if ZoneResult(m.CurrentOrientation, s) == m.CurrentInstruction {
			targetSide = s
			break
		}
	}

	// Les flèches sont informatives : on clique sur la tuile, dans le secteur
	// correspondant au flip attendu (comme sur le plateau de jeu).
	layout := CrownLayout(ex.centerX, ex.centerY, ex.tileSize, crownGap)
	tileRect := ex.tileRect()
	localX, localY := tileClickPointForFlip(int(ex.tileSize), layout[targetSide].Flip)
	mx := int(tileRect.X) + localX
	my := int(tileRect.Y) + localY

	if !ex.HandleClick(mx, my) {
		t.Fatalf("Expected HandleClick on tile for side %d (flip %v) to succeed", targetSide, layout[targetSide].Flip)
	}
	// Au clic : indications masquées pendant l'animation
	if m.ShowIndicators {
		t.Errorf("Expected ShowIndicators=false immediately on click during flip animation")
	}
	if !ex.animActive {
		t.Errorf("Expected flip animation to be active")
	}

	// Avance l'animation jusqu'à la fin (dérivé de flipDuration)
	maxFrames := int(math.Ceil(flipDuration*60.0)) + 5
	for i := 0; i < maxFrames && ex.animActive; i++ {
		ex.Update(1.0 / 60.0)
	}
	if ex.animActive {
		t.Fatalf("Flip animation did not complete: progress=%v speed=%v state=%v", ex.anim.Progress, ex.anim.Speed, m.State)
	}
	if m.State != StateSuccess {
		t.Errorf("Expected StateSuccess after matching flip, got %v", m.State)
	}
	if ex.feedbackMessage1 == "" {
		t.Errorf("Expected feedbackMessage1 to be set after flip")
	}
	// Les indications réapparaissent au niveau 1 après la fin du flip
	if !m.ShowIndicators {
		t.Errorf("Expected ShowIndicators=true after flip end on Level 1")
	}

	// Rendu sans panique sur niveau 1, niveau 4 (zone de menace + impact + lunge),
	// niveau 6 (Invert + attaque) et niveau 10 (Flou + attaque).
	screen := ebiten.NewImage(ui.ScreenWidth, ui.ScreenHeight)
	ex.Render(screen, am)

	m.Level = 4
	m.ApplyLevelRules()
	m.CurrentOrientation = DirRight
	ex.tileRevealed = true
	// Sans ancre menacée, le lunge suit l'orientation de la tuile (droite).
	m.AnchorSet = false
	m.StartAttack()
	ex.Update(0.08) // pic du lunge (~20% de 25 ticks = 0.083s)
	lx, ly := ex.attackLungeOffset()
	if lx <= 0 || ly != 0 {
		t.Errorf("Expected positive X lunge offset for DirRight attack, got (%v, %v)", lx, ly)
	}
	ex.Render(screen, am)
	m.EndAttack()

	// Marqueurs de menace : attaque manquée = 3 blancs, attaque touchée =
	// 2 blancs (la direction de l'impact est remplacée par le rouge).
	if got := len(ex.attackThreatDirections()); got != 3 {
		t.Errorf("Missed attack: expected 3 white threat markers, got %d", got)
	}
	m.CurrentOrientation = DirRight
	m.Anchor = player.BorderRight
	m.AnchorSet = true
	m.HitPlayer = true
	hitDir := AnchorToDirection8(m.Anchor)
	dirs := ex.attackThreatDirections()
	if len(dirs) != 2 {
		t.Errorf("Hit attack: expected 2 white threat markers, got %d", len(dirs))
	}
	for _, d := range dirs {
		if d == hitDir {
			t.Errorf("Hit attack: white marker must not be drawn on impact direction %d", d)
		}
	}
	ex.Render(screen, am)
	m.EndAttack()

	// Sans ancre connue, aucune direction ne peut être retirée.
	m.AnchorSet = false
	if got := len(ex.attackThreatDirections()); got != 3 {
		t.Errorf("Hit flag without anchor: expected 3 white markers, got %d", got)
	}
	m.HitPlayer = false

	m.Level = 6
	m.ApplyLevelRules()
	ex.Update(0.1)
	ex.Render(screen, am)

	m.Level = 10
	m.ApplyLevelRules()
	ex.Update(0.1)
	ex.Render(screen, am)

	// Clic Retour : reset propre StateWaiting + arrêt des effets
	bx := int(ex.backBtn.X + ex.backBtn.W/2)
	by := int(ex.backBtn.Y + ex.backBtn.H/2)
	if !ex.HandleClick(bx, by) {
		t.Fatalf("Expected back button click to be handled")
	}
	if !backCalled {
		t.Errorf("Expected onBack callback to be called")
	}
	if m.State != StateWaiting || len(m.ActiveEffects) != 0 || ex.animActive || ex.feedbackMessage1 != "" || ex.feedbackMessage2 != "" {
		t.Errorf("Expected clean reset after Back click, got state=%v effects=%v anim=%v msg1=%q msg2=%q",
			m.State, m.ActiveEffects, ex.animActive, ex.feedbackMessage1, ex.feedbackMessage2)
	}

	// Vérifie que ZoneFlip reste cohérent avec FlipToSide
	for s := IndicatorSide(0); s < indicatorSideCount; s++ {
		f := ZoneFlip(DirUp, s)
		if f != entity.FlipDirection(s) {
			t.Errorf("ZoneFlip(DirUp, %d) = %v, want %v", s, f, entity.FlipDirection(s))
		}
	}
}

// TestTutorialScreenCallbacks vérifie l'écran de sélection : survol, clic sur
// l'exercice et clic sur le bouton Retour, sans dépendre de l'application.
func TestTutorialScreenCallbacks(t *testing.T) {
	s := NewTutorialScreen()
	started, back := false, false
	s.SetCallbacks(func() { started = true }, func() { back = true })

	exX := int(s.exerciseBtn.X + s.exerciseBtn.W/2)
	exY := int(s.exerciseBtn.Y + s.exerciseBtn.H/2)
	s.Update(exX, exY)
	if s.hoverButton != "exercise" {
		t.Errorf("Hover exercise expected, got %q", s.hoverButton)
	}
	if !s.HandleClick(exX, exY) || !started {
		t.Error("Click on exercise button should call OnStartExercise")
	}

	backX := int(s.backBtn.X + s.backBtn.W/2)
	backY := int(s.backBtn.Y + s.backBtn.H/2)
	s.Update(backX, backY)
	if s.hoverButton != "back" {
		t.Errorf("Hover back expected, got %q", s.hoverButton)
	}
	if !s.HandleClick(backX, backY) || !back {
		t.Error("Click on back button should call OnBack")
	}

	if s.HandleClick(5, 700) {
		t.Error("Click outside buttons should not be consumed")
	}
	screen := ebiten.NewImage(ui.ScreenWidth, ui.ScreenHeight)
	s.Render(screen)
}

func TestExerciseBackButtonMatchesOtherBackButtons(t *testing.T) {
	am := assets.NewManager()
	r := renderer.NewBoardRenderer(am)
	ex := NewExercise(r, NewTutorialManager(), am)
	s := NewTutorialScreen()
	if ex.backBtn != s.backBtn {
		t.Errorf("bouton back de l'exercice %+v différent de l'écran tutoriel %+v", ex.backBtn, s.backBtn)
	}
}

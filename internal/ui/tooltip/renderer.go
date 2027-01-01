package tooltip

import (
	"image/color"
	"math"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	tooltipPadding      = 8
	tooltipLineHeight   = 18
	tooltipMaxTextWidth = 300
)

// tooltipBoxHeight calcule une hauteur de cartouche à marges égales.
func tooltipBoxHeight(lineCount, ascent, descent int) int {
	if lineCount < 1 {
		lineCount = 1
	}
	return 2*tooltipPadding + ascent + descent + (lineCount-1)*tooltipLineHeight
}

// Flags décrit les troubles qui altèrent uniquement l'affichage de l'infobulle.
type Flags struct {
	Aphasia bool
	Agnosia bool
	Amnesia bool
	Vertigo bool
	Invert  bool
}

// Renderer gère le délai d'apparition, le positioning, le clamping et les
// glitches visuels des infobulles.
type Renderer struct {
	delay     float64
	hoverTime float64
	key       string
	target    Target
	content   Content
	x, y      int
	active    bool
	toggled   bool
	frame        int
	cooldown     int
	hideInFrames int // Fermeture différée après relâchement d'un appui long
	blocked      []Rect

	pixel *ebiten.Image
}

// Rect décrit une zone dans l'espace logique réel de la fenêtre.
type Rect struct {
	X, Y, W, H int
}

func (r Rect) right() int  { return r.X + r.W }
func (r Rect) bottom() int { return r.Y + r.H }

// SetBlockedRects définit les zones HUD que les infobulles doivent éviter.
func (r *Renderer) SetBlockedRects(rects []Rect) {
	r.blocked = append(r.blocked[:0], rects...)
}

// NewRenderer crée un renderer avec un délai de 0,3 s par défaut.
func NewRenderer() *Renderer {
	pixel := ebiten.NewImage(1, 1)
	pixel.Fill(color.White)
	return &Renderer{delay: 0.3, pixel: pixel}
}

// Clear ferme immédiatement l'infobulle (changement d'écran).
func (r *Renderer) Clear() {
	r.key = ""
	r.target = Target{}
	r.content = Content{}
	r.hoverTime = 0
	r.active = false
	r.toggled = false
	r.hideInFrames = 0
}

// ScheduleClear programme la fermeture de l'infobulle après frames frames,
// même si Update() n'est pas appelé (mode tactile sans survol souris).
func (r *Renderer) ScheduleClear(frames int) {
	if frames < 0 {
		frames = 0
	}
	r.hideInFrames = frames
}

// SetDelay permet de régler le délai au survol (tests, accessibilité).
func (r *Renderer) SetDelay(delay float64) {
	if delay < 0 {
		delay = 0
	}
	r.delay = delay
}

// NotifyError applique un cooldown anti-spam après un message d'erreur.
func (r *Renderer) NotifyError(frames int) {
	if frames > r.cooldown {
		r.cooldown = frames
	}
}

// Update fait progresser le délai au survol et mémorise la position curseur.
func (r *Renderer) Update(dt float64, target Target, content Content, x, y int) {
	if r.cooldown > 0 {
		r.cooldown--
	}
	r.frame++
	r.x, r.y = x, y

	key := targetKey(target)
	if key != r.key {
		r.key = key
		r.target = target
		r.content = content
		r.hoverTime = dt
		r.active = r.delay <= 0 && !content.Empty
		r.toggled = false
		r.hideInFrames = 0
		return
	}
	r.content = content
	if r.toggled {
		return
	}
	r.hoverTime += dt
	if r.hoverTime >= r.delay && !content.Empty {
		r.active = true
	}
}

// ToggleAt active/désactive immédiatement l'infobulle (appui long tactile).
func (r *Renderer) ToggleAt(target Target, content Content, x, y int) {
	key := targetKey(target)
	if r.key == key && r.active {
		r.active = false
		r.toggled = false
		return
	}
	r.key = key
	r.target = target
	r.content = content
	r.x, r.y = x, y
	r.active = !content.Empty
	r.toggled = r.active
	r.hideInFrames = 0
}

// Draw dessine l'infobulle au-dessus de tout le reste, avec clamping écran.
func (r *Renderer) Draw(screen *ebiten.Image, flags Flags) {
	if r.hideInFrames > 0 {
		r.hideInFrames--
		if r.hideInFrames == 0 {
			r.Clear()
			return
		}
	}
	if !r.active || r.content.Empty || r.cooldown > 0 || screen == nil {
		return
	}

	w, h := 1280, 720
	if b := screen.Bounds(); b.Dx() > 0 && b.Dy() > 0 {
		w, h = b.Dx(), b.Dy()
	}
	// textutil.Draw traite y comme une ligne de base : sans ce décalage, le
	// premier texte vient coller (et déborder) au bord supérieur du panneau.
	metrics := textutil.Face.Metrics()
	ascent := int(metrics.HAscent)
	descent := int(metrics.HDescent)

	title := r.content.Title
	lines := make([]string, 0, len(r.content.Lines)+1)
	lines = append(lines, title)
	for _, line := range r.content.Lines {
		if line.Visible {
			lines = append(lines, line.Text)
		}
	}

	if flags.Agnosia {
		title = i18n.T("tooltip.anonymous")
		lines[0] = title
	}
	if flags.Aphasia {
		for i := range lines {
			lines[i] = glitchText(lines[i], r.frame)
		}
	}

	wrapped := make([]string, 0, len(lines)*2)
	for _, line := range lines {
		parts := textutil.WrapText(line, tooltipMaxTextWidth)
		if len(parts) == 0 {
			parts = []string{""}
		}
		wrapped = append(wrapped, parts...)
	}

	textW := 0
	for _, line := range wrapped {
		if m := textutil.MeasureWidth(line); m > textW {
			textW = m
		}
	}
	// On réserve la place du badge pour qu'il ne recouvre pas le titre.
	badgeW := 0
	if r.content.StatusLabel != "" {
		badgeW = textutil.MeasureWidth(r.content.StatusLabel) + 12
		textW += badgeW
	}
	boxW := textW + tooltipPadding*2
	// Marges haute et basse identiques ; le badge est aligné sur la première ligne.
	topPad := tooltipPadding
	boxH := tooltipBoxHeight(len(wrapped), ascent, descent)

	x := clampInt(r.x+14, 8, w-boxW-8)
	y := clampInt(r.y+14, 8, h-boxH-8)
	if r.target.Kind == KindActionButton || r.target.Kind == KindExit {
		var ok bool
		x, y, ok = solvePosition(r.x, r.y, boxW, boxH, w, h, r.blocked)
		if !ok {
			return
		}
		if flags.Vertigo {
			jitterX := clampInt(x+int(math.Sin(float64(r.frame)*0.3)*4), 8, w-boxW-8)
			jitterY := clampInt(y+int(math.Cos(float64(r.frame)*0.27)*3), 8, h-boxH-8)
			if positionValid(jitterX, jitterY, boxW, boxH, w, h, r.blocked) {
				x, y = jitterX, jitterY
			}
		}
	} else if flags.Vertigo {
		x = clampInt(x+int(math.Sin(float64(r.frame)*0.3)*4), 8, w-boxW-8)
		y = clampInt(y+int(math.Cos(float64(r.frame)*0.27)*3), 8, h-boxH-8)
	}

	bg := color.RGBA{18, 18, 28, 235}
	border := color.RGBA{140, 150, 210, 255}
	if flags.Invert {
		bg, border = color.RGBA{237, 237, 227, 235}, color.RGBA{115, 105, 45, 255}
	}
	r.fillRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), bg)
	r.strokeRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), 1, border)

	var textColor color.Color = color.RGBA{240, 240, 255, 255}
	if flags.Agnosia {
		textColor = color.White
	}
	if flags.Invert {
		textColor = color.RGBA{20, 20, 35, 255}
	}
	for i, line := range wrapped {
		textutil.Draw(screen, line, x+tooltipPadding, y+topPad+ascent+i*tooltipLineHeight, textColor)
	}

	if badgeW > 0 {
		bx := x + boxW - tooltipPadding - badgeW
		by := y + topPad // aligné avec la première ligne de texte
		bw := float32(badgeW)
		badgeBg := color.RGBA{120, 40, 40, 220}
		badgeText := color.RGBA{255, 190, 190, 255}
		if r.content.StatusActive {
			badgeBg = color.RGBA{40, 100, 60, 220}
			badgeText = color.RGBA{190, 255, 200, 255}
		}
		r.fillRect(screen, float32(bx), float32(by), bw, float32(tooltipLineHeight), badgeBg)
		textutil.Draw(screen, r.content.StatusLabel, bx+6, by+ascent, badgeText)
	}
}

func solvePosition(cursorX, cursorY, boxW, boxH, screenW, screenH int, blocked []Rect) (int, int, bool) {
	const margin = 8
	const offset = 14
	angle := math.Atan2(float64(screenH/2-cursorY), float64(screenW/2-cursorX))
	candidates := [][2]int{
		{cursorX - boxW/2, cursorY - boxH - offset},
		{cursorX - boxW/2, cursorY + offset},
		{cursorX - boxW - offset, cursorY - boxH/2},
		{cursorX + offset, cursorY - boxH/2},
		{cursorX - boxW - offset, cursorY - boxH - offset},
		{cursorX + offset, cursorY - boxH - offset},
		{cursorX - boxW - offset, cursorY + offset},
		{cursorX + offset, cursorY + offset},
	}

	bestX, bestY, bestScore := 0, 0, math.Inf(1)
	found := false
	for i, candidate := range candidates {
		box := Rect{X: candidate[0], Y: candidate[1], W: boxW, H: boxH}
		overlap := blockedOverlap(box, blocked)
		if overlap > 0 {
			continue
		}
		offscreen := outOfBounds(candidate[0], candidate[1], boxW, boxH, screenW, screenH, margin)
		if offscreen > 0 {
			continue
		}
		candidateAngle := math.Atan2(float64(candidate[1]-cursorY), float64(candidate[0]-cursorX))
		angleDelta := math.Abs(candidateAngle - angle)
		distance := math.Abs(float64(candidate[0]-cursorX)) + math.Abs(float64(candidate[1]-cursorY))
		score := distance + angleDelta*2 + float64(i)*0.0001
		if !found || score < bestScore {
			found = true
			bestScore = score
			bestX, bestY = candidate[0], candidate[1]
		}
	}
	if found {
		return bestX, bestY, true
	}

	// Clamp final limité aux candidats proches, sans recherche qui téléporte à travers le HUD.
	maxX := screenW - boxW - margin
	maxY := screenH - boxH - margin
	for _, candidate := range candidates {
		xs := []int{clampInt(candidate[0], margin, maxX), margin, maxX}
		ys := []int{clampInt(candidate[1], margin, maxY), margin, maxY}
		for _, x := range xs {
			for _, y := range ys {
				if positionValid(x, y, boxW, boxH, screenW, screenH, blocked) {
					return x, y, true
				}
			}
		}
	}
	return 0, 0, false
}

func blockedOverlap(box Rect, blocked []Rect) int {
	area := 0
	for _, zone := range blocked {
		left := maxInt(box.X, zone.X)
		top := maxInt(box.Y, zone.Y)
		right := minInt(box.right(), zone.right())
		bottom := minInt(box.bottom(), zone.bottom())
		if right > left && bottom > top {
			area += (right - left) * (bottom - top)
		}
	}
	return area
}

func outOfBounds(x, y, boxW, boxH, screenW, screenH, margin int) int {
	overflow := 0
	if x < margin {
		overflow += margin - x
	}
	if y < margin {
		overflow += margin - y
	}
	if x+boxW > screenW-margin {
		overflow += x + boxW - (screenW - margin)
	}
	if y+boxH > screenH-margin {
		overflow += y + boxH - (screenH - margin)
	}
	return overflow
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func positionValid(x, y, boxW, boxH, screenW, screenH int, blocked []Rect) bool {
	const margin = 8
	if x < margin || y < margin || x+boxW > screenW-margin || y+boxH > screenH-margin {
		return false
	}
	box := Rect{X: x, Y: y, W: boxW, H: boxH}
	for _, zone := range blocked {
		if box.X < zone.right() && box.right() > zone.X &&
			box.Y < zone.bottom() && box.bottom() > zone.Y {
			return false
		}
	}
	return true
}

func (r *Renderer) fillRect(dst *ebiten.Image, x, y, w, h float32, clr color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(h))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	dst.DrawImage(r.pixel, op)
}

func (r *Renderer) strokeRect(dst *ebiten.Image, x, y, w, h, t float32, clr color.Color) {
	r.fillRect(dst, x, y, w, t, clr)
	r.fillRect(dst, x, y+h-t, w, t, clr)
	r.fillRect(dst, x, y, t, h, clr)
	r.fillRect(dst, x+w-t, y, t, h, clr)
}

func glitchText(text string, frame int) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return text
	}
	symbols := []rune{'@', '#', '$', '!', '%', '&', '*', '?', '0', '3', '4', '7'}
	count := len(runes)/4 + 1
	for i := 0; i < count; i++ {
		idx := (frame*7 + i*13) % len(runes)
		runes[idx] = symbols[(frame+i)%len(symbols)]
	}
	return string(runes)
}

func targetKey(t Target) string {
	return string(rune(int(t.Kind))) + "|" + t.ID + "|" + fmtInt(t.Index)
}

func fmtInt(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	buf := [20]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func clampInt(v, min, max int) int {
	if max < min {
		return min
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

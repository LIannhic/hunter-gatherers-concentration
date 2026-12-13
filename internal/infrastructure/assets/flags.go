// Package assets - Drapeaux générés procéduralement pour l'internationalisation
//
// ⚠️  ASSETS TEMPORAIRES / PLACEHOLDERS
// Ces drapeaux sont générés procéduralement avec fonds transparents
// pour l'interface de sélection de langue. À remplacer par des sprites
// finaux avant la release si nécessaire.
//
// TODO: Remplacer par des assets finaux avant release
package assets

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// FlagPalette contient les couleurs principales d'un drapeau
type FlagPalette struct {
	Primary   color.Color
	Secondary color.Color
	Accent    color.Color
	Border    color.Color
}

var (
	// FrancePalette - Bleu, blanc, rouge
	FrancePalette = FlagPalette{
		Primary:   color.RGBA{0, 38, 127, 255},
		Secondary: color.RGBA{255, 255, 255, 255},
		Accent:    color.RGBA{206, 17, 38, 255},
		Border:    color.RGBA{40, 40, 45, 220},
	}

	// UKPalette - Union Jack (bleu nuit, blanc, rouge)
	UKPalette = FlagPalette{
		Primary:   color.RGBA{1, 33, 105, 255},
		Secondary: color.RGBA{255, 255, 255, 255},
		Accent:    color.RGBA{200, 16, 46, 255},
		Border:    color.RGBA{40, 40, 45, 220},
	}

	// USPalette - États-Unis (rouge, blanc, canton bleu)
	USPalette = FlagPalette{
		Primary:   color.RGBA{178, 34, 52, 255},
		Secondary: color.RGBA{255, 255, 255, 255},
		Accent:    color.RGBA{60, 59, 110, 255},
		Border:    color.RGBA{40, 40, 45, 220},
	}

	// GermanyPalette - Noir, rouge, or
	GermanyPalette = FlagPalette{
		Primary:   color.RGBA{20, 20, 20, 255},
		Secondary: color.RGBA{221, 0, 0, 255},
		Accent:    color.RGBA{255, 206, 0, 255},
		Border:    color.RGBA{40, 40, 45, 220},
	}

	// SpainPalette - Rouge, jaune d'or, rouge
	SpainPalette = FlagPalette{
		Primary:   color.RGBA{170, 21, 27, 255},
		Secondary: color.RGBA{241, 191, 0, 255},
		Accent:    color.RGBA{170, 21, 27, 255},
		Border:    color.RGBA{40, 40, 45, 220},
	}

	// ItalyPalette - Vert, blanc, rouge
	ItalyPalette = FlagPalette{
		Primary:   color.RGBA{0, 146, 70, 255},
		Secondary: color.RGBA{255, 255, 255, 255},
		Accent:    color.RGBA{206, 43, 55, 255},
		Border:    color.RGBA{40, 40, 45, 220},
	}

	// JapanPalette - Fond blanc, disque rouge centré
	JapanPalette = FlagPalette{
		Primary:   color.RGBA{255, 255, 255, 255},
		Secondary: color.RGBA{188, 0, 45, 255},
		Accent:    color.RGBA{188, 0, 45, 255},
		Border:    color.RGBA{40, 40, 45, 220},
	}
)

// flagRect retourne le rectangle (ratio 3:2) centré dans une image de taille size × size.
func flagRect(size int) (x, y, w, h float32) {
	w = float32(size)
	h = float32(math.Round(float64(size) * 2.0 / 3.0))
	if h > float32(size) {
		h = float32(size)
	}
	x = 0
	y = (float32(size) - h) / 2.0
	return x, y, w, h
}

func strokeFlagBorder(img *ebiten.Image, x, y, w, h float32, p FlagPalette) {
	if p.Border == nil {
		return
	}
	vector.StrokeRect(img, x, y, w, h, 1.5, p.Border, true)
}

func generateVerticalTricolorFlag(size int, p FlagPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{0, 0, 0, 0})

	x, y, w, h := flagRect(size)
	stripeW := w / 3.0

	vector.DrawFilledRect(img, x, y, stripeW, h, p.Primary, true)
	vector.DrawFilledRect(img, x+stripeW, y, stripeW, h, p.Secondary, true)
	vector.DrawFilledRect(img, x+2*stripeW, y, w-2*stripeW, h, p.Accent, true)
	strokeFlagBorder(img, x, y, w, h, p)

	return img
}

func generateHorizontalTricolorFlag(size int, p FlagPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{0, 0, 0, 0})

	x, y, w, h := flagRect(size)
	stripeH := h / 3.0

	vector.DrawFilledRect(img, x, y, w, stripeH, p.Primary, true)
	vector.DrawFilledRect(img, x, y+stripeH, w, stripeH, p.Secondary, true)
	vector.DrawFilledRect(img, x, y+2*stripeH, w, h-2*stripeH, p.Accent, true)
	strokeFlagBorder(img, x, y, w, h, p)

	return img
}

func generateJapanFlag(size int, p FlagPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{0, 0, 0, 0})

	x, y, w, h := flagRect(size)
	vector.DrawFilledRect(img, x, y, w, h, p.Primary, true)

	cx := x + w/2.0
	cy := y + h/2.0
	radius := h * 0.30
	vector.DrawFilledCircle(img, cx, cy, radius, p.Secondary, true)
	strokeFlagBorder(img, x, y, w, h, p)

	return img
}

func generateUSFlag(size int, p FlagPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{0, 0, 0, 0})

	x, y, w, h := flagRect(size)
	const stripes = 13
	stripeH := h / float32(stripes)

	for i := 0; i < stripes; i++ {
		col := p.Primary
		if i%2 == 1 {
			col = p.Secondary
		}
		sy := y + float32(i)*stripeH
		vector.DrawFilledRect(img, x, sy, w, stripeH+0.5, col, true)
	}

	// Canton supérieur gauche (7 bandes de haut, ~40 % de la largeur)
	cantonW := w * 0.42
	cantonH := stripeH * 7.0
	vector.DrawFilledRect(img, x, y, cantonW, cantonH, p.Accent, true)

	// Grille simplifiée de points blancs dans le canton
	const rows, cols = 4, 5
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			sx := x + cantonW*(float32(c)+0.7)/float32(cols+0.4)
			sy := y + cantonH*(float32(r)+0.7)/float32(rows+0.4)
			rad := float32(math.Max(1.0, float64(stripeH)*0.22))
			vector.DrawFilledCircle(img, sx, sy, rad, p.Secondary, true)
		}
	}

	strokeFlagBorder(img, x, y, w, h, p)
	return img
}

func generateUKFlag(size int, p FlagPalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{0, 0, 0, 0})

	x, y, w, h := flagRect(size)
	vector.DrawFilledRect(img, x, y, w, h, p.Primary, true)

	// Diagonales blanches (Saint André)
	diagW := h * 0.20
	vector.StrokeLine(img, x, y, x+w, y+h, diagW, p.Secondary, true)
	vector.StrokeLine(img, x+w, y, x, y+h, diagW, p.Secondary, true)

	// Diagonales rouges (Saint Patrick)
	redDiagW := diagW * 0.48
	vector.StrokeLine(img, x, y, x+w, y+h, redDiagW, p.Accent, true)
	vector.StrokeLine(img, x+w, y, x, y+h, redDiagW, p.Accent, true)

	// Croix blanche (Saint Georges)
	crossW := h * 0.30
	cx := x + w/2.0
	cy := y + h/2.0
	vector.DrawFilledRect(img, x, cy-crossW/2.0, w, crossW, p.Secondary, true)
	vector.DrawFilledRect(img, cx-crossW/2.0, y, crossW, h, p.Secondary, true)

	// Croix rouge (Saint Georges)
	redCrossW := crossW * 0.60
	vector.DrawFilledRect(img, x, cy-redCrossW/2.0, w, redCrossW, p.Accent, true)
	vector.DrawFilledRect(img, cx-redCrossW/2.0, y, redCrossW, h, p.Accent, true)

	strokeFlagBorder(img, x, y, w, h, p)
	return img
}

// GenerateFlagAsset génère l'asset visuel d'un drapeau selon un code langue ou pays
// (ex: "fr", "en", "en-gb", "en-us", "de", "es", "it", "ja").
func GenerateFlagAsset(code string, size int) *ebiten.Image {
	if size <= 0 {
		size = 48
	}

	normalized := strings.ToLower(strings.TrimSpace(code))
	normalized = strings.ReplaceAll(normalized, "_", "-")

	switch normalized {
	case "fr", "fr-fr", "france":
		return generateVerticalTricolorFlag(size, FrancePalette)
	case "en", "en-gb", "gb", "uk", "united-kingdom":
		return generateUKFlag(size, UKPalette)
	case "en-us", "us", "usa", "united-states":
		return generateUSFlag(size, USPalette)
	case "de", "de-de", "germany":
		return generateHorizontalTricolorFlag(size, GermanyPalette)
	case "es", "es-es", "spain":
		return generateHorizontalTricolorFlag(size, SpainPalette)
	case "it", "it-it", "italy":
		return generateVerticalTricolorFlag(size, ItalyPalette)
	case "ja", "jp", "ja-jp", "japan":
		return generateJapanFlag(size, JapanPalette)
	default:
		// Fallback neutre : drapeau type anglais
		return generateUKFlag(size, UKPalette)
	}
}
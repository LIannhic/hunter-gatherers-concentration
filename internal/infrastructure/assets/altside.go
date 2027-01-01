// Package assets - Envers (AltSide) des icônes d'entités
//
// L'AltSide est la variante visuelle alternative de l'icône d'une créature ou
// d'une ressource : yeux absents, ordre de tracé inversé, cas spéciaux propres à
// certaines espèces (Shadowstalker). Ce n'est NI la tuile cachée
// (generateTileHidden, pilotée par TileState.Hidden), NI un simple FlipX/FlipY
// du recto : la géométrie D4 reste portée uniquement par Transform.
package assets

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// generateCreatureAltSide dessine l'envers d'une icône de créature : mêmes
// couleurs et silhouette reconnaissable, mais couches tracées en ordre inverse,
// sans yeux, avec un marquage d'envers propre à certaines espèces.
// Aucune lecture de pixels (compatible avec l'initialisation headless).
func generateCreatureAltSide(size int, species string, p CreaturePalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(p.Bg)

	cx := float32(size / 2)
	cy := float32(size / 2)

	switch species {
	case "lumifly":
		// Ordre inversé : corps/tête d'abord, ailes par-dessus, sans yeux.
		vector.DrawFilledCircle(img, cx, cy+8, 10, p.Body, true)
		vector.DrawFilledCircle(img, cx, cy+8, 6, p.Highlight, true)
		vector.DrawFilledCircle(img, cx, cy-8, 8, p.Shadow, true)
		wing := color.RGBA{255, 255, 255, 140}
		vector.DrawFilledRect(img, cx-25, cy-10, 18, 12, wing, true)
		vector.DrawFilledRect(img, cx-22, cy-5, 12, 15, wing, true)
		vector.DrawFilledRect(img, cx+7, cy-10, 18, 12, wing, true)
		vector.DrawFilledRect(img, cx+10, cy-5, 12, 15, wing, true)
		vector.StrokeLine(img, cx-3, cy-14, cx-8, cy-22, 2, p.Shadow, true)
		vector.StrokeLine(img, cx+3, cy-14, cx+8, cy-22, 2, p.Shadow, true)

	case "shadowstalker":
		// Cas spécial : aura et griffes au premier plan, oreilles devant la tête,
		// aucun œil rouge, et un sigil d'envers en lieu et place du regard.
		vector.DrawFilledCircle(img, cx, cy, 28, color.RGBA{60, 40, 70, 110}, true)
		vector.DrawFilledRect(img, cx-20, cy+8, 4, 12, p.Shadow, true)
		vector.DrawFilledRect(img, cx+16, cy+8, 4, 12, p.Shadow, true)
		vector.DrawFilledRect(img, cx-15, cy-8, 30, 22, p.Body, true)
		vector.DrawFilledRect(img, cx-12, cy-18, 24, 12, p.Body, true)
		vector.DrawFilledRect(img, cx-18, cy-22, 6, 12, p.Shadow, true)
		vector.DrawFilledRect(img, cx+12, cy-22, 6, 12, p.Shadow, true)
		// Sigil d'envers (deux traits croisés sourds, sans surbrillance rouge).
		vector.StrokeLine(img, cx-7, cy-14, cx+7, cy-8, 2, p.Highlight, true)
		vector.StrokeLine(img, cx+7, cy-14, cx-7, cy-8, 2, p.Highlight, true)

	case "burrower":
		// Pattes et museau d'abord, bandes puis corps en dernier : sans yeux.
		vector.DrawFilledRect(img, cx-20, cy-2, 8, 4, p.Shadow, true)
		vector.DrawFilledRect(img, cx+12, cy-2, 8, 4, p.Shadow, true)
		vector.DrawFilledRect(img, cx-22, cy+12, 10, 4, p.Shadow, true)
		vector.DrawFilledRect(img, cx+12, cy+12, 10, 4, p.Shadow, true)
		vector.DrawFilledRect(img, cx-6, cy-22, 12, 10, p.Shadow, true)
		vector.DrawFilledRect(img, cx-10, cy-8, 20, 4, p.Highlight, true)
		vector.DrawFilledRect(img, cx-10, cy+5, 20, 4, p.Highlight, true)
		vector.DrawFilledRect(img, cx-12, cy-15, 24, 35, p.Body, true)

	case "flutterwing":
		// Antennes, tête et corps d'abord, grandes ailes par-dessus : sans yeux.
		vector.StrokeLine(img, cx-1, cy-23, cx-4, cy-28, 2, p.Shadow, true)
		vector.StrokeLine(img, cx+1, cy-23, cx+4, cy-28, 2, p.Shadow, true)
		vector.DrawFilledCircle(img, cx, cy-18, 6, p.Shadow, true)
		vector.DrawFilledRect(img, cx-2, cy-15, 4, 30, p.Shadow, true)
		vector.DrawFilledCircle(img, cx-18, cy-5, 15, p.Body, true)
		vector.DrawFilledCircle(img, cx+18, cy-5, 15, p.Body, true)
		vector.DrawFilledCircle(img, cx-15, cy-8, 8, p.Highlight, true)
		vector.DrawFilledCircle(img, cx+15, cy-8, 8, p.Highlight, true)

	case "specter":
		// Halo puis traînée, corps vaporeux en dernier : sans yeux.
		vector.DrawFilledCircle(img, cx, cy-5, 25, color.RGBA{150, 255, 255, 50}, true)
		vector.DrawFilledCircle(img, cx-7, cy+15, 8, p.Body, true)
		vector.DrawFilledCircle(img, cx+7, cy+15, 8, p.Body, true)
		vector.DrawFilledRect(img, cx-14, cy-5, 28, 20, p.Body, true)
		vector.DrawFilledCircle(img, cx, cy-5, 18, p.Body, true)

	case "echo_hound":
		// Pattes, oreilles, tête puis corps : sans yeux radioactifs.
		for _, dx := range []float32{-15, -5, 5, 15} {
			vector.DrawFilledRect(img, cx+dx, cy+10, 4, 15, p.Shadow, true)
		}
		vector.DrawFilledRect(img, cx-2, cy-28, 6, 10, p.Shadow, true)
		vector.DrawFilledRect(img, cx+12, cy-28, 6, 10, p.Shadow, true)
		vector.DrawFilledRect(img, cx-5, cy-20, 25, 18, p.Body, true)
		vector.DrawFilledRect(img, cx-20, cy-5, 40, 15, p.Body, true)

	case "moss_monkey":
		// Bras, oreilles, touffes, tête puis corps : sans yeux ni pupilles.
		vector.StrokeLine(img, cx-15, cy+5, cx-22, cy+20, 3, p.Body, true)
		vector.StrokeLine(img, cx+15, cy+5, cx+22, cy+20, 3, p.Body, true)
		vector.DrawFilledCircle(img, cx-12, cy-8, 5, p.Shadow, true)
		vector.DrawFilledCircle(img, cx+12, cy-8, 5, p.Shadow, true)
		vector.DrawFilledCircle(img, cx, cy-5, 12, p.Shadow, true)
		vector.DrawFilledCircle(img, cx-10, cy-5, 8, p.Body, true)
		vector.DrawFilledCircle(img, cx+10, cy-5, 8, p.Body, true)
		vector.DrawFilledCircle(img, cx, cy-12, 10, p.Highlight, true)
		vector.DrawFilledCircle(img, cx, cy+5, 18, p.Body, true)

	case "stonewarden":
		// Lichen, tête, épaules puis bloc : sans fentes lumineuses.
		moss := color.RGBA{80, 120, 60, 200}
		vector.DrawFilledCircle(img, cx-10, cy+5, 4, moss, true)
		vector.DrawFilledCircle(img, cx+12, cy-2, 3, moss, true)
		vector.DrawFilledCircle(img, cx-5, cy+20, 5, moss, true)
		vector.DrawFilledRect(img, cx-10, cy-22, 20, 15, p.Body, true)
		vector.DrawFilledRect(img, cx-10, cy-22, 20, 2, p.Highlight, true)
		vector.DrawFilledRect(img, cx-24, cy-5, 12, 12, p.Shadow, true)
		vector.DrawFilledRect(img, cx+12, cy-5, 12, 12, p.Shadow, true)
		vector.DrawFilledRect(img, cx-18, cy-10, 36, 30, p.Body, true)
		vector.DrawFilledRect(img, cx-18, cy-10, 36, 4, p.Highlight, true)
		vector.DrawFilledRect(img, cx-18, cy+16, 36, 4, p.Shadow, true)

	case "fleeing_sprite":
		// Traînée, éclats puis noyau : sans yeux expressifs.
		vector.DrawFilledCircle(img, cx-25, cy+18, 4, p.Shadow, true)
		vector.DrawFilledCircle(img, cx-15, cy+10, 6, p.Shadow, true)
		for i := 0; i < 4; i++ {
			angle := float64(i) * math.Pi / 2
			dx := float32(math.Cos(angle)) * 20
			dy := float32(math.Sin(angle)) * 20
			vector.StrokeLine(img, cx-dx, cy-dy, cx+dx, cy+dy, 4, p.Body, true)
		}
		vector.DrawFilledCircle(img, cx, cy, 12, p.Highlight, true)

	default:
		// Repli générique : ordre inversé, sans yeux.
		radius := float32(size / 3)
		vector.DrawFilledCircle(img, cx-5, cy-5, 5, p.Highlight, true)
		vector.DrawFilledCircle(img, cx, cy, radius, p.Body, true)
	}

	return img
}

// generateResourceAltSide dessine l'envers d'une icône de ressource : mêmes
// teintes que le recto, mais ordre de tracé inversé (détails/accent dessous,
// masse principale par-dessus) et couture d'envers diagonale, sans être un
// miroir ni la tuile cachée.
func generateResourceAltSide(size int, resourceType, stage string, p ResourcePalette) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(p.Bg)

	cx := float32(size / 2)
	cy := float32(size / 2)

	// Couture d'envers : marqueur visuel stable, distinct du motif du recto.
	vector.StrokeLine(img, cx-18, cy-18, cx+18, cy+18, 2, p.Secondary, true)

	switch resourceType {
	case "dreamberry":
		body := stageBodyColor(stage, p)
		scale := resourceStageScale(stage)
		// Reflet et baies secondaires dessous, baie principale par-dessus.
		berryRadius := float32(size) / 3 * scale
		vector.DrawFilledCircle(img, cx-8*scale, cy-2*scale, berryRadius/3, p.Accent, true)
		vector.DrawFilledCircle(img, cx-18*scale, cy+15*scale, 6*scale, p.Secondary, true)
		vector.DrawFilledCircle(img, cx+18*scale, cy+15*scale, 6*scale, p.Secondary, true)
		vector.DrawFilledCircle(img, cx, cy+5*scale, berryRadius, body, true)
		vector.DrawFilledCircle(img, cx-12*scale, cy-15*scale, 8*scale, p.Secondary, true)
		vector.DrawFilledCircle(img, cx+12*scale, cy-15*scale, 8*scale, p.Secondary, true)

	case "whispering_herb":
		leaf := herbStageColor(stage, p)
		scale := resourceStageScale(stage)
		baseY := float32(size - 10)
		vector.DrawFilledCircle(img, cx-12*scale, baseY-20*scale, 6*scale, p.Bg, true)
		vector.DrawFilledCircle(img, cx+12*scale, baseY-20*scale, 6*scale, p.Bg, true)
		vector.DrawFilledCircle(img, cx-12*scale, baseY-20*scale, 10*scale, leaf, true)
		vector.DrawFilledCircle(img, cx+12*scale, baseY-20*scale, 10*scale, leaf, true)
		vector.DrawFilledRect(img, cx-2*scale, baseY-30*scale, 4*scale, 30*scale, p.Secondary, true)

	default:
		// Ordre inversé générique : accent/éclats d'abord, masse primaire en dernier.
		vector.DrawFilledCircle(img, cx-6, cy-6, 5, p.Accent, true)
		vector.DrawFilledRect(img, cx-22, cy-18, 3, 3, p.Accent, true)
		vector.DrawFilledRect(img, cx+20, cy-20, 2, 2, p.Accent, true)
		vector.DrawFilledRect(img, cx-8, cy-15, 16, 12, p.Secondary, true)
		vector.DrawFilledRect(img, cx-15, cy+8, 30, 8, p.Secondary, true)
		vector.DrawFilledCircle(img, cx, cy, float32(size)/3, p.Primary, true)
	}

	return img
}

func resourceStageScale(stage string) float32 {
	switch stage {
	case "bourgeon", "graine":
		return 0.8
	case "fleur", "pousse":
		return 0.9
	default:
		return 1.0
	}
}

func stageBodyColor(stage string, p ResourcePalette) color.Color {
	switch stage {
	case "bourgeon":
		return color.RGBA{100, 200, 100, 255}
	case "fleur":
		return color.RGBA{255, 180, 220, 255}
	case "gâté":
		return color.RGBA{80, 60, 70, 255}
	default:
		return p.Primary
	}
}

func herbStageColor(stage string, p ResourcePalette) color.Color {
	switch stage {
	case "graine":
		return color.RGBA{140, 100, 60, 255}
	case "pousse":
		return color.RGBA{150, 255, 150, 255}
	default:
		return p.Primary
	}
}

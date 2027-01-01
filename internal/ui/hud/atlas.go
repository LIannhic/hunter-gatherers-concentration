package hud

import (
	"strings"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/hajimehoshi/ebiten/v2"
)

// Définition unique de la grille de l'Atlas des Assets (partagée par le rendu
// et la gestion des clics pour éviter toute dérive).
const (
	atlasWinW         = 800
	atlasWinH         = 500
	atlasItemsPerPage = 15
	atlasItemsPerRow  = 5
	atlasColWidth     = 150
	atlasRowHeight    = 140
	atlasFrameSize    = 88
	atlasGridX        = 30
	atlasGridY        = 60
)

// atlasAsset décrit une entrée de l'atlas. HasAltSide est vrai uniquement pour
// les icônes d'entités (créatures / ressources) : la tuile cachée et les fonds
// de tuile ne basculent jamais vers un AltSide.
type atlasAsset struct {
	Name       string
	Key        string
	HasAltSide bool
}

var atlasResourceStages = map[string][]string{
	"resource_dreamberry":      {"bourgeon", "fleur", "fruit", "gâté"},
	"resource_whispering_herb": {"graine", "pousse", "mature"},
	"resource_void_bloom":      {"graine", "éclosion", "pleine"},
	"resource_moss_truffle":    {"bourgeon", "pousse", "mature"},
	"resource_echo_crystal":    {"vibrant", "résonnant"},
	"resource_sand_core":       {"instable", "stable"},
}

// atlasAssets est la source unique des entrées de l'atlas (ordre d'affichage).
func atlasAssets() []atlasAsset {
	return []atlasAsset{
		{"Dos Tuile Std", "tile_hidden", false},
		{"Tuile Révélée", "tile_revealed", false},
		{"Tuile Cumul Niv.1", "tile_cumul_1", false},
		{"Tuile Cumul Niv.2", "tile_cumul_2", false},
		{"Tuile Matchée", "tile_matched", false},
		{"Tuile Piège", "tile_trap", false},
		{"Tuile Bloquée", "tile_blocked", false},
		{"Tuile Scellée", "tile_sealed", false},
		{"Portail", "tile_portal", false},
		{"Sortie", "tile_exit", false},
		{"Case Vide", "square_empty", false},
		{"Trace Boue", "mud", false},
		{"Trace Griffes", "claws", false},
		{"Herbe Cassée", "broken_grass", false},
		{"Empreinte Pas", "footprints", false},
		{"Rayon Attaque", "intent_beam", false},
		{"Lumifly", "creature_lumifly", true},
		{"Shadowstalker", "creature_shadowstalker", true},
		{"Burrower", "creature_burrower", true},
		{"Flutterwing", "creature_flutterwing", true},
		{"Fleeing Sprite", "creature_fleeing_sprite", true},
		{"Specter", "creature_specter", true},
		{"Echo Hound", "creature_echo_hound", true},
		{"Moss Monkey", "creature_moss_monkey", true},
		{"Stonewarden", "creature_stonewarden", true},
		{"Dreamberry", "resource_dreamberry", true},
		{"Moonstone", "resource_moonstone", true},
		{"Whisper Herb", "resource_whispering_herb", true},
		{"Shard", "resource_crystal_shard", true},
		{"Moss Truffle", "resource_moss_truffle", true},
		{"Void Bloom", "resource_void_bloom", true},
		{"Echo Crystal", "resource_echo_crystal", true},
		{"Sand Core", "resource_sand_core", true},
		{"Shadow Essence", "resource_shadow_essence", true},
	}
}

// atlasImageKey retourne la clé effective à afficher pour une entrée (avec
// suffixe de stade pour les ressources multi-stades) et la liste des stades.
func atlasImageKey(asset atlasAsset, stageIndex map[string]int) (string, []string) {
	stages, hasStages := atlasResourceStages[asset.Key]
	if !hasStages {
		return asset.Key, nil
	}
	idx := stageIndex[asset.Key]
	if idx < 0 || idx >= len(stages) {
		idx = 0
	}
	return asset.Key + "_" + stages[idx], stages
}

// atlasItemRect retourne le coin haut-gauche du cadre d'une entrée sur la page.
func atlasItemRect(winX, winY int, localIdx int) (int, int) {
	return winX + atlasGridX + (localIdx%atlasItemsPerRow)*atlasColWidth,
		winY + atlasGridY + (localIdx/atlasItemsPerRow)*atlasRowHeight
}

// atlasResolveImage résout l'icône recto ou l'envers (AltSide) d'une entrée.
// L'AltSide est un asset distinct du recto et de la tuile cachée : aucun
// FlipX/FlipY ni double XOR. Repli sur le recto si l'asset AltSide est absent
// ou si l'entrée n'est pas une icône d'entité.
func atlasResolveImage(mgr *assets.Manager, key string, altSide bool) *ebiten.Image {
	if mgr == nil {
		return nil
	}
	recto := mgr.GetImage(key)
	if !altSide || recto == nil {
		return recto
	}
	var alt *ebiten.Image
	if strings.HasPrefix(key, "creature_") {
		alt = mgr.GetCreatureAltIcon(strings.TrimPrefix(key, "creature_"))
	} else if strings.HasPrefix(key, "resource_") {
		alt = atlasResourceAltIcon(mgr, key)
	}
	if alt != nil {
		return alt
	}
	return recto
}

// atlasResourceAltIcon résout l'AltSide d'une ressource, avec ou sans suffixe
// de stade, à partir des tables de stades de l'atlas.
func atlasResourceAltIcon(mgr *assets.Manager, key string) *ebiten.Image {
	for base, stages := range atlasResourceStages {
		if key == base {
			return mgr.GetResourceAltIcon(strings.TrimPrefix(base, "resource_"), "")
		}
		for _, stage := range stages {
			if key == base+"_"+stage {
				return mgr.GetResourceAltIcon(strings.TrimPrefix(base, "resource_"), stage)
			}
		}
	}
	// Ressources sans stade (moonstone, crystal_shard, shadow_essence).
	return mgr.GetResourceAltIcon(strings.TrimPrefix(key, "resource_"), "")
}

// atlasArrowHit indique si le clic atteint une flèche de navigation de stade.
// Prioritaire sur le cadre de l'asset.
func atlasArrowHit(fx, fy, ax, ay int) (prev bool, next bool) {
	yMin, yMax := ay+68, ay+83
	prev = fx >= ax+2 && fx <= ax+12 && fy >= yMin && fy <= yMax
	next = fx >= ax+78 && fx <= ax+88 && fy >= yMin && fy <= yMax
	return prev, next
}

// atlasFrameHit indique si le clic atteint le cadre 88×88 d'une entrée,
// en excluant explicitement les chevrons / flèches de stade : ceux-ci servent
// uniquement au changement de stade et ne doivent jamais basculer l'AltSide
// (garde-fou indépendant de l'ordre des tests dans HandleClick).
func atlasFrameHit(fx, fy, ax, ay int) bool {
	if fx < ax || fx >= ax+atlasFrameSize || fy < ay || fy >= ay+atlasFrameSize {
		return false
	}
	prev, next := atlasArrowHit(fx, fy, ax, ay)
	return !prev && !next
}

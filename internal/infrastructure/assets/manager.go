// Package assets gère le chargement et la mise en cache des ressources graphiques
//
// ⚠️  ASSETS TEMPORAIRES / PLACEHOLDERS
// Ce package génère tous les assets procéduralement. Ce sont des placeholders
// temporaires pour faciliter le développement sans dépendances externes.
//
// Les assets seront remplacés par :
// - Sprites/Pixel art pour les tuiles
// - Illustrations pour les ressources et créatures
// - Animations pour les effets de flip
//
// TODO: Intégrer le chargement d'assets externes avant release
package assets

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Manager gère les assets du jeu
type Manager struct {
	// Cache d'images générées
	images map[string]*ebiten.Image
	colors map[string]color.Color
	themes map[string]TileTheme
}

const (
	gaugeRiskLowAlpha  = uint8(55)
	gaugeRiskHighAlpha = uint8(145)
)

// NewManager crée un nouveau gestionnaire d'assets
func NewManager() *Manager {
	m := &Manager{
		images: make(map[string]*ebiten.Image),
		colors: map[string]color.Color{
			"hidden_bg":        color.RGBA{40, 40, 60, 255},
			"hidden_border":    color.RGBA{80, 80, 100, 255},
			"revealed_bg":      color.RGBA{60, 60, 80, 255},
			"matched_bg":       color.RGBA{40, 100, 40, 255},
			"grid_lines":       color.RGBA{100, 100, 120, 255},
			"text_default":     color.RGBA{220, 220, 220, 255},
			"highlight":        color.RGBA{255, 255, 100, 255},
			"creature":         color.RGBA{255, 100, 100, 255},
			"resource_plant":   color.RGBA{100, 255, 100, 255},
			"resource_mineral": color.RGBA{150, 150, 200, 255},
		},
		themes: map[string]TileTheme{
			"default": ThemeDefault,
			"cave":    ThemeCave,
			"desert":  ThemeDesert,
			"forest":  ThemeForest,
			"swamp":   ThemeSwamp,
		},
	}

	m.generateAllAssets()
	return m
}

// GetImage retourne une image du cache (ou une image par défaut)
func (m *Manager) GetImage(name string) *ebiten.Image {
	if img, ok := m.images[name]; ok {
		return img
	}
	// Retourne une image par défaut
	return m.images["default"]
}

// GetColor retourne une couleur par nom
func (m *Manager) GetColor(name string) color.Color {
	if c, ok := m.colors[name]; ok {
		return c
	}
	return color.White
}

// GetTheme retourne un thème par nom
func (m *Manager) GetTheme(name string) TileTheme {
	if theme, ok := m.themes[name]; ok {
		return theme
	}
	return ThemeDefault
}

// generateAllAssets génère tous les assets du jeu
func (m *Manager) generateAllAssets() {
	size := 88 // Augmenté pour correspondre au nouveau rendu (87.5px)

	// Image par défaut
	defaultImg := ebiten.NewImage(size, size)
	defaultImg.Fill(color.RGBA{100, 100, 100, 255})
	m.images["default"] = defaultImg

	// Image blanche (pour les triangles colorés)
	whiteImg := ebiten.NewImage(1, 1)
	whiteImg.Fill(color.White)
	m.images["white"] = whiteImg

	// Images de risque transparentes pour les jauges (clignotement par assets).
	// NRGBA porte l'alpha directement, comme les fonds translucides de l'écran
	// titre ; RGBA.RGBA() ne prémultiplie pas les composantes avec l'alpha.
	riskLow := ebiten.NewImage(1, 1)
	riskLow.Fill(color.NRGBA{R: 255, G: 255, B: 255, A: gaugeRiskLowAlpha})
	m.images["gauge_risk_low"] = riskLow
	riskHigh := ebiten.NewImage(1, 1)
	riskHigh.Fill(color.NRGBA{R: 255, G: 255, B: 255, A: gaugeRiskHighAlpha})
	m.images["gauge_risk_high"] = riskHigh

	// === TUILES AVEC THEMES ===
	for themeName, theme := range m.themes {
		// Tuile cachée avec motif décoratif
		hiddenImg := generateTileHidden(size, theme)
		m.images["tile_hidden_"+themeName] = hiddenImg

		// Tuile révélée
		revealedImg := generateTileRevealed(size, theme)
		m.images["tile_revealed_"+themeName] = revealedImg

		// Tuile appairée
		matchedImg := generateTileMatched(size, theme)
		m.images["tile_matched_"+themeName] = matchedImg

		// Tuile bloquée
		blockedImg := generateTileBlocked(size, theme)
		m.images["tile_blocked_"+themeName] = blockedImg

		// Tuile scellée
		sealedImg := generateTileSealed(size, theme)
		m.images["tile_sealed_"+themeName] = sealedImg

		// Tuile piège (trap)
		trapTileImg := generateTileTrap(size, theme)
		m.images["tile_trap_"+themeName] = trapTileImg

		// Tuile structure (base révélée pour les structures visibles)
		structImg := generateTileRevealed(size, theme)
		// On ajoute un motif de pierre/structure au milieu
		vector.StrokeRect(structImg, float32(size)/4, float32(size)/4, float32(size)/2, float32(size)/2, 2, theme.RevealedPattern, true)
		m.images["tile_structure_"+themeName] = structImg

		// Tuile dolmen
		m.images["tile_dolmen_"+themeName] = generateTileDolmen(size, theme)

		// Tuile obélisque
		m.images["tile_obelisk_"+themeName] = generateTileObelisk(size, theme)

		// Tuile portail
		m.images["tile_portal_"+themeName] = generateTilePortal(size, theme)

		// Tuile de sortie (navigation)
		m.images["tile_exit_"+themeName] = generateTileExit(size, theme)

		// Variantes de couleur pour l'animation de pulsation des demi-flèches
		m.images["tile_exit_green_"+themeName] = generateTileExitColor(size, theme, color.RGBA{100, 220, 120, 255}) // Vert vif
		m.images["tile_exit_blue_"+themeName] = generateTileExitColor(size, theme, color.RGBA{100, 180, 240, 255})  // Bleu lumineux
		m.images["tile_exit_amber_"+themeName] = generateTileExitColor(size, theme, color.RGBA{240, 180, 80, 255})  // Ambre/jaune
	}

	// Tuiles par défaut (sans suffixe de thème)
	m.images["tile_hidden"] = m.images["tile_hidden_default"]
	m.images["tile_revealed"] = m.images["tile_revealed_default"]
	m.images["tile_matched"] = m.images["tile_matched_default"]
	m.images["tile_blocked"] = m.images["tile_blocked_default"]
	m.images["tile_sealed"] = m.images["tile_sealed_default"]
	m.images["tile_trap"] = m.images["tile_trap_default"]
	m.images["tile_structure"] = m.images["tile_structure_default"]
	m.images["tile_dolmen"] = m.images["tile_dolmen_default"]
	m.images["tile_obelisk"] = m.images["tile_obelisk_default"]
	m.images["tile_portal"] = m.images["tile_portal_default"]
	m.images["resource_portable_portal"] = m.images["tile_portal_default"]
	m.images["tile_exit"] = m.images["tile_exit_default"]

	// Tuiles de fusion sans entité (atlas / debug visuel)
	m.images["tile_cumul_1"] = GenerateCumulTile(size, 1)
	m.images["tile_cumul_2"] = GenerateCumulTile(size, 2)

	// Sprites pré-rendus du liseré et des cadres de boutons (évite le vector par frame)
	m.images["cumul_frame_0"] = GenerateCumulButtonFrameSprite(32, 0)
	for level := 1; level <= 4; level++ {
		m.images[fmt.Sprintf("cumul_border_%d", level)] = GenerateCumulBorderSprite(size, level)
		m.images[fmt.Sprintf("cumul_frame_%d", level)] = GenerateCumulButtonFrameSprite(32, level)
	}

	// Pastilles pré-rendues (point de comportement, badge de stade)
	for state := range behaviorDotColors {
		m.images["behavior_dot_"+state] = GenerateBehaviorDotSprite(state)
	}
	m.images["behavior_dot_idle"] = GenerateBehaviorDotSprite("")
	m.images["stage_badge"] = GenerateStageBadgeSprite()

	// Image pour case vide (sol nu avec quadrillage)
	m.images["square_empty"] = generateEmptySquare(size)

	// Compatibilité
	m.images["tile_empty"] = m.images["tile_trap"]

	// === RESSOURCES ===
	// Dreamberry (avec stades)
	dreamberryStages := []string{"bourgeon", "fleur", "fruit", "gâté"}
	for _, stage := range dreamberryStages {
		m.images[fmt.Sprintf("resource_dreamberry_%s", stage)] = generateDreamberry(size, DreamberryPalette, stage)
	}
	// Par défaut pour compatibilité
	m.images["resource_dreamberry"] = m.images["resource_dreamberry_fruit"]

	// Moonstone
	m.images["resource_moonstone"] = generateMoonstone(size, MoonstonePalette)

	// Whispering Herb (avec stades)
	herbStages := []string{"graine", "pousse", "mature"}
	for _, stage := range herbStages {
		m.images[fmt.Sprintf("resource_whispering_herb_%s", stage)] = generateWhisperingHerb(size, WhisperingHerbPalette, stage)
	}
	// Par défaut pour compatibilité
	m.images["resource_whispering_herb"] = m.images["resource_whispering_herb_mature"]

	// Void Bloom (avec stades)
	voidBloomStages := []string{"graine", "éclosion", "pleine"}
	for _, stage := range voidBloomStages {
		m.images[fmt.Sprintf("resource_void_bloom_%s", stage)] = generateVoidBloom(size, VoidBloomPalette, stage)
	}
	m.images["resource_void_bloom"] = m.images["resource_void_bloom_pleine"]

	// Moss Truffle (avec stades)
	mossTruffleStages := []string{"bourgeon", "pousse", "mature"}
	for _, stage := range mossTruffleStages {
		m.images[fmt.Sprintf("resource_moss_truffle_%s", stage)] = generateMossTruffle(size, MossTrufflePalette, stage)
	}
	m.images["resource_moss_truffle"] = m.images["resource_moss_truffle_mature"]

	// Echo Crystal (avec stades)
	echoCrystalStages := []string{"vibrant", "résonnant"}
	for _, stage := range echoCrystalStages {
		m.images[fmt.Sprintf("resource_echo_crystal_%s", stage)] = generateEchoCrystal(size, EchoCrystalPalette, stage)
	}
	m.images["resource_echo_crystal"] = m.images["resource_echo_crystal_résonnant"]

	// Sand Core (avec stades)
	sandCoreStages := []string{"instable", "stable"}
	for _, stage := range sandCoreStages {
		m.images[fmt.Sprintf("resource_sand_core_%s", stage)] = generateSandCore(size, SandCorePalette, stage)
	}
	m.images["resource_sand_core"] = m.images["resource_sand_core_stable"]

	// Shadow Essence
	m.images["resource_shadow_essence"] = generateShadowEssence(size, ShadowEssencePalette)
	// Crystal Shard
	m.images["resource_crystal_shard"] = generateCrystalShard(size, CrystalShardPalette)

	// === CRÉATURES ===
	// Lumifly
	m.images["creature_lumifly"] = generateLumifly(size, LumiflyPalette)
	// Shadowstalker
	m.images["creature_shadowstalker"] = generateShadowstalker(size, ShadowstalkerPalette)
	// Burrower
	m.images["creature_burrower"] = generateBurrower(size, BurrowerPalette)
	// Flutterwing
	m.images["creature_flutterwing"] = generateFlutterwing(size, FlutterwingPalette)
	// Specter
	m.images["creature_specter"] = generateSpecter(size, SpecterPalette)
	// Echo Hound
	m.images["creature_echo_hound"] = generateEchoHound(size, EchoHoundPalette)
	// Moss Monkey
	m.images["creature_moss_monkey"] = generateMossMonkey(size, MossMonkeyPalette)
	// Stonewarden
	m.images["creature_stonewarden"] = generateStonewarden(size, StonewardenPalette)
	// Fleeing Sprite
	m.images["creature_fleeing_sprite"] = generateFleeingSprite(size, FleeingSpritePalette)

	// === SILHOUETTES (icônes sans fond pour effets de révélation) ===
	m.images["silhouette_creature_lumifly"] = generateLumiflySilhouette(size)
	m.images["silhouette_creature_shadowstalker"] = generateShadowstalkerSilhouette(size)
	m.images["silhouette_creature_burrower"] = generateBurrowerSilhouette(size)
	m.images["silhouette_creature_flutterwing"] = generateFlutterwingSilhouette(size)
	m.images["silhouette_creature_specter"] = generateSpecterSilhouette(size)
	m.images["silhouette_creature_echo_hound"] = generateEchoHoundSilhouette(size)
	m.images["silhouette_creature_moss_monkey"] = generateMossMonkeySilhouette(size)
	m.images["silhouette_creature_stonewarden"] = generateStonewardenSilhouette(size)
	m.images["silhouette_creature_fleeing_sprite"] = generateFleeingSpriteSilhouette(size)

	for _, stage := range []string{"bourgeon", "fleur", "fruit", "gâté"} {
		m.images[fmt.Sprintf("silhouette_resource_dreamberry_%s", stage)] = generateDreamberrySilhouette(size, stage)
	}
	m.images["silhouette_resource_dreamberry"] = m.images["silhouette_resource_dreamberry_fruit"]

	m.images["silhouette_resource_moonstone"] = generateMoonstoneSilhouette(size)

	for _, stage := range []string{"graine", "pousse", "mature"} {
		m.images[fmt.Sprintf("silhouette_resource_whispering_herb_%s", stage)] = generateWhisperingHerbSilhouette(size, stage)
	}
	m.images["silhouette_resource_whispering_herb"] = m.images["silhouette_resource_whispering_herb_mature"]

	for _, stage := range []string{"graine", "éclosion", "pleine"} {
		m.images[fmt.Sprintf("silhouette_resource_void_bloom_%s", stage)] = generateVoidBloomSilhouette(size, stage)
	}
	m.images["silhouette_resource_void_bloom"] = m.images["silhouette_resource_void_bloom_pleine"]

	for _, stage := range []string{"bourgeon", "pousse", "mature"} {
		m.images[fmt.Sprintf("silhouette_resource_moss_truffle_%s", stage)] = generateMossTruffleSilhouette(size, stage)
	}
	m.images["silhouette_resource_moss_truffle"] = m.images["silhouette_resource_moss_truffle_mature"]

	for _, stage := range []string{"vibrant", "résonnant"} {
		m.images[fmt.Sprintf("silhouette_resource_echo_crystal_%s", stage)] = generateEchoCrystalSilhouette(size, stage)
	}
	m.images["silhouette_resource_echo_crystal"] = m.images["silhouette_resource_echo_crystal_résonnant"]

	for _, stage := range []string{"instable", "stable"} {
		m.images[fmt.Sprintf("silhouette_resource_sand_core_%s", stage)] = generateSandCoreSilhouette(size, stage)
	}
	m.images["silhouette_resource_sand_core"] = m.images["silhouette_resource_sand_core_stable"]

	m.images["silhouette_resource_shadow_essence"] = generateShadowEssenceSilhouette(size)
	m.images["silhouette_resource_crystal_shard"] = generateCrystalShardSilhouette(size)
	m.images["silhouette_trap"] = generateTrapSilhouette(size)

	// === EFFETS DE FLIP ===
	m.images["flip_overlay_top"] = generateFlipEffectOverlay(size, "top")
	m.images["flip_overlay_bottom"] = generateFlipEffectOverlay(size, "bottom")
	m.images["flip_overlay_left"] = generateFlipEffectOverlay(size, "left")
	m.images["flip_overlay_right"] = generateFlipEffectOverlay(size, "right")
	m.images["flip_overlay_center"] = generateFlipEffectOverlay(size, "center")

	// === INDICATEURS DE DIRECTION ===
	m.images["direction_top"] = generateDirectionIndicator(size, "top")
	m.images["direction_bottom"] = generateDirectionIndicator(size, "bottom")
	m.images["direction_left"] = generateDirectionIndicator(size, "left")
	m.images["direction_right"] = generateDirectionIndicator(size, "right")

	// === TRACES (TRACKS) ===
	m.images["mud"] = GenerateTrackAsset("mud", size)
	m.images["claws"] = GenerateTrackAsset("claws", size)
	m.images["broken_grass"] = GenerateTrackAsset("broken_grass", size)
	m.images["footprints"] = GenerateTrackAsset("footprints", size)
	m.images["intent_beam"] = GenerateTrackAsset("intent_beam", size)
	m.images["intent_beam_white"] = GenerateTrackAsset("intent_beam_white", size)

	// === ICÔNES DE COMPORTEMENT ===
	m.generateBehaviorIcons(size)

	// === ICÔNES D'UI ===
	m.generateUIIcons(size)

	// === ICÔNES DE MINIMAP ===
	m.images["minimap_default"] = generateBiomeIcon(26, "default")
	m.images["minimap_forest"] = generateBiomeIcon(26, "forest")
	m.images["minimap_cave"] = generateBiomeIcon(26, "cave")
	m.images["minimap_desert"] = generateBiomeIcon(26, "desert")
	m.images["minimap_swamp"] = generateBiomeIcon(26, "swamp")

	// === INDICATIONS TUTORIEL (8 directions autour de la tuile centrale) ===
	m.generateTutorialDirectionIndicators(size)

	// === ENVERS (AltSide) DES ICÔNES D'ENTITÉS ===
	m.generateAltSideAssets(size)
}

// generateAltSideAssets peuple le cache avec les variantes « envers » (AltSide)
// des icônes de créatures et de ressources. Distinctes de generateTileHidden et
// du recto, elles sont sélectionnées par IsMirrored() sans double XOR.
func (m *Manager) generateAltSideAssets(size int) {
	creatures := []struct {
		species string
		palette CreaturePalette
	}{
		{"lumifly", LumiflyPalette},
		{"shadowstalker", ShadowstalkerPalette},
		{"burrower", BurrowerPalette},
		{"flutterwing", FlutterwingPalette},
		{"specter", SpecterPalette},
		{"echo_hound", EchoHoundPalette},
		{"moss_monkey", MossMonkeyPalette},
		{"stonewarden", StonewardenPalette},
		{"fleeing_sprite", FleeingSpritePalette},
	}
	for _, c := range creatures {
		m.images["creature_alt_"+c.species] = generateCreatureAltSide(size, c.species, c.palette)
	}

	resources := []struct {
		resourceType string
		stage        string
		palette      ResourcePalette
	}{
		{"dreamberry", "bourgeon", DreamberryPalette},
		{"dreamberry", "fleur", DreamberryPalette},
		{"dreamberry", "fruit", DreamberryPalette},
		{"dreamberry", "gâté", DreamberryPalette},
		{"moonstone", "", MoonstonePalette},
		{"whispering_herb", "graine", WhisperingHerbPalette},
		{"whispering_herb", "pousse", WhisperingHerbPalette},
		{"whispering_herb", "mature", WhisperingHerbPalette},
		{"void_bloom", "graine", VoidBloomPalette},
		{"void_bloom", "éclosion", VoidBloomPalette},
		{"void_bloom", "pleine", VoidBloomPalette},
		{"moss_truffle", "bourgeon", MossTrufflePalette},
		{"moss_truffle", "pousse", MossTrufflePalette},
		{"moss_truffle", "mature", MossTrufflePalette},
		{"echo_crystal", "vibrant", EchoCrystalPalette},
		{"echo_crystal", "résonnant", EchoCrystalPalette},
		{"sand_core", "instable", SandCorePalette},
		{"sand_core", "stable", SandCorePalette},
		{"shadow_essence", "", ShadowEssencePalette},
		{"crystal_shard", "", CrystalShardPalette},
	}
	for _, r := range resources {
		key := "resource_alt_" + r.resourceType
		if r.stage != "" {
			key += "_" + r.stage
		}
		m.images[key] = generateResourceAltSide(size, r.resourceType, r.stage, r.palette)
	}
	// Raccourcis par défaut alignés sur les clés recto.
	m.images["resource_alt_dreamberry"] = m.images["resource_alt_dreamberry_fruit"]
	m.images["resource_alt_whispering_herb"] = m.images["resource_alt_whispering_herb_mature"]
	m.images["resource_alt_void_bloom"] = m.images["resource_alt_void_bloom_pleine"]
	m.images["resource_alt_moss_truffle"] = m.images["resource_alt_moss_truffle_mature"]
	m.images["resource_alt_echo_crystal"] = m.images["resource_alt_echo_crystal_résonnant"]
	m.images["resource_alt_sand_core"] = m.images["resource_alt_sand_core_stable"]
}

// generateBehaviorIcons crée les icônes pour les états de comportement des créatures
func (m *Manager) generateBehaviorIcons(size int) {
	// Chasse (hunting) - Rouge
	huntingImg := ebiten.NewImage(size/2, size/2)
	vector.DrawFilledCircle(huntingImg, float32(size/4), float32(size/4), float32(size/8), color.RGBA{255, 80, 80, 255}, true)
	m.images["behavior_hunting"] = huntingImg

	// Fuite (fleeing) - Bleu
	fleeingImg := ebiten.NewImage(size/2, size/2)
	vector.DrawFilledCircle(fleeingImg, float32(size/4), float32(size/4), float32(size/8), color.RGBA{80, 100, 255, 255}, true)
	m.images["behavior_fleeing"] = fleeingImg

	// Pollinisation (pollinating) - Vert
	pollinatingImg := ebiten.NewImage(size/2, size/2)
	vector.DrawFilledCircle(pollinatingImg, float32(size/4), float32(size/4), float32(size/8), color.RGBA{100, 255, 100, 255}, true)
	m.images["behavior_pollinating"] = pollinatingImg

	// Inactif (idle) - Gris
	idleImg := ebiten.NewImage(size/2, size/2)
	vector.DrawFilledCircle(idleImg, float32(size/4), float32(size/4), float32(size/8), color.RGBA{180, 180, 180, 255}, true)
	m.images["behavior_idle"] = idleImg
}

// generateUIIcons crée les icônes pour l'interface utilisateur
func (m *Manager) generateUIIcons(size int) {
	// Icône de rotation
	rotationImg := ebiten.NewImage(size/2, size/2)
	center := float32(size / 4)
	// Cercle
	vector.StrokeCircle(rotationImg, center, center, float32(size/6), 3, color.RGBA{200, 200, 200, 255}, true)
	// Flèche de rotation
	vector.StrokeLine(rotationImg, center+5, center-8, center+12, center-12, 3, color.RGBA{200, 200, 200, 255}, true)
	vector.StrokeLine(rotationImg, center+12, center-12, center+8, center-5, 3, color.RGBA{200, 200, 200, 255}, true)
	m.images["ui_rotation"] = rotationImg

	// Icône de flip
	flipImg := ebiten.NewImage(size/2, size/2)
	// Rectangle
	vector.StrokeRect(flipImg, 8, 8, float32(size/2-16), float32(size/2-16), 2, color.RGBA{200, 200, 200, 255}, true)
	// Flèche de flip
	vector.StrokeLine(flipImg, float32(size/4), 4, float32(size/4), 12, 3, color.RGBA{255, 255, 100, 255}, true)
	m.images["ui_flip"] = flipImg
}

// GetFlagImage retourne l'image du drapeau pour le code langue donné, générée
// procéduralement via GenerateFlagAsset et mise en cache pour éviter de
// régénérer l'asset à chaque frame.
// Clé de cache : "flag_<code>_<size>".
func (m *Manager) GetFlagImage(code string, size int) *ebiten.Image {
	if size <= 0 {
		size = 48
	}

	key := "flag_" + code + "_" + itoa(size)
	if img, ok := m.images[key]; ok {
		return img
	}

	img := GenerateFlagAsset(code, size)
	m.images[key] = img
	return img
}

// itoa convertit un int en string sans allocation fmt.Sprintf (pour le cache).
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := make([]byte, 0, 10)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	if neg {
		buf = append([]byte{'-'}, buf...)
	}
	return string(buf)
}

// GetResourceIcon retourne l'icône pour une ressource selon son type et éventuellement son stade
func (m *Manager) GetResourceIcon(resourceType string, stage string) *ebiten.Image {
	key := "resource_" + resourceType
	if stage != "" {
		stageKey := key + "_" + stage
		if img, ok := m.images[stageKey]; ok {
			return img
		}
	}

	if img, ok := m.images[key]; ok {
		return img
	}

	// Génère une icône générique si non trouvée
	return generateGenericResource(64, ResourcePalette{
		Primary:   color.RGBA{150, 150, 150, 255},
		Secondary: color.RGBA{100, 100, 100, 255},
		Accent:    color.RGBA{200, 200, 200, 255},
		Bg:        color.RGBA{60, 60, 60, 255},
	})
}

// GetCreatureIcon retourne l'icône pour une créature
func (m *Manager) GetCreatureIcon(species string) *ebiten.Image {
	key := "creature_" + species
	if img, ok := m.images[key]; ok {
		return img
	}
	// Génère une icône générique si non trouvée
	return generateGenericCreature(64, CreaturePalette{
		Body:      color.RGBA{150, 150, 150, 255},
		Highlight: color.RGBA{200, 200, 200, 255},
		Shadow:    color.RGBA{100, 100, 100, 255},
		Eye:       color.RGBA{50, 50, 50, 255},
		Bg:        color.RGBA{60, 60, 60, 255},
	})
}

// GetCreatureAltIcon retourne l'envers (AltSide) de l'icône d'une créature,
// ou nil si l'asset n'est pas présent (repli sur le recto par l'appelant).
func (m *Manager) GetCreatureAltIcon(species string) *ebiten.Image {
	return m.images["creature_alt_"+species]
}

// GetResourceAltIcon retourne l'envers (AltSide) de l'icône d'une ressource,
// ou nil si l'asset n'est pas présent (repli sur le recto par l'appelant).
func (m *Manager) GetResourceAltIcon(resourceType string, stage string) *ebiten.Image {
	key := "resource_alt_" + resourceType
	if stage != "" {
		if img, ok := m.images[key+"_"+stage]; ok {
			return img
		}
	}
	return m.images[key]
}

// GetTileImage retourne l'image de tuile avec le thème spécifié
func (m *Manager) GetTileImage(tileType string, themeName string) *ebiten.Image {
	key := "tile_" + tileType + "_" + themeName
	if img, ok := m.images[key]; ok {
		return img
	}
	// Retourne l'image par défaut
	return m.images["tile_"+tileType]
}

// GetCumulBorderSprite retourne le liseré pré-rendu pour un niveau de cumul.
func (m *Manager) GetCumulBorderSprite(level int) *ebiten.Image {
	if level < 1 {
		return nil
	}
	if level > 4 {
		level = 4
	}
	return m.images[fmt.Sprintf("cumul_border_%d", level)]
}

// GetCumulFrameSprite retourne le cadre d'icône pré-rendu pour un niveau de cumul.
func (m *Manager) GetCumulFrameSprite(level int) *ebiten.Image {
	if level < 0 {
		level = 0
	}
	if level > 4 {
		level = 4
	}
	return m.images[fmt.Sprintf("cumul_frame_%d", level)]
}

// GetBehaviorDotSprite retourne la pastille pré-rendue d'un état d'IA.
func (m *Manager) GetBehaviorDotSprite(state string) *ebiten.Image {
	if _, ok := behaviorDotColors[state]; !ok {
		state = "idle"
	}
	return m.images["behavior_dot_"+state]
}

// GetStageBadgeSprite retourne le cercle sombre pré-rendu de la lettre de stade.
func (m *Manager) GetStageBadgeSprite() *ebiten.Image {
	return m.images["stage_badge"]
}

// GetCreatureSilhouette retourne la silhouette (sans fond) d'une créature
func (m *Manager) GetCreatureSilhouette(species string) *ebiten.Image {
	key := "silhouette_creature_" + species
	if img, ok := m.images[key]; ok {
		return img
	}
	return nil
}

// GetResourceSilhouette retourne la silhouette (sans fond) d'une ressource
func (m *Manager) GetResourceSilhouette(resourceType string, stage string) *ebiten.Image {
	key := "silhouette_resource_" + resourceType
	if stage != "" {
		stageKey := key + "_" + stage
		if img, ok := m.images[stageKey]; ok {
			return img
		}
	}
	if img, ok := m.images[key]; ok {
		return img
	}
	return nil
}

func (m *Manager) GetTrapSilhouette() *ebiten.Image {
	return m.images["silhouette_trap"]
}

// GetFlipOverlay retourne l'overlay d'effet de flip pour une direction
func (m *Manager) GetFlipOverlay(direction string) *ebiten.Image {
	key := "flip_overlay_" + direction
	if img, ok := m.images[key]; ok {
		return img
	}
	return m.images["flip_overlay_center"]
}

// GetDirectionIndicator retourne l'indicateur de direction
func (m *Manager) GetDirectionIndicator(direction string) *ebiten.Image {
	key := "direction_" + direction
	if img, ok := m.images[key]; ok {
		return img
	}
	return m.images["default"]
}

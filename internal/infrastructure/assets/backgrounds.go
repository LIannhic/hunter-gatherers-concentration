package assets

import "image/color"

// Fonds de couleur des icônes de créatures et de ressources (palette Bg).
// Exposés séparément pour permettre au renderer de remplir l'intérieur du
// liseré de fusion avec la couleur propre à l'entité, au lieu d'un carré.
var (
	creatureBackgrounds = map[string]color.Color{
		"lumifly":        LumiflyPalette.Bg,
		"shadowstalker":  ShadowstalkerPalette.Bg,
		"burrower":       BurrowerPalette.Bg,
		"flutterwing":    FlutterwingPalette.Bg,
		"specter":        SpecterPalette.Bg,
		"echo_hound":     EchoHoundPalette.Bg,
		"moss_monkey":    MossMonkeyPalette.Bg,
		"stonewarden":    StonewardenPalette.Bg,
		"fleeing_sprite": FleeingSpritePalette.Bg,
	}

	resourceBackgrounds = map[string]color.Color{
		"dreamberry":      DreamberryPalette.Bg,
		"moonstone":       MoonstonePalette.Bg,
		"whispering_herb": WhisperingHerbPalette.Bg,
		"shadow_essence":  ShadowEssencePalette.Bg,
		"crystal_shard":   CrystalShardPalette.Bg,
		"moss_truffle":    MossTrufflePalette.Bg,
		"void_bloom":      VoidBloomPalette.Bg,
		"echo_crystal":    EchoCrystalPalette.Bg,
		"sand_core":       SandCorePalette.Bg,
	}
)

// GetCreatureBackground retourne la couleur de fond d'une espèce, ou nil si inconnue.
func GetCreatureBackground(species string) color.Color {
	return creatureBackgrounds[species]
}

// GetResourceBackground retourne la couleur de fond d'un type de ressource, ou nil si inconnu.
func GetResourceBackground(resourceType string) color.Color {
	return resourceBackgrounds[resourceType]
}

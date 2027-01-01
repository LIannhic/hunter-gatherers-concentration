package assets

import "testing"

// TestAltSideIconsPopulated vérifie que les variantes AltSide sont réellement
// générées et peuplées dans le cache (pas un stub nil / repli recto), tout en
// restant distinctes du recto et de la tuile cachée (generateTileHidden).
func TestAltSideIconsPopulated(t *testing.T) {
	m := NewManager()

	creatures := []string{
		"lumifly", "shadowstalker", "burrower", "flutterwing",
		"specter", "echo_hound", "moss_monkey", "stonewarden", "fleeing_sprite",
	}
	for _, species := range creatures {
		alt := m.GetCreatureAltIcon(species)
		recto := m.GetCreatureIcon(species)
		hidden := m.GetTileImage("hidden", "default")
		if alt == nil {
			t.Errorf("AltSide manquant pour la créature %q", species)
			continue
		}
		if alt == recto {
			t.Errorf("AltSide de %q ne doit pas être le recto", species)
		}
		if alt == hidden {
			t.Errorf("AltSide de %q ne doit pas être la tuile cachée", species)
		}
	}

	resources := []struct {
		resourceType string
		stage        string
	}{
		{"dreamberry", "fruit"}, {"dreamberry", "gâté"}, {"moonstone", ""},
		{"whispering_herb", "mature"}, {"void_bloom", "pleine"},
		{"moss_truffle", "mature"}, {"echo_crystal", "résonnant"},
		{"sand_core", "stable"}, {"shadow_essence", ""}, {"crystal_shard", ""},
	}
	for _, r := range resources {
		alt := m.GetResourceAltIcon(r.resourceType, r.stage)
		recto := m.GetResourceIcon(r.resourceType, r.stage)
		hidden := m.GetTileImage("hidden", "default")
		if alt == nil {
			t.Errorf("AltSide manquant pour la ressource %q/%q", r.resourceType, r.stage)
			continue
		}
		if alt == recto || alt == hidden {
			t.Errorf("AltSide de %q/%q doit être distinct du recto et de la tuile cachée", r.resourceType, r.stage)
		}
	}

	// Le cas spécial Shadowstalker possède bien son propre envers.
	if m.GetCreatureAltIcon("shadowstalker") == m.GetCreatureAltIcon("lumifly") {
		t.Error("l'AltSide de Shadowstalker doit être spécifique à l'espèce")
	}
}

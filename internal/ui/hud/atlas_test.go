package hud

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
)

func TestAtlasResolveImageAltSideToggle(t *testing.T) {
	mgr := assets.NewManager()

	cases := []struct {
		key    string
		toggle bool
		isTile bool
	}{
		{"creature_shadowstalker", true, false},
		{"creature_lumifly", true, false},
		{"resource_dreamberry_fruit", true, false},
		{"resource_moonstone", true, false},
		{"tile_hidden", true, true},
		{"tile_revealed", true, true},
	}
	for _, tc := range cases {
		recto := atlasResolveImage(mgr, tc.key, false)
		if recto == nil {
			t.Fatalf("recto manquant pour %q", tc.key)
		}
		alt := atlasResolveImage(mgr, tc.key, tc.toggle)
		if alt == nil {
			t.Fatalf("image résolue nil pour %q (alt=%t)", tc.key, tc.toggle)
		}
		if tc.isTile {
			if alt != recto {
				t.Errorf("la tuile %q ne doit jamais basculer vers un AltSide", tc.key)
			}
		} else {
			if alt == recto {
				t.Errorf("l'icône %q doit basculer vers un AltSide distinct du recto", tc.key)
			}
			if alt == mgr.GetTileImage("hidden", "default") {
				t.Errorf("l'AltSide de %q ne doit pas être la tuile cachée", tc.key)
			}
		}
	}
}

func TestAtlasAssetsHaveValidRectoAndAltSide(t *testing.T) {
	mgr := assets.NewManager()
	for _, asset := range atlasAssets() {
		key, _ := atlasImageKey(asset, nil)
		if atlasResolveImage(mgr, key, false) == nil {
			t.Errorf("recto manquant dans le cache pour %q", key)
		}
		if asset.HasAltSide && atlasResolveImage(mgr, key, true) == atlasResolveImage(mgr, key, false) {
			t.Errorf("AltSide manquant ou identique au recto pour %q", key)
		}
	}
}

func TestAtlasClickTogglesAltSideAndArrowsKeepPriority(t *testing.T) {
	h := NewHUD(system.NewWorld())
	h.showAssetsDetails = true

	wx := (ui.ScreenWidth - atlasWinW) / 2
	wy := (ui.ScreenHeight - atlasWinH) / 2
	all := atlasAssets()

	// Page 1 : créatures et ressources (HasAltSide).
	h.assetPage = 1
	startIdx := h.assetPage * atlasItemsPerPage

	// Entrée "Lumifly" (icône d'entité, sans stade) : clic centre = bascule.
	lumiflyIdx := -1
	for i, a := range all {
		if a.Key == "creature_lumifly" {
			lumiflyIdx = i
			break
		}
	}
	if lumiflyIdx < 0 {
		t.Fatal("creature_lumifly absent de l'atlas")
	}
	ax, ay := atlasItemRect(wx, wy, lumiflyIdx-startIdx)
	if !h.HandleClick(ax+40, ay+40) {
		t.Fatal("le clic dans l'atlas doit être consommé")
	}
	if !h.atlasAltSide["creature_lumifly"] {
		t.Error("le clic doit activer l'AltSide de creature_lumifly")
	}
	h.HandleClick(ax+40, ay+40)
	if h.atlasAltSide["creature_lumifly"] {
		t.Error("un second clic doit revenir au recto")
	}

	// Entrée "tile_hidden" (tuile cachée, page 0) : aucun AltSide, pas d'état créé.
	h.assetPage = 0
	ax, ay = atlasItemRect(wx, wy, 0)
	h.HandleClick(ax+40, ay+40)
	if h.atlasAltSide["tile_hidden"] {
		t.Error("la tuile cachée ne doit pas basculer en AltSide")
	}

	// Entrée "Dreamberry" (avec stades, page 1) : la flèche gauche change le
	// stade sans activer l'AltSide.
	h.assetPage = 1
	dreamberryIdx := -1
	for i, a := range all {
		if a.Key == "resource_dreamberry" {
			dreamberryIdx = i
			break
		}
	}
	if dreamberryIdx < startIdx || dreamberryIdx >= startIdx+atlasItemsPerPage {
		t.Fatal("Dreamberry hors de la page 1")
	}
	ax, ay = atlasItemRect(wx, wy, dreamberryIdx-startIdx)
	before := h.resourceStageIndex["resource_dreamberry"]
	h.HandleClick(ax+6, ay+75)
	if h.resourceStageIndex["resource_dreamberry"] == before {
		t.Error("la flèche gauche doit changer le stade")
	}
	if h.atlasAltSide["resource_dreamberry_"+atlasResourceStages["resource_dreamberry"][h.resourceStageIndex["resource_dreamberry"]]] {
		t.Error("la flèche de stade ne doit pas activer l'AltSide")
	}
	// Garde-fou explicite : les zones des chevrons ne sont jamais des zones de
	// bascule AltSide (indépendamment de l'ordre des tests dans HandleClick).
	if atlasFrameHit(ax+6, ay+75, ax, ay) || atlasFrameHit(ax+82, ay+75, ax, ay) {
		t.Error("atlasFrameHit doit exclure les chevrons de stade")
	}
	imgKeyAfterArrow, _ := atlasImageKey(all[dreamberryIdx], h.resourceStageIndex)
	if h.atlasAltSide[imgKeyAfterArrow] {
		t.Error("un clic sur chevron ne doit jamais basculer l'AltSide")
	}

	// Clic au centre du cadre (hors flèches) : bascule du stade courant.
	imgKey, _ := atlasImageKey(all[dreamberryIdx], h.resourceStageIndex)
	h.HandleClick(ax+40, ay+40)
	if !h.atlasAltSide[imgKey] {
		t.Errorf("le clic sur le cadre doit activer l'AltSide de %q", imgKey)
	}
}

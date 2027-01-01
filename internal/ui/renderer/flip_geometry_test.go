package renderer

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
)

func TestResolveAltSideIconUsesAltAssetWhenSticky(t *testing.T) {
	manager := assets.NewManager()
	renderer := NewBoardRenderer(manager)
	ent := entity.NewBaseEntity(entity.TypeCreature)
	ent.SetFacing(entity.NewFacingWithAltSide(entity.TransIdentity, false, true))

	recto := manager.GetCreatureIcon("fleeing_sprite")
	alt := manager.GetCreatureAltIcon("fleeing_sprite")
	if recto == nil || alt == nil {
		t.Fatal("les assets recto et AltSide de fleeing_sprite doivent être disponibles")
	}

	got := renderer.resolveAltSideIcon(recto, &ent, "fleeing_sprite", "", true)
	if got != alt {
		t.Fatal("une entité avec AltSide=true doit utiliser l'asset AltSide")
	}
}

package entity

import (
	"testing"
)

func TestNewID(t *testing.T) {
	id1 := NewID()
	id2 := NewID()

	if id1 == id2 {
		t.Error("NewID should generate unique IDs")
	}

	if len(id1) == 0 {
		t.Error("NewID should not return empty string")
	}
}

func TestBaseEntity(t *testing.T) {
	e := NewBaseEntity(TypeResource)

	if e.GetType() != TypeResource {
		t.Errorf("Expected type %v, got %v", TypeResource, e.GetType())
	}

	if !e.IsActive() {
		t.Error("New entity should be active")
	}

	e.Deactivate()
	if e.IsActive() {
		t.Error("Entity should be inactive after Deactivate()")
	}
}

func TestPosition(t *testing.T) {
	p1 := Position{X: 1, Y: 2}
	p2 := Position{X: 3, Y: 4}

	result := p1.Add(p2)
	if result.X != 4 || result.Y != 6 {
		t.Errorf("Add failed: expected (4,6), got (%d,%d)", result.X, result.Y)
	}

	dist := p1.Distance(p2)
	if dist != 4 { // |1-3| + |2-4| = 2 + 2 = 4
		t.Errorf("Distance failed: expected 4, got %d", dist)
	}
}

func TestEntityManager(t *testing.T) {
	mgr := NewManager()

	// Test registration
	e1 := &BaseEntity{
		ID:     NewID(),
		EType:  TypeResource,
		Active: true,
	}
	e1.SetPosition(Position{X: 0, Y: 0})

	mgr.Register(e1)

	if mgr.Count() != 1 {
		t.Errorf("Expected 1 entity, got %d", mgr.Count())
	}

	// Test Get
	retrieved, ok := mgr.Get(e1.GetID())
	if !ok {
		t.Error("Failed to retrieve entity")
	}
	if retrieved.GetID() != e1.GetID() {
		t.Error("Retrieved wrong entity")
	}

	// Test GetByPosition
	byPos, ok := mgr.GetByPosition(Position{X: 0, Y: 0})
	if !ok {
		t.Error("Failed to get entity by position")
	}
	if byPos.GetID() != e1.GetID() {
		t.Error("GetByPosition returned wrong entity")
	}

	// Test UpdatePosition
	err := mgr.UpdatePosition(e1.GetID(), Position{X: 5, Y: 5})
	if err != nil {
		t.Errorf("UpdatePosition failed: %v", err)
	}

	// Old position should be empty
	_, ok = mgr.GetByPosition(Position{X: 0, Y: 0})
	if ok {
		t.Error("Old position should be empty after update")
	}

	// Test Remove
	mgr.Remove(e1.GetID())
	if mgr.Count() != 0 {
		t.Errorf("Expected 0 entities after removal, got %d", mgr.Count())
	}
}

func TestEntityTags(t *testing.T) {
	e := NewBaseEntity(TypeCreature)

	e.AddTag("hostile")
	if !e.HasTag("hostile") {
		t.Error("HasTag should return true for added tag")
	}

	// Duplicate tags should be ignored
	e.AddTag("hostile")
	if len(e.Tags) != 1 {
		t.Errorf("Duplicate tags should be ignored, got %d tags", len(e.Tags))
	}

	e.RemoveTag("hostile")
	if e.HasTag("hostile") {
		t.Error("Tag should be removed after RemoveTag")
	}
}

func TestQueryByTag(t *testing.T) {
	mgr := NewManager()

	e1 := NewBaseEntity(TypeResource)
	e1.SetPosition(Position{X: 0, Y: 0})
	e1.AddTag("valuable")

	e2 := NewBaseEntity(TypeCreature)
	e2.SetPosition(Position{X: 1, Y: 1})
	e2.AddTag("hostile")

	mgr.Register(&e1)
	mgr.Register(&e2)

	valuables := mgr.QueryByTag("valuable")
	if len(valuables) != 1 {
		t.Errorf("Expected 1 valuable entity, got %d", len(valuables))
	}
}

func TestGetByType(t *testing.T) {
	mgr := NewManager()

	e1 := NewBaseEntity(TypeResource)
	e1.SetPosition(Position{X: 0, Y: 0})

	e2 := NewBaseEntity(TypeCreature)
	e2.SetPosition(Position{X: 1, Y: 1})

	mgr.Register(&e1)
	mgr.Register(&e2)

	resources := mgr.GetByType(TypeResource)
	if len(resources) != 1 {
		t.Errorf("Expected 1 resource, got %d", len(resources))
	}

	creatures := mgr.GetByType(TypeCreature)
	if len(creatures) != 1 {
		t.Errorf("Expected 1 creature, got %d", len(creatures))
	}
}

func TestGetTypeVersion(t *testing.T) {
	mgr := NewManager()

	if v := mgr.GetTypeVersion(TypeTrack); v != 0 {
		t.Fatalf("Expected initial track version 0, got %d", v)
	}

	// Registering another entity type should not change TypeTrack version
	res := NewBaseEntity(TypeResource)
	res.SetPosition(Position{X: 0, Y: 0})
	mgr.Register(&res)
	if v := mgr.GetTypeVersion(TypeTrack); v != 0 {
		t.Errorf("Expected track version 0 after registering resource, got %d", v)
	}

	// Registering a track increments TypeTrack version
	track := NewTrack("intent_beam", 2, Position{X: 1, Y: 1}, Position{X: 1, Y: 0})
	mgr.Register(track)
	if v := mgr.GetTypeVersion(TypeTrack); v != 1 {
		t.Errorf("Expected track version 1 after registering track, got %d", v)
	}

	// Removing a non-existent ID does not change version
	mgr.Remove("non_existent")
	if v := mgr.GetTypeVersion(TypeTrack); v != 1 {
		t.Errorf("Expected track version 1 after removing unknown ID, got %d", v)
	}

	// Removing the track increments TypeTrack version again
	mgr.Remove(track.GetID())
	if v := mgr.GetTypeVersion(TypeTrack); v != 2 {
		t.Errorf("Expected track version 2 after removing track, got %d", v)
	}
}

func TestD4OrientationAndMirrorParity(t *testing.T) {
	allTrans := []Transformation{
		TransIdentity, TransRot90, TransRot180, TransRot270,
		TransMirrorH, TransMirrorD1, TransMirrorV, TransMirrorD2,
	}

	// Toutes les transformations D4 projettent DirNorth dans {N, E, S, O}
	// et admettent une transformation inverse exacte.
	for _, tr := range allTrans {
		dir := TransformDirection(DirNorth, tr)
		if !IsCardinalDirection(dir) {
			t.Errorf("Transform %v mapped DirNorth to non-cardinal %v", tr, dir)
		}
		inv := InverseTransformation(tr)
		if got := Compose(tr, inv); got != TransIdentity {
			t.Errorf("Compose(%v, Inverse(%v)=%v) = %v, want Identity", tr, tr, inv, got)
		}
		if got := Compose(inv, tr); got != TransIdentity {
			t.Errorf("Compose(Inverse(%v)=%v, %v) = %v, want Identity", tr, inv, tr, got)
		}
	}

	// Vérifie IsMirrored
	for _, tr := range []Transformation{TransIdentity, TransRot90, TransRot180, TransRot270} {
		if IsMirrored(tr) {
			t.Errorf("Expected %v not to be mirrored", tr)
		}
	}
	for _, tr := range []Transformation{TransMirrorH, TransMirrorD1, TransMirrorV, TransMirrorD2} {
		if !IsMirrored(tr) {
			t.Errorf("Expected %v to be mirrored", tr)
		}
	}

	// RotateToOrientation préserve la parité géométrique, contrairement à SetOrientation.
	e := NewBaseEntity(TypeResource)
	e.SetFacing(NewFacing(TransMirrorH, false)) // North, réflexion D4
	if e.GetOrientation() != DirNorth {
		t.Fatalf("Expected DirNorth for TransMirrorH, got %v", e.GetOrientation())
	}
	e.RotateToOrientation(DirEast)
	if e.GetOrientation() != DirEast {
		t.Errorf("Expected DirEast after RotateToOrientation(DirEast), got %v", e.GetOrientation())
	}
	if !IsMirrored(e.GetFacing().Transform()) {
		t.Errorf("Expected mirror parity preserved after RotateToOrientation, got %v", e.GetFacing().Transform())
	}
	e.SetOrientation(DirSouth)
	if e.GetOrientation() != DirSouth || IsMirrored(e.GetFacing().Transform()) {
		t.Errorf("Expected pure rotation DirSouth without mirror after SetOrientation, got %v", e.GetFacing().Transform())
	}

	// Une réflexion D4 ne porte plus AltSide : l'état reste explicite.
	if e.GetFacing().AltSide() || e.IsMirrored() {
		t.Error("une rotation pure ne doit pas activer AltSide")
	}

	// Sur une entité vierge, ToggleMirrored/SetMirrored pilotent uniquement
	// FlatFlipParity ; AltSide reste réservé aux événements.
	clean := NewBaseEntity(TypeResource)
	if clean.IsMirrored() || clean.GetFacing().FlatFlipParity() {
		t.Error("la parité doit démarrer à false")
	}
	clean.ToggleMirrored()
	if !clean.GetFacing().FlatFlipParity() || clean.IsMirrored() || clean.GetFacing().AltSide() {
		t.Error("ToggleMirrored doit piloter FlatFlipParity sans activer AltSide")
	}
	clean.ToggleMirrored()
	if clean.GetFacing().FlatFlipParity() {
		t.Error("le second ToggleMirrored doit désactiver FlatFlipParity")
	}
	if clean.IsMirrored() || clean.GetFacing().AltSide() {
		t.Error("le second ToggleMirrored ne doit pas activer AltSide")
	}
	clean.SetMirrored(true)
	if !clean.GetFacing().FlatFlipParity() || clean.IsMirrored() || clean.GetFacing().AltSide() {
		t.Error("SetMirrored(true) doit piloter FlatFlipParity sans activer AltSide")
	}

	// Séquence multi-clics (FlipTop -> FlipTopRight -> FlipLeft -> Rot90)
	e2 := NewBaseEntity(TypeStructure)
	for _, step := range []Transformation{
		FlipTop.ToTransformation(),
		FlipTopRight.ToTransformation(),
		FlipLeft.ToTransformation(),
		TransRot90,
	} {
		e2.SetFacing(e2.GetFacing().WithRotation(step))
		if e2.GetOrientation() != TransformDirection(DirNorth, e2.GetFacing().Transform()) {
			t.Fatalf("GetOrientation diverged from TransformDirection(DirNorth, Transform)")
		}
	}
}

func TestCompareAndClassifyOrientations(t *testing.T) {
	if got := CompareOrientations(DirNorth, DirNorth); got != OrientationIdentical {
		t.Errorf("CompareOrientations(N,N) = %v, want Identique", got)
	}
	if got := CompareOrientations(DirEast, DirWest); got != OrientationOpposite {
		t.Errorf("CompareOrientations(E,O) = %v, want Opposée", got)
	}
	if got := CompareOrientations(DirNorth, DirEast); got != OrientationPerpendicular {
		t.Errorf("CompareOrientations(N,E) = %v, want Perpendiculaire", got)
	}
	if got := CompareOrientations(DirNorth, DirNorthEast); got != OrientationOther {
		t.Errorf("CompareOrientations(N,NE) = %v, want Autre", got)
	}

	if got := ClassifyOrientations([]Direction{DirNorth, DirSouth, DirEast}); got != OrientationOpposite {
		t.Errorf("ClassifyOrientations(N,S,E) = %v, want Opposée", got)
	}
	if got := ClassifyOrientations([]Direction{DirNorth, DirNorth, DirEast}); got != OrientationPerpendicular {
		t.Errorf("ClassifyOrientations(N,N,E) = %v, want Perpendiculaire", got)
	}
	if got := ClassifyOrientations([]Direction{DirNorth, DirNorth, DirNorthEast}); got != OrientationOther {
		t.Errorf("ClassifyOrientations(N,N,NE) = %v, want Autre", got)
	}
}

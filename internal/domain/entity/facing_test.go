package entity

import "testing"

func TestFacingEffectiveParityTruthTable(t *testing.T) {
	for _, tr := range []Transformation{
		TransIdentity, TransRot90, TransRot180, TransRot270,
		TransMirrorH, TransMirrorD1, TransMirrorV, TransMirrorD2,
	} {
		for _, flatParity := range []bool{false, true} {
			f := NewFacing(tr, flatParity)
			want := false
			if got := f.IsMirrored(); got != want {
				t.Errorf("NewFacing(%v, %t).IsMirrored() = %t, attendu %t", tr, flatParity, got, want)
			}
			if got := f.Orientation(); got != TransformDirection(DirNorth, tr) {
				t.Errorf("NewFacing(%v, %t).Orientation() = %v, attendu %v", tr, flatParity, got, TransformDirection(DirNorth, tr))
			}
			snap := f.Snapshot()
			if snap.Orientation != f.Orientation() || snap.Mirrored != f.IsMirrored() {
				t.Errorf("Snapshot(%v, %t) = %+v incohérent", tr, flatParity, snap)
			}
		}
	}
}

func TestFacingApplyFlipPreservesInvariant(t *testing.T) {
	cases := []struct {
		name         string
		start        Facing
		flip         FlipDirection
		flatPlot     bool
		wantTrans    Transformation
		wantFlat     bool
		wantOrient   Direction
		wantMirrored bool
	}{
		{
			name:         "parcelle pentue : flip gauche puis droite annule la réflexion",
			start:        NewFacing(TransIdentity, false),
			flip:         FlipLeft,
			flatPlot:     false,
			wantTrans:    TransMirrorH,
			wantFlat:     false,
			wantOrient:   DirNorth,
			wantMirrored: false,
		},
		{
			name:         "parcelle plate : flip centre sans changement de cap ni de D4",
			start:        NewFacing(TransRot90, false),
			flip:         FlipCenter,
			flatPlot:     true,
			wantTrans:    TransRot90,
			wantFlat:     true,
			wantOrient:   DirEast,
			wantMirrored: true,
		},
		{
			name:         "parcelle plate : reveal directionnel après masquage centre",
			start:        NewFacing(TransRot270, true),
			flip:         FlipLeft,
			flatPlot:     true,
			wantTrans:    TransMirrorD2,
			wantFlat:     false,
			wantOrient:   DirEast,
			wantMirrored: true,
		},
		{
			name:         "parcelle pentue : reveal droite conserve AltSide",
			start:        NewFacingWithAltSide(TransMirrorD1, false, true),
			flip:         FlipRight,
			flatPlot:     false,
			wantTrans:    TransRot90,
			wantFlat:     false,
			wantOrient:   DirEast,
			wantMirrored: true,
		},
		{
			name:         "clic directionnel hors plat conserve AltSide",
			start:        NewFacingWithAltSide(TransRot90, true, true),
			flip:         FlipLeft,
			flatPlot:     false,
			wantTrans:    TransMirrorD1,
			wantFlat:     true,
			wantOrient:   DirWest,
			wantMirrored: true,
		},
		{
			name:         "Revealed -> Hidden sur SlopeFlat bascule AltSide",
			start:        NewFacing(TransMirrorD2, false),
			flip:         FlipCenter,
			flatPlot:     true,
			wantTrans:    TransMirrorD2,
			wantFlat:     true,
			wantOrient:   DirEast,
			wantMirrored: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			beforeTrans, beforeFlat := tc.start.Transform(), tc.start.FlatFlipParity()
			got := tc.start.ApplyFlip(tc.flip, tc.flatPlot)
			if got.Transform() != tc.wantTrans || got.FlatFlipParity() != tc.wantFlat {
				t.Errorf("ApplyFlip = (%v,%t), attendu (%v,%t)", got.Transform(), got.FlatFlipParity(), tc.wantTrans, tc.wantFlat)
			}
			if got.Orientation() != tc.wantOrient || got.IsMirrored() != tc.wantMirrored {
				t.Errorf("ApplyFlip orientation/parité = (%v,%t), attendu (%v,%t)", got.Orientation(), got.IsMirrored(), tc.wantOrient, tc.wantMirrored)
			}
			if tc.start.Transform() != beforeTrans || tc.start.FlatFlipParity() != beforeFlat {
				t.Fatal("ApplyFlip a muté le Value Object d'origine")
			}
		})
	}
}

func TestFacingWithOrientationAndRotatePreserveFlatParity(t *testing.T) {
	f := NewFacing(TransMirrorH, true)
	if got := f.WithOrientation(DirSouth); got.Transform() != TransRot180 || !got.FlatFlipParity() || got.IsMirrored() {
		t.Errorf("WithOrientation(DirSouth) = %+v, attendu (Rot180, flat=true, effective=false)", got)
	}
	r := f.RotateToOrientation(DirEast)
	if r.Transform() != TransMirrorD2 || !r.FlatFlipParity() || r.IsMirrored() {
		t.Errorf("RotateToOrientation(DirEast) = %+v, attendu (MirrorD2, flat=true, effective=false)", r)
	}
	if w := f.WithTransform(TransRot270); w.Transform() != TransRot270 || !w.FlatFlipParity() || w.IsMirrored() {
		t.Errorf("WithTransform(Rot270) = %+v, attendu (Rot270, flat=true, effective=false)", w)
	}
	if w := f.WithRotation(TransRot90); w.Transform() != TransMirrorD2 || !w.FlatFlipParity() || w.IsMirrored() {
		t.Errorf("WithRotation(Rot90) = %+v, attendu (MirrorD2, flat=true, effective=false)", w)
	}
}

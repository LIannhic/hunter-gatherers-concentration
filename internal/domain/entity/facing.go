package entity

// FacingSnapshot est le snapshot immuable de l'orientation et de la parité
// « dos / envers » effective d'une tuile. Il est capturé avant RemoveEntity()
// et transporté dans les événements de domaine (TileMatched, TileMerged).
type FacingSnapshot struct {
	Orientation Direction
	Mirrored    bool
}

// Facing est le Value Object immuable regroupant la transformation D4 d'une
// tuile, la parité des retournements sur parcelle plate et l'état AltSide
// explicite porté par la tuile.
//
// Invariant métier :
//   - AltSide bascule uniquement lors de Revealed -> Hidden sur SlopeFlat,
//     quand flatPlot vaut true dans ApplyFlip ;
//   - RevealTile et les changements D4 conservent AltSide ;
//   - IsMirrored() retourne directement AltSide.
//
// AltSide pilote les libellés REFLET / REFLET OPPOSÉ du combo et le choix de
// l'icône AltSide, sans effet sur l'association ni sur le delta d'XP.
type Facing struct {
	transform      Transformation
	flatFlipParity bool
	altSide        bool
}

// NewFacing construit un Facing à partir d'une transformation D4 et de la
// parité des flips sur parcelle plate. AltSide démarre à false.
func NewFacing(t Transformation, flatFlipParity bool) Facing {
	return Facing{
		transform:      t,
		flatFlipParity: flatFlipParity,
		altSide:        false,
	}
}

// NewFacingWithAltSide restaure un Facing depuis le composant ECS.
func NewFacingWithAltSide(t Transformation, flatFlipParity, altSide bool) Facing {
	return Facing{
		transform:      t,
		flatFlipParity: flatFlipParity,
		altSide:        altSide,
	}
}

// Transform retourne la transformation D4 persistante (géométrie uniquement).
func (f Facing) Transform() Transformation { return f.transform }

// FlatFlipParity retourne la parité des retournements sur parcelle plate.
func (f Facing) FlatFlipParity() bool { return f.flatFlipParity }

// GeometricParity retourne la parité géométrique (réflexion) de la transformation D4.
func (f Facing) GeometricParity() bool { return IsMirrored(f.transform) }

// AltSide retourne l'état « envers » de la tuile.
func (f Facing) AltSide() bool { return f.altSide }

// IsMirrored retourne l'état AltSide porté explicitement par la tuile.
func (f Facing) IsMirrored() bool { return f.altSide }

// Orientation retourne le cap cardinal vers lequel pointe le « haut » de la tuile
// après application de la transformation D4.
func (f Facing) Orientation() Direction { return TransformDirection(DirNorth, f.transform) }

// ApplyFlip applique un retournement et retourne un nouveau Facing (VO immuable).
// flatPlot vaut true uniquement pour Revealed -> Hidden sur SlopeFlat : il
// bascule flatFlipParity et AltSide. RevealTile passe false.
func (f Facing) ApplyFlip(flipDir FlipDirection, flatPlot bool) Facing {
	newTransform := Compose(f.transform, flipDir.ToTransformation())
	newFlat := f.flatFlipParity != flatPlot
	return Facing{
		transform:      newTransform,
		flatFlipParity: newFlat,
		altSide:        f.altSide != flatPlot,
	}
}

// WithTransform remplace la transformation D4 en conservant flatFlipParity et
// AltSide.
// Utilisé par la rotation de grille et la persistance des animations de flip.
func (f Facing) WithTransform(t Transformation) Facing {
	return NewFacingWithAltSide(t, f.flatFlipParity, f.altSide)
}

// WithRotation compose une rotation pure (ex. TransRot90 lors d'un séisme) en
// conservant flatFlipParity et AltSide.
func (f Facing) WithRotation(rot Transformation) Facing {
	return f.WithTransform(Compose(f.transform, rot))
}

// WithOrientation réinitialise la transformation vers une rotation pure pointant
// vers o (sans réflexion D4 résiduelle), en conservant flatFlipParity et AltSide.
func (f Facing) WithOrientation(o Direction) Facing {
	var t Transformation
	switch o {
	case DirNorth:
		t = TransIdentity
	case DirEast:
		t = TransRot90
	case DirSouth:
		t = TransRot180
	case DirWest:
		t = TransRot270
	default:
		return f
	}
	return f.WithTransform(t)
}

// RotateToOrientation ajuste l'orientation cardinale via une rotation pure,
// en conservant flatFlipParity et AltSide.
func (f Facing) RotateToOrientation(o Direction) Facing {
	current := f.Orientation()
	if !IsCardinalDirection(o) || !IsCardinalDirection(current) || current == o {
		return f
	}
	steps := (orientationStep(o) - orientationStep(current) + 4) % 4
	var rot Transformation
	switch steps {
	case 1:
		rot = TransRot90
	case 2:
		rot = TransRot180
	case 3:
		rot = TransRot270
	default:
		return f
	}
	return f.WithRotation(rot)
}

// Snapshot fige l'orientation et AltSide pour transport dans un événement.
func (f Facing) Snapshot() FacingSnapshot {
	return FacingSnapshot{Orientation: f.Orientation(), Mirrored: f.IsMirrored()}
}

// CaptureFacing retourne le snapshot immuable du facing d'une entité.
func CaptureFacing(e Entity) FacingSnapshot {
	return e.GetFacing().Snapshot()
}

package renderer

import (
	"image/color"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// La géométrie et la palette du liseré vivent dans le package assets afin d'être
// partagées avec la génération des sprites et des tuiles de fusion de l'atlas.

func cumulBorderColor(level int) color.RGBA {
	return assets.CumulBorderColor(level)
}

func cumulBorderPolygon(level int) [][2]float32 {
	return assets.CumulBorderPolygon(level)
}

func cumulFramePolygon(level int) [][2]float32 {
	return assets.CumulFramePolygon(level)
}

func scaleCumulPolygon(pts [][2]float32, scale float32) [][2]float32 {
	return assets.ScaleCumulPolygon(pts, scale)
}

// mapCumulPolygonToQuad projette un contour normalisé [0,1]² sur le quad de la face,
// via interpolation bilinéaire (TL, TR, BR, BL). Le fond polygonal suit ainsi le
// tilt 3D, la rotation du plateau, le bounce et la mise à l'échelle du cumul.
func mapCumulPolygonToQuad(pts [][2]float32, v []ebiten.Vertex) [][2]float32 {
	quad := [4][2]float32{
		{v[0].DstX, v[0].DstY},
		{v[1].DstX, v[1].DstY},
		{v[2].DstX, v[2].DstY},
		{v[3].DstX, v[3].DstY},
	}
	return assets.MapCumulPolygonToQuad(pts, quad)
}

func alphaCumulColor(c color.RGBA, alpha float32) color.RGBA {
	if alpha < 0 {
		alpha = 0
	} else if alpha > 1 {
		alpha = 1
	}
	return color.RGBA{c.R, c.G, c.B, uint8(float32(c.A) * alpha)}
}

func toCumulRGBA(c color.Color) color.RGBA {
	if c == nil {
		return color.RGBA{}
	}
	r, g, b, a := c.RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

// drawCumulFill remplit l'intérieur du liseré avec la couleur de fond de l'entité,
// en un seul appel DrawTriangles (tilt, rotation, échelle de cumul conservés).
func drawCumulFill(target, white *ebiten.Image, v []ebiten.Vertex, level int, clr color.Color, alpha float32) {
	if level <= 0 || clr == nil || white == nil || len(v) < 4 {
		return
	}
	pts := mapCumulPolygonToQuad(scaleCumulPolygon(cumulBorderPolygon(level), 0.96), v)
	var path vector.Path
	path.MoveTo(pts[0][0], pts[0][1])
	for _, p := range pts[1:] {
		path.LineTo(p[0], p[1])
	}
	path.Close()

	vertices, indices := path.AppendVerticesAndIndicesForFilling(nil, nil)
	c := alphaCumulColor(toCumulRGBA(clr), alpha)
	cr, cg, cb, ca := float32(c.R)/255, float32(c.G)/255, float32(c.B)/255, float32(c.A)/255
	for i := range vertices {
		vertices[i].SrcX, vertices[i].SrcY = 0.5, 0.5
		vertices[i].ColorR, vertices[i].ColorG, vertices[i].ColorB, vertices[i].ColorA = cr, cg, cb, ca
	}
	target.DrawTriangles(vertices, indices, white, &ebiten.DrawTrianglesOptions{AntiAlias: true})
}

// drawCumulButtonFrame dessine le cadre d'icône pré-rendu teinté par la couleur du
// bouton : 1 DrawImage au lieu de dizaines de vector.StrokeLine par frame.
func drawCumulButtonFrame(target, sprite *ebiten.Image, x, y, size float32, clr color.Color) {
	if sprite == nil || clr == nil {
		return
	}
	sw, sh := sprite.Size()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(size)/float64(sw), float64(size)/float64(sh))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	target.DrawImage(sprite, op)
}

// drawCumulBorder dessine le liseré de fusion pré-rendu sur la géométrie de la face
// (tilt, rotation, échelle de cumul) en un seul appel DrawTriangles.
func drawCumulBorder(target, sprite *ebiten.Image, v []ebiten.Vertex, alpha float32) {
	if sprite == nil || len(v) < 4 {
		return
	}
	sw, sh := sprite.Size()
	vBorder := make([]ebiten.Vertex, 4)
	copy(vBorder, v[:4])
	vBorder[0].SrcX, vBorder[0].SrcY = 0, 0
	vBorder[1].SrcX, vBorder[1].SrcY = float32(sw), 0
	vBorder[2].SrcX, vBorder[2].SrcY = float32(sw), float32(sh)
	vBorder[3].SrcX, vBorder[3].SrcY = 0, float32(sh)

	if alpha < 1 {
		if alpha < 0 {
			alpha = 0
		}
		for i := range vBorder {
			vBorder[i].ColorR *= alpha
			vBorder[i].ColorG *= alpha
			vBorder[i].ColorB *= alpha
			vBorder[i].ColorA *= alpha
		}
	}
	target.DrawTriangles(vBorder, []uint16{0, 1, 2, 0, 2, 3}, sprite, &ebiten.DrawTrianglesOptions{AntiAlias: true})
}

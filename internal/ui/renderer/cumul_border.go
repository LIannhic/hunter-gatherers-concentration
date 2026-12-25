package renderer

import (
	"image/color"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// La géométrie et la palette du liseré vivent dans le package assets afin d'être
// partagées avec la génération des tuiles de fusion de l'atlas.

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
// via interpolation bilinéaire (TL, TR, BR, BL). Le liseré suit ainsi le tilt 3D,
// la rotation du plateau, le bounce et la mise à l'échelle du cumul.
func mapCumulPolygonToQuad(pts [][2]float32, v []ebiten.Vertex) [][2]float32 {
	quad := [4][2]float32{
		{v[0].DstX, v[0].DstY},
		{v[1].DstX, v[1].DstY},
		{v[2].DstX, v[2].DstY},
		{v[3].DstX, v[3].DstY},
	}
	return assets.MapCumulPolygonToQuad(pts, quad)
}

func strokeCumulPolygon(target *ebiten.Image, pts [][2]float32, width float32, clr color.Color) {
	for i := 0; i < len(pts); i++ {
		a := pts[i]
		b := pts[(i+1)%len(pts)]
		vector.StrokeLine(target, a[0], a[1], b[0], b[1], width, clr, true)
	}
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
// en suivant la même géométrie (tilt, rotation, échelle de cumul).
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

// drawCumulButtonFrame trace le cadre d'une icône de bouton selon le niveau de cumul.
// Seule la forme change ; la couleur est fournie par l'appelant (inchangée).
func drawCumulButtonFrame(target *ebiten.Image, x, y, size float32, level int, width float32, clr color.Color) {
	quad := []ebiten.Vertex{
		{DstX: x, DstY: y},
		{DstX: x + size, DstY: y},
		{DstX: x + size, DstY: y + size},
		{DstX: x, DstY: y + size},
	}
	strokeCumulPolygon(target, mapCumulPolygonToQuad(cumulFramePolygon(level), quad), width, clr)
}

// drawCumulBorder dessine le liseré de fusion (octogone + pointes) sur la face d'une
// tuile cumulée. Double contour sombre/coloré, avec un filet interne pour les niveaux 2+.
func drawCumulBorder(target *ebiten.Image, v []ebiten.Vertex, level int, alpha float32) {
	if level <= 0 || len(v) < 4 {
		return
	}

	base := cumulBorderPolygon(level)
	bright := cumulBorderColor(level)

	// Contour externe sombre pour détacher le liseré du fond de la tuile.
	strokeCumulPolygon(target, mapCumulPolygonToQuad(base, v), 3.5, alphaCumulColor(color.RGBA{20, 15, 25, 235}, alpha))

	// Liseré principal coloré, légèrement rentré.
	strokeCumulPolygon(target, mapCumulPolygonToQuad(scaleCumulPolygon(base, 0.96), v), 2, alphaCumulColor(bright, alpha))

	// Filet interne éclairci à partir du niveau 2 (effet « double liseré »).
	if level >= 2 {
		highlight := color.RGBA{
			R: min(uint8(255), bright.R+55),
			G: min(uint8(255), bright.G+55),
			B: min(uint8(255), bright.B+55),
			A: 220,
		}
		strokeCumulPolygon(target, mapCumulPolygonToQuad(scaleCumulPolygon(base, 0.91), v), 1, alphaCumulColor(highlight, alpha))
	}
}

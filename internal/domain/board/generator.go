package board

import (
	"fmt"
	"math/rand"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

// LayoutGenerator est un service de domaine responsable de la création structurelle du monde.
type LayoutGenerator struct{}

// NewLayoutGenerator crée une nouvelle instance du générateur.
func NewLayoutGenerator() *LayoutGenerator {
	return &LayoutGenerator{}
}

const (
	minimapSize  = 9  // minimap 9x9 (81 emplacements de zones)
	maxPathZones = 40 // plafond du chemin principal (réserve zone de fin + impasses + marge anti-saturation)
)

// GenerateDreamPlane génère un réseau de zones interconnectées selon la difficulté choisie.
// L'extension du plan est strictement bornée par min(playerLevel, worldsCleared).
func (g *LayoutGenerator) GenerateDreamPlane(id string, level meta.DifficultyLevel, worldsCleared, playerLevel int) *DreamPlane {
	plane := NewDreamPlane(id)

	// 1. Détermination de l'échelle de l'expédition
	pathLength := g.calculatePathLength(level, worldsCleared, playerLevel)
	sizes := g.getZoneSizes(level)

	var pathZoneIDs []string

	// 2. Création de la zone de départ (Toujours 6x6 pour accueillir le portail de base)
	startGrid := NewGrid("zone_start", 6, 6, BiomeDefault)
	plane.AddZone(startGrid)
	plane.StartZoneID = startGrid.ID
	plane.Coords[startGrid.ID] = Position{4, 4} // Position centrale sur la minimap 9x9
	pathZoneIDs = append(pathZoneIDs, startGrid.ID)

	// 3. Expansion du chemin principal
	biomes := []BiomeType{BiomeForest, BiomeCave, BiomeDesert, BiomeSwamp}
	for i := 0; i < pathLength; i++ {
		biome := biomes[rand.Intn(len(biomes))]
		gridID := fmt.Sprintf("zone_%d", i+1)

		// La taille augmente progressivement du départ vers l'arrivée
		w, h := g.pickSizeProgressive(sizes, i, pathLength)
		grid := NewGrid(gridID, w, h, biome)

		prevID := pathZoneIDs[len(pathZoneIDs)-1]
		dir, coords, ok := g.findAvailableDirectionAndCoords(plane, prevID)
		if !ok {
			break // Arrêt du chemin si l'espace est saturé
		}

		plane.AddZone(grid)
		plane.Coords[gridID] = coords
		plane.Connect(prevID, gridID, dir)
		pathZoneIDs = append(pathZoneIDs, grid.ID)
	}

	// 4. Création de la zone finale
	lastID := pathZoneIDs[len(pathZoneIDs)-1]
	dir, coords, ok := g.findAvailableDirectionAndCoords(plane, lastID)
	if ok {
		endGrid := NewGrid("zone_end", 6, 6, BiomeDefault)
		plane.AddZone(endGrid)
		plane.EndZoneID = endGrid.ID
		plane.Coords[endGrid.ID] = coords
		plane.Connect(lastID, endGrid.ID, dir)
		pathZoneIDs = append(pathZoneIDs, endGrid.ID)
	} else {
		plane.EndZoneID = lastID
	}

	// 5. Ajout de chemins secondaires (impasses) — jamais sur la zone de fin
	g.addDeadEnds(plane, pathZoneIDs, plane.EndZoneID, biomes, sizes)

	// 6. Configuration des zones de sécurité (Portails)
	g.SetupPortalArea(plane.Zones[plane.StartZoneID], true)
	if _, ok := plane.Zones[plane.EndZoneID]; ok {
		g.SetupPortalArea(plane.Zones[plane.EndZoneID], false)
	}

	return plane
}

// GenerateArcadePlane génère une grille 6x6 simple pour le mode Arcade.
func (g *LayoutGenerator) GenerateArcadePlane(id string) *DreamPlane {
	plane := NewDreamPlane(id)

	startGrid := NewGrid("zone_arcade", 6, 6, BiomeDefault)
	plane.AddZone(startGrid)
	plane.Coords[startGrid.ID] = Position{4, 4}

	return plane
}

// CalculateWorldExtension borne l'extension liée aux éclats de plan par
// min(playerLevel, worldsCleared), clampée à 0 si négatif et plafonnée pour
// éviter la saturation de la minimap 9x9 (avec zone de fin et impasses).
func CalculateWorldExtension(level meta.DifficultyLevel, worldsCleared, playerLevel int) int {
	base, coeff := 6, 2
	switch level {
	case meta.LevelEasy:
		base, coeff = 4, 1
	case meta.LevelNormal:
		base, coeff = 5, 2
	}
	extension := max(0, min(playerLevel, worldsCleared))
	maxExtra := max(0, (maxPathZones-base)/coeff)
	return min(extension, maxExtra)
}

// calculatePathLength définit le nombre de zones à traverser.
func (g *LayoutGenerator) calculatePathLength(level meta.DifficultyLevel, cleared, playerLevel int) int {
	extension := CalculateWorldExtension(level, cleared, playerLevel)
	switch level {
	case meta.LevelEasy:
		return min(4+extension, maxPathZones)
	case meta.LevelNormal:
		return min(5+2*extension, maxPathZones)
	default:
		return min(6+2*extension, maxPathZones)
	}
}

// getZoneSizes retourne la liste des tailles possibles pour une difficulté,
// triées par surface croissante (largeur, hauteur).
// Easy  : 3x3, 3x4, 4x3, 4x4
// Normal: 3x4, 4x3, 4x4, 4x5, 5x4
// Hard  : 4x5, 5x4, 5x5, 5x6, 6x5, 6x6
// Insane: 6x6 uniquement
func (g *LayoutGenerator) getZoneSizes(level meta.DifficultyLevel) [][2]int {
	switch level {
	case meta.LevelEasy:
		return [][2]int{{3, 3}, {3, 4}, {4, 3}, {4, 4}}
	case meta.LevelNormal:
		return [][2]int{{3, 4}, {4, 3}, {4, 4}, {4, 5}, {5, 4}}
	case meta.LevelInsane:
		return [][2]int{{6, 6}}
	default: // Hard
		return [][2]int{{4, 5}, {5, 4}, {5, 5}, {5, 6}, {6, 5}, {6, 6}}
	}
}

// ZoneSizes expose les tailles de grille possibles pour une difficulté.
// Utilisé notamment par les infobulles du sélecteur de difficulté.
func ZoneSizes(level meta.DifficultyLevel) [][2]int {
	return (&LayoutGenerator{}).getZoneSizes(level)
}

// pickSizeProgressive choisit une taille dans la liste en fonction de la position
// dans le chemin (index sur total). Plus index est grand, plus la taille choisie
// est grande, donnant une progression du départ vers l'arrivée.
func (g *LayoutGenerator) pickSizeProgressive(sizes [][2]int, index, total int) (int, int) {
	if len(sizes) == 0 {
		return 6, 6
	}
	if total <= 1 {
		s := sizes[len(sizes)/2]
		return s[0], s[1]
	}
	// Répartition linéaire : index 0 -> taille 0, index total-1 -> taille dernière
	idx := (index * (len(sizes) - 1)) / (total - 1)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sizes) {
		idx = len(sizes) - 1
	}
	s := sizes[idx]
	return s[0], s[1]
}

// findAvailableDirectionAndCoords localise un emplacement adjacent libre pour une nouvelle zone.
func (g *LayoutGenerator) findAvailableDirectionAndCoords(plane *DreamPlane, zoneID string) (Direction, Position, bool) {
	currentPos := plane.Coords[zoneID]
	allDirs := []Direction{North, South, East, West}
	rand.Shuffle(len(allDirs), func(i, j int) {
		allDirs[i], allDirs[j] = allDirs[j], allDirs[i]
	})

	for _, d := range allDirs {
		if _, exists := plane.GetConnectedZone(zoneID, d); exists {
			continue
		}

		vec := DirectionVector(d)
		newPos := Position{X: currentPos.X + vec.X, Y: currentPos.Y + vec.Y}

		if newPos.X < 0 || newPos.X > 8 || newPos.Y < 0 || newPos.Y > 8 {
			continue
		}

		occupied := false
		for _, pos := range plane.Coords {
			if pos == newPos {
				occupied = true
				break
			}
		}

		if !occupied {
			return d, newPos, true
		}
	}

	return -1, Position{}, false
}

// addDeadEnds injecte des zones optionnelles pour l'exploration.
// Aucune impasse n'est créée sur la zone de fin (endZoneID).
func (g *LayoutGenerator) addDeadEnds(plane *DreamPlane, path []string, endZoneID string, biomes []BiomeType, sizes [][2]int) {
	numDeadEnds := rand.Intn(2) + 1
	for i := 0; i < numDeadEnds; i++ {
		// Choisir un parent parmi les zones du chemin, sauf la zone de fin
		var candidates []string
		for _, p := range path {
			if p != endZoneID {
				candidates = append(candidates, p)
			}
		}
		if len(candidates) == 0 {
			continue
		}

		parentID := candidates[rand.Intn(len(candidates))]
		dir, coords, ok := g.findAvailableDirectionAndCoords(plane, parentID)
		if !ok {
			continue
		}

		deadID := fmt.Sprintf("deadend_%d", i+1)
		biome := biomes[rand.Intn(len(biomes))]

		// La taille suit la progression du chemin vers la zone de fin : une
		// impasse depuis la zone de commencement prend la taille minimale,
		// sinon elle reprend la taille du parent (définie par pickSizeProgressive).
		var s [2]int
		if parentID == plane.StartZoneID {
			s = sizes[0]
		} else if parentGrid, ok := plane.Zones[parentID]; ok {
			s = [2]int{parentGrid.Width, parentGrid.Height}
		} else {
			s = sizes[0]
		}
		grid := NewGrid(deadID, s[0], s[1], biome)
		plane.AddZone(grid)
		plane.Coords[deadID] = coords
		plane.Connect(parentID, deadID, dir)
	}
}

// SetupPortalArea configure les dolmens/obélisques autour du portail dans une zone 6x6.
func (g *LayoutGenerator) SetupPortalArea(grid *Grid, isStart bool) {
	structureType := "obelisk"
	if isStart {
		structureType = "dolmen"
	}

	corners := map[Position]bool{
		{1, 1}: true, {1, 4}: true, {4, 1}: true, {4, 4}: true,
	}
	portals := map[Position]bool{
		{2, 2}: true, {2, 3}: true, {3, 2}: true, {3, 3}: true,
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			pos := Position{X: x, Y: y}
			plot, err := grid.Get(pos)
			if err != nil {
				continue
			}

			if corners[pos] {
				plot.StructureID = fmt.Sprintf("struct_%s_%d_%d", structureType, pos.X, pos.Y)
				plot.Empty = false
			} else if portals[pos] {
				if isStart {
					plot.StructureID = "start_portal"
				} else {
					plot.StructureID = "finish_portal"
				}
				plot.Empty = false
			} else {
				plot.Empty = true
				plot.StructureID = ""
			}
		}
	}
}

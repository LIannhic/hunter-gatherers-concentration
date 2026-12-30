package system

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/component"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
)

// CreateGrid crée un nouveau grid et l'ajoute au monde
func (w *World) CreateGrid(id string, width, height int, biome board.BiomeType) *board.Grid {
	grid := board.NewGrid(id, width, height, biome)
	if id == board.InventoryGridID {
		w.InventoryGrid = grid
		// Ajoute une inclinaison par défaut (SlopeTop) à toutes les parcelles de l'inventaire pour les animations
		for x := 0; x < width; x++ {
			for y := 0; y < height; y++ {
				pos := board.Position{X: x, Y: y}
				if plot, err := grid.Get(pos); err == nil {
					plot.Tilt = board.SlopeTop
				}
			}
		}
		return grid
	}

	w.Grids[id] = grid
	w.GridOrder = append(w.GridOrder, id)
	if w.CurrentGridID == "" {
		w.CurrentGridID = id
	}
	return grid
}

// countRemainingPairable compte les entités créature/ressource encore à résoudre sur
// la grille. Les entités cumulées (survivantes d'une fusion) et celles déjà marquées
// Matched ne comptent plus : une fusion comme un appairage consomme 2 tuiles de ce
// pool et incrémente MatchedTargetsCount d'une seule paire.
func (w *World) countRemainingPairable(gridID string) int {
	remaining := 0
	for _, ent := range w.Entities.GetAllActive() {
		if ent.GetGridID() != gridID {
			continue
		}
		if ent.GetType() != entity.TypeCreature && ent.GetType() != entity.TypeResource {
			continue
		}
		if ent.IsCumulated() || ent.GetState()&entity.Matched != 0 {
			continue
		}
		remaining++
	}
	return remaining
}

func (w *World) IsNavigationOpen(gridID string) bool {
	// Le mode Arcade est une grille unique sans plateau de navigation.
	if w.IsArcade {
		return false
	}

	grid, ok := w.GetGrid(gridID)
	if !ok {
		return false
	}

	isOpen := false
	if grid.NavigationForcedOpen {
		isOpen = true
	} else if w.DreamPlane != nil && (gridID == w.DreamPlane.StartZoneID || gridID == w.DreamPlane.EndZoneID) {
		isOpen = true
	} else if grid.ObjectivePairTarget >= 0 {
		// Objectif figé à l'entrée de la zone : appairages et fusions comptent
		// également (MatchedTargetsCount est leur somme), sans être perturbés par
		// la propagation ni par les fusions de tuiles déjà cumulées.
		isOpen = grid.MatchedTargetsCount >= grid.ObjectivePairTarget
	} else {
		// Repli pour les grilles sans objectif figé : ratio sur les entités
		// encore à résoudre et le seuil de difficulté courant.
		remaining := w.countRemainingPairable(gridID)

		total := remaining + grid.MatchedTargetsCount
		if total == 0 {
			isOpen = true
		} else {
			ratio := float64(grid.MatchedTargetsCount) / float64(total)

			threshold := w.Difficulty.NavThreshold
			if w.Debug.OverrideDifficulty {
				threshold = w.Debug.Difficulty.NavThreshold
			}
			isOpen = ratio >= threshold
		}
	}

	// NOUVEAU : Détection de transition d'état pour les animations de scellage
	if grid.LastNavigationOpen != isOpen {
		grid.LastNavigationOpen = isOpen
		target, done := w.RequiredPairsForNavigation(gridID)
		progress := ""
		if target > 0 {
			progress = fmt.Sprintf(" (%d/%d paires)", done, target)
		}
		if isOpen {
			fmt.Printf("[NAVIGATION] La zone %s est désormais libre d'accès !%s\n", gridID, progress)
			w.EventBus.PublishImmediate(event.NewNavigationOpenedEvent(gridID))
		} else {
			fmt.Printf("[NAVIGATION] La zone %s est de nouveau scellée !%s\n", gridID, progress)
			w.EventBus.PublishImmediate(event.NewNavigationClosedEvent(gridID))
		}
	}

	return isOpen
}

// InitObjectivePairTarget calcule le seuil de paires de l'objectif :
// - en Aventure, il est figé à l'entrée de la zone (formule NavThreshold) ;
// - en Arcade, il vaut les paires actuellement disponibles (remaining / 2) et
//   est réévalué à chaque SpawnPairs, avec remise à zéro de MatchedTargetsCount.
func (w *World) InitObjectivePairTarget(gridID string) {
	grid, ok := w.GetGrid(gridID)
	if !ok {
		return
	}
	if w.IsArcade {
		// En Arcade, toutes les créatures et ressources encore présentes (y compris
		// cumulées, toujours rejouables) forment les paires disponibles ; les pièges
		// sont exclus.
		remaining := 0
		for _, ent := range w.Entities.GetAllActive() {
			if ent.GetGridID() != gridID {
				continue
			}
			if ent.GetType() == entity.TypeCreature || ent.GetType() == entity.TypeResource {
				remaining++
			}
		}
		grid.ObjectivePairTarget = remaining / 2
		return
	}

	done := grid.MatchedTargetsCount
	remaining := w.countRemainingPairable(gridID)
	if grid.NavigationForcedOpen ||
		(w.DreamPlane != nil && (gridID == w.DreamPlane.StartZoneID || gridID == w.DreamPlane.EndZoneID)) {
		grid.ObjectivePairTarget = -1
		return
	}

	pairableTotal := remaining + 2*done

	threshold := w.Difficulty.NavThreshold
	if w.Debug.OverrideDifficulty {
		threshold = w.Debug.Difficulty.NavThreshold
	}
	if pairableTotal == 0 || threshold <= 0 {
		grid.ObjectivePairTarget = -1
		return
	}
	// Condition de IsNavigationOpen : k / (N - k) >= NavThreshold
	// → plus petit entier k = ceil(NavThreshold * N / (1 + NavThreshold)),
	// figé à l'entrée de la zone ; IsNavigationOpen compare ensuite
	// MatchedTargetsCount (matchs + fusions) à ce seuil.
	grid.ObjectivePairTarget = int(math.Ceil(threshold * float64(pairableTotal) / (1 + threshold)))
}

// RequiredPairsForNavigation retourne le seuil figé à l'entrée de la zone et le
// nombre de paires déjà faites. Le seuil n'est pas plafonné à done : si le joueur
// continue après l'avoir atteint, l'indicateur affiche un dépassement (4/3, 5/3).
func (w *World) RequiredPairsForNavigation(gridID string) (target, done int) {
	grid, ok := w.GetGrid(gridID)
	if !ok {
		return 0, 0
	}
	done = grid.MatchedTargetsCount
	if grid.ObjectivePairTarget < 0 {
		// Zone forcée ouverte / grille sans objectif : 0 paire requise.
		return done, done
	}
	return grid.ObjectivePairTarget, done
}

// GetGrid retourne un grid par son ID
func (w *World) GetGrid(id string) (*board.Grid, bool) {
	if id == board.InventoryGridID {
		if w.InventoryGrid == nil {
			return nil, false
		}
		return w.InventoryGrid, true
	}
	grid, ok := w.Grids[id]
	return grid, ok
}

// GetCurrentGrid retourne le grid actuel du joueur
func (w *World) GetCurrentGrid() (*board.Grid, bool) {
	if w.CurrentGridID == "" {
		return nil, false
	}
	return w.GetGrid(w.CurrentGridID)
}

// SetCurrentGrid change le grid actuel du joueur
func (w *World) SetCurrentGrid(gridID string) bool {
	return w.SetCurrentGridFrom(gridID, -1) // -1 pour direction inconnue
}

// SetCurrentGridFrom change la grille active en spécifiant la direction d'arrivée
func (w *World) SetCurrentGridFrom(gridID string, arrivalDir entity.Direction) bool {
	if grid, ok := w.Grids[gridID]; ok {
		w.CurrentGridID = gridID
		// Seuil d'objectif figé à l'entrée de la zone (avant l'événement GridEntered).
		w.InitObjectivePairTarget(gridID)
		w.UpdateDiscovery()

		// NOUVEAU : Persistance de l'entrée
		// Si on arrive d'une direction cardinale, l'entrée correspondante dans la nouvelle grille
		// est immédiatement considérée comme découverte et ouverte.
		if arrivalDir >= entity.DirNorth && arrivalDir <= entity.DirWest {
			// L'entrée est la direction OPPOSÉE à celle empruntée pour arriver ici.
			entranceDir := w.DreamPlane.OppositeDirection(arrivalDir)
			grid.ExitsState[entranceDir] = [2]entity.TileState{
				entity.Revealed | entity.Matched,
				entity.Revealed | entity.Matched,
			}
		}

		// Déclenche l'événement d'entrée pour les systèmes
		w.EventBus.PublishImmediate(event.Event{
			Type:     event.GridEntered,
			SourceID: gridID,
			Payload: map[string]interface{}{
				"grid_id":     gridID,
				"arrival_dir": arrivalDir,
			},
		})
		return true
	}
	return false
}

func (w *World) UpdateDiscovery() {
	if w.DreamPlane == nil || w.CurrentGridID == "" {
		return
	}

	if w.DreamPlane.DiscoveryStates == nil {
		w.DreamPlane.DiscoveryStates = make(map[string]board.DiscoveryState)
	}

	current := w.CurrentGridID
	if _, ok := w.DreamPlane.DiscoveryStates[current]; !ok {
		w.DreamPlane.DiscoveryStates[current] = board.StateHidden
	}

	// Marque la zone actuelle comme visitée.
	w.DreamPlane.DiscoveryStates[current] = board.StateVisited

	neighbors := make(map[string]bool)
	if conns, ok := w.DreamPlane.Connections[current]; ok {
		for _, neighborID := range conns {
			neighbors[neighborID] = true
			if _, ok := w.DreamPlane.DiscoveryStates[neighborID]; !ok {
				w.DreamPlane.DiscoveryStates[neighborID] = board.StateHidden
			}
		}
	}

	for zoneID := range w.DreamPlane.Zones {
		if zoneID == current {
			continue
		}
		if neighbors[zoneID] {
			if w.DreamPlane.DiscoveryStates[zoneID] != board.StateVisited {
				w.DreamPlane.DiscoveryStates[zoneID] = board.StateAdjacent
			}
		}
		// NOTE : On ne remet JAMAIS un état à Hidden si il était déjà Adjacent ou Visited.
		// Cela permet de garder les sorties découvertes affichées sur la mini-carte.
	}
}

// SyncInventoryGrid synchronise la grille logique d'inventaire avec la liste des objets du joueur.
func (w *World) SyncInventoryGrid() {
	grid, ok := w.GetGrid(board.InventoryGridID)
	if !ok {
		return
	}

	// 1. Vide tous les emplacements de la grille d'inventaire
	for _, plot := range grid.Plots {
		plot.EntitiesID = nil
	}

	// 2. Replace les entités selon leur nouvel index (compactage)
	for i, item := range w.Player.Inventory.Items {
		pos := board.Position{X: i % 3, Y: i / 3}
		_ = grid.PlaceEntity(pos, string(item.GetID()))
		item.SetPosition(pos)
		item.SetGridID(board.InventoryGridID)
	}
}

// RemoveLootItem retire un objet de l'inventaire par son index et synchronise la grille.
func (w *World) RemoveLootItem(index int) error {
	if index < 0 || index >= len(w.Player.Inventory.Items) {
		return errors.New("index invalide")
	}

	item := w.Player.Inventory.Items[index]
	// Retire de la liste slice
	err := w.Player.Inventory.RemoveItem(index)
	if err != nil {
		return err
	}

	// Désinscrit l'entité
	w.Entities.Remove(item.GetID())

	// Re-synchronise toute la grille pour le compactage
	w.SyncInventoryGrid()
	return nil
}

// AddLootItem ajoute un objet à l'inventaire et le synchronise sur la grille logicielle.
func (w *World) AddLootItem(item *player.LootItem) error {
	err := w.Player.Inventory.AddItem(item)
	if err != nil {
		return err
	}

	w.Entities.Register(item)
	item.SetState(entity.Revealed) // Toujours visible en inventaire
	w.SyncInventoryGrid()
	return nil
}

// GetHoverableAt retourne l'élément interactif à une position donnée d'une grille.
// Gère les entités standard, le butin d'inventaire et les sorties (via GridID spéciaux).
func (w *World) GetHoverableAt(gridID string, pos board.Position) board.Hoverable {
	// 1. Cas de la grille d'inventaire
	if gridID == board.InventoryGridID {
		grid, ok := w.GetGrid(gridID)
		if !ok {
			return nil
		}
		plot, err := grid.Get(pos)
		if err != nil || len(plot.EntitiesID) == 0 {
			return nil
		}
		topID := plot.EntitiesID[len(plot.EntitiesID)-1]
		ent, ok := w.Entities.Get(entity.ID(topID))
		if !ok {
			return nil
		}
		return ent
	}

	// 2. Cas des sorties (Navigation) - On utilise des GridID virtuels "exit_north", etc.
	if strings.HasPrefix(gridID, "exit_") {
		dirStr := strings.TrimPrefix(gridID, "exit_")
		var dir entity.Direction
		switch dirStr {
		case "north":
			dir = entity.DirNorth
		case "east":
			dir = entity.DirEast
		case "south":
			dir = entity.DirSouth
		case "west":
			dir = entity.DirWest
		default:
			return nil
		}

		grid, ok := w.GetGrid(w.CurrentGridID)
		if !ok {
			return nil
		}

		index := pos.X // Pour les sorties, on utilise X comme index (0 ou 1)
		if index < 0 || index > 1 {
			return nil
		}

		return &board.ExitTile{
			Direction: dir,
			Index:     index,
			State:     grid.ExitsState[dir][index],
		}
	}

	// 3. Cas standard (Grilles de jeu)
	grid, ok := w.GetGrid(gridID)
	if !ok {
		return nil
	}

	plot, err := grid.Get(pos)
	if err != nil || len(plot.EntitiesID) == 0 {
		return nil
	}

	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	ent, ok := w.Entities.Get(entity.ID(topID))
	if !ok {
		return nil
	}

	return ent
}

// GenerateLayout génère la structure du monde (Dream Plane)
func (w *World) GenerateLayout(id string) {
	fmt.Printf("[WORLD] Génération du Dream Plane: %s (Difficulté: %s)\n", id, w.Difficulty.Level)

	gen := board.NewLayoutGenerator()
	w.DreamPlane = gen.GenerateDreamPlane(id, w.Difficulty.Level, w.WorldsCleared, w.Player.Stats.Level)

	// Nettoie les anciens grids et entités
	w.Grids = make(map[string]*board.Grid)
	w.GridOrder = make([]string, 0)
	w.Entities = entity.NewManager() // Reset des entités
	w.IsArcade = false
	w.LastSpawnedTiles = nil
	w.Components = component.NewStore()
	w.RevealedBySpecies = make(map[string]int)

	// Enregistre les zones dans World
	// Priorité au début et à la fin
	priorityIDs := []string{w.DreamPlane.StartZoneID, w.DreamPlane.EndZoneID}
	for _, gridID := range priorityIDs {
		if grid, ok := w.DreamPlane.Zones[gridID]; ok {
			w.Grids[grid.ID] = grid
			w.GridOrder = append(w.GridOrder, grid.ID)
		}
	}

	// Réinitialiser la séquence des dolmens pour la nouvelle partie
	w.DolmenSequencePlayed = false
	w.DolmenSequence = make([]StructureSequenceStep, 0)
	w.ObeliskSequence = make([]StructureSequenceStep, 0)
	w.ObeliskFlipCount = 0
	w.ObeliskAttemptCount = 0

	// Ajoute les autres zones (intermédiaires et impasses)
	for id, grid := range w.DreamPlane.Zones {
		found := false
		for _, addedID := range w.GridOrder {
			if addedID == id {
				found = true
				break
			}
		}
		if !found {
			w.Grids[id] = grid
			w.GridOrder = append(w.GridOrder, id)
		}
	}

	w.CurrentGridID = w.DreamPlane.StartZoneID
	w.UpdateDiscovery()

	// Zone de départ ouverte par défaut : les plateaux de navigation sont
	// accessibles immédiatement sans étape d'ouverture préalable.
	startGrid, ok := w.Grids[w.CurrentGridID]
	if ok {
		startGrid.NavigationForcedOpen = true
		// Les sorties de la zone de départ sont révélées et appairées d'emblée
		// pour que le joueur puisse changer de tapis en un seul clic.
		for d := entity.DirNorth; d <= entity.DirWest; d++ {
			startGrid.ExitsState[d] = [2]entity.TileState{
				entity.Revealed | entity.Matched,
				entity.Revealed | entity.Matched,
			}
		}
		fmt.Printf("[NAVIGATION] Zone de départ %s ouverte par défaut\n", w.CurrentGridID)

		// Publie l'événement d'ouverture pour déclencher l'animation de déscellage
		// des plateaux de navigation sur la zone de départ.
		w.EventBus.PublishImmediate(event.NewNavigationOpenedEvent(w.CurrentGridID))
	}

	// Place le joueur au centre de la zone de départ
	if grid, ok := w.Grids[w.CurrentGridID]; ok {
		w.SetPlayerPosition(entity.Position{X: grid.Width / 2, Y: grid.Height / 2})
	}

	w.PopulateInitialStructures()
	w.PopulateZones()

	fmt.Printf("[WORLD] Layout généré avec %d zones. Départ: %s, Fin: %s\n",
		len(w.Grids), w.DreamPlane.StartZoneID, w.DreamPlane.EndZoneID)

	w.EventBus.PublishImmediate(event.NewWorldGeneratedEvent(id, len(w.Grids)))
}

// PopulateZones remplit toutes les zones non-portal générées avec des entités aléatoires.
func (w *World) PopulateZones() {
	if w.DreamPlane == nil {
		return
	}

	for _, gridID := range w.GridOrder {
		if gridID == w.DreamPlane.StartZoneID || gridID == w.DreamPlane.EndZoneID {
			continue
		}
		w.FillGridRandomly(gridID)
	}
}

// GenerateArcadeLayout génère un monde de test avec une seule paire initiale
func (w *World) GenerateArcadeLayout(id string) {
	fmt.Printf("[WORLD] Génération du Layout de ARCADE: %s\n", id)

	gen := board.NewLayoutGenerator()
	w.DreamPlane = gen.GenerateArcadePlane(id)

	w.Grids = make(map[string]*board.Grid)
	w.GridOrder = make([]string, 0)
	w.Entities = entity.NewManager()
	w.Components = component.NewStore()
	w.RevealedBySpecies = make(map[string]int)
	w.IsArcade = true
	w.SpawnLevel = 1

	var grid *board.Grid
	for _, g := range w.DreamPlane.Zones {
		grid = g
		break
	}
	w.Grids[grid.ID] = grid
	w.GridOrder = append(w.GridOrder, grid.ID)
	w.CurrentGridID = grid.ID
	w.UpdateDiscovery()

	// Pas de changement de zone en Arcade : aucun plateau de sortie n'est ouvert.
	w.SpawnPairs(grid.ID, 1)

	w.SetPlayerPosition(entity.Position{X: grid.Width / 2, Y: grid.Height / 2})

	fmt.Printf("[WORLD] Arcade layout prêt. Zones: %d, Entités: %d\n",
		len(w.Grids), w.Entities.Count())

	w.EventBus.PublishImmediate(event.NewWorldGeneratedEvent(id, len(w.Grids)))
}

// RotateGrid fait pivoter une grille et met à jour ses entités
func (w *World) RotateGrid(gridID string) error {
	grid, ok := w.GetGrid(gridID)
	if !ok {
		return ErrGridNotFound
	}

	// 1. Sauvegarde la hauteur pour la transformation
	oldHeight := grid.Height

	// 2. Rotation logique du plateau (permute Width/Height, tourne les pentes)
	grid.RotateClockwise()

	// 3. Mise à jour de toutes les entités présentes sur cette grille
	for _, e := range w.Entities.GetAllActive() {
		if e.GetGridID() == gridID {
			// Recalcule la position physique avec l'ancienne hauteur
			oldPos := e.GetPosition()
			newPos := board.Position{
				X: oldHeight - 1 - oldPos.Y,
				Y: oldPos.X,
			}

			// Met à jour la position dans l'interface et l'index du manager
			_ = w.Entities.UpdatePosition(e.GetID(), newPos)

			// Met à jour la transformation diédrique (Rotation du plateau : +90°)
			// On compose la transformation actuelle avec une rotation de 90°.
			currentTrans := e.GetTransformation()
			newTrans := entity.Compose(currentTrans, entity.TransRot90)
			e.SetTransformation(newTrans)
		}
	}

	// 4. Mettre à jour la position du joueur si il est sur cette grille et a une position déterminée
	if w.CurrentGridID == gridID && w.playerOnBoard && w.playerPosition != nil {
		oldPlayerPos := *w.playerPosition
		w.playerPosition = &board.Position{
			X: oldHeight - 1 - oldPlayerPos.Y,
			Y: oldPlayerPos.X,
		}
	}

	// 5. Mettre à jour les tuiles retournées suivies (Memory)
	for i, pos := range w.tilesFlippedThisTurn {
		// On suppose ici que w.tilesFlippedThisTurn sont sur la grille actuelle
		w.tilesFlippedThisTurn[i] = board.Position{
			X: oldHeight - 1 - pos.Y,
			Y: pos.X,
		}
	}

	// 6. Mise à jour des connexions dans le DreamPlane
	if w.DreamPlane != nil {
		w.DreamPlane.RotateConnectionsClockwise(gridID)
	}

	return nil
}

package usecase

import (
	"errors"
	"fmt"
	"strings"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
)

// knowledgeSnapshot capture l'état observable avant/après un usage de butin.
func knowledgeSnapshot(w *domain.World, confirmed, invalid bool) knowledge.Snapshot {
	if w == nil || w.Player == nil {
		return knowledge.Snapshot{Invalid: true}
	}
	s := w.Player.Stats
	return knowledge.Snapshot{
		Health: s.Health, MaxHealth: s.MaxHealth,
		Mana: s.Mana, MaxMana: s.MaxMana,
		Sanity: s.Sanity, MaxSanity: s.MaxSanity,
		Turn: w.Turn, Confirmed: confirmed, Invalid: invalid,
	}
}

// isClearEffectMessage distingue un effet réussi d'un message « aucune cible ».
func isClearEffectMessage(messageKey string) bool {
	if messageKey == "" {
		return false
	}
	return !strings.Contains(messageKey, "_no_") && !strings.HasSuffix(messageKey, "_none")
}

// DefaultFlipDirection est la direction par défaut si non spécifiée
var DefaultFlipDirection = domain.FlipCenter

type Command interface {
	Execute() error
	CanExecute() bool
}

// --- REVEAL TILE COMMAND ---

type RevealTileCommand struct {
	World         *domain.World
	GridID        string
	Position      board.Position
	FlipDirection domain.FlipDirection
}

func (c *RevealTileCommand) CanExecute() bool {
	// 1. Vérifie si la grille existe
	grid, ok := c.World.GetGrid(c.GridID)
	if !ok {
		return false
	}

	// 2. Vérifie si le joueur est sur cette grille
	if c.World.CurrentGridID != c.GridID {
		return false
	}

	// 3. Vérifie si la parcelle existe et contient une entité cachée
	tile, err := grid.Get(c.Position)
	if err != nil {
		return false
	}

	if len(tile.EntitiesID) == 0 {
		return false
	}

	topID := tile.EntitiesID[len(tile.EntitiesID)-1]
	ent, ok := c.World.Entities.Get(entity.ID(topID))
	if !ok {
		return false
	}

	// Vérifie le coût en mana pour révéler une tuile cumulée (Coût = Niveau)
	if ent.GetCumulationLevel() > 0 {
		if c.World.Player.Stats.Mana < ent.GetCumulationLevel() {
			return false
		}
	}

	state := ent.GetState()
	// Si c'est un piège révélé, on peut toujours le recacher (flip inverse)
	if ent.GetType() == entity.TypeTrap && state&entity.Revealed != 0 {
		return state&entity.Matched == 0
	}

	// Sinon, impossible de révéler une tuile déjà révélée ou appairée
	if state&entity.Revealed != 0 || state&entity.Matched != 0 {
		return false
	}

	// 4. Vérifie la limite de tuiles retournées par tour
	if !c.World.CanFlipTile() {
		return false
	}

	return true
}

func (c *RevealTileCommand) Execute() error {
	if c.World.CurrentGridID != c.GridID {
		fmt.Printf("[ERREUR] Joueur sur la grille %s mais a tenté %s\n", c.World.CurrentGridID, c.GridID)
		return errors.New("le joueur n'est pas sur cette grille")
	}

	if !c.CanExecute() {
		return errors.New("impossible de révéler cette tuile")
	}

	// Consommation de mana pour les tuiles cumulées
	grid, _ := c.World.GetGrid(c.GridID)
	tile, _ := grid.Get(c.Position)
	topID := tile.EntitiesID[len(tile.EntitiesID)-1]
	ent, _ := c.World.Entities.Get(entity.ID(topID))

	if ent.GetCumulationLevel() > 0 {
		c.World.Player.ConsumeMana(ent.GetCumulationLevel())
		fmt.Printf("[ALCHIMIE] Révélation d'une tuile Niv.%d : -%d Mana\n", ent.GetCumulationLevel(), ent.GetCumulationLevel())
	}

	// Met à jour l'ancre du joueur (bord de la tuile cliquée)
	border := flipToPlayerState(c.FlipDirection)
	c.World.Player.SetAnchor(border)
	playerPos := c.Position
	c.World.SetPlayerPosition(playerPos)

	// Déplace les shadowstalkers d'une case vers le joueur (comportement pré-révélation)
	if c.World != nil && c.World.IsPlayerOnBoard() && c.World.HasPlayerPosition() {
		c.World.MoveSpeciesOneStepTowards("shadowstalker", *c.World.GetPlayerPosition())
	}

	// Révèle l'entité via le world
	_, err := c.World.RevealTile(c.GridID, c.Position, c.FlipDirection, "player_action")
	if err != nil {
		return err
	}

	// Les structures (dolmen, obelisk, portail, etc.) ne comptent pas dans
	// la mémoire tampon des tuiles retournées pour la comparaison d'association.
	if ent.GetType() != entity.TypeStructure {
		c.World.AddFlippedTile(c.Position)
	}

	return nil
}

// --- MATCH TILES COMMAND ---

type MatchResult struct {
	Success   bool
	IsMatch   bool
	Positions [2]board.Position
	Entities  [2]domain.Entity
}

type MatchTilesCommand struct {
	World      *domain.World
	AssocEng   *domain.AssocEngine
	GridID     string // GridID pour la première tuile (backward compat)
	GridID2    string // GridID pour la seconde tuile (vide = même grid que GridID)
	Pos1, Pos2 board.Position
	EntityID1  string // ID de la 1ère entité révélée (prioritaire sur la résolution par position)
	EntityID2  string // ID de la 2ème entité révélée
	OnSuccess  func()
	OnFailure  func()
}

func (c *MatchTilesCommand) CanExecute() bool {
	gridID1 := c.GridID
	gridID2 := c.GridID2
	if gridID2 == "" {
		gridID2 = gridID1
	}

	// Résolution des entités : priorité aux EntityIDs fournis (résilient au swap Shadowstalker)
	var e1, e2 entity.Entity
	if c.EntityID1 != "" && c.EntityID2 != "" {
		var ok1, ok2 bool
		e1, ok1 = c.World.Entities.Get(entity.ID(c.EntityID1))
		e2, ok2 = c.World.Entities.Get(entity.ID(c.EntityID2))
		if !ok1 || !ok2 {
			return false
		}
	} else {
		// Fallback : résolution par position (backward compat)
		grid1, ok1 := c.World.GetGrid(gridID1)
		grid2, ok2 := c.World.GetGrid(gridID2)
		if !ok1 || !ok2 {
			return false
		}

		tile1, err1 := grid1.Get(c.Pos1)
		tile2, err2 := grid2.Get(c.Pos2)
		if err1 != nil || err2 != nil {
			return false
		}

		if len(tile1.EntitiesID) == 0 || len(tile2.EntitiesID) == 0 {
			return false
		}

		topID1 := tile1.EntitiesID[len(tile1.EntitiesID)-1]
		topID2 := tile2.EntitiesID[len(tile2.EntitiesID)-1]
		e1, ok1 = c.World.Entities.Get(entity.ID(topID1))
		e2, ok2 = c.World.Entities.Get(entity.ID(topID2))
		if !ok1 || !ok2 {
			return false
		}
	}

	// Vérifie que les entités sont bien révélées
	if e1.GetState()&entity.Revealed == 0 || e2.GetState()&entity.Revealed == 0 {
		return false
	}

	// Vérifie le coût en mana selon la difficulté (Easy 3, Normal/Arcade 2, Hard/Insane 1).
	if c.World.Player.Stats.Mana < c.World.Difficulty.PairManaCost {
		return false
	}

	return true
}

func (c *MatchTilesCommand) Execute() error {
	if !c.CanExecute() {
		return errors.New("impossible d'appairer ces tuiles (mana insuffisant ou invalide)")
	}

	gridID1 := c.GridID
	gridID2 := c.GridID2
	if gridID2 == "" {
		gridID2 = gridID1
	}

	grid1, _ := c.World.GetGrid(gridID1)
	grid2, _ := c.World.GetGrid(gridID2)

	// Résolution des entités : priorité aux EntityIDs (résilient au swap Shadowstalker)
	var entity1, entity2 entity.Entity
	if c.EntityID1 != "" && c.EntityID2 != "" {
		entity1, _ = c.World.Entities.Get(entity.ID(c.EntityID1))
		entity2, _ = c.World.Entities.Get(entity.ID(c.EntityID2))
	} else {
		tile1, _ := grid1.Get(c.Pos1)
		tile2, _ := grid2.Get(c.Pos2)
		topID1 := tile1.EntitiesID[len(tile1.EntitiesID)-1]
		topID2 := tile2.EntitiesID[len(tile2.EntitiesID)-1]
		entity1, _ = c.World.Entities.Get(entity.ID(topID1))
		entity2, _ = c.World.Entities.Get(entity.ID(topID2))
	}

	pos1 := entity1.GetPosition()
	pos2 := entity2.GetPosition()
	level := entity1.GetCumulationLevel()
	// Orientation et parité miroir capturées avant RemoveEntity (les entités ne
	// sont plus disponibles dans le manager au moment du traitement de l'événement).
	orient1 := entity1.GetOrientation()
	orient2 := entity2.GetOrientation()
	mirrored1 := entity1.IsMirrored()
	mirrored2 := entity2.IsMirrored()

	c.World.Player.ConsumeMana(c.World.Difficulty.PairManaCost)

	// Refactorisation DDD : La logique d'association est déléguée au Domaine (AssocEngine)
	result, err := c.AssocEng.TryAssociate(entity1, entity2)

	if err == nil && result.Success {
		// --- LOGIQUE DE MATCH FINAL (LOOT) ---
		entity1.SetState(entity.Matched)
		entity2.SetState(entity.Matched)

		// Les pièges ne comptent pas dans l'objectif de paires (MATCH/merge de créatures/ressources).
		if entity1.GetType() == entity.TypeCreature || entity1.GetType() == entity.TypeResource {
			// Une paire = 2 tuiles = +1 sur chaque grille concernée.
			// Sur une même grille, grid1 et grid2 pointent vers le même objet :
			// ne l'incrémenter qu'une seule fois.
			grid1.MatchedTargetsCount += 1
			c.World.IsNavigationOpen(gridID1)
			if gridID2 != gridID1 {
				grid2.MatchedTargetsCount += 1
				c.World.IsNavigationOpen(gridID2)
			}
		}

		typeName := "unknown"
		if r := entity1.GetMatchID(); r != "" {
			typeName = r
		}

		assocTypeStrings := make([]string, len(result.Types))
		for i, t := range result.Types {
			assocTypeStrings[i] = t.String()
		}

		c.World.EventBus.Publish(event.Event{
			Type:     event.TileMatched,
			SourceID: string(entity1.GetID()),
			Payload: map[string]interface{}{
				"position":    pos1,
				"entity_id":   string(entity1.GetID()),
				"other_id":    string(entity2.GetID()),
				"grid_id":     gridID1,
				"grid_id_2":   gridID2,
				"name":        typeName,
				"entity_type": entity1.GetType(),
				"assoc_types":       assocTypeStrings,
				"level":             level,
				"orientation":       orient1,
				"other_orientation": orient2,
				"mirrored":          mirrored1,
				"other_mirrored":    mirrored2,
			},
		})

		c.World.RemoveEntity(entity1.GetID())
		c.World.RemoveEntity(entity2.GetID())

		// Crucial pour le mode Arcade : on force le traitement des événements (TileMatched)
		// avant d'appeler OnSuccess, car OnSuccess déclenche le spawn de nouvelles paires
		// basé sur le SpawnLevel mis à jour par l'event.
		c.World.EventBus.ProcessQueue()

		if c.OnSuccess != nil {
			c.OnSuccess()
		}
		return nil
	}

	// Échec : Association invalide
	creatureCount := 0
	if entity1.GetType() == entity.TypeCreature {
		creatureCount++
	}
	if entity2.GetType() == entity.TypeCreature {
		creatureCount++
	}

	resourceCount := 0
	if entity1.GetType() == entity.TypeResource {
		resourceCount++
	}
	if entity2.GetType() == entity.TypeResource {
		resourceCount++
	}

	if creatureCount > 0 {
		damage := creatureCount * 5
		fmt.Printf("[COMBAT] Match invalide avec %d créature(s) ! Dégâts : %d\n", creatureCount, damage)
		c.World.Player.TakeDamage(damage, "creature_fail")

		c.World.EventBus.Publish(event.NewPlayerDamagedEvent(
			"system",
			damage,
			"creature_fail",
			"invalid_match",
		))
	}

	if resourceCount > 0 {
		manaLoss := resourceCount * 5
		fmt.Printf("[ALCHIMIE] Match invalide avec %d ressource(s) ! Mana : -%d\n", resourceCount, manaLoss)
		c.World.Player.ConsumeMana(manaLoss)

		c.World.EventBus.Publish(event.NewPlayerDamagedEvent(
			"system",
			manaLoss,
			"resource_fail",
			"invalid_match",
		))
	}

	// Recacher les entités — gère le cas où une entité n'est plus au sommet (swap Shadowstalker)
	c.hideEntityOnFail(entity1, gridID1, pos1)
	c.hideEntityOnFail(entity2, gridID2, pos2)

	if c.OnFailure != nil {
		c.OnFailure()
	}

	return errors.New("association échouée")
}

// hideEntityOnFail recache une entité en cas d'échec de match.
// Si l'entité est au sommet de la tuile, utilise FlipTile (animation intégrée).
// Sinon, change l'état directement (entité couverte par une autre, ex: Shadowstalker).
func (c *MatchTilesCommand) hideEntityOnFail(ent entity.Entity, gridID string, pos board.Position) {
	grid, ok := c.World.GetGrid(gridID)
	if !ok {
		ent.SetState(entity.Hidden)
		return
	}

	plot, err := grid.Get(pos)
	if err != nil || len(plot.EntitiesID) == 0 {
		ent.SetState(entity.Hidden)
		return
	}

	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	if topID == string(ent.GetID()) {
		// L'entité est au sommet : FlipTile gère l'animation + la transformation
		// Ne jamais basculer les structures dolmen et obelisk.
		if ent.GetType() == entity.TypeStructure && (ent.HasTag("dolmen") || ent.HasTag("obelisk")) {
			return
		}
		_, _ = c.World.FlipTile(gridID, pos, plot.Tilt.ToFlipDirection(), "system_hide")
		c.World.EventBus.PublishImmediate(event.NewEntityRevealedEvent(
			entity.Position(pos), string(ent.GetID()), gridID, entity.FlipCenter,
			map[string]interface{}{"reason": "system_hide"}))
	} else {
		// L'entité est couverte (ex: Shadowstalker swap) : on change l'état directement
		if ent.GetType() == entity.TypeStructure && (ent.HasTag("dolmen") || ent.HasTag("obelisk")) {
			return
		}
		ent.SetState(entity.Hidden)
	}
}

// --- MERGE TILES COMMAND ---

type MergeTilesCommand struct {
	World      *domain.World
	AssocEng   *domain.AssocEngine
	GridID     string
	Pos1, Pos2 board.Position
	EntityID1  string // ID de la 1ère entité révélée (prioritaire sur la résolution par position)
	EntityID2  string // ID de la 2ème entité révélée
	OnSuccess  func()
	OnFailure  func()
}

func (c *MergeTilesCommand) CanExecute() bool {
	// La fusion se débloque après 3 victoires Aventure (Aventure comme Arcade).
	if !c.World.IsMergeUnlocked() {
		return false
	}
	grid, ok := c.World.GetGrid(c.GridID)
	if !ok {
		return false
	}

	// Résolution des entités : priorité aux EntityIDs fournis (résilient au swap Shadowstalker)
	var e1, e2 entity.Entity
	if c.EntityID1 != "" && c.EntityID2 != "" {
		var ok1, ok2 bool
		e1, ok1 = c.World.Entities.Get(entity.ID(c.EntityID1))
		e2, ok2 = c.World.Entities.Get(entity.ID(c.EntityID2))
		if !ok1 || !ok2 {
			return false
		}
	} else {
		// Fallback : résolution par position (backward compat)
		tile1, err1 := grid.Get(c.Pos1)
		tile2, err2 := grid.Get(c.Pos2)
		if err1 != nil || err2 != nil {
			return false
		}

		if len(tile1.EntitiesID) == 0 || len(tile2.EntitiesID) == 0 {
			return false
		}

		id1 := tile1.EntitiesID[len(tile1.EntitiesID)-1]
		id2 := tile2.EntitiesID[len(tile2.EntitiesID)-1]
		e1, ok = c.World.Entities.Get(entity.ID(id1))
		if !ok {
			return false
		}
		e2, ok = c.World.Entities.Get(entity.ID(id2))
		if !ok {
			return false
		}
	}

	// Uniquement si les entités sont bien révélées
	if e1.GetState()&entity.Revealed == 0 || e2.GetState()&entity.Revealed == 0 {
		return false
	}

	level := e1.GetCumulationLevel()
	maxLevel := 2
	if level >= maxLevel {
		return false
	}

	// Coût augmenté : 3 * (Niveau + 1)
	cost := 3 * (level + 1)
	if c.World.Player.Stats.Mana < cost || c.World.Player.Stats.Sanity < 1 {
		return false
	}

	return true
}

func (c *MergeTilesCommand) Execute() error {
	if !c.CanExecute() {
		return errors.New("impossible de fusionner ces tuiles (mana insuffisant ou invalide)")
	}

	grid, _ := c.World.GetGrid(c.GridID)

	// Résolution des entités : priorité aux EntityIDs (résilient au swap Shadowstalker)
	var e1, e2 entity.Entity
	if c.EntityID1 != "" && c.EntityID2 != "" {
		e1, _ = c.World.Entities.Get(entity.ID(c.EntityID1))
		e2, _ = c.World.Entities.Get(entity.ID(c.EntityID2))
	} else {
		tile1, _ := grid.Get(c.Pos1)
		tile2, _ := grid.Get(c.Pos2)
		id1 := tile1.EntitiesID[len(tile1.EntitiesID)-1]
		id2 := tile2.EntitiesID[len(tile2.EntitiesID)-1]
		e1, _ = c.World.Entities.Get(entity.ID(id1))
		e2, _ = c.World.Entities.Get(entity.ID(id2))
	}

	pos1 := e1.GetPosition()
	level := e1.GetCumulationLevel()
	// Capture avant RemoveEntity(e2) : e1 survit mais e2 est retiré avant publication.
	orient1 := e1.GetOrientation()
	orient2 := e2.GetOrientation()
	mirrored1 := e1.IsMirrored()
	mirrored2 := e2.IsMirrored()
	cost := 3 * (level + 1)
	c.World.Player.ConsumeMana(cost)
	c.World.Player.ConsumeSanity(1)

	// Refactorisation DDD : On utilise le moteur d'association
	result, err := c.AssocEng.TryAssociate(e1, e2)
	isMatch := (err == nil && result.Success)

	if isMatch {
		fmt.Printf("[ALCHIMIE] Fusion réussie en %v (Niveau %d -> %d)\n", pos1, level, level+1)

		// Mise à jour de l'entité survivante
		e1.SetCumulationLevel(level + 1)
		e1.SetState(entity.Hidden) // Se recache après fusion
		e1.AddTag("cumulated")

		// On retire l'autre entité
		c.World.RemoveEntity(e2.GetID())

		// Navigation : Une fusion de créature/ressource compte pour 1 point
		// (les pièges n'entrent pas dans l'objectif de paires).
		if e1.GetType() == entity.TypeCreature || e1.GetType() == entity.TypeResource {
			grid.MatchedTargetsCount += 1
			c.World.IsNavigationOpen(c.GridID)
		}

		// Notification de fusion
		mergeEv := event.NewTileMergedEvent(
			entity.Position(pos1),
			string(e1.GetID()),
			e1.GetMatchID(),
			e1.GetType(),
			level+1,
			c.GridID,
			orient1,
			orient2,
		)
		mergeEv.Payload["mirrored"] = mirrored1
		mergeEv.Payload["other_mirrored"] = mirrored2
		c.World.EventBus.Publish(mergeEv)

		// Animation visuelle de retournement (fermeture)
		// Utilise le Tilt de la tuile si l'entité est au sommet, sinon direction par défaut
		flipDir := c.resolveFlipDir(e1, grid)
		c.World.EventBus.PublishImmediate(event.NewEntityRevealedEvent(
			entity.Position(pos1),
			string(e1.GetID()),
			c.GridID,
			flipDir,
			map[string]interface{}{"reason": "system_hide"},
		))

		// Après une fusion, on referme TOUTES les tuiles révélées
		if grid, ok := c.World.GetGrid(c.GridID); ok {
			for pos, plot := range grid.Plots {
				if len(plot.EntitiesID) == 0 {
					continue
				}
				topID := plot.EntitiesID[len(plot.EntitiesID)-1]
				if ent, exists := c.World.Entities.Get(entity.ID(topID)); exists {
					if ent.GetState()&entity.Revealed != 0 && ent.GetState()&entity.Blocked == 0 {
						// Ne jamais cacher les structures dolmen et obelisk.
						if ent.GetType() == entity.TypeStructure && (ent.HasTag("dolmen") || ent.HasTag("obelisk")) {
							continue
						}
						// On ferme avec un flip neutre (pas de topographie de biome)
						_, _ = c.World.FlipTile(c.GridID, pos, plot.Tilt.ToFlipDirection(), "system_hide")
						c.World.EventBus.PublishImmediate(event.NewEntityRevealedEvent(
							entity.Position(pos), string(ent.GetID()), c.GridID, entity.FlipCenter,
							map[string]interface{}{"reason": "system_hide"}))
					}
				}
			}
		}

		// Traite la file d'événements (notamment TileMerged) AVANT OnSuccess :
		// en Arcade, la progression et le niveau de spawn doivent être à jour
		// quand finishArcadeTurn décide du prochain lot de tuiles.
		c.World.EventBus.ProcessQueue()

		if c.OnSuccess != nil {
			c.OnSuccess()
		}
		return nil
	}

	// Échec : Association invalide (même punition que le match)
	creatureCount := 0
	if e1.GetType() == entity.TypeCreature {
		creatureCount++
	}
	if e2.GetType() == entity.TypeCreature {
		creatureCount++
	}

	resourceCount := 0
	if e1.GetType() == entity.TypeResource {
		resourceCount++
	}
	if e2.GetType() == entity.TypeResource {
		resourceCount++
	}
	if creatureCount > 0 {
		c.World.Player.TakeDamage(creatureCount*5, "creature_fail")
	}
	if resourceCount > 0 {
		c.World.Player.ConsumeMana(resourceCount * 5)
	}

	// Recacher les entités — gère le cas où une entité n'est plus au sommet (swap Shadowstalker)
	c.hideEntityOnFailMerge(e1, grid, c.Pos1)
	c.hideEntityOnFailMerge(e2, grid, c.Pos2)

	if c.OnFailure != nil {
		c.OnFailure()
	}

	return errors.New("fusion échouée")
}

// resolveFlipDir retourne la direction de flip en se basant sur le Tilt de la tuile si l'entité est au sommet.
func (c *MergeTilesCommand) resolveFlipDir(ent entity.Entity, grid *board.Grid) entity.FlipDirection {
	pos := ent.GetPosition()
	plot, err := grid.Get(pos)
	if err != nil || len(plot.EntitiesID) == 0 {
		return entity.FlipCenter
	}
	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	if topID == string(ent.GetID()) {
		return plot.Tilt.ToFlipDirection()
	}
	return plot.Tilt.ToFlipDirection()
}

// hideEntityOnFailMerge recache une entité en cas d'échec de merge.
// Si l'entité est au sommet de la tuile, utilise FlipTile (animation intégrée).
// Sinon, change l'état directement (entité couverte par une autre, ex: Shadowstalker).
func (c *MergeTilesCommand) hideEntityOnFailMerge(ent entity.Entity, grid *board.Grid, fallbackPos board.Position) {
	pos := ent.GetPosition()
	plot, err := grid.Get(pos)
	if err != nil || len(plot.EntitiesID) == 0 {
		ent.SetState(entity.Hidden)
		return
	}

	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	if topID == string(ent.GetID()) {
		// L'entité est au sommet : FlipTile gère l'animation + la transformation
		// Ne jamais basculer les structures dolmen et obelisk.
		if ent.GetType() == entity.TypeStructure && (ent.HasTag("dolmen") || ent.HasTag("obelisk")) {
			return
		}
		_, _ = c.World.FlipTile(c.GridID, pos, plot.Tilt.ToFlipDirection(), "system_hide")
		c.World.EventBus.PublishImmediate(event.NewEntityRevealedEvent(
			entity.Position(pos), string(ent.GetID()), c.GridID, entity.FlipCenter,
			map[string]interface{}{"reason": "system_hide"}))
	} else {
		// L'entité est couverte (ex: Shadowstalker swap) : on change l'état directement
		if ent.GetType() == entity.TypeStructure && (ent.HasTag("dolmen") || ent.HasTag("obelisk")) {
			return
		}
		ent.SetState(entity.Hidden)
	}
}

// --- DISCARD TRAP COMMAND ---

type DiscardTrapCommand struct {
	World     *domain.World
	GridID    string
	Position  board.Position
	OnSuccess func()
}

func (c *DiscardTrapCommand) CanExecute() bool {
	grid, ok := c.World.GetGrid(c.GridID)
	if !ok {
		return false
	}
	plot, err := grid.Get(c.Position)
	if err != nil || len(plot.EntitiesID) == 0 {
		return false
	}
	topID := plot.EntitiesID[len(plot.EntitiesID)-1]
	ent, ok := c.World.Entities.Get(entity.ID(topID))
	if !ok {
		return false
	}
	if ent.GetType() != entity.TypeTrap || ent.GetState()&entity.Revealed == 0 {
		return false
	}
	// Coût : 3 mana + 1 sanité (retourne une tuile orpheline / piège isolé).
	return c.World.Player.Stats.Mana >= 3 && c.World.Player.Stats.Sanity >= 1
}

func (c *DiscardTrapCommand) Execute() error {
	if !c.CanExecute() {
		return errors.New("impossible de retirer ce piège")
	}

	c.World.Player.ConsumeMana(3)
	c.World.Player.ConsumeSanity(1)

	grid, _ := c.World.GetGrid(c.GridID)
	plot, _ := grid.Get(c.Position)
	topID := plot.EntitiesID[len(plot.EntitiesID)-1]

	c.World.RemoveEntity(entity.ID(topID))

	// RETIRER / TAKE OFF agit sur une seule tuile piège : il brise le combo.
	// Seul l'appariement de 2 tuiles piège le prolonge (ComboSystem.onMatch).
	if c.World.Engine != nil {
		c.World.Engine.ResetCombo()
	}

	if c.OnSuccess != nil {
		c.OnSuccess()
	}

	return nil
}

// --- END TURN & SKIP COMMANDS ---

type EndTurnCommand struct {
	World *domain.World
}

func (c *EndTurnCommand) CanExecute() bool {
	return true
}

func (c *EndTurnCommand) Execute() error {
	if c.World.Player.Stats.Sanity > 0 {
		c.World.Player.Stats.Sanity--
	}

	c.World.EventBus.Publish(event.NewTurnEndedEvent(c.World.Turn))
	c.World.EventBus.ProcessQueue()

	return nil
}

// SkipTurnCommand ferme toutes les tuiles non appairées ouvertes (comme les séismes) et termine le tour.
type SkipTurnCommand struct {
	World *domain.World
}

func (c *SkipTurnCommand) CanExecute() bool {
	return true
}

func (c *SkipTurnCommand) Execute() error {
	gridID := c.World.CurrentGridID
	if grid, ok := c.World.GetGrid(gridID); ok {
		for pos, plot := range grid.Plots {
			if len(plot.EntitiesID) == 0 {
				continue
			}

			topID := plot.EntitiesID[len(plot.EntitiesID)-1]
			if ent, exists := c.World.Entities.Get(entity.ID(topID)); exists {
				state := ent.GetState()

				// Dans la zone de départ et la zone de fin, on ne cache jamais les tuiles :
				// elles restent dans leur état actuel.
				if c.World.DreamPlane != nil && (gridID == c.World.DreamPlane.StartZoneID || gridID == c.World.DreamPlane.EndZoneID) {
					continue
				}

				// Cache et anime toutes les tuiles révélées qui ne sont pas validées
				if state&entity.Revealed != 0 && state&entity.Matched == 0 && state&entity.Blocked == 0 {
					// Ne jamais cacher les structures dolmen et obelisk.
					if ent.GetType() == entity.TypeStructure && (ent.HasTag("dolmen") || ent.HasTag("obelisk")) {
						continue
					}
					_, _ = c.World.FlipTile(gridID, pos, plot.Tilt.ToFlipDirection(), "system_hide")

					c.World.EventBus.PublishImmediate(event.NewEntityRevealedEvent(
						entity.Position(pos),
						string(ent.GetID()),
						gridID,
						plot.Tilt.ToFlipDirection(),
						map[string]interface{}{"reason": "system_hide"},
					))
				}
			}
		}
	}

	endTurn := &EndTurnCommand{World: c.World}
	return endTurn.Execute()
}

// --- MANAGEMENT & LOOT COMMANDS ---

type SpawnTestEntitiesCommand struct {
	World  *domain.World
	GridID string
}

func (c *SpawnTestEntitiesCommand) CanExecute() bool {
	return true
}

func (c *SpawnTestEntitiesCommand) Execute() error {
	positions := []board.Position{
		{X: 1, Y: 1}, {X: 2, Y: 1},
		{X: 3, Y: 2}, {X: 4, Y: 2},
		{X: 1, Y: 3}, {X: 2, Y: 3},
	}

	resourceTypes := []string{"dreamberry", "dreamberry", "moonstone", "moonstone", "whispering_herb", "whispering_herb"}

	for i, pos := range positions {
		if i < len(resourceTypes) {
			_, err := c.World.SpawnResource(c.GridID, resourceTypes[i], entity.Position{X: pos.X, Y: pos.Y})
			if err != nil {
				return err
			}
		}
	}

	c.World.SpawnCreature(c.GridID, "lumifly", entity.Position{X: 3, Y: 3})
	return nil
}

type ClearBoardCommand struct {
	World  *domain.World
	GridID string
}

func (c *ClearBoardCommand) CanExecute() bool {
	return true
}

func (c *ClearBoardCommand) Execute() error {
	grid, ok := c.World.GetGrid(c.GridID)
	if !ok {
		return errors.New("grille non trouvée")
	}

	for _, e := range c.World.Entities.GetAllActive() {
		if e.GetGridID() == c.GridID {
			c.World.RemoveEntity(e.GetID())
		}
	}

	grid.InitialMatchableCount = 0
	return nil
}

type UsePortablePortalCommand struct {
	World  *domain.World
	GridID string
	Center board.Position
}

func (c *UsePortablePortalCommand) CanExecute() bool {
	if c.World == nil {
		return false
	}
	if _, ok := c.World.GetGrid(c.GridID); !ok {
		return false
	}
	return c.World.HasPortablePortal()
}

func (c *UsePortablePortalCommand) Execute() error {
	if !c.CanExecute() {
		return errors.New("impossible de déployer le portail portable")
	}

	if c.Center.X < 0 || c.Center.Y < 0 {
		_, err := c.World.DeployPortablePortal(c.GridID)
		if err == nil && c.World.Knowledge != nil {
			c.World.Knowledge.MarkUsed(player.PortablePortalItemSourceID, 0)
		}
		return err
	}

	_, err := c.World.DeployPortablePortalAt(c.GridID, c.Center)
	if err == nil && c.World.Knowledge != nil {
		c.World.Knowledge.MarkUsed(player.PortablePortalItemSourceID, 0)
	}
	return err
}

type UseScannerItemCommand struct {
	World     *domain.World
	GridID    string
	ItemIndex int
}

func (c *UseScannerItemCommand) CanExecute() bool {
	if c.World == nil || c.World.Player == nil {
		return false
	}

	inv := &c.World.Player.Inventory
	if c.ItemIndex < 0 || c.ItemIndex >= len(inv.Items) {
		return false
	}

	item, err := inv.GetItem(c.ItemIndex)
	if err != nil {
		return false
	}

	if item.Name != "echo_hound" || !item.IsUsable {
		return false
	}

	return true
}

func (c *UseScannerItemCommand) Execute() error {
	item, err := c.World.Player.Inventory.GetItem(c.ItemIndex)
	if err != nil {
		return err
	}

	if !c.CanExecute() {
		return errors.New("impossible d'utiliser le scanner (item invalide ou inutilisable)")
	}

	targetGrid := c.GridID
	if targetGrid == "" {
		targetGrid = c.World.CurrentGridID
	}

	before := knowledgeSnapshot(c.World, false, false)
	err = c.World.TriggerScannerEffect(targetGrid, item.GetCumulationLevel())
	// Le scanner a un effet observable même sans delta de jauge.
	after := knowledgeSnapshot(c.World, err == nil, err != nil)
	if c.World.Knowledge != nil {
		c.World.Knowledge.EvaluateUseOutcome(item.SourceID, item.GetCumulationLevel(), before, after)
	}
	if err != nil {
		return fmt.Errorf("échec de l'effet de scan : %w", err)
	}

	err = c.World.RemoveLootItem(c.ItemIndex)
	if err != nil {
		return fmt.Errorf("erreur lors de la suppression de l'objet : %w", err)
	}

	fmt.Printf("[ITEM] Le joueur a utilisé le cri de l'Echo Hound depuis l'emplacement %d\n", c.ItemIndex)
	return nil
}

type UseLootItemCommand struct {
	World     *domain.World
	ItemIndex int
}

func (c *UseLootItemCommand) CanExecute() bool {
	if c.World == nil || c.World.Player == nil {
		return false
	}

	inv := &c.World.Player.Inventory
	if c.ItemIndex < 0 || c.ItemIndex >= len(inv.Items) {
		return false
	}

	item, err := inv.GetItem(c.ItemIndex)
	if err != nil || !item.IsUsable {
		return false
	}

	if ability, exists := ItemAbilities[item.Name]; exists {
		return ability.CanExecute(c.World)
	}

	return false
}

func (c *UseLootItemCommand) Execute() error {
	item, err := c.World.Player.Inventory.GetItem(c.ItemIndex)
	if err != nil {
		return err
	}

	ability, exists := ItemAbilities[item.Name]
	if !exists {
		return fmt.Errorf("aucune capacité définie pour l'objet : %s", item.Name)
	}

	if !ability.CanExecute(c.World) {
		return fmt.Errorf("les conditions d'utilisation pour %s ne sont pas remplies (aucune pile trouvée ?)", item.Name)
	}

	before := knowledgeSnapshot(c.World, false, false)
	messageKey, messageArgs, errAbility := ability.Execute(c.World, item.GetCumulationLevel())
	after := knowledgeSnapshot(c.World, errAbility == nil && isClearEffectMessage(messageKey), errAbility != nil)
	if c.World.Knowledge != nil {
		c.World.Knowledge.EvaluateUseOutcome(item.SourceID, item.GetCumulationLevel(), before, after)
	}
	if errAbility != nil {
		return errAbility
	}

	err = c.World.RemoveLootItem(c.ItemIndex)
	if err != nil {
		return fmt.Errorf("erreur lors de la suppression de l'objet : %w", err)
	}

	if messageKey != "" {
		c.World.EventBus.Publish(event.NewItemMessageKeyedEvent(messageKey, messageArgs...))
	}

	fmt.Printf("[ITEM] %s utilisé (Ability activée) depuis l'emplacement %d\n", item.Name, c.ItemIndex)
	return nil
}

type UseDreamberryItemCommand struct {
	World     *domain.World
	ItemIndex int
}

func (c *UseDreamberryItemCommand) CanExecute() bool {
	if c.World == nil || c.World.Player == nil {
		return false
	}

	inv := &c.World.Player.Inventory
	if c.ItemIndex < 0 || c.ItemIndex >= len(inv.Items) {
		return false
	}

	item, err := inv.GetItem(c.ItemIndex)
	if err != nil {
		return false
	}

	if item.Name != "dreamberry" || !item.IsUsable {
		return false
	}

	return true
}

func (c *UseDreamberryItemCommand) Execute() error {
	if !c.CanExecute() {
		return errors.New("impossible d'utiliser la dreamberry (item invalide ou inutilisable)")
	}

	const manaRestorationAmount = 5
	c.World.Player.RestoreMana(manaRestorationAmount)

	err := c.World.RemoveLootItem(c.ItemIndex)
	if err != nil {
		return fmt.Errorf("erreur lors de la suppression de la dreamberry : %w", err)
	}

	fmt.Printf("[ITEM] Le joueur a consommé une Dreamberry (Mana +%d) depuis l'emplacement %d\n", manaRestorationAmount, c.ItemIndex)
	return nil
}

// --- NAVIGATION & ZONE COMMANDS ---

type ClearAllBoardsCommand struct {
	World *domain.World
}

func (c *ClearAllBoardsCommand) CanExecute() bool {
	return true
}

func (c *ClearAllBoardsCommand) Execute() error {
	for _, e := range c.World.Entities.GetAllActive() {
		c.World.RemoveEntity(e.GetID())
	}
	return nil
}

type SwitchGridCommand struct {
	World  *domain.World
	GridID string
}

func (c *SwitchGridCommand) CanExecute() bool {
	_, ok := c.World.GetGrid(c.GridID)
	return ok
}

func (c *SwitchGridCommand) Execute() error {
	if !c.CanExecute() {
		return errors.New("grille non trouvée")
	}
	c.World.SetCurrentGrid(c.GridID)
	c.World.SetPlayerOnBoard(true)
	// Le joueur arrive sur le tapis mais sa position sur le plateau de jeu reste indéterminée
	// jusqu'à ce qu'il retourne une tuile (pas de SetPlayerPosition forcé ici).

	return nil
}

type UnlockNavigationCommand struct {
	World  *domain.World
	GridID string
}

func (c *UnlockNavigationCommand) CanExecute() bool {
	_, ok := c.World.GetGrid(c.GridID)
	return ok
}

func (c *UnlockNavigationCommand) Execute() error {
	grid, ok := c.World.GetGrid(c.GridID)
	if !ok {
		return errors.New("grille non trouvée")
	}

	grid.NavigationForcedOpen = true
	fmt.Printf("[DEBUG] Navigation forcée pour la zone %s\n", c.GridID)
	return nil
}

type SwitchZoneCommand struct {
	World     *domain.World
	Direction entity.Direction
}

func (c *SwitchZoneCommand) CanExecute() bool {
	if c.World.DreamPlane == nil {
		return false
	}
	_, ok := c.World.DreamPlane.GetConnectedZone(c.World.CurrentGridID, c.Direction)
	if !ok {
		return false
	}

	return c.World.IsNavigationOpen(c.World.CurrentGridID)
}

func (c *SwitchZoneCommand) Execute() error {
	if !c.CanExecute() {
		return errors.New("aucune zone connectée dans cette direction ou conditions non remplies")
	}

	sourceID := c.World.CurrentGridID
	targetID, _ := c.World.DreamPlane.GetConnectedZone(sourceID, c.Direction)

	if grid, ok := c.World.GetGrid(sourceID); ok {
		grid.ExitsState[c.Direction] = [2]entity.TileState{
			entity.Revealed | entity.Matched,
			entity.Revealed | entity.Matched,
		}
	}

	c.World.SetCurrentGridFrom(targetID, c.Direction)
	c.World.SetPlayerOnBoard(true)
	// Le joueur arrive sur le nouveau tapis mais sa position sur le plateau de jeu reste indéterminée
	// jusqu'à ce qu'il retourne une tuile (pas de SetPlayerPosition forcé ici).
	// L'empreinte de départ est gérée côté handler d'entrée (GridEntered) pour éviter les doublons.

	return nil
}

type RotateGridCommand struct {
	World  *domain.World
	GridID string
}

func (c *RotateGridCommand) CanExecute() bool {
	_, ok := c.World.GetGrid(c.GridID)
	return ok
}

func (c *RotateGridCommand) Execute() error {
	if !c.CanExecute() {
		return errors.New("grille non trouvée")
	}
	return c.World.RotateGrid(c.GridID)
}

// --- HELPERS ---

func flipToPlayerState(f domain.FlipDirection) player.BorderPosition {
	switch f {
	case domain.FlipTop:
		return player.BorderTop
	case domain.FlipTopRight:
		return player.BorderTopRight
	case domain.FlipRight:
		return player.BorderRight
	case domain.FlipBottomRight:
		return player.BorderBottomRight
	case domain.FlipBottom:
		return player.BorderBottom
	case domain.FlipBottomLeft:
		return player.BorderBottomLeft
	case domain.FlipLeft:
		return player.BorderLeft
	case domain.FlipTopLeft:
		return player.BorderTopLeft
	default:
		return player.BorderTop
	}
}

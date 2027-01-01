package tooltip

import (
	"fmt"
	"math"
	"strings"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
)

// Provider construit le contenu des infobulles sans toucher au rendu.
type Provider struct{}

func NewProvider() *Provider { return &Provider{} }

// Build retourne le contenu d'une infobulle. Une cible invalide (notamment une
// zone de la minicarte encore inconnue) retourne Content.Empty = true.
func (p *Provider) Build(t Target, ctx Context) Content {
	switch t.Kind {
	case KindDifficulty:
		return p.difficulty(t.ID, ctx)
	case KindActionButton:
		return p.action(t.ID, ctx)
	case KindGauge:
		return p.gauge(t.ID, ctx)
	case KindMinimap:
		return p.minimap(t.ID, ctx)
	case KindLoot:
		return p.loot(t, ctx)
	case KindMenuButton:
		return p.menuButton(t.ID)
	case KindExit:
		return p.navigationExit(t.ID, ctx)
	default:
		return Content{Empty: true}
	}
}

func (p *Provider) menuButton(key string) Content {
	return Content{
		Title: i18n.T("tooltip.menu." + key + ".title"),
		Lines: []Line{VisibleLine(i18n.T("tooltip.menu." + key + ".desc"))},
	}
}

// navigationExit construit l'infobulle d'un plateau de navigation.
// Aucune info n'est donnée pour une direction non reliée à une autre zone.
func (p *Provider) navigationExit(dirKey string, ctx Context) Content {
	var dir board.Direction
	switch dirKey {
	case "north":
		dir = board.North
	case "east":
		dir = board.East
	case "south":
		dir = board.South
	case "west":
		dir = board.West
	default:
		return Content{Empty: true}
	}

	w := ctx.World
	if w == nil || w.IsArcade || w.DreamPlane == nil {
		return Content{Empty: true}
	}
	if _, connected := w.DreamPlane.GetConnectedZone(w.CurrentGridID, dir); !connected {
		return Content{Empty: true}
	}

	stateKey := "locked"
	if w.IsNavigationOpen(w.CurrentGridID) {
		stateKey = "closed"
		if grid, ok := w.GetGrid(w.CurrentGridID); ok {
			states := grid.ExitsState[dir]
			if states[0]&entity.Matched != 0 && states[1]&entity.Matched != 0 {
				stateKey = "open"
			}
		}
	}
	return Content{
		Title: i18n.T("tooltip.exit.title", i18n.T("tooltip.exit."+dirKey)),
		Lines: []Line{VisibleLine(i18n.T("tooltip.exit." + stateKey))},
	}
}

func (p *Provider) difficulty(levelID string, ctx Context) Content {
	level := meta.DifficultyLevel(levelID)
	settings := meta.GetSettings(level)
	title := i18n.T("difficulty." + strings.ToLower(string(level)))
	lines := []Line{
		VisibleLine(i18n.T("tooltip.difficulty.timer", settings.TurnTimerDuration)),
		VisibleLine(i18n.T("tooltip.difficulty.preview", meta.PreviewDurationForBuild(settings), int(settings.PreviewRatio*100))),
		VisibleLine(i18n.T("tooltip.difficulty.reveals", settings.MaxSafeReveals)),
	}
	// Les détails avancés ne sont affichés que pour le niveau sélectionné.
	if ctx.SelectedDifficulty == "" || ctx.SelectedDifficulty == level {
		lines = append(lines,
			VisibleLine(i18n.T("tooltip.difficulty.mana_cost", settings.PairManaCost)),
			VisibleLine(i18n.T("tooltip.difficulty.grids", formatGridSizes(board.ZoneSizes(level)))),
		)
	}
	return Content{Title: title, Lines: lines}
}

func (p *Provider) action(key string, ctx Context) Content {
	// Le nom du bouton occupe la première ligne, aligné avec le badge d'état.
	title := i18n.T("btn." + key)
	roleKey := "tooltip.action." + key + ".role"

	// Les boutons contextuels changent de sens au fil du jeu : l'infobulle
	// suit le libellé affiché, y compris quand il provient d'une traduction.
	switch ctx.ActiveLabel {
	case i18n.T("preview_hide"):
		title = ctx.ActiveLabel
		roleKey = "tooltip.action.hide.role"
	case "EXTRACT":
		title = "EXTRACT"
		roleKey = "tooltip.action.extract.role"
	case "STAY":
		title = "STAY"
		roleKey = "tooltip.action.stay.role"
	case "CAST":
		title = "CAST"
		roleKey = "tooltip.action.cast.role"
	case "ABORT":
		title = "ABORT"
		roleKey = "tooltip.action.abort.role"
	case "END GAME":
		title = "END GAME"
		roleKey = "tooltip.action.endgame.role"
	case i18n.T("btn.take_off"):
		title = ctx.ActiveLabel
		roleKey = "tooltip.action.take_off.role"
	}

	// L'état est uniquement porté par le badge coloré : pas de texte
	// "available/inactive" (les couleurs suffisent, le détail ira dans How to Play).
	statusLabel := i18n.T("tooltip.status.inactive")
	if ctx.Active {
		statusLabel = i18n.T("tooltip.status.active")
	}
	lines := []Line{VisibleLine(i18n.T(roleKey))}
	if key == "match" || key == "merge" {
		lines = append(lines, VisibleLine(i18n.T("tooltip.action."+key+".penalty")))
	}
	// La pénalité de SKIP est un avertissement distinct, sur sa propre ligne.
	if key == "skip" {
		lines = append(lines, VisibleLine(i18n.T("tooltip.action.skip.penalty")))
	}
	// Coût sur une ligne, en valeurs positives.
	if ctx.Active {
		parts := make([]string, 0, 3)
		if ctx.CostMana > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", ctx.CostMana, i18n.T("tooltip.cost.mana")))
		}
		if ctx.CostSanity > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", ctx.CostSanity, i18n.T("tooltip.cost.sanity")))
		}
		if len(parts) > 0 {
			lines = append(lines, VisibleLine(i18n.T("tooltip.action.cost", strings.Join(parts, ", "))))
		}

		// Terminer le tour avec 0 ou 1 tuile révélée n'expose à aucun risque ;
		// avec 2 tuiles, TURN est inactif au profit de MATCH/MERGE/SKIP.
		if key != "turn" {
			riskParts := make([]string, 0, 2)
			if ctx.RiskCreatureCount > 0 {
				riskParts = append(riskParts, fmt.Sprintf("%d %s", ctx.RiskCreatureCount*5, i18n.T("tooltip.risk.health")))
			}
			if ctx.RiskResourceCount > 0 {
				riskParts = append(riskParts, fmt.Sprintf("%d %s", ctx.RiskResourceCount*5, i18n.T("tooltip.risk.mana")))
			}
			if len(riskParts) > 0 {
				lines = append(lines, VisibleLine(i18n.T("tooltip.action.risk", strings.Join(riskParts, ", "))))
			}
		}
	}
	return Content{Title: title, Lines: lines, StatusLabel: statusLabel, StatusActive: ctx.Active}
}

func (p *Provider) gauge(id string, ctx Context) Content {
	title := i18n.T("tooltip.gauge." + id + ".title")
	var lines []Line
	switch id {
	case "health", "mana", "sanity":
		if ctx.World == nil || ctx.World.Player == nil {
			return Content{Empty: true}
		}
		s := ctx.World.Player.Stats
		var value, max int
		switch id {
		case "health":
			value, max = s.Health, s.MaxHealth
		case "mana":
			value, max = s.Mana, s.MaxMana
		default:
			value, max = s.Sanity, s.MaxSanity
		}
		lines = append(lines, VisibleLine(i18n.T("tooltip.gauge.value", value, max)))
	case "turn":
		lines = append(lines, VisibleLine(i18n.T("tooltip.gauge.value", int(ctx.TurnRemaining), int(ctx.TurnMax))))
		// Le drapeau évite d'afficher la panique quand la jauge n'est pas là.
		lines = append(lines, Line{Text: i18n.T("tooltip.gauge.panic"), Visible: ctx.TurnPanic && ctx.TurnMax > 0})
	case "preview":
		if !ctx.PreviewActive {
			return Content{Empty: true}
		}
		lines = append(lines, VisibleLine(i18n.T("tooltip.gauge.preview", int(ctx.PreviewProgress*100))))
	default:
		return Content{Empty: true}
	}
	return Content{Title: title, Lines: lines}
}

func (p *Provider) minimap(gridID string, ctx Context) Content {
	if ctx.World == nil || ctx.World.DreamPlane == nil {
		return Content{Empty: true}
	}
	state, ok := ctx.World.DreamPlane.DiscoveryStates[gridID]
	if !ok || state == board.StateHidden {
		// Fog of War : aucune fuite de nom, biome ou connexion.
		return Content{Title: i18n.T("tooltip.minimap.hidden"), Empty: true}
	}

	var stateKey string
	switch state {
	case board.StateAdjacent:
		stateKey = "adjacent"
	case board.StateVisited:
		stateKey = "visited"
	default:
		stateKey = "current"
	}
	if gridID == ctx.World.CurrentGridID {
		stateKey = "current"
	}
	lines := []Line{VisibleLine(i18n.T("tooltip.minimap.state." + stateKey))}

	grid, ok := ctx.World.GetGrid(gridID)
	if ok && (state == board.StateVisited || stateKey == "current") {
		lines = append(lines, VisibleLine(i18n.T("tooltip.minimap.biome", string(grid.Biome))))
		// Compte les plateaux de navigation révélés et réellement reliés à une
		// autre zone (1 par direction, pas 1 par tuile du domino).
		knownExits := 0
		if ctx.World.DreamPlane != nil {
			for dir, states := range grid.ExitsState {
				if _, connected := ctx.World.DreamPlane.GetConnectedZone(gridID, dir); !connected {
					continue
				}
				if states[0]&entity.Revealed != 0 && states[1]&entity.Revealed != 0 {
					knownExits++
				}
			}
		}
		lines = append(lines, Line{Text: i18n.T("tooltip.minimap.exits", knownExits), Visible: knownExits > 0})
	}
	return Content{Title: i18n.T("tooltip.minimap.title"), Lines: lines}
}

func (p *Provider) loot(t Target, ctx Context) Content {
	if ctx.World == nil || ctx.World.Player == nil || t.Index < 0 {
		return Content{Empty: true}
	}
	items := ctx.World.Player.Inventory.Items
	if t.Index >= len(items) {
		return Content{Empty: true}
	}
	item := items[t.Index]
	// Anti-triche : on n'accepte que le butin réellement présent dans l'inventaire.
	if item == nil || item.SourceID != t.ID {
		return Content{Empty: true}
	}

	// Amnésie : plus aucun nom de butin, d'effet ni de message dédié (portail
	// portable inclus) — uniquement « Butin inconnu » et le message d'oubli.
	if ctx.World.Player.AmnesiaTurns > 0 {
		return Content{
			Title: i18n.T("tooltip.loot.unknown"),
			Lines: []Line{VisibleLine(i18n.T("tooltip.memory.forgotten"))},
			State: knowledge.StateUnknown,
		}
	}

	state := knowledge.StateUnknown
	var resistance float64
	if ctx.World.Knowledge != nil {
		state = ctx.World.Knowledge.GetState(t.ID)
		resistance = ctx.World.Knowledge.MasteryResistance(t.ID)
	}
	content := Content{Title: item.Name, State: state, Resistance: resistance, Mastered: state == knowledge.StateMastered}

	// Le portail portable a un message dédié selon qu'il a déjà été utilisé.
	if item.SourceID == player.PortablePortalItemSourceID {
		key := "tooltip.loot.portable_portal.first"
		uses := 0
		if ctx.World.Knowledge != nil {
			if e, ok := ctx.World.Knowledge.Entries[item.SourceID]; ok {
				uses = e.ClearUsesCount
			}
		}
		if uses > 0 {
			key = "tooltip.loot.portable_portal.used"
		}
		content.Lines = []Line{VisibleLine(i18n.T(key))}
		return content
	}

	// Seuls le nom et ce que le personnage en sait sont visibles : niveau,
	// maîtrise et résistance restent silencieux pour le joueur.
	switch state {
	case knowledge.StateUnknown:
		content.Lines = []Line{VisibleLine(i18n.T("tooltip.memory.unknown"))}
	case knowledge.StateUnclear:
		content.Lines = []Line{VisibleLine(i18n.T("tooltip.memory.unclear"))}
	case knowledge.StatePartial:
		content.Lines = []Line{VisibleLine(i18n.T("tooltip.memory.partial"))}
	case knowledge.StateForgotten:
		content.Lines = []Line{VisibleLine(i18n.T("tooltip.memory.forgotten"))}
	default:
		content.Lines = []Line{VisibleLine(effectPreview(item.Name, item.GetCumulationLevel()))}
	}
	return content
}

// effectPreview décrit un effet connu, adapté au niveau du butin. Les formules
// reprennent celles de usecase/loot_abilities (base * 2.2^niveau).
func effectPreview(name string, level int) string {
	base := 0.0
	label := "tooltip.effect." + name
	switch name {
	case "dreamberry", "moss_truffle":
		base = 5
	case "moonstone", "void_bloom":
		base = 5
	case "crystal_shard", "echo_crystal", "sand_core":
		base = 5
	}
	if base == 0 {
		return i18n.T(label, level)
	}
	amount := int(math.Round(base * math.Pow(2.2, float64(level))))
	return i18n.T(label, amount, level)
}

func formatGridSizes(sizes [][2]int) string {
	parts := make([]string, 0, len(sizes))
	for _, s := range sizes {
		parts = append(parts, fmt.Sprintf("%dx%d", s[0], s[1]))
	}
	return strings.Join(parts, ", ")
}

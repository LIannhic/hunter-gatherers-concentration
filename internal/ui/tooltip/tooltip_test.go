package tooltip

import (
	"strings"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/player"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestProviderAntiCheat(t *testing.T) {
	p := NewProvider()

	// Minicarte : une zone inconnue ne révèle ni nom, ni biome, ni sortie.
	w := domain.NewWorld()
	w.CreateGrid("hidden_zone", 6, 6, board.BiomeCave)
	plane := board.NewDreamPlane("plane")
	plane.AddZone(w.Grids["hidden_zone"])
	w.DreamPlane = plane
	got := p.Build(Target{Kind: KindMinimap, ID: "hidden_zone"}, Context{World: w})
	if !got.Empty || len(got.Lines) != 0 {
		t.Errorf("zone cachée doit retourner un contenu vide: %+v", got)
	}

	// Butin : refus si l'index ne correspond pas à un objet de l'inventaire.
	got = p.Build(Target{Kind: KindLoot, ID: "dreamberry", Index: 0}, Context{World: w})
	if !got.Empty {
		t.Errorf("butin absent de l'inventaire doit être refusé: %+v", got)
	}
}

func TestProviderLootStates(t *testing.T) {
	w := domain.NewWorld()
	w.Knowledge = knowledge.NewMemory()
	if err := w.AddLootItem(player.NewDreamberryItem(2)); err != nil {
		t.Fatal(err)
	}
	item := w.Player.Inventory.Items[0]
	p := NewProvider()

	w.Knowledge.Force(item.SourceID, knowledge.StateUnknown, 2)
	got := p.Build(Target{Kind: KindLoot, ID: item.SourceID, Index: 0}, Context{World: w})
	if got.State != knowledge.StateUnknown || len(got.Lines) != 1 {
		t.Fatalf("état Unknown incorrect: %+v", got)
	}

	w.Knowledge.Force(item.SourceID, knowledge.StateMastered, 2)
	w.Knowledge.Entries[item.SourceID].AnchorCount = 3
	got = p.Build(Target{Kind: KindLoot, ID: item.SourceID, Index: 0}, Context{World: w})
	if !got.Mastered || got.Resistance <= 0 || len(got.Lines) != 1 {
		t.Fatalf("Mastered doit n'afficher que l'effet connu: %+v", got)
	}
	for _, line := range got.Lines {
		if strings.Contains(line.Text, "niveau") || strings.Contains(line.Text, "résistance") {
			t.Errorf("niveau et résistance doivent rester silencieux: %q", line.Text)
		}
	}
}

func TestProviderPortablePortalMessage(t *testing.T) {
	w := domain.NewWorld()
	portal := player.NewPortablePortalItem(0)
	if err := w.AddLootItem(portal); err != nil {
		t.Fatal(err)
	}
	p := NewProvider()
	idx := 0

	first := p.Build(Target{Kind: KindLoot, ID: portal.SourceID, Index: idx}, Context{World: w})
	if len(first.Lines) != 1 || first.Lines[0].Text != i18n.T("tooltip.loot.portable_portal.first") {
		t.Errorf("message avant première utilisation incorrect: %+v", first)
	}

	w.Knowledge.MarkUsed(portal.SourceID, 0)
	used := p.Build(Target{Kind: KindLoot, ID: portal.SourceID, Index: idx}, Context{World: w})
	if len(used.Lines) != 1 || used.Lines[0].Text != i18n.T("tooltip.loot.portable_portal.used") {
		t.Errorf("message après première utilisation incorrect: %+v", used)
	}
}

func TestProviderLootUnderAmnesia(t *testing.T) {
	w := domain.NewWorld()
	w.Knowledge = knowledge.NewMemory()
	if err := w.AddLootItem(player.NewDreamberryItem(2)); err != nil {
		t.Fatal(err)
	}
	if err := w.AddLootItem(player.NewPortablePortalItem(0)); err != nil {
		t.Fatal(err)
	}
	berry := w.Player.Inventory.Items[0]
	portal := w.Player.Inventory.Items[1]
	w.Knowledge.Force(berry.SourceID, knowledge.StateMastered, 2)
	w.Knowledge.Entries[berry.SourceID].AnchorCount = 3

	p := NewProvider()
	underAmnesia := func(idx int, id string) Content {
		w.Player.AmnesiaTurns = 3
		got := p.Build(Target{Kind: KindLoot, ID: id, Index: idx}, Context{World: w})
		if got.Empty {
			t.Fatalf("butin %s sous amnésie ne doit pas être vide", id)
		}
		if got.Title != i18n.T("tooltip.loot.unknown") || got.Title == id {
			t.Errorf("titre sous amnésie = %q, attendu %q", got.Title, i18n.T("tooltip.loot.unknown"))
		}
		if len(got.Lines) != 1 || !got.Lines[0].Visible || got.Lines[0].Text != i18n.T("tooltip.memory.forgotten") {
			t.Errorf("description sous amnésie attendue = message d'oubli seul, eu %+v", got.Lines)
		}
		if got.State != knowledge.StateUnknown || got.Mastered || got.Resistance != 0 {
			t.Errorf("métadonnées de maîtrise ne doivent pas fuir sous amnésie : %+v", got)
		}
		return got
	}

	underAmnesia(0, berry.SourceID)
	underAmnesia(1, portal.SourceID)

	// Anti-triche conservé : un index/ID invalide reste refusé sous amnésie.
	w.Player.AmnesiaTurns = 3
	if got := p.Build(Target{Kind: KindLoot, ID: "dreamberry", Index: 9}, Context{World: w}); !got.Empty {
		t.Errorf("butin absent doit rester refusé sous amnésie : %+v", got)
	}

	// Fin de l'amnésie : retour aux libellés et effets normaux.
	w.Player.AmnesiaTurns = 0
	restored := p.Build(Target{Kind: KindLoot, ID: berry.SourceID, Index: 0}, Context{World: w})
	if restored.Title != berry.Name || !restored.Mastered || len(restored.Lines) != 1 {
		t.Errorf("butin normal après amnésie incorrect : %+v", restored)
	}
	portalRestored := p.Build(Target{Kind: KindLoot, ID: portal.SourceID, Index: 1}, Context{World: w})
	if portalRestored.Lines[0].Text != i18n.T("tooltip.loot.portable_portal.first") {
		t.Errorf("message du portail portable après amnésie incorrect : %+v", portalRestored.Lines)
	}
}

func TestProviderFollowsDynamicButtonLabels(t *testing.T) {
	p := NewProvider()
	tests := []struct {
		label     string
		wantTitle string
	}{
		{i18n.T("preview_hide"), i18n.T("preview_hide")},
		{"CAST", "CAST"},
		{"END GAME", "END GAME"},
	}
	for _, tt := range tests {
		got := p.Build(Target{Kind: KindActionButton, ID: "match"},
			Context{ActiveLabel: tt.label, Active: true})
		if got.Title != tt.wantTitle {
			t.Errorf("label %q: titre = %q, want %q", tt.label, got.Title, tt.wantTitle)
		}
		if got.Empty || len(got.Lines) == 0 {
			t.Errorf("label %q: contenu vide", tt.label)
		}
	}
}

func TestProviderEndTurnAction(t *testing.T) {
	p := NewProvider()
	got := p.Build(Target{Kind: KindActionButton, ID: "turn"}, Context{Active: true, CostSanity: 1})
	if got.Title != i18n.T("btn.turn") {
		t.Errorf("titre END TURN = %q, want %q (nom du bouton)", got.Title, i18n.T("btn.turn"))
	}
	var visible []Line
	for _, line := range got.Lines {
		if line.Visible {
			visible = append(visible, line)
		}
	}
	if len(visible) != 2 {
		t.Fatalf("END TURN doit afficher rôle + coût uniquement: %+v", visible)
	}
	if visible[0].Text != i18n.T("tooltip.action.turn.role") {
		t.Errorf("rôle = %q, want %q", visible[0].Text, i18n.T("tooltip.action.turn.role"))
	}
	if !strings.Contains(visible[1].Text, "sanité") && !strings.Contains(visible[1].Text, "sanity") {
		t.Errorf("la ligne de coût doit indiquer la sanité: %+v", visible)
	}
	for _, line := range visible {
		if strings.Contains(line.Text, "Available") || strings.Contains(line.Text, "Disponible") {
			t.Errorf("les libellés 'available' doivent être absents: %q", line.Text)
		}
	}
}

func TestProviderEndTurnNeverShowsRisk(t *testing.T) {
	p := NewProvider()
	ctx := Context{
		Active:            true,
		CostSanity:        1,
		RiskCreatureCount: 2,
		RiskResourceCount: 2,
	}

	var visible []Line
	for _, line := range p.Build(Target{Kind: KindActionButton, ID: "turn"}, ctx).Lines {
		if line.Visible {
			visible = append(visible, line)
		}
	}
	if len(visible) != 2 {
		t.Fatalf("END TURN doit afficher rôle + coût uniquement, sans risque : %+v", visible)
	}
	for _, line := range visible {
		if strings.Contains(line.Text, "risque") || strings.Contains(line.Text, "risk") {
			t.Errorf("aucun risque ne doit être affiché pour END TURN : %q", line.Text)
		}
	}

	// Les autres boutons conservent l'estimation de risque.
	skipVisible := 0
	for _, line := range p.Build(Target{Kind: KindActionButton, ID: "skip"}, ctx).Lines {
		if line.Visible {
			skipVisible++
		}
	}
	if skipVisible != 4 {
		t.Errorf("SKIP doit conserver rôle + pénalité + coût + risque : %d lignes visibles", skipVisible)
	}
}

func TestProviderTakeOffAction(t *testing.T) {
	p := NewProvider()
	got := p.Build(Target{Kind: KindActionButton, ID: "take_off"},
		Context{Active: true, ActiveLabel: i18n.T("btn.take_off"), CostMana: 3, CostSanity: 1})

	if got.Title != i18n.T("btn.take_off") {
		t.Errorf("titre = %q, attendu %q", got.Title, i18n.T("btn.take_off"))
	}
	if len(got.Lines) != 2 {
		t.Fatalf("rôle + coût uniquement attendus : %+v", got.Lines)
	}
	if got.Lines[0].Text != i18n.T("tooltip.action.take_off.role") {
		t.Errorf("rôle = %q, attendu %q", got.Lines[0].Text, i18n.T("tooltip.action.take_off.role"))
	}
	cost := got.Lines[1].Text
	if !strings.Contains(cost, "3") || !strings.Contains(cost, i18n.T("tooltip.cost.mana")) ||
		!strings.Contains(cost, "1") || !strings.Contains(cost, i18n.T("tooltip.cost.sanity")) {
		t.Errorf("coût 3 mana + 1 sanité attendu : %q", cost)
	}
	for _, line := range got.Lines {
		if strings.Contains(line.Text, "risque") || strings.Contains(line.Text, "risk") {
			t.Errorf("aucun risque attendu pour RETIRER : %q", line.Text)
		}
	}
}

func TestProviderActionStatusIsBadge(t *testing.T) {
	p := NewProvider()
	active := p.Build(Target{Kind: KindActionButton, ID: "match"}, Context{Active: true, ActiveLabel: "APPARIER"})
	if active.StatusLabel != i18n.T("tooltip.status.active") || !active.StatusActive {
		t.Errorf("badge actif manquant: %+v", active)
	}
	inactive := p.Build(Target{Kind: KindActionButton, ID: "match"},
		Context{Active: false, ActiveLabel: "APPARIER", CostMana: 1, CostSanity: 1})
	if inactive.StatusLabel != i18n.T("tooltip.status.inactive") || inactive.StatusActive {
		t.Errorf("badge inactif manquant: %+v", inactive)
	}
	for _, line := range active.Lines {
		if strings.Contains(line.Text, "Disponible") || strings.Contains(line.Text, "Available") {
			t.Errorf("le statut ne doit plus être une ligne de texte: %q", line.Text)
		}
	}
	for _, line := range inactive.Lines {
		if line.Visible && (strings.Contains(line.Text, "Cost") || strings.Contains(line.Text, "coût")) {
			t.Errorf("aucun coût ne doit s'afficher sur un bouton inactif: %q", line.Text)
		}
	}
}

func TestProviderMenuButtonDescriptions(t *testing.T) {
	p := NewProvider()
	for _, key := range []string{"start", "profile", "arcade", "tutorial", "language", "menu", "fullscreen"} {
		got := p.Build(Target{Kind: KindMenuButton, ID: key}, Context{})
		if got.Empty || got.Title == "" || len(got.Lines) != 1 || got.Lines[0].Text == "" || !got.Lines[0].Visible {
			t.Errorf("description du bouton %q manquante: %+v", key, got)
		}
	}
}

func TestProviderMinimapCountsConnectedBoards(t *testing.T) {
	w := domain.NewWorld()
	start := w.CreateGrid("start", 6, 6, board.BiomeDefault)
	other := w.CreateGrid("other", 4, 4, board.BiomeForest)
	plane := board.NewDreamPlane("plane")
	plane.AddZone(start)
	plane.AddZone(other)
	plane.DiscoveryStates["start"] = board.StateVisited
	plane.StartZoneID = "start"
	plane.Connect("start", "other", board.North)
	w.DreamPlane = plane
	p := NewProvider()

	// Les 4 plateaux sont révélés (8 tuiles), mais une seule voie est reliée.
	for d := board.North; d <= board.West; d++ {
		start.ExitsState[d] = [2]domain.TileState{entity.Revealed | entity.Matched, entity.Revealed | entity.Matched}
	}
	got := p.Build(Target{Kind: KindMinimap, ID: "start"}, Context{World: w})
	if len(got.Lines) < 3 || got.Lines[2].Text != i18n.T("tooltip.minimap.exits", 1) {
		t.Fatalf("1 sortie reliée attendue, eu %+v", got.Lines)
	}

	// Une 2e connexion révélée compte une 2e sortie.
	plane.Connect("start", "other", board.East)
	got = p.Build(Target{Kind: KindMinimap, ID: "start"}, Context{World: w})
	if got.Lines[2].Text != i18n.T("tooltip.minimap.exits", 2) {
		t.Errorf("2 sorties reliées attendues, eu %+v", got.Lines)
	}

	// Un plateau relié mais caché n'est pas compté.
	start.ExitsState[board.North] = [2]domain.TileState{entity.Hidden | entity.Blocked, entity.Hidden | entity.Blocked}
	got = p.Build(Target{Kind: KindMinimap, ID: "start"}, Context{World: w})
	if got.Lines[2].Text != i18n.T("tooltip.minimap.exits", 1) {
		t.Errorf("1 sortie révélée attendue, eu %+v", got.Lines)
	}
}

func TestProviderDifficultyAdvancedDetails(t *testing.T) {
	p := NewProvider()
	selected := p.Build(Target{Kind: KindDifficulty, ID: string(meta.LevelInsane)},
		Context{SelectedDifficulty: meta.LevelInsane})
	other := p.Build(Target{Kind: KindDifficulty, ID: string(meta.LevelInsane)},
		Context{SelectedDifficulty: meta.LevelEasy})
	if len(selected.Lines) <= len(other.Lines) {
		t.Errorf("le niveau sélectionné doit afficher plus de détails: %d vs %d", len(selected.Lines), len(other.Lines))
	}
}

func TestProviderDifficultyManaCostReplacesAggression(t *testing.T) {
	p := NewProvider()
	cases := []struct {
		level meta.DifficultyLevel
		mana  int
	}{
		{meta.LevelEasy, 3},
		{meta.LevelNormal, 2},
		{meta.LevelArcade, 2},
		{meta.LevelHard, 1},
		{meta.LevelInsane, 1},
	}
	for _, tc := range cases {
		got := p.Build(Target{Kind: KindDifficulty, ID: string(tc.level)},
			Context{SelectedDifficulty: tc.level})
		wantLine := i18n.T("tooltip.difficulty.mana_cost", tc.mana)
		found := false
		for _, line := range got.Lines {
			if strings.Contains(line.Text, "Agressivité") || strings.Contains(line.Text, "Aggression") {
				t.Errorf("%s : l'agressivité ne doit plus apparaître : %q", tc.level, line.Text)
			}
			if line.Text == wantLine {
				found = true
			}
		}
		if !found {
			t.Errorf("%s : coût en mana %q attendu dans %+v", tc.level, wantLine, got.Lines)
		}
	}
}

func TestTooltipBoxHeightSymmetric(t *testing.T) {
	got := tooltipBoxHeight(3, 10, 3)
	want := 2*tooltipPadding + 10 + 3 + 2*tooltipLineHeight
	if got != want {
		t.Errorf("hauteur = %d, want %d", got, want)
	}
	// Les marges haute et basse sont la même constante.
	if tooltipPadding != 8 {
		t.Errorf("padding = %d, want 8", tooltipPadding)
	}
}

func TestSolvePositionAvoidsBlockedHudAndScreenEdges(t *testing.T) {
	blocked := []Rect{{X: 992, Y: 52, W: 286, H: 336}}
	for _, cursor := range [][2]int{{1260, 700}, {20, 700}, {1260, 20}, {20, 20}, {1040, 80}} {
		x, y, ok := solvePosition(cursor[0], cursor[1], 180, 72, 1280, 720, blocked)
		if !ok {
			t.Fatalf("curseur %v: aucune position valide", cursor)
		}
		if !positionValid(x, y, 180, 72, 1280, 720, blocked) {
			t.Fatalf("curseur %v: position invalide (%d,%d)", cursor, x, y)
		}
	}
}

func TestSolvePositionLargeTooltipReturnsNoSolutionInsteadOfOverlap(t *testing.T) {
	blocked := []Rect{{X: 0, Y: 0, W: 1280, H: 720}}
	if _, _, ok := solvePosition(640, 360, 200, 100, 1280, 720, blocked); ok {
		t.Fatal("un tooltip ne doit pas être placé sur une zone entièrement interdite")
	}
}

func TestPositionValidRejectsHudOverlap(t *testing.T) {
	blocked := []Rect{{X: 1000, Y: 60, W: 270, H: 320}}
	if positionValid(980, 100, 80, 60, 1280, 720, blocked) {
		t.Fatal("une infobulle chevauchant les jauges doit être rejetée")
	}
}

func TestScheduleClearAfterLongPress(t *testing.T) {
	r := NewRenderer()
	r.SetDelay(0)
	screen := ebiten.NewImage(320, 240)
	defer screen.Dispose()

	tgt := Target{Kind: KindDifficulty, ID: string(meta.LevelEasy)}
	r.ToggleAt(tgt, Content{Title: "Facile"}, 10, 10)
	if !r.active {
		t.Fatal("infobulle d'appui long attendue")
	}
	r.ScheduleClear(30)
	for i := 0; i < 29; i++ {
		r.Draw(screen, Flags{})
		if !r.active {
			t.Fatalf("fermeture prématurée à la frame %d", i+1)
		}
	}
	r.Draw(screen, Flags{})
	if r.active {
		t.Error("l'infobulle doit être fermée 30 frames après le relâchement")
	}
}

func TestClampInt(t *testing.T) {
	tests := []struct{ v, min, max, want int }{
		{5, 8, 100, 8},
		{200, 8, 100, 100},
		{50, 8, 100, 50},
		{5, 100, 50, 100}, // max < min -> min
	}
	for _, tt := range tests {
		if got := clampInt(tt.v, tt.min, tt.max); got != tt.want {
			t.Errorf("clampInt(%d,%d,%d) = %d, want %d", tt.v, tt.min, tt.max, got, tt.want)
		}
	}
}

func TestRendererHoverDelay(t *testing.T) {
	r := NewRenderer()
	r.SetDelay(0.3)
	tgt := Target{Kind: KindDifficulty, ID: string(meta.LevelEasy)}
	content := Content{Title: "Facile", Lines: []Line{VisibleLine("Tour : 15.0 s")}}

	for i := 0; i < 17; i++ {
		r.Update(1.0/60.0, tgt, content, 100, 100)
	}
	if r.active {
		t.Error("infobulle ne doit pas apparaître avant 0,3 s")
	}
	for i := 0; i < 4; i++ {
		r.Update(1.0/60.0, tgt, content, 100, 100)
	}
	if !r.active {
		t.Error("infobulle doit apparaître après 0,3 s")
	}
}

func TestRendererSmallScreenAndToggle(t *testing.T) {
	r := NewRenderer()
	r.SetDelay(0)
	screen := ebiten.NewImage(320, 240)
	defer screen.Dispose()

	r.Update(0.1, Target{Kind: KindDifficulty, ID: string(meta.LevelEasy)},
		Content{Title: "Facile", Lines: []Line{VisibleLine("Tour : 15.0 s"), VisibleLine("Prévisualisation : 5.0 s")}}, 310, 230)
	r.Draw(screen, Flags{})
	if !r.active {
		t.Error("infobulle attendue après le délai")
	}

	r.ToggleAt(Target{Kind: KindDifficulty, ID: string(meta.LevelEasy)}, Content{Title: "Facile"}, 10, 10)
	if r.active {
		t.Error("ToggleAt doit désactiver une infobulle déjà visible")
	}

	// Appui long tactile : l'infobulle reste affichée tant que Update n'est pas
	// appelé (mode tactile, sans survol).
	r.ToggleAt(Target{Kind: KindDifficulty, ID: string(meta.LevelEasy)}, Content{Title: "Facile"}, 42, 24)
	for i := 0; i < 60; i++ {
		if !r.active {
			t.Fatalf("l'infobulle d'appui long doit rester active (frame %d)", i)
		}
		r.Draw(screen, Flags{})
	}
}

func TestProviderNavigationExitTitlesAndStates(t *testing.T) {
	w := domain.NewWorld()
	start := w.CreateGrid("start", 6, 6, board.BiomeDefault)
	other := w.CreateGrid("other", 4, 4, board.BiomeForest)
	plane := board.NewDreamPlane("plane")
	plane.AddZone(start)
	plane.AddZone(other)
	w.DreamPlane = plane
	w.CurrentGridID = "start"
	for _, dir := range []board.Direction{board.North, board.East, board.South, board.West} {
		plane.Connect("start", "other", dir)
	}

	p := NewProvider()
	for key, dirKey := range map[string]string{
		"north": "tooltip.exit.north",
		"east":  "tooltip.exit.east",
		"south": "tooltip.exit.south",
		"west":  "tooltip.exit.west",
	} {
		want := i18n.T("tooltip.exit.title", i18n.T(dirKey))
		if got := p.Build(Target{Kind: KindExit, ID: key}, Context{World: w}); got.Empty || got.Title != want {
			t.Errorf("plateau %q : titre %q attendu, eu %+v", key, want, got)
		}
	}

	// Objectif non atteint : navigation verrouillée.
	start.ObjectivePairTarget = 99
	start.MatchedTargetsCount = 0
	got := p.Build(Target{Kind: KindExit, ID: "east"}, Context{World: w})
	if len(got.Lines) != 1 || got.Lines[0].Text != i18n.T("tooltip.exit.locked") {
		t.Errorf("état verrouillé attendu : %+v", got.Lines)
	}

	// Navigation ouverte mais plateau encore caché : cliquer pour ouvrir.
	start.ObjectivePairTarget = 0
	got = p.Build(Target{Kind: KindExit, ID: "east"}, Context{World: w})
	if len(got.Lines) != 1 || got.Lines[0].Text != i18n.T("tooltip.exit.closed") {
		t.Errorf("état fermé attendu : %+v", got.Lines)
	}

	// Paire de sortie appairée : cliquer pour changer de zone.
	start.ExitsState[board.East] = [2]domain.TileState{
		entity.Revealed | entity.Matched,
		entity.Revealed | entity.Matched,
	}
	got = p.Build(Target{Kind: KindExit, ID: "east"}, Context{World: w})
	if len(got.Lines) != 1 || got.Lines[0].Text != i18n.T("tooltip.exit.open") {
		t.Errorf("état ouvert attendu : %+v", got.Lines)
	}

	// Direction sans connexion : aucune infobulle.
	delete(plane.Connections["start"], board.West)
	if got := p.Build(Target{Kind: KindExit, ID: "west"}, Context{World: w}); !got.Empty {
		t.Errorf("aucune infobulle attendue sur une sortie non connectée : %+v", got)
	}
}

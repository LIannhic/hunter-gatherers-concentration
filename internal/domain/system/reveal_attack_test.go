package system

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/board"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/creature"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/event"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/meta"
)

func newRevealAttackTestWorld(t *testing.T, level meta.DifficultyLevel, species string, width, height int) (*World, *creature.Creature) {
	t.Helper()

	w := NewWorld()
	w.Difficulty = meta.GetSettings(level)
	w.CreateGrid("test", width, height, board.BiomeForest)
	w.CurrentGridID = "test"
	NewRevealAttackSystem(w)
	NewCreatureAttackEffectSystem(w)

	c, err := w.SpawnCreature("test", species, entity.Position{X: 2, Y: 2})
	if err != nil {
		t.Fatal(err)
	}
	c.SetOrientation(entity.DirNorth) // Menace le Nord (2, 1)
	w.SetPlayerPosition(entity.Position{X: 2, Y: 1})

	return w, c
}

func publishReveal(w *World, c *creature.Creature, reason string) {
	w.EventBus.PublishImmediate(event.Event{
		Type:     event.TileRevealed,
		SourceID: string(c.GetID()),
		Payload: map[string]interface{}{
			"position": c.GetPosition(),
			"grid_id":  c.GetGridID(),
			"reason":   reason,
		},
	})
}

func publishFlipEnded(w *World, c *creature.Creature, state entity.TileState) {
	w.EventBus.PublishImmediate(event.Event{
		Type:     event.AnimationEnded,
		SourceID: string(c.GetID()),
		Payload: map[string]interface{}{
			"animation_type": "flip",
			"tile_state":     state,
		},
	})
	w.EventBus.ProcessQueue()
}

func TestRevealAttackSystem_ThresholdByDifficulty(t *testing.T) {
	cases := []struct {
		level         meta.DifficultyLevel
		attacksOnNth  int
		expectedSteps []int
	}{
		{meta.LevelEasy, 4, []int{25, 50, 75, 100}},
		{meta.LevelNormal, 3, []int{33, 67, 100}},
		{meta.LevelHard, 2, []int{50, 100}},
		{meta.LevelInsane, 1, []int{100}},
		{meta.LevelArcade, 3, []int{33, 67, 100}},
	}

	for _, tc := range cases {
		t.Run(string(tc.level), func(t *testing.T) {
			w, c := newRevealAttackTestWorld(t, tc.level, "lumifly", 5, 5)
			initialHP := w.Player.Stats.Health

			for i := 1; i <= tc.attacksOnNth; i++ {
				publishReveal(w, c, "player_action")
				if c.Behavior.Aggression != tc.expectedSteps[i-1] {
					t.Errorf("révélation %d : agressivité %d, attendue %d", i, c.Behavior.Aggression, tc.expectedSteps[i-1])
				}

				publishFlipEnded(w, c, entity.Revealed)
				wantHP := initialHP
				if i == tc.attacksOnNth {
					wantHP = initialHP - 10
				}
				if w.Player.Stats.Health != wantHP {
					t.Fatalf("révélation %d : HP %d, attendus %d", i, w.Player.Stats.Health, wantHP)
				}
			}

			if c.Behavior.RevealCount != tc.attacksOnNth {
				t.Errorf("RevealCount = %d, attendu %d", c.Behavior.RevealCount, tc.attacksOnNth)
			}
		})
	}
}

func TestRevealAttackSystem_IgnoresBaseAndFactors(t *testing.T) {
	// Shadowstalker : AggressionBase 80 en Normal, ne doit pas attaquer avant la 3e révélation.
	for _, species := range []string{"lumifly", "shadowstalker", "specter", "stonewarden"} {
		t.Run(species, func(t *testing.T) {
			w, c := newRevealAttackTestWorld(t, meta.LevelNormal, species, 5, 5)
			// Des facteurs hérités de l'ancien système ne doivent pas influencer le résultat.
			if c.Behavior.AggressionFactors == nil {
				c.Behavior.AggressionFactors = make(map[string]int)
			}
			c.Behavior.AggressionFactors["patience"] = 50
			c.Behavior.AggressionFactors["inventory"] = 50
			c.Behavior.AggressionFactors["species_anger"] = 100
			initialHP := w.Player.Stats.Health

			publishReveal(w, c, "player_action")
			if c.Behavior.Aggression != 33 {
				t.Errorf("1re révélation : agressivité %d, attendue 33 (base et facteurs ignorés)", c.Behavior.Aggression)
			}
			publishFlipEnded(w, c, entity.Revealed)
			if w.Player.Stats.Health != initialHP {
				t.Errorf("attaque prématurée dès la 1re révélation")
			}

			publishReveal(w, c, "player_action")
			if c.Behavior.Aggression != 67 {
				t.Errorf("2e révélation : agressivité %d, attendue 67", c.Behavior.Aggression)
			}
			publishFlipEnded(w, c, entity.Revealed)
			if w.Player.Stats.Health != initialHP {
				t.Errorf("attaque prématurée à la 2e révélation")
			}

			publishReveal(w, c, "player_action")
			publishFlipEnded(w, c, entity.Revealed)
			if w.Player.Stats.Health != initialHP-10 {
				t.Errorf("attaque attendue à la 3e révélation : HP %d", w.Player.Stats.Health)
			}
		})
	}
}

func TestRevealAttackSystem_PerTileIsolation(t *testing.T) {
	w, c1 := newRevealAttackTestWorld(t, meta.LevelNormal, "lumifly", 5, 5)
	c2, err := w.SpawnCreature("test", "lumifly", entity.Position{X: 4, Y: 4})
	if err != nil {
		t.Fatal(err)
	}

	attacks := []string{}
	w.EventBus.SubscribeFunc(event.CreatureAttacked, func(e event.Event) {
		attacks = append(attacks, e.SourceID)
	})

	// Deux révélations de c1 : aucune attaque, c2 reste intacte.
	for i := 0; i < 2; i++ {
		publishReveal(w, c1, "player_action")
		publishFlipEnded(w, c1, entity.Revealed)
	}
	if c2.Behavior.RevealCount != 0 || c2.Behavior.Aggression != 0 {
		t.Errorf("c2 a été influencée par c1 : RevealCount=%d Aggression=%d", c2.Behavior.RevealCount, c2.Behavior.Aggression)
	}
	if len(attacks) != 0 {
		t.Fatalf("attaque prématurée : %v", attacks)
	}

	// 3e révélation de c1 : seule c1 attaque.
	publishReveal(w, c1, "player_action")
	publishFlipEnded(w, c1, entity.Revealed)
	if len(attacks) != 1 || attacks[0] != string(c1.GetID()) {
		t.Fatalf("attaques attendues de c1 uniquement, obtenues %v", attacks)
	}

	// Première révélation de c2 : aucun impact, compteur indépendant.
	publishReveal(w, c2, "player_action")
	if c2.Behavior.RevealCount != 1 || c2.Behavior.Aggression != 33 {
		t.Errorf("c2 devrait être à 1 révélation / 33%%, eu %d / %d%%", c2.Behavior.RevealCount, c2.Behavior.Aggression)
	}
	publishFlipEnded(w, c2, entity.Revealed)
	if len(attacks) != 1 {
		t.Errorf("c2 ne devait pas attaquer à sa 1re révélation")
	}
}

func TestRevealAttackSystem_OnlyPlayerActionAndRevealFlip(t *testing.T) {
	w, c := newRevealAttackTestWorld(t, meta.LevelInsane, "lumifly", 5, 5)
	initialHP := w.Player.Stats.Health

	for _, reason := range []string{"system_action", "system_hide", "preview"} {
		publishReveal(w, c, reason)
		publishFlipEnded(w, c, entity.Revealed)
	}
	if c.Behavior.RevealCount != 0 || c.Behavior.Aggression != 0 {
		t.Errorf("révélations système ont compté : %d / %d", c.Behavior.RevealCount, c.Behavior.Aggression)
	}
	if w.Player.Stats.Health != initialHP {
		t.Error("aucune attaque ne doit se déclencher sur révélation système")
	}

	// Une révélation joueur sans fin d'animation ne déclenche rien.
	publishReveal(w, c, "player_action")
	if w.Player.Stats.Health != initialHP {
		t.Error("attaque déclenchée avant la fin de l'animation de flip")
	}

	// Fin d'animation vers Hidden : pas d'attaque.
	publishFlipEnded(w, c, entity.Hidden)
	if w.Player.Stats.Health != initialHP {
		t.Error("attaque déclenchée sur fermeture de tuile")
	}

	// Fin d'animation vers Revealed : attaque immédiate en Insane.
	publishFlipEnded(w, c, entity.Revealed)
	if w.Player.Stats.Health != initialHP-10 {
		t.Errorf("attaque attendue à la fin du flip : HP %d", w.Player.Stats.Health)
	}
}

func TestRevealAttackSystem_MissGraceAndNoPlayerPosition(t *testing.T) {
	t.Run("hors zone de menace", func(t *testing.T) {
		w, c := newRevealAttackTestWorld(t, meta.LevelInsane, "lumifly", 5, 5)
		// Joueur au Sud : hors du cône orienté Nord.
		w.SetPlayerPosition(entity.Position{X: 2, Y: 3})
		initialHP := w.Player.Stats.Health

		var attackPayload interface{}
		w.EventBus.SubscribeFunc(event.CreatureAttacked, func(e event.Event) {
			attackPayload = e.Payload["hit_target"]
		})

		publishReveal(w, c, "player_action")
		publishFlipEnded(w, c, entity.Revealed)

		if w.Player.Stats.Health != initialHP {
			t.Error("le joueur hors zone de menace ne doit pas prendre de dégâts")
		}
		if target, ok := attackPayload.(*entity.Position); !ok || target != nil {
			t.Errorf("hit_target devrait être un pointeur nil lors d'une esquive, eu %v", attackPayload)
		}
	})

	t.Run("grâce active", func(t *testing.T) {
		w, c := newRevealAttackTestWorld(t, meta.LevelInsane, "lumifly", 5, 5)
		w.Player.GraceTurns = 1
		initialHP := w.Player.Stats.Health

		publishReveal(w, c, "player_action")
		publishFlipEnded(w, c, entity.Revealed)

		if w.Player.Stats.Health != initialHP {
			t.Error("la grâce doit bloquer les dégâts de l'attaque")
		}
	})

	t.Run("position joueur indéterminée", func(t *testing.T) {
		w, c := newRevealAttackTestWorld(t, meta.LevelInsane, "lumifly", 5, 5)
		w.ClearPlayerPosition()
		initialHP := w.Player.Stats.Health

		attacked := false
		w.EventBus.SubscribeFunc(event.CreatureAttacked, func(e event.Event) {
			attacked = true
		})

		publishReveal(w, c, "player_action")
		publishFlipEnded(w, c, entity.Revealed)

		if attacked {
			t.Error("aucune attaque ne doit être publiée sans position joueur")
		}
		if w.Player.Stats.Health != initialHP {
			t.Error("aucun dégât sans position joueur")
		}
	})
}

func TestRevealAttackSystem_ExistingSpeciesEffectsStillApplied(t *testing.T) {
	// En Hard (2 révélations), le Stonewarden touche le joueur et déclenche le séisme.
	w, c := newRevealAttackTestWorld(t, meta.LevelHard, "stonewarden", 4, 5)
	grid, ok := w.GetGrid("test")
	if !ok {
		t.Fatal("grille absente")
	}
	oldW, oldH := grid.Width, grid.Height

	publishReveal(w, c, "player_action")
	publishFlipEnded(w, c, entity.Revealed)
	if grid.Width != oldW || grid.Height != oldH {
		t.Fatal("séisme déclenché avant l'attaque")
	}

	publishReveal(w, c, "player_action")
	publishFlipEnded(w, c, entity.Revealed)
	if grid.Width != oldH || grid.Height != oldW {
		t.Errorf("séisme attendu : dimensions %dx%d -> %dx%d", oldW, oldH, grid.Width, grid.Height)
	}
}

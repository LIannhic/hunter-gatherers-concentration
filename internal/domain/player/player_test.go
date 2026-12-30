package player

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/entity"
)

func TestNewPlayer(t *testing.T) {
	p := New("player1")
	
	if p.ID != "player1" {
		t.Errorf("Expected ID 'player1', got '%s'", p.ID)
	}
	
	if p.Stats.Health != 100 {
		t.Errorf("Expected health 100, got %d", p.Stats.Health)
	}
	
	if p.Stats.Mana != 100 || p.Stats.MaxMana != 100 {
		t.Errorf("Expected mana/max 100/100, got %d/%d", p.Stats.Mana, p.Stats.MaxMana)
	}
	
	if p.Stats.Level != 1 {
		t.Errorf("Expected level 1, got %d", p.Stats.Level)
	}
}

func TestConsumeMana(t *testing.T) {
	p := New("player1")
	
	// Should be able to consume available mana
	if !p.ConsumeMana(20) {
		t.Error("Should be able to consume 20 mana")
	}
	
	if p.Stats.Mana != 80 {
		t.Errorf("Expected 80 mana remaining, got %d", p.Stats.Mana)
	}
	
	// Should not be able to consume more than available
	if p.ConsumeMana(90) {
		t.Error("Should not be able to consume 90 mana when only 80 available")
	}
	
	// Mana should be unchanged
	if p.Stats.Mana != 80 {
		t.Errorf("Mana should still be 80, got %d", p.Stats.Mana)
	}
}

func TestTakeDamage(t *testing.T) {
	p := New("player1")
	
	p.TakeDamage(30, "physical")
	
	if p.Stats.Health != 70 {
		t.Errorf("Expected health 70, got %d", p.Stats.Health)
	}
	
	// Test damage with resistance
	p.Skills.Resistances["physical"] = 50 // 50% resistance
	p.TakeDamage(20, "physical")
	
	// Expected: 20 - (20 * 50 / 100) = 10 damage
	if p.Stats.Health != 60 {
		t.Errorf("Expected health 60 with resistance, got %d", p.Stats.Health)
	}
}

func TestHeal(t *testing.T) {
	p := New("player1")
	
	p.TakeDamage(50, "physical")
	p.Heal(20)
	
	if p.Stats.Health != 70 {
		t.Errorf("Expected health 70, got %d", p.Stats.Health)
	}
	
	// Should not exceed max health
	p.Heal(100)
	if p.Stats.Health != 100 {
		t.Errorf("Health should not exceed max, got %d", p.Stats.Health)
	}
}

func TestRestoreMana(t *testing.T) {
	p := New("player1")
	
	p.ConsumeMana(30)
	p.RestoreMana(10)
	
	if p.Stats.Mana != 80 {
		t.Errorf("Expected mana 80, got %d", p.Stats.Mana)
	}
	
	// Should not exceed max mana
	p.RestoreMana(100)
	if p.Stats.Mana != 100 {
		t.Errorf("Mana should not exceed max, got %d", p.Stats.Mana)
	}
}

func TestIsAlive(t *testing.T) {
	p := New("player1")
	
	if !p.IsAlive() {
		t.Error("New player should be alive")
	}
	
	p.TakeDamage(200, "physical")
	
	if p.IsAlive() {
		t.Error("Player with 0 health should not be alive")
	}
}

func TestGainExperience(t *testing.T) {
	p := New("player1")

	p.GainExperience(50)

	if p.Stats.Experience != 50 || p.Stats.RunExperience != 50 || p.Stats.TotalExperience != 50 {
		t.Errorf("Expected 50 XP on all counters, got %+v", p.Stats)
	}
	if p.Stats.Level != 1 {
		t.Error("Should still be level 1")
	}

	// Palier du niveau 1 = 100 XP
	p.GainExperience(50)

	if p.Stats.Level != 2 {
		t.Errorf("Should be level 2, got %d", p.Stats.Level)
	}
	if p.Stats.Experience != 0 || p.Stats.RunExperience != 100 || p.Stats.TotalExperience != 100 {
		t.Errorf("compteurs incorrects : %+v", p.Stats)
	}
}

func TestXPThresholdForLevel(t *testing.T) {
	want := []int{100, 250, 450, 700, 1000, 1350}
	for i, expected := range want {
		if got := XPThresholdForLevel(i + 1); got != expected {
			t.Errorf("XPThresholdForLevel(%d) = %d, attendu %d", i+1, got, expected)
		}
	}
	if got := XPThresholdForLevel(0); got != 100 {
		t.Errorf("XPThresholdForLevel(0) = %d, attendu 100", got)
	}
}

func TestGainExperienceMultipleLevelUps(t *testing.T) {
	p := New("player1")
	// Seuils cumulés : 100, 250, 450, 700, 1000, 1350.
	// 1000 XP atteint le palier du niveau 5 (1000) -> Level 6,
	// Experience = TotalExperience - XPThresholdForLevel(5) = 0.
	p.GainExperience(1000)
	if p.Stats.Level != 6 || p.Stats.Experience != 0 {
		t.Errorf("niveau/Experience attendus 6/0, eu %d/%d", p.Stats.Level, p.Stats.Experience)
	}
	if p.Stats.RunExperience != 1000 || p.Stats.TotalExperience != 1000 {
		t.Errorf("RunExperience/TotalExperience attendues 1000/1000, eu %d/%d",
			p.Stats.RunExperience, p.Stats.TotalExperience)
	}
	if p.Stats.MaxHealth != 150 || p.Stats.MaxMana != 150 || p.Stats.MaxSanity != 100 {
		t.Errorf("maxima attendus 150/150/100, eu %d/%d/%d",
			p.Stats.MaxHealth, p.Stats.MaxMana, p.Stats.MaxSanity)
	}
}

func TestApplyPersistentExperienceDoesNotTouchRunExperience(t *testing.T) {
	p := New("player1")
	p.Stats.RunExperience = 777
	p.ApplyPersistentExperience(350)
	// 350 >= 250 (palier niveau 2) -> Level 3 ;
	// Experience = 350 - XPThresholdForLevel(2) = 100 XP dans le niveau 3.
	if p.Stats.Level != 3 || p.Stats.Experience != 100 || p.Stats.TotalExperience != 350 {
		t.Errorf("progression persistée incorrecte : %+v", p.Stats)
	}
	if p.Stats.RunExperience != 777 {
		t.Errorf("RunExperience ne doit pas être modifiée, eu %d", p.Stats.RunExperience)
	}
}

func TestLevelUp(t *testing.T) {
	p := New("player1")
	p.Stats.Health = 50
	p.Stats.Mana = 50
	p.Stats.Sanity = 50

	oldMaxHealth := p.Stats.MaxHealth
	oldMaxMana := p.Stats.MaxMana
	oldMaxSanity := p.Stats.MaxSanity

	p.LevelUp()

	if p.Stats.MaxHealth != oldMaxHealth+10 {
		t.Errorf("Max health should increase by 10, got %d", p.Stats.MaxHealth)
	}
	if p.Stats.MaxMana != oldMaxMana+10 {
		t.Errorf("Max mana should increase by 10, got %d", p.Stats.MaxMana)
	}
	if p.Stats.MaxSanity != oldMaxSanity {
		t.Errorf("Max sanity should stay unchanged, got %d", p.Stats.MaxSanity)
	}
	if p.Stats.Health != 55 || p.Stats.Mana != 55 || p.Stats.Sanity != 55 {
		t.Errorf("restauration +5/+5/+5 attendue, eu %d/%d/%d",
			p.Stats.Health, p.Stats.Mana, p.Stats.Sanity)
	}
}

func TestUnlockAssociation(t *testing.T) {
	p := New("player1")
	
	// Player starts with "identical"
	if !p.CanAssociate("identical") {
		t.Error("Player should start with 'identical' association")
	}
	
	if p.CanAssociate("elemental") {
		t.Error("Player should not start with 'elemental' association")
	}
	
	p.UnlockAssociation("elemental")
	
	if !p.CanAssociate("elemental") {
		t.Error("Player should now have 'elemental' association")
	}
	
	// Duplicate unlock should be safe
	p.UnlockAssociation("elemental")
	
	count := 0
	for _, a := range p.Skills.UnlockedAssociations {
		if a == "elemental" {
			count++
		}
	}
	if count != 1 {
		t.Error("Should not duplicate association types")
	}
}

func TestInventory(t *testing.T) {
	inv := NewInventory(10)
	
	// Add resources
	err := inv.AddResource("wood", 3)
	if err != nil {
		t.Errorf("Failed to add resource: %v", err)
	}
	
	err = inv.AddResource("stone", 2)
	if err != nil {
		t.Errorf("Failed to add resource: %v", err)
	}
	
	if inv.GetResourceCount("wood") != 3 {
		t.Errorf("Expected 3 wood, got %d", inv.GetResourceCount("wood"))
	}
	
	if !inv.HasResource("wood") {
		t.Error("Should have wood resource")
	}
	
	if inv.HasResource("gold") {
		t.Error("Should not have gold resource")
	}
	
	// Remove resources
	err = inv.RemoveResource("wood", 1)
	if err != nil {
		t.Errorf("Failed to remove resource: %v", err)
	}
	
	if inv.GetResourceCount("wood") != 2 {
		t.Errorf("Expected 2 wood, got %d", inv.GetResourceCount("wood"))
	}
	
	// Remove all - should delete entry
	inv.RemoveResource("wood", 2)
	if inv.HasResource("wood") {
		t.Error("Should not have wood after removing all")
	}
	
	// Can't remove more than available
	err = inv.RemoveResource("stone", 10)
	if err == nil {
		t.Error("Should not be able to remove more than available")
	}
}

func TestInventoryFull(t *testing.T) {
	inv := NewInventory(5)
	
	err := inv.AddResource("item1", 5)
	if err != nil {
		t.Errorf("Failed to fill inventory: %v", err)
	}
	
	err = inv.AddResource("item2", 1)
	if err == nil {
		t.Error("Should not be able to add when inventory is full")
	}
}

func TestIsLookingAt(t *testing.T) {
	p := New("player1")
	p.Position = entity.Position{X: 2, Y: 2}

	// Case 1: Anchor Top (regarde vers le bas)
	p.anchor = BorderTop // GetInwardDirection -> DirSouth
	if !p.IsLookingAt(entity.Position{X: 2, Y: 3}) {
		t.Error("Should be looking at target below when anchored top")
	}
	if p.IsLookingAt(entity.Position{X: 2, Y: 1}) {
		t.Error("Should NOT be looking at target above when anchored top")
	}

	// Case 2: Anchor Left (regarde vers la droite)
	p.anchor = BorderLeft // GetInwardDirection -> DirEast
	if !p.IsLookingAt(entity.Position{X: 3, Y: 2}) {
		t.Error("Should be looking at target on the right when anchored left")
	}
	if p.IsLookingAt(entity.Position{X: 1, Y: 2}) {
		t.Error("Should NOT be looking at target on the left when anchored left")
	}

	// Case 3: Anchor Bottom (regarde vers le haut)
	p.anchor = BorderBottom // GetInwardDirection -> DirNorth
	if !p.IsLookingAt(entity.Position{X: 2, Y: 1}) {
		t.Error("Should be looking at target above when anchored bottom")
	}

	// Case 4: Anchor Right (regarde vers la gauche)
	p.anchor = BorderRight // GetInwardDirection -> DirWest
	if !p.IsLookingAt(entity.Position{X: 1, Y: 2}) {
		t.Error("Should be looking at target on the left when anchored right")
	}
}

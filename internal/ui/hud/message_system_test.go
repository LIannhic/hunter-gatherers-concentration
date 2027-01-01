package hud

import (
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain"
)

func TestMessageQueue(t *testing.T) {
	world := domain.NewWorld()
	h := NewHUD(world)

	// 1. Ajouter un message
	h.AddMessage("Test Message", "left")
	if len(h.queueLeft) != 1 {
		t.Errorf("Expected queue size 1, got %d", len(h.queueLeft))
	}

	// 2. Première mise à jour : le message devient actif
	h.Update()
	if h.activeLeft == nil {
		t.Fatal("Message should be active after Update")
	}
	if h.activeLeft.Text != "Test Message" {
		t.Errorf("Expected 'Test Message', got %s", h.activeLeft.Text)
	}

	// 3. Simuler la fin du passage unique : le message disparaît sans répétition.
	h.activeLeft.X = -1000
	h.Update()

	if h.activeLeft != nil {
		t.Error("Message should be finished after a single pass")
	}
}

func TestMessageQueueSeparation(t *testing.T) {
	world := domain.NewWorld()
	h := NewHUD(world)

	h.AddMessage("Left", "left")
	h.AddMessage("Right", "right")

	h.Update()

	if h.activeLeft == nil || h.activeLeft.Text != "Left" {
		t.Error("Left area should have active message 'Left'")
	}
	if h.activeRight == nil || h.activeRight.Text != "Right" {
		t.Error("Right area should have active message 'Right'")
	}
}

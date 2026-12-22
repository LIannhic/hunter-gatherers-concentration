//go:build js

package persistence

import (
	"encoding/json"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/knowledge"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
)

// TestWebKnowledgeRoundTrip valide que la mémoire survit à la sérialisation
// utilisée par LocalStorage (même structure JSON que le dépôt desktop).
func TestWebKnowledgeRoundTrip(t *testing.T) {
	data := persistence.NewSaveData(1)
	data.Knowledge.Force("moonstone", knowledge.StateMastered, 2)
	data.Knowledge.Entries["moonstone"].AnchorCount = 3

	bytes, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	var restored persistence.SaveData
	if err := json.Unmarshal(bytes, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Knowledge == nil || restored.Knowledge.GetState("moonstone") != knowledge.StateMastered {
		t.Fatalf("mémoire perdue lors du round-trip WASM: %+v", restored.Knowledge)
	}
}

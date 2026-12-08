//go:build !js

package persistence

import (
	"fmt"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
)

// WebConfigStore stub for non-WASM builds.
type WebConfigStore struct{}

// NewWebConfigStore retourne nil hors build WASM (le desktop utilise
// JsonConfigStore).
func NewWebConfigStore() *WebConfigStore {
	return nil
}

// Load est indisponible hors WASM.
func (s *WebConfigStore) Load() (*persistence.UserConfig, error) {
	return nil, fmt.Errorf("WebConfigStore is only available in WASM builds")
}

// Save est indisponible hors WASM.
func (s *WebConfigStore) Save(cfg *persistence.UserConfig) error {
	return fmt.Errorf("WebConfigStore is only available in WASM builds")
}

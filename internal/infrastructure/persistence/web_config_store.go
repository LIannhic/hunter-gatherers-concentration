//go:build js

package persistence

import (
	"encoding/json"
	"fmt"
	"syscall/js"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
)

// WebConfigStore implémente persistence.ConfigStore via le LocalStorage du
// navigateur. La clé "hgc_config" est distincte des clés de sauvegarde
// ("hgc_slot_%d") : la config générale n'est jamais confondue avec les slots.
type WebConfigStore struct {
	storage js.Value
}

// NewWebConfigStore crée une nouvelle instance du store de config Web.
func NewWebConfigStore() *WebConfigStore {
	window := js.Global().Get("window")
	if window.IsUndefined() {
		return nil
	}
	storage := window.Get("localStorage")
	return &WebConfigStore{storage: storage}
}

// Load récupère la configuration depuis LocalStorage. Clé absente (premier
// lancement) -> config par défaut sans erreur.
func (s *WebConfigStore) Load() (*persistence.UserConfig, error) {
	if s == nil {
		return &persistence.UserConfig{}, nil
	}
	item := s.storage.Call("getItem", configKey)
	if item.IsNull() || item.IsUndefined() {
		return &persistence.UserConfig{}, nil
	}

	var cfg persistence.UserConfig
	if err := json.Unmarshal([]byte(item.String()), &cfg); err != nil {
		return nil, fmt.Errorf("erreur de désérialisation de la config : %w", err)
	}

	return &cfg, nil
}

// Save enregistre la configuration dans LocalStorage.
func (s *WebConfigStore) Save(cfg *persistence.UserConfig) error {
	if s == nil {
		return fmt.Errorf("WebConfigStore indisponible")
	}
	if cfg == nil {
		return fmt.Errorf("config nulle")
	}

	bytes, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("erreur de sérialisation de la config : %w", err)
	}

	s.storage.Call("setItem", configKey, string(bytes))
	return nil
}

// configKey est la clé LocalStorage dédiée à la config générale du jeu.
const configKey = "hgc_config"

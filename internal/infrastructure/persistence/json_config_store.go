package persistence

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
)

// JsonConfigStore implémente persistence.ConfigStore en stockant la
// configuration GÉNÉRALE du jeu dans un fichier JSON unique.
//
// Ce fichier est volontairement distinct des sauvegardes de partie
// (cf. JsonRepository, dossier ./saves avec slot_1..3.json) : supprimer
// les sauvegardes ne touche pas à la config, et inversement.
type JsonConfigStore struct {
	path string
}

// NewJsonConfigStore crée un store de config pointant sur le fichier donné
// (ex : "./config.json", à côté du dossier "./saves").
func NewJsonConfigStore(path string) *JsonConfigStore {
	return &JsonConfigStore{path: path}
}

// Load lit le fichier de configuration. Si le fichier n'existe pas
// (tout premier lancement), renvoie la config par défaut (false) sans erreur,
// afin que l'appelant n'ait pas à distinguer "absent" de "vide".
func (s *JsonConfigStore) Load() (*persistence.UserConfig, error) {
	bytes, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return &persistence.UserConfig{}, nil
		}
		return nil, fmt.Errorf("impossible de lire la config : %w", err)
	}

	var cfg persistence.UserConfig
	if err := json.Unmarshal(bytes, &cfg); err != nil {
		return nil, fmt.Errorf("erreur de désérialisation de la config : %w", err)
	}

	return &cfg, nil
}

// Save écrit la configuration dans le fichier JSON (création du fichier
// parent si besoin, comme JsonRepository le fait pour ./saves).
func (s *JsonConfigStore) Save(cfg *persistence.UserConfig) error {
	if cfg == nil {
		return fmt.Errorf("config nulle")
	}

	if dir := filepath.Dir(s.path); dir != "" {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			_ = os.MkdirAll(dir, 0755)
		}
	}

	bytes, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("erreur de sérialisation de la config : %w", err)
	}

	return os.WriteFile(s.path, bytes, 0644)
}

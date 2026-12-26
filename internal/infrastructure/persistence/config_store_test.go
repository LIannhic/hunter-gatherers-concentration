package persistence

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
)

// TestJsonConfigStore vérifie le cycle de vie du fichier de configuration
// GÉNÉRALE (./config.json), distinct des sauvegardes de partie.
func TestJsonConfigStore(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "config_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	cfgPath := filepath.Join(tmpDir, "config.json")
	store := NewJsonConfigStore(cfgPath)

	t.Run("Premier lancement sans fichier", func(t *testing.T) {
		cfg, err := store.Load()
		if err != nil {
			t.Errorf("Load sans fichier ne doit pas échouer : %v", err)
		}
		if cfg == nil {
			t.Fatalf("Load sans fichier doit renvoyer la config par défaut, pas nil")
		}
		if cfg.TitleButtonsRevealed {
			t.Error("Premier lancement : TitleButtonsRevealed doit être false")
		}
		if cfg.Language != "" || cfg.TutorialMaxLevel != 0 {
			t.Errorf("Premier lancement : Language=%q TutorialMaxLevel=%d, valeurs nulles attendues", cfg.Language, cfg.TutorialMaxLevel)
		}
	})

	t.Run("Save puis Load round-trip", func(t *testing.T) {
		want := &persistence.UserConfig{
			TitleButtonsRevealed: true,
			Language:             "fr",
			TutorialMaxLevel:     12,
			SelectedSlot:         2,
		}
		if err := store.Save(want); err != nil {
			t.Fatalf("Save a échoué : %v", err)
		}
		cfg, err := store.Load()
		if err != nil {
			t.Fatalf("Load a échoué : %v", err)
		}
		if !cfg.TitleButtonsRevealed {
			t.Error("Round-trip : TitleButtonsRevealed doit être true après rechargement")
		}
		if cfg.Language != want.Language {
			t.Errorf("Round-trip : Language = %q, want %q", cfg.Language, want.Language)
		}
		if cfg.TutorialMaxLevel != want.TutorialMaxLevel {
			t.Errorf("Round-trip : TutorialMaxLevel = %d, want %d", cfg.TutorialMaxLevel, want.TutorialMaxLevel)
		}
		if cfg.SelectedSlot != want.SelectedSlot {
			t.Errorf("Round-trip : SelectedSlot = %d, want %d", cfg.SelectedSlot, want.SelectedSlot)
		}
	})

	t.Run("Config corrompue renvoie une erreur", func(t *testing.T) {
		if err := os.WriteFile(cfgPath, []byte("{pas du json"), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Load(); err == nil {
			t.Error("Load d'un fichier corrompu doit renvoyer une erreur")
		}
		// Restaure une config valide pour la suite
		if err := store.Save(&persistence.UserConfig{}); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("Séparation des sauvegardes", func(t *testing.T) {
		// Sauvegardes de partie : dossier ./saves avec slot_1..3.json
		savesDir := filepath.Join(tmpDir, "saves")
		repo := NewJsonRepository(savesDir)
		if err := repo.Save(1, persistence.NewSaveData(1)); err != nil {
			t.Fatalf("Save slot a échoué : %v", err)
		}

		// La config vit dans SON fichier, hors du dossier de sauvegardes
		if strings.Contains(cfgPath, "saves") {
			t.Errorf("Le fichier de config ne doit pas être dans le dossier de sauvegardes : %s", cfgPath)
		}
		if filepath.Dir(cfgPath) == savesDir {
			t.Error("Le dossier de config doit être distinct du dossier de sauvegardes")
		}

		// Écrire la config ne crée aucun slot, et ne touche pas aux slots
		if err := store.Save(&persistence.UserConfig{TitleButtonsRevealed: true}); err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(savesDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !strings.HasPrefix(e.Name(), "slot_") {
				t.Errorf("Le dossier de sauvegardes ne doit contenir que des slots, trouvé %q", e.Name())
			}
		}
		if !repo.Exists(1) {
			t.Error("L'écriture de la config ne doit pas supprimer les sauvegardes")
		}

		// Supprimer les sauvegardes ne touche pas à la config
		if err := repo.Delete(1); err != nil {
			t.Fatal(err)
		}
		cfg, err := store.Load()
		if err != nil {
			t.Fatalf("La config doit survivre à la suppression des sauvegardes : %v", err)
		}
		if !cfg.TitleButtonsRevealed {
			t.Error("La config doit garder TitleButtonsRevealed=true après suppression des sauvegardes")
		}
	})

	t.Run("Save nil renvoie une erreur", func(t *testing.T) {
		if err := store.Save(nil); err == nil {
			t.Error("Save(nil) doit renvoyer une erreur")
		}
	})
}

package hud

import (
	"strings"
	"testing"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/system"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
)

func TestWelcomeWindowToggleAndClose(t *testing.T) {
	w := system.NewWorld()
	h := NewHUD(w)

	h.ShowWelcome()
	if !h.showWelcome || !h.IsModalOpen() {
		t.Fatal("ShowWelcome doit ouvrir la fenêtre de bienvenue")
	}
	if strings.Contains(i18n.T("welcome.title"), "HGC") == false ||
		!(strings.Contains(i18n.T("welcome.message"), "paires") || strings.Contains(i18n.T("welcome.message"), "pairs")) {
		t.Error("texte de bienvenue attendu dans les locales")
	}

	// Une autre fenêtre modale ferme la bienvenue.
	h.ToggleModal("H")
	if h.showWelcome || !h.showHelp {
		t.Error("H doit fermer la fenêtre de bienvenue")
	}

	// F8 / WELCOME bascule la fenêtre de bienvenue.
	h.CloseAllModals()
	h.ToggleModal("WELCOME")
	if !h.showWelcome {
		t.Error("WELCOME doit ouvrir la fenêtre de bienvenue")
	}
	h.ToggleModal("WELCOME")
	if h.showWelcome || h.IsModalOpen() {
		t.Error("WELCOME doit refermer la fenêtre de bienvenue")
	}

	// Clic hors fenêtre ferme la bienvenue.
	h.ShowWelcome()
	if !h.HandleClick(5, 5) || h.showWelcome {
		t.Error("un clic à l'extérieur doit fermer la fenêtre de bienvenue")
	}
}

func TestHelpSectionsMatchActualShortcuts(t *testing.T) {
	w := system.NewWorld()
	h := NewHUD(w)

	sections := h.buildHelpSections()
	var entries []helpKeyEntry
	for _, sec := range sections {
		entries = append(entries, sec.entries...)
	}
	if len(sections[0].entries) == 0 || sections[0].entries[0].key != i18n.T("help.key_left_click") {
		t.Error("le clic gauche doit être en haut de la liste d'aide")
	}
	for _, e := range entries {
		if e.key == i18n.T("help.key_spawn_all") || strings.Contains(e.desc, "Shift+S") {
			t.Errorf("raccourci supprimé encore listé : %q / %q", e.key, e.desc)
		}
		if e.key == "\\" || strings.Contains(e.key, "backslash") {
			t.Errorf("la touche \\ ne doit plus apparaître dans l'aide : %+v", e)
		}
		if e.key == i18n.T("help.key_reset_rot") && e.isCheat {
			t.Error("R ne déclenche pas le flag de triche")
		}
		if e.key == i18n.T("help.key_welcome") && (e.isCheat || e.desc != i18n.T("help.desc_welcome")) {
			t.Errorf("entrée F8 attendue pour le message de bienvenue : %+v", e)
		}
	}
}

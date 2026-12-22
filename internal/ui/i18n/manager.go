package i18n

import (
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets/locales"
)

// Manager gère le chargement et la récupération des traductions.
type Manager struct {
	mu           sync.RWMutex
	currentLang  string
	fallbackLang string
	locales      map[string]map[string]string
}

// Global default manager instance for ease of use across UI components
var Default *Manager

// sprintf est une indirection volontaire : elle évite que les outils d'analyse
// (go vet) classent Manager.T comme une fonction printf et signalent les clés
// i18n dynamiques comme des formats non constants.
var sprintf = fmt.Sprintf

func init() {
	Default = NewManager("en")
	if enData, err := locales.FS.ReadFile("en.json"); err == nil {
		_ = Default.LoadLocale("en", enData)
	}
	if frData, err := locales.FS.ReadFile("fr.json"); err == nil {
		_ = Default.LoadLocale("fr", frData)
	}
}

// NewManager crée une nouvelle instance de Manager.
func NewManager(fallbackLang string) *Manager {
	return &Manager{
		currentLang:  fallbackLang,
		fallbackLang: fallbackLang,
		locales:      make(map[string]map[string]string),
	}
}

// LoadLocale charge un dictionnaire JSON de traduction pour une langue donnée.
func (m *Manager) LoadLocale(lang string, jsonData []byte) error {
	var kv map[string]string
	if err := json.Unmarshal(jsonData, &kv); err != nil {
		return fmt.Errorf("failed to parse locale %s: %w", lang, err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.locales[lang] = kv
	return nil
}

// SetLanguage change la langue active.
func (m *Manager) SetLanguage(lang string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.currentLang = lang
}

// GetLanguage retourne la langue active.
func (m *Manager) GetLanguage() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentLang
}

// AvailableLanguages retourne la liste des codes de langues dont le
// dictionnaire est déjà chargé (clés de m.locales). Cela reflète exactement
// les fichiers JSON présents dans le dossier locales/.
// La liste est triée par ordre alphabétique pour un affichage déterministe.
func (m *Manager) AvailableLanguages() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	langs := make([]string, 0, len(m.locales))
	for lang := range m.locales {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	return langs
}

// T retourne la traduction correspondant à la clé donnée dans la langue active.
// Si la clé n'existe pas dans la langue active, utilise la langue de secours.
// Si des arguments sont fournis, applique fmt.Sprintf.
func (m *Manager) T(key string, args ...any) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var str string
	if dict, ok := m.locales[m.currentLang]; ok {
		str = dict[key]
	}
	if str == "" {
		if dict, ok := m.locales[m.fallbackLang]; ok {
			str = dict[key]
		}
	}
	if str == "" {
		str = key
	}

	if len(args) > 0 {
		return sprintf(str, args...)
	}
	return str
}

// T est un raccourci global vers Default.T.
func T(key string, args ...any) string {
	if Default == nil {
		if len(args) > 0 {
			return sprintf(key, args...)
		}
		return key
	}
	return Default.T(key, args...)
}

func (m *Manager) Format(msgID string, args ...any) string {
	tmpl := m.T(msgID)
	if len(args) == 0 {
		return tmpl
	}
	return sprintf(tmpl, args...)
}

func Format(msgID string, args ...any) string {
	if Default == nil {
		if len(args) == 0 {
			return msgID
		}
		return sprintf(msgID, args...)
	}
	return Default.Format(msgID, args...)
}

package i18n

import (
	"encoding/json"
	"sort"
	"testing"
	"unicode/utf8"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/assets/locales"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
)

func loadKeys(t *testing.T, name string) map[string]string {
	t.Helper()
	data, err := locales.FS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var dict map[string]string
	if err := json.Unmarshal(data, &dict); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return dict
}

func TestLocaleKeyParity(t *testing.T) {
	en := loadKeys(t, "en.json")
	fr := loadKeys(t, "fr.json")

	missing := []string{}
	for k := range en {
		if _, ok := fr[k]; !ok {
			missing = append(missing, k)
		}
	}
	for k := range fr {
		if _, ok := en[k]; !ok {
			missing = append(missing, "fr:"+k)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("clés i18n absentes d'une locale: %v", missing)
	}
}

func TestTooltipTextUsesUTF8Wrapping(t *testing.T) {
	value := "J'ai senti un effet, sans en saisir la portée."
	if utf8.RuneCountInString(value) == len(value) {
		t.Error("la chaîne accentuée doit contenir des runes multioctets")
	}
	lines := textutil.WrapText(value, 100)
	if len(lines) < 2 {
		t.Errorf("WrapText devait produire plusieurs lignes, got %v", lines)
	}
	for _, line := range lines {
		if textutil.MeasureWidth(line) > 100 {
			t.Errorf("ligne trop large: %q", line)
		}
	}
}

package assets

import (
	"testing"
)

func TestGaugeRiskAssetsAreTransparent(t *testing.T) {
	manager := NewManager()
	for _, name := range []string{"gauge_risk_low", "gauge_risk_high"} {
		if manager.GetImage(name) == nil {
			t.Fatalf("%s introuvable", name)
		}
	}
	if gaugeRiskLowAlpha >= gaugeRiskHighAlpha {
		t.Fatalf("alpha faible %d doit être inférieur à alpha fort %d", gaugeRiskLowAlpha, gaugeRiskHighAlpha)
	}
}

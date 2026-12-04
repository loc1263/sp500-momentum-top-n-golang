// Pruebas de la detección de resumen financiero y de Ensure cuando todo viene del caché (sin tocar la red).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package company

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"topwx/internal/db"
	"topwx/internal/repo"
)

func TestHasFinancialsNeedsAtLeastOneSummaryField(t *testing.T) {
	if hasFinancials(map[string]any{"sector": "Tech"}) {
		t.Error("sin resumen financiero no debe contar")
	}
	for _, k := range []string{"totalRevenue", "operatingCashflow", "ebitda", "profitMargins", "totalDebt"} {
		if !hasFinancials(map[string]any{k: 1.0}) {
			t.Errorf("%s debe bastar", k)
		}
	}
}

func TestEnsureReturnsCachedSnapshotsWithoutDownloading(t *testing.T) {
	d, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	js, _ := json.Marshal(stored{V: version, Info: map[string]any{"sector": "Tech"}})
	if err := repo.SaveFundamentals(d, map[string]string{"AAPL": string(js)}, db.Today()); err != nil {
		t.Fatal(err)
	}
	got, err := Ensure(context.Background(), d, nil, []string{"AAPL"}, true, 7, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["AAPL"].Info["sector"] != "Tech" {
		t.Errorf("snapshot desde el caché: %v", got)
	}
	if got, err := Ensure(context.Background(), d, nil, nil, true, 7, 2); err != nil || len(got) != 0 {
		t.Errorf("sin tickers: %v %v", got, err)
	}
}

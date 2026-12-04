// Pruebas del repositorio de ETFs: último reporte y categorías.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package repo

import (
	"encoding/json"
	"testing"
)

func TestLatestEtfqIsNilWhenEmptyAndKeepsOnlyTheLastReport(t *testing.T) {
	d := openTemp(t)
	if got, err := LatestEtfq(d); err != nil || got != nil {
		t.Fatalf("sin reportes: %v %v", got, err)
	}
	must(t, SaveLatestEtfq(d, "2026-12-01 10:00:00", "2026-11-30", json.RawMessage(`{"v":1}`)))
	must(t, SaveLatestEtfq(d, "2026-12-02 10:00:00", "2026-12-01", json.RawMessage(`{"v":2}`)))
	got, err := LatestEtfq(d)
	if err != nil || string(got) != `{"v":2}` {
		t.Errorf("último reporte: %s %v", got, err)
	}
	var n int
	if err := d.QueryRow("SELECT COUNT(*) FROM etfq_runs").Scan(&n); err != nil || n != 1 {
		t.Errorf("solo debe quedar el último: %d filas (%v)", n, err)
	}
}

func TestEtfqCategoriesUpsert(t *testing.T) {
	d := openTemp(t)
	must(t, SaveEtfqCategories(d, map[string]string{"AAA": "Large Blend", "BBB": "Bonds"}))
	must(t, SaveEtfqCategories(d, map[string]string{"AAA": "Large Growth"}))
	got, err := EtfqCategories(d)
	if err != nil || len(got) != 2 {
		t.Fatalf("categorías: %v %v", got, err)
	}
	if got["AAA"][0] != "Large Growth" || got["BBB"][0] != "Bonds" || got["AAA"][1] == "" {
		t.Errorf("valores: %v", got)
	}
}

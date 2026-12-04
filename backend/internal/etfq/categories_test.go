// Pruebas de la resolución de categorías de ETFs cuando todo viene de la base (sin consultar a Yahoo).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package etfq

import (
	"path/filepath"
	"testing"

	"topwx/internal/db"
	"topwx/internal/repo"
)

func TestResolveCategoriesUsesFreshSavedValuesAndSkipsEmptyOnes(t *testing.T) {
	d, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := repo.SaveEtfqCategories(d, map[string]string{"AAA": "Large Blend", "BBB": ""}); err != nil {
		t.Fatal(err)
	}
	got, err := resolveCategories(t.Context(), d, nil, []string{"AAA", "BBB"}, 30, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["AAA"] != "Large Blend" {
		t.Errorf("categorías: %v", got)
	}
}

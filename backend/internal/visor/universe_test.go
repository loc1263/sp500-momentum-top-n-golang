// Pruebas de las series del Visor y del universo de acciones veteranas con un Info simulado y el caché de años de fundación.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package visor

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/loc1263/gohoo"
)

func TestSeriesOfSkipsInvalidAdjustedCloses(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	s := SeriesOf([]gohoo.Bar{
		{Time: day(2), AdjClose: 10},
		{Time: day(3), AdjClose: math.NaN()},
		{Time: day(4), AdjClose: 0},
		{Time: day(5), AdjClose: 12},
	})
	if !slices.Equal(s.Dates, []string{"2026-01-02", "2026-01-05"}) || !slices.Equal(s.Close, []float64{10, 12}) {
		t.Errorf("serie: %+v", s)
	}
}

func TestStaticOfFallsBackFromLongNameToShortNameToSymbol(t *testing.T) {
	if got := StaticOf("AAA", "Largo", "Corto", 0, nil); got.Name != "Largo" {
		t.Errorf("nombre largo: %q", got.Name)
	}
	if got := StaticOf("AAA", "", "Corto", 0, nil); got.Name != "Corto" {
		t.Errorf("nombre corto: %q", got.Name)
	}
	got := StaticOf("AAA", "", "", 5e9, map[string]any{"netAssets": 2e9, "netExpenseRatio": 0.0})
	if got.Name != "AAA" || got.MarketCap == nil || *got.MarketCap != 5e9 || got.AUM == nil || got.ExpenseRatio == nil {
		t.Errorf("campos: %+v", got)
	}
	got = StaticOf("AAA", "", "", 0, map[string]any{"netAssets": -1.0, "netExpenseRatio": -0.1})
	if got.MarketCap != nil || got.AUM != nil || got.ExpenseRatio != nil {
		t.Errorf("valores no válidos se descartan: %+v", got)
	}
}

func TestVeteranUniverseReadsFoundedYearsOnceAndCachesThem(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "sub", "founded.json")
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	statics := map[string]Static{"OLD": {}, "NEW": {}, "FAIL": {}, "WFC-PC": {}}
	order := []string{"OLD", "NEW", "FAIL", "WFC-PC"}
	calls := map[string]int{}
	info := func(_ context.Context, ticker string) (map[string]any, error) {
		calls[ticker]++
		switch ticker {
		case "OLD":
			return map[string]any{"longBusinessSummary": "The company was founded in 1886 in Atlanta."}, nil
		case "NEW":
			return map[string]any{"longBusinessSummary": "A startup founded in 2015."}, nil
		case "WFC-PC":
			return map[string]any{"longBusinessSummary": "Founded in 1852."}, nil
		}
		return nil, errors.New("sin respuesta")
	}

	kept, out, err := VeteranUniverse(t.Context(), statics, order, info, 50, 2, cache, now)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(out, []string{"OLD"}) || kept["OLD"].Founded != 1886 {
		t.Errorf("veteranas: %v %+v", out, kept)
	}
	if _, err := os.Stat(cache); err != nil {
		t.Fatalf("el caché debía guardarse: %v", err)
	}

	calls = map[string]int{}
	statics = map[string]Static{"OLD": {}, "NEW": {}, "FAIL": {}, "WFC-PC": {}}
	if _, _, err := VeteranUniverse(t.Context(), statics, order, info, 50, 2, cache, now); err != nil {
		t.Fatal(err)
	}
	if calls["OLD"] != 0 || calls["NEW"] != 0 || calls["FAIL"] != 1 {
		t.Errorf("solo debe reintentar la que falló: %v", calls)
	}
}

func TestLoadFoundedCacheRebuildsACorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "founded.json")
	if got := loadFoundedCache(path); len(got) != 0 {
		t.Errorf("sin archivo: %v", got)
	}
	if err := os.WriteFile(path, []byte("{no es json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadFoundedCache(path); len(got) != 0 {
		t.Errorf("archivo corrupto se rehace vacío: %v", got)
	}
	if err := saveFoundedCache(path, map[string]int{"AAA": 1900}); err != nil {
		t.Fatal(err)
	}
	if got := loadFoundedCache(path); got["AAA"] != 1900 {
		t.Errorf("ida y vuelta: %v", got)
	}
}

// Pruebas de la caché de historial del Visor: extensión con días nuevos, detección de cambios en el pasado y ida y vuelta a disco.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package visor

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/loc1263/gohoo"
)

func bars(s Series) []gohoo.Bar {
	var out []gohoo.Bar
	for i, d := range s.Dates {
		t, _ := time.Parse(time.DateOnly, d)
		out = append(out, gohoo.Bar{Time: t, AdjClose: s.Close[i]})
	}
	return out
}

func cached(s Series) cachedChart { return cachedChart{Dates: s.Dates, Close: s.Close} }

var keepAll = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func TestExtendAddsNewDays(t *testing.T) {
	old := series("2026-11-02", 10, 11, 12, 13, 14)
	// La respuesta repite los últimos días y suma dos nuevos; el último guardado cambió porque era una rueda abierta.
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 12, 13, 14.5, 15, 16))}
	got, ok := extend(cached(old), res, keepAll)
	if !ok {
		t.Fatal("el pasado no cambió: debía extender")
	}
	want := series("2026-11-02", 10, 11, 12, 13, 14.5, 15, 16)
	if len(got.Close) != len(want.Close) {
		t.Fatalf("largo %d, quiero %d (%v)", len(got.Close), len(want.Close), got.Dates)
	}
	for i := range want.Close {
		if got.Dates[i] != want.Dates[i] || got.Close[i] != want.Close[i] {
			t.Errorf("posición %d: %s %v, quiero %s %v", i, got.Dates[i], got.Close[i], want.Dates[i], want.Close[i])
		}
	}
}

func TestExtendDetectsRewrittenPast(t *testing.T) {
	old := series("2026-11-02", 100, 101, 102, 103, 104)
	// Un dividendo desplaza 1% todo el pasado ajustado.
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 102*0.99, 103*0.99, 104*0.99, 105))}
	if _, ok := extend(cached(old), res, keepAll); ok {
		t.Error("el pasado cambió: debía pedir el historial completo")
	}
}

func TestExtendDetectsSplit(t *testing.T) {
	old := series("2026-11-02", 100, 101, 102, 103, 104)
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 102, 103, 104, 105)), Splits: map[string]float64{"2026-11-06": 2}}
	if _, ok := extend(cached(old), res, keepAll); ok {
		t.Error("hubo un split: debía pedir el historial completo")
	}
}

func TestExtendNeedsOverlap(t *testing.T) {
	old := series("2026-11-02", 10, 11, 12)
	// Solo hay barras desde la última fecha guardada: no hay nada anterior con qué comparar.
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 12, 13))}
	if _, ok := extend(cached(old), res, keepAll); ok {
		t.Error("sin solape comprobable debía pedir el historial completo")
	}
	if _, ok := extend(cached(old), &gohoo.ChartResult{}, keepAll); ok {
		t.Error("respuesta vacía: debía pedir el historial completo")
	}
}

func TestExtendMergesDividendsAndTrims(t *testing.T) {
	old := cached(series("2026-11-02", 10, 11, 12, 13, 14))
	old.Divs = map[string]float64{"2020-01-01": 1, "2026-11-03": 0.5}
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 12, 13, 14, 15)), Dividends: map[string]float64{"2026-11-09": 0.6}}
	got, ok := extend(old, res, time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC))
	if !ok {
		t.Fatal("debía extender")
	}
	if got.Dates[0] != "2026-11-04" {
		t.Errorf("primera fecha %s, quiero 2026-11-04 (lo anterior se recorta)", got.Dates[0])
	}
	if len(got.Divs) != 1 || got.Divs["2026-11-09"] != 0.6 {
		t.Errorf("dividendos %v, quiero solo el de 2026-11-09", got.Divs)
	}
}

func TestChartRoundTrip(t *testing.T) {
	path := chartPath(t.TempDir(), "BRK-B")
	want := cached(series("2026-11-02", 10, 11.5, 12))
	want.Divs = map[string]float64{"2026-11-03": 0.25}
	if err := saveChart(path, want); err != nil {
		t.Fatal(err)
	}
	got, ok := loadChart(path)
	if !ok || len(got.Dates) != 3 || got.Close[1] != 11.5 || got.Divs["2026-11-03"] != 0.25 {
		t.Errorf("leído %+v, quiero %+v", got, want)
	}
	if _, ok := loadChart(filepath.Join(t.TempDir(), "no-existe.json.gz")); ok {
		t.Error("un archivo inexistente no es una caché válida")
	}
}

func TestChartPathSanitizesTicker(t *testing.T) {
	if got := filepath.Base(chartPath("d", "^GSPC")); got != "_GSPC.json.gz" {
		t.Errorf("nombre %s", got)
	}
}

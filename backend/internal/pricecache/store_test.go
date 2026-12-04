// Pruebas de la caché de precios: extensión con días nuevos, detección de cambios en el pasado y ida y vuelta a disco.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package pricecache

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/loc1263/gohoo"
)

var (
	keepAll = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	today   = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
)

// series arma una serie de días hábiles desde start; el cierre sin ajustar es el doble del ajustado.
func series(start string, values ...float64) Chart {
	d, _ := time.Parse(time.DateOnly, start)
	var c Chart
	for _, v := range values {
		for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			d = d.AddDate(0, 0, 1)
		}
		c.Dates = append(c.Dates, d.Format(time.DateOnly))
		c.Close = append(c.Close, v*2)
		c.Adj = append(c.Adj, v)
		d = d.AddDate(0, 0, 1)
	}
	return c
}

func bars(c Chart) []gohoo.Bar {
	var out []gohoo.Bar
	for i, d := range c.Dates {
		t, _ := time.Parse(time.DateOnly, d)
		out = append(out, gohoo.Bar{Time: t, Close: c.Close[i], AdjClose: c.Adj[i]})
	}
	return out
}

func TestExtendAddsNewDays(t *testing.T) {
	old := series("2026-11-02", 10, 11, 12, 13, 14)
	// La respuesta repite los últimos días y suma dos nuevos; el último guardado cambió porque era una rueda abierta.
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 12, 13, 14.5, 15, 16))}
	got, ok := extend(old, res, keepAll, today)
	if !ok {
		t.Fatal("el pasado no cambió: debía extender")
	}
	want := series("2026-11-02", 10, 11, 12, 13, 14.5, 15, 16)
	if len(got.Adj) != len(want.Adj) {
		t.Fatalf("largo %d, quiero %d (%v)", len(got.Adj), len(want.Adj), got.Dates)
	}
	for i := range want.Adj {
		if got.Dates[i] != want.Dates[i] || got.Adj[i] != want.Adj[i] || got.Close[i] != want.Close[i] {
			t.Errorf("posición %d: %s %v/%v, quiero %s %v/%v", i, got.Dates[i], got.Close[i], got.Adj[i], want.Dates[i], want.Close[i], want.Adj[i])
		}
	}
}

func TestExtendDetectsRewrittenPast(t *testing.T) {
	old := series("2026-11-02", 100, 101, 102, 103, 104)
	// Un dividendo desplaza 1% todo el pasado ajustado.
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 102*0.99, 103*0.99, 104*0.99, 105))}
	if _, ok := extend(old, res, keepAll, today); ok {
		t.Error("el pasado cambió: debía pedir el historial completo")
	}
}

func TestExtendDetectsSplit(t *testing.T) {
	old := series("2026-11-02", 100, 101, 102, 103, 104)
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 102, 103, 104, 105)), Splits: map[string]float64{"2026-11-06": 2}}
	if _, ok := extend(old, res, keepAll, today); ok {
		t.Error("hubo un split: debía pedir el historial completo")
	}
}

func TestExtendNeedsOverlap(t *testing.T) {
	old := series("2026-11-02", 10, 11, 12)
	// Solo hay barras desde la última fecha guardada: no hay nada anterior con qué comparar.
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 12, 13))}
	if _, ok := extend(old, res, keepAll, today); ok {
		t.Error("sin solape comprobable debía pedir el historial completo")
	}
	if _, ok := extend(old, &gohoo.ChartResult{}, keepAll, today); ok {
		t.Error("respuesta vacía: debía pedir el historial completo")
	}
}

func TestExtendMergesDividendsAndTrims(t *testing.T) {
	old := series("2026-11-02", 10, 11, 12, 13, 14)
	old.Divs = map[string]float64{"2020-01-01": 1, "2026-11-03": 0.5}
	old.Splits = map[string]float64{"2020-02-01": 2}
	res := &gohoo.ChartResult{Bars: bars(series("2026-11-04", 12, 13, 14, 15)), Dividends: map[string]float64{"2026-11-09": 0.6}}
	got, ok := extend(old, res, time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC), today)
	if !ok {
		t.Fatal("debía extender")
	}
	if got.Dates[0] != "2026-11-04" {
		t.Errorf("primera fecha %s, quiero 2026-11-04 (lo anterior se recorta)", got.Dates[0])
	}
	if len(got.Divs) != 1 || got.Divs["2026-11-09"] != 0.6 {
		t.Errorf("dividendos %v, quiero solo el de 2026-11-09", got.Divs)
	}
	if len(got.Splits) != 0 {
		t.Errorf("splits %v, el anterior a la ventana se recorta", got.Splits)
	}
}

func TestChartOfSkipsIncompleteBars(t *testing.T) {
	nan := func() float64 { var z float64; return z / z }()
	res := &gohoo.ChartResult{Bars: []gohoo.Bar{
		{Time: today, Close: 10, AdjClose: 9},
		{Time: today.AddDate(0, 0, 1), Close: nan, AdjClose: 9},
		{Time: today.AddDate(0, 0, 2), Close: 10, AdjClose: nan},
	}}
	c := chartOf(res, keepAll, today)
	if len(c.Dates) != 1 || c.Close[0] != 10 || c.Adj[0] != 9 {
		t.Errorf("barras %+v, quiero solo la primera", c)
	}
}

func TestChartRoundTrip(t *testing.T) {
	path := chartPath(t.TempDir(), "BRK-B")
	want := series("2026-11-02", 10, 11.5, 12)
	want.Divs = map[string]float64{"2026-11-03": 0.25}
	want.From = "2015-12-04"
	if err := saveChart(path, want); err != nil {
		t.Fatal(err)
	}
	got, ok := loadChart(path)
	if !ok || len(got.Dates) != 3 || got.Adj[1] != 11.5 || got.Close[1] != 23 || got.Divs["2026-11-03"] != 0.25 || got.From != want.From {
		t.Errorf("leído %+v, quiero %+v", got, want)
	}
	if _, ok := loadChart(filepath.Join(t.TempDir(), "no-existe.json.gz")); ok {
		t.Error("un archivo inexistente no es una caché válida")
	}
}

func TestLoadChartRejectsOversizedPayload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.json.gz")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := gzip.NewWriter(f)
	zw.Write([]byte(`{"dates":["`))
	zw.Write(bytes.Repeat([]byte("a"), maxChartBytes+1))
	zw.Write([]byte(`"]}`))
	zw.Close()
	f.Close()
	if _, ok := loadChart(path); ok {
		t.Error("un archivo que se descomprime por encima del tope no es una caché válida")
	}
}

func TestChartPathSanitizesTicker(t *testing.T) {
	if got := filepath.Base(chartPath("d", "^GSPC")); got != "_GSPC.json.gz" {
		t.Errorf("nombre %s", got)
	}
}

func TestSinceCutsWindow(t *testing.T) {
	c := series("2026-11-02", 10, 11, 12, 13)
	got := c.since("2026-11-04")
	if got.Dates[0] != "2026-11-04" || len(got.Adj) != 2 || len(got.Close) != 2 {
		t.Errorf("recorte %v", got.Dates)
	}
}

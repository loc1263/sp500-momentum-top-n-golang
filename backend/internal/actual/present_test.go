// Pruebas de la salida por consola del Top actual: filas del top, suplentes y peso igual.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package actual

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/loc1263/gologx"
	"topwx/internal/repo"
	"topwx/internal/testutil"
)

func TestPresentPrintsTopAlternatesAndEqualWeight(t *testing.T) {
	var buf bytes.Buffer
	gologx.Out = &buf
	t.Cleanup(func() { gologx.Out = os.Stdout })

	window := testutil.MakePrices("2026-06-01", "2026-12-03", 3)
	cap := 3e12
	r := &Result{
		Months: 6, TopN: 2, MinCapB: 10,
		AsOf:       window.Dates[window.Rows()-1],
		Window:     window,
		Picks:      []repo.Pick{{Rank: 1, Ticker: "AAA", ReturnLookback: 0.25, Price: 1234.5, MarketCap: &cap}, {Rank: 2, Ticker: "BBB", ReturnLookback: -0.1, Price: 20}},
		Alternates: []repo.Pick{{Rank: 3, Ticker: "CCC", ReturnLookback: 0.05, Price: 5}},
	}
	Present(r, []string{"nota de prueba"})
	out := buf.String()
	for _, want := range []string{"TOP 2 S&P 500", "últimos 6 meses", "AAA", "+25.0%", "3,000", "1,234.50", "50.0%", "BBB", "-10.0%", "n/d", "Suplentes", "CCC", "nota de prueba"} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q en:\n%s", want, out)
		}
	}
}

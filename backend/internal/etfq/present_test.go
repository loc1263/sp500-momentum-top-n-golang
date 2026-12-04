// Pruebas de la salida por consola de ETFs por gestora: formato de cifras y tabla del Top.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package etfq

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/loc1263/gologx"
)

func TestTrimAndOptional(t *testing.T) {
	if got := trim(70); got != "70" {
		t.Errorf("trim(70) = %q", got)
	}
	if got := trim(0.25); got != "0.25" {
		t.Errorf("trim(0.25) = %q", got)
	}
	if got := optional(nil, "%.2f%%", 1); got != "n/d" {
		t.Errorf("sin dato: %q", got)
	}
	v := 0.0003
	if got := optional(&v, "%.2f%%", 1000); got != "0.30%" {
		t.Errorf("con escala: %q", got)
	}
}

func TestErrOrEmptyFallsBackToAMessage(t *testing.T) {
	boom := errors.New("boom")
	if got := errOrEmpty(boom); got != any(boom) {
		t.Errorf("con error: %v", got)
	}
	if got, ok := errOrEmpty(nil).(string); !ok || !strings.Contains(got, "no devolvió") {
		t.Errorf("sin error: %v", got)
	}
}

func TestPresentPrintsHeaderTopTableAndExcludedCount(t *testing.T) {
	var buf bytes.Buffer
	gologx.Out = &buf
	t.Cleanup(func() { gologx.Out = os.Stdout })

	r1, r2 := 1, 2
	final, mom, qual, ter, aum := 90.0, 80.0, 70.0, 0.03, 2.5e9
	p := Payload{
		AsOf:      "2026-12-03",
		Settings:  Settings{MaxTER: 0.5, MinAumMillions: 500, QualityWeight: 0.3},
		Issuers:   []Issuer{{Name: "iShares", Funds: 10}, {Name: "Vanguard", Funds: 4}},
		NotRanked: 2,
		Rows: []Row{
			{Rank: &r1, Ticker: "AAA", Issuer: "iShares", Category: "Large Blend", Final: &final, Momentum: &mom, Quality: &qual, TER: &ter, AUM: &aum},
			{Rank: &r2, Ticker: "BBB", Issuer: "Vanguard", Category: "Bonds", Final: &final, Momentum: &mom, Quality: &qual},
			{Ticker: "CCC", Excluded: []string{"ter"}},
		},
	}
	present(p, 3)
	out := buf.String()
	for _, want := range []string{
		"ETFS POR GESTORA - momentum y calidad (3 rankeados)",
		"Datos al cierre del 2026-12-03",
		"ETFs listados: iShares 10 | Vanguard 4",
		"70% momentum + 30% calidad",
		"Top 3:",
		"AAA",
		"0.03%",
		"2.5 B",
		"n/d",
		"Fuera del ranking final por el filtro de TER o AUM: 1. Sin historia suficiente, con huecos o de tipo efectivo: 2.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q en:\n%s", want, out)
		}
	}
	if strings.Contains(out, "CCC") {
		t.Error("un ETF sin ranking no debe salir en la tabla del Top")
	}
}

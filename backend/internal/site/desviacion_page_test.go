// Pruebas de la página de desviación estándar: copia de los JSON a public y selector de universos.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesviacionCopiaLosUniversosQueExisten(t *testing.T) {
	src, out := t.TempDir(), t.TempDir()
	for rel, body := range map[string]string{"etf/index.json": `{"id":"etf"}`, "etf/series/SPY.json": `{"a":1}`} {
		path := filepath.Join(src, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Build(Inputs{DesviacionDir: src}, out); err != nil {
		t.Fatal(err)
	}
	if got := pub(t, out, "desviacion/etf/series/SPY.json"); got != `{"a":1}` {
		t.Errorf("serie copiada = %q", got)
	}
	if _, err := os.Stat(filepath.Join(out, "public", "desviacion", "sp500")); err == nil {
		t.Error("no debía existir el universo sp500")
	}
	wantAll(t, "desviacion", page(t, out, "desviacion"), `"Page":"desviacion"`, `"ID":"etf","Label":"ETF","Selected":true`, `"Href":"desviacion.html","Active":true`)
}

func TestDesviacionSinDatosAvisaQueComando(t *testing.T) {
	out := t.TempDir()
	if _, err := Build(Inputs{DesviacionDir: filepath.Join(t.TempDir(), "no-existe")}, out); err != nil {
		t.Fatal(err)
	}
	if got := page(t, out, "desviacion"); !strings.Contains(got, "topwx desviacion") {
		t.Errorf("sin aviso del comando: %s", got)
	}
}

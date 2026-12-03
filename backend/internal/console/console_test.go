// Pruebas de la salida por consola: alineación de tablas, ajuste de ancho, banner y color de celdas.
//
// Fecha: 2026-11-19

package console

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	Out = &buf
	t.Cleanup(func() { Out = os.Stdout })
	return &buf
}

func TestTableAlignsColumnsAndRightAlignsFromTheGivenOne(t *testing.T) {
	buf := capture(t)
	Table([]string{"Ticker", "Retorno"}, [][]string{{"AAPL", "+12.3%"}, {"MSFT", "-4.0%"}, {"BRK-B", "+100.0%"}}, 1)
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	want := []string{
		"Ticker | Retorno",
		"-------+--------",
		"AAPL   |  +12.3%",
		"MSFT   |   -4.0%",
		"BRK-B  | +100.0%",
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("línea %d: %q, quiero %q", i, lines[i], w)
		}
	}
}

func TestTableShrinksWideColumnsToTheMaximumWidth(t *testing.T) {
	buf := capture(t)
	long := strings.Repeat("x", 200)
	Table([]string{"A", "B"}, [][]string{{"1", long}}, 1)
	for _, l := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		if utf8.RuneCountInString(l) > 130 {
			t.Fatalf("línea de %d caracteres", utf8.RuneCountInString(l))
		}
	}
	if !strings.Contains(buf.String(), "…") {
		t.Fatal("el texto recortado debe terminar en «…»")
	}
}

func TestBannerAndLineWrapLongText(t *testing.T) {
	buf := capture(t)
	Banner("TÍTULO", 10)
	Line(strings.Repeat("palabra ", 40))
	out := buf.String()
	if !strings.Contains(out, "==========\nTÍTULO\n==========") {
		t.Fatalf("marco: %q", out)
	}
	for _, l := range strings.Split(out, "\n") {
		if utf8.RuneCountInString(l) > 130 {
			t.Fatalf("línea sin partir: %d caracteres", utf8.RuneCountInString(l))
		}
	}
}

func TestPaintCellColorsGainsAndLossesOnly(t *testing.T) {
	if got := paintCell("+1.0%", " +1.0%"); !strings.Contains(got, "\033[32m") {
		t.Errorf("ganancia sin verde: %q", got)
	}
	if got := paintCell("-1.0%", " -1.0%"); !strings.Contains(got, "\033[31m") {
		t.Errorf("pérdida sin rojo: %q", got)
	}
	for _, plain := range []string{"+0.0%", "n/d", "AAPL", "12.5%"} {
		if got := paintCell(plain, plain); got != plain {
			t.Errorf("%q no debía pintarse: %q", plain, got)
		}
	}
}

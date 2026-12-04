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

	"topwx/internal/ui"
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
		"Ticker │ Retorno",
		"────────────────",
		"AAPL   │  +12.3%",
		"MSFT   │   -4.0%",
		"BRK-B  │ +100.0%",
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

func TestCellToneColorsGainsAndLossesOnly(t *testing.T) {
	if got := cellTone("+1.0%"); got != ui.Green {
		t.Errorf("ganancia: %v", got)
	}
	if got := cellTone("-1.0%"); got != ui.Red {
		t.Errorf("pérdida: %v", got)
	}
	for _, plain := range []string{"+0.0%", "n/d", "AAPL", "12.5%"} {
		if got := cellTone(plain); got != ui.Plain {
			t.Errorf("%q no debía pintarse: %v", plain, got)
		}
	}
}

func TestEtapaShowsTableAndNotes(t *testing.T) {
	buf := capture(t)
	long := "nota larga: " + strings.Repeat("palabra ", 30)
	Etapa("Panel · precios: 3 procesados", []string{"620.528 filas → a.csv", "71 splits → b.csv", "nota sin flecha", long})
	lines := strings.Split(strings.TrimRight(strings.TrimLeft(buf.String(), "\n"), "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	want := []string{
		strings.Repeat("=", bannerWidth),
		"Panel · precios: 3 procesados",
		strings.Repeat("=", bannerWidth),
		"",
		"Cantidad │ Concepto │ Archivo",
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("línea %d = %q, quiero %q", i, lines[i], w)
		}
	}
	text := strings.Join(lines, "\n")
	for _, w := range []string{" 620.528 │ filas    │ a.csv", "      71 │ splits   │ b.csv", "\n  · nota sin flecha\n  · nota larga"} {
		if !strings.Contains(text, w) {
			t.Errorf("falta %q en:\n%s", w, text)
		}
	}
	at := strings.Index(text, "  · nota larga")
	cont := strings.Split(text[at:], "\n")[1:]
	if len(cont) == 0 {
		t.Fatalf("la nota larga debía partirse: %q", lines)
	}
	for _, l := range cont {
		if !strings.HasPrefix(l, "    ") || strings.HasPrefix(l, "     ") {
			t.Errorf("continuación mal sangrada: %q", l)
		}
	}
}

// Pruebas del resumen de etapa del Panel: tabla de lo generado y notas sangradas.
//
// Fecha: 2026-11-19

package console

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/loc1263/gologx"
)

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	gologx.Out = &buf
	t.Cleanup(func() { gologx.Out = os.Stdout })
	return &buf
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

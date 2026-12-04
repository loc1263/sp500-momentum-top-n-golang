// Pruebas del color de estado del resumen del pipeline y de sus códigos de salida ante opciones inválidas.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package pipeline

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/loc1263/gologx/ui"
)

func TestStateToneColorsEachState(t *testing.T) {
	cases := map[string]ui.Tone{
		"OK":                          ui.Green,
		"FALLÓ (opcional, se siguió)": ui.Yellow,
		"FALLÓ":                       ui.Red,
		"omitido":                     ui.Dim,
		"otra cosa":                   ui.Plain,
	}
	for cell, want := range cases {
		if got := stateTone(cell); got != want {
			t.Errorf("%q: tono %v, quiero %v", cell, got, want)
		}
	}
}

func TestMainReturnsExitCodesForHelpAndBadFlags(t *testing.T) {
	if code := Main([]string{"-h"}); code != 0 {
		t.Errorf("--help: código %d", code)
	}
	if code := Main([]string{"--no-existe"}); code != 2 {
		t.Errorf("opción desconocida: código %d", code)
	}
}

func TestMainFailsOnAnInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "malo.toml")
	if err := os.WriteFile(path, []byte("esto no es [toml"), 0o644); err != nil {
		t.Fatal(err)
	}
	devnull, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	defer devnull.Close()
	orig := os.Stderr
	os.Stderr = devnull
	defer func() { os.Stderr = orig }()
	if code := Main([]string{"--config", path}); code != 1 {
		t.Errorf("configuración inválida: código %d", code)
	}
}

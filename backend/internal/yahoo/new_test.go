// Pruebas de la creación del cliente de Yahoo: no abre conexiones al construirse y acepta un User-Agent propio.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package yahoo

import "testing"

func TestNewBuildsAClientWithoutTouchingTheNetwork(t *testing.T) {
	for _, ua := range []string{"", "Mozilla/5.0", "topwx-test/1.0"} {
		c, err := New(ua)
		if err != nil || c == nil || c.Client == nil {
			t.Errorf("New(%q): %v %v", ua, c, err)
		}
	}
}

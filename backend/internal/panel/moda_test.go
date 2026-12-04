// Pruebas de la fecha de referencia del Panel: la más frecuente, no la máxima.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package panel

import (
	"testing"
	"time"
)

func TestFechaModaIgnoraAdelantados(t *testing.T) {
	got := fechaModa([]string{"2026-12-02", "2026-12-02", "2026-12-03", "2026-12-02", "2026-12-01"})
	if got != "2026-12-02" {
		t.Errorf("moda %s, quiero 2026-12-02", got)
	}
}

func TestFechaModaEmpateGanaLaReciente(t *testing.T) {
	if got := fechaModa([]string{"2026-12-02", "2026-12-03"}); got != "2026-12-03" {
		t.Errorf("moda %s, quiero 2026-12-03", got)
	}
}

func TestFechaPrecioModa(t *testing.T) {
	d := func(s string) time.Time { x, _ := time.Parse(time.DateOnly, s); return x }
	filas := []*filaScreening{{fechaPrecio: d("2026-12-02")}, {fechaPrecio: d("2026-12-02")}, {fechaPrecio: d("2026-12-03")}}
	if got := fechaPrecioModa(filas); !got.Equal(d("2026-12-02")) {
		t.Errorf("moda %v, quiero 2026-12-02", got)
	}
}

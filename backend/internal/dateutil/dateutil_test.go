// Pruebas de las utilidades de fecha: suma de meses con ajuste de fin de mes.
//
// Fecha: 2026-11-19

package dateutil

import "testing"

func TestAddMonthsClampsEndOfMonth(t *testing.T) {
	got := Day(AddMonths(MustParse("2024-01-31"), 1))
	if got != "2024-02-29" {
		t.Fatalf("got %s", got)
	}
	if got := Day(AddMonths(MustParse("2024-03-15"), -4)); got != "2023-11-15" {
		t.Fatalf("got %s", got)
	}
}

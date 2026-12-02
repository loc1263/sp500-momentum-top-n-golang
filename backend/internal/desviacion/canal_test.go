// Pruebas de la regresión, las bandas y el cálculo de la fila del canal.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package desviacion

import (
	"fmt"
	"math"
	"testing"
)

func TestRegresionRectaExacta(t *testing.T) {
	y := make([]float64, 100)
	for i := range y {
		y[i] = 10 + 0.5*float64(i)
	}
	a, b, sd := Regresion(y)
	if math.Abs(a-10) > 1e-9 || math.Abs(b-0.5) > 1e-9 || sd > 1e-9 {
		t.Fatalf("a=%v b=%v sd=%v", a, b, sd)
	}
}

func TestRegresionDesviacion(t *testing.T) {
	y := []float64{0, 2, 2, 4, 4, 6}
	_, b, sd := Regresion(y)
	if b < 0.9 || b > 1.1 || sd <= 0 {
		t.Fatalf("b=%v sd=%v", b, sd)
	}
}

func TestBanda(t *testing.T) {
	casos := map[float64]string{-4: "≤ -4σ", -3.5: "-3σ a -4σ", -3: "-3σ a -4σ", -2.5: "-2σ a -3σ",
		-1.5: "-1σ a -2σ", 0: "-1σ a +1σ", 1: "+1σ a +2σ", 2.5: "+2σ a +3σ", 3: "≥ +3σ"}
	for z, want := range casos {
		if got := Banda(z); got != want {
			t.Errorf("Banda(%v)=%q, esperaba %q", z, got, want)
		}
	}
}

func TestCalcularCaidaFinal(t *testing.T) {
	const n = 800
	fechas := make([]string, n)
	px := make([]float64, n)
	for i := range px {
		fechas[i] = fmt.Sprintf("d%04d", i)
		px[i] = 100 + 0.1*float64(i) + 3*math.Sin(float64(i)/7)
	}
	px[n-1] = 40
	f, sr := Calcular(Empresa{Ticker: "T", Name: "Test", MCap: math.NaN()}, fechas, px, n)
	if f.Z > -3 || f.Banda == "-1σ a +1σ" || f.McapBn != nil || f.Bajista || !f.HistCorta {
		t.Fatalf("fila inesperada: %+v", f)
	}
	if sr.X[len(sr.X)-1] != n-1 || len(sr.D) != len(sr.X) || sr.S5 != 0 {
		t.Fatalf("serie inesperada: %+v", sr.X[len(sr.X)-1])
	}
}

func TestCalcularPrecioPlanoNoEsValido(t *testing.T) {
	const n = 600
	fechas := make([]string, n)
	px := make([]float64, n)
	for i := range px {
		fechas[i] = fmt.Sprintf("d%04d", i)
		px[i] = 10
	}
	if f, _ := Calcular(Empresa{Ticker: "P", MCap: math.NaN()}, fechas, px, n); f.Valida() {
		t.Fatalf("un precio plano no tiene canal calculable: %+v", f)
	}
}

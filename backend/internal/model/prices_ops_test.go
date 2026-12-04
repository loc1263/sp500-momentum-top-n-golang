// Pruebas de las operaciones sobre la matriz de precios: selección, reindexado, cortes, columnas completas y unión.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package model

import (
	"math"
	"slices"
	"testing"
)

// sample: A completa en 3 días; B sin dato el 2.º día; C sin ningún dato.
func sample() *Prices {
	return FromRows([]PriceRow{
		{Ticker: "A", Date: "2026-01-02", Close: 1},
		{Ticker: "A", Date: "2026-01-03", Close: 2},
		{Ticker: "A", Date: "2026-01-04", Close: 3},
		{Ticker: "B", Date: "2026-01-02", Close: 10},
		{Ticker: "B", Date: "2026-01-04", Close: 30},
	})
}

func TestHasAndSeries(t *testing.T) {
	p := sample()
	if !p.Has("A") || p.Has("Z") {
		t.Error("Has debe distinguir tickers presentes y ausentes")
	}
	if got := p.Series("A"); !slices.Equal(got, []float64{1, 2, 3}) {
		t.Errorf("serie de A: %v", got)
	}
	if p.Series("Z") != nil {
		t.Error("un ticker ausente no tiene serie")
	}
	if b := p.Series("B"); !math.IsNaN(b[1]) {
		t.Errorf("el hueco de B debía ser NaN: %v", b)
	}
}

func TestSelectKeepsOnlyKnownTickersInTheGivenOrder(t *testing.T) {
	got := sample().Select([]string{"B", "Z", "A"})
	if !slices.Equal(got.Tickers, []string{"B", "A"}) || got.Rows() != 3 {
		t.Fatalf("forma: %v, %d filas", got.Tickers, got.Rows())
	}
	if !slices.Equal(got.Series("A"), []float64{1, 2, 3}) || got.Series("B")[2] != 30 {
		t.Error("los valores deben seguir a su ticker")
	}
}

func TestReindexAddsMissingTickersAsNaN(t *testing.T) {
	got := sample().Reindex([]string{"A", "Z"})
	if !slices.Equal(got.Tickers, []string{"A", "Z"}) {
		t.Fatalf("tickers: %v", got.Tickers)
	}
	if got.Series("A")[0] != 1 {
		t.Error("A debe conservar sus datos")
	}
	for _, v := range got.Series("Z") {
		if !math.IsNaN(v) {
			t.Fatal("un ticker nuevo parte en NaN")
		}
	}
}

func TestTailAndSlice(t *testing.T) {
	p := sample()
	if got := p.Tail(2); got.Rows() != 2 || got.At(0, 0) != 2 {
		t.Errorf("Tail(2): %d filas, primer valor %v", got.Rows(), got.At(0, 0))
	}
	if got := p.Tail(10); got.Rows() != 3 {
		t.Errorf("Tail mayor que la matriz devuelve todo: %d", got.Rows())
	}
	if got := p.Slice(1, 2); got.Rows() != 1 || got.At(0, 0) != 2 {
		t.Errorf("Slice(1,2): %d filas", got.Rows())
	}
}

func TestTrimEmptyTailDropsLastRowsWithLessThanHalfPriced(t *testing.T) {
	p := FromRows([]PriceRow{
		{Ticker: "A", Date: "2026-01-02", Close: 1},
		{Ticker: "B", Date: "2026-01-02", Close: 1},
		{Ticker: "A", Date: "2026-01-03", Close: 2},
		{Ticker: "B", Date: "2026-01-03", Close: 2},
		{Ticker: "A", Date: "2026-01-04", Close: 3},
		{Ticker: "C", Date: "2026-01-04", Close: math.NaN()},
	})
	// 3 tickers: el 3.er día tiene 1 con precio (A) y 1 NaN; C sin datos antes. 1*2 < 3 → se recorta.
	if got := p.TrimEmptyTail(); got.Rows() != 2 {
		t.Errorf("filas tras recortar: %d", got.Rows())
	}
	if got := sample().TrimEmptyTail(); got.Rows() != 3 {
		t.Errorf("sin cola vacía no debe recortar: %d", got.Rows())
	}
}

func TestDropAllNaNAndCompleteCols(t *testing.T) {
	p := FromRows([]PriceRow{
		{Ticker: "A", Date: "2026-01-02", Close: 1},
		{Ticker: "A", Date: "2026-01-03", Close: 2},
		{Ticker: "B", Date: "2026-01-02", Close: 5},
		{Ticker: "C", Date: "2026-01-02", Close: math.NaN()},
	})
	if got := p.DropAllNaN().Tickers; !slices.Equal(got, []string{"A", "B"}) {
		t.Errorf("DropAllNaN: %v", got)
	}
	if got := p.CompleteCols(); !slices.Equal(got, []string{"A"}) {
		t.Errorf("CompleteCols: %v", got)
	}
}

func TestLastValidWalksBackOverGaps(t *testing.T) {
	p := sample()
	jb, _ := p.Col("B")
	if got := p.LastValid(jb, 1); got != 10 {
		t.Errorf("LastValid con hueco: %v", got)
	}
	if got := p.LastValid(jb, 99); got != 30 {
		t.Errorf("una fila fuera de rango se acota a la última: %v", got)
	}
	jc := NewPrices(p.Dates, []string{"C"})
	if got := jc.LastValid(0, 2); !math.IsNaN(got) {
		t.Errorf("sin datos devuelve NaN: %v", got)
	}
}

func TestMergeColumnsUnitesDatesAndKeepsFirstOccurrence(t *testing.T) {
	a := FromRows([]PriceRow{{Ticker: "A", Date: "2026-01-02", Close: 1}, {Ticker: "B", Date: "2026-01-02", Close: 100}})
	b := FromRows([]PriceRow{{Ticker: "B", Date: "2026-01-03", Close: 200}, {Ticker: "C", Date: "2026-01-03", Close: 7}})
	got := MergeColumns(a, nil, b)
	if !slices.Equal(got.Tickers, []string{"A", "B", "C"}) || got.Rows() != 2 {
		t.Fatalf("forma: %v, %d filas", got.Tickers, got.Rows())
	}
	jb, _ := got.Col("B")
	if got.At(0, jb) != 100 || !math.IsNaN(got.At(1, jb)) {
		t.Error("B debe salir solo de la primera matriz que la trae")
	}
	jc, _ := got.Col("C")
	if got.At(1, jc) != 7 || !math.IsNaN(got.At(0, jc)) {
		t.Error("C debe quedar en su fecha")
	}
}

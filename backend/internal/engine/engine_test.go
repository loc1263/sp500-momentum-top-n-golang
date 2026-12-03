// Pruebas del ranking: orden por retorno y exigencia de historia suficiente.
//
// Fecha: 2026-11-19

package engine

import (
	"testing"

	"topwx/internal/dateutil"
	"topwx/internal/testutil"
)

func TestRankReturnsOrdersAndRequiresHistory(t *testing.T) {
	prices := testutil.MakePrices("2023-01-02", "2024-12-31", 4)
	m := NewMatrix(prices)
	got, ok := RankReturns(m, prices.Tickers, dateutil.MustParse("2024-06-03"), 21)
	if !ok || got[0].Ticker != "T03" || got[3].Ticker != "T00" {
		t.Fatalf("got %v %v", got, ok)
	}
	if _, ok := RankReturns(m, prices.Tickers, dateutil.MustParse("2023-01-10"), 21); ok {
		t.Fatal("con pocas ruedas no se puede rankear")
	}
}

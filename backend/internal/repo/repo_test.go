// Pruebas del repositorio: caché por fecha de corte, constituyentes, selecciones, precios y OHLCV.
//
// Fecha: 2026-11-19

package repo

import (
	"database/sql"
	"math"
	"path/filepath"
	"reflect"
	"testing"

	"topwx/internal/db"
	"topwx/internal/model"
)

func openTemp(t *testing.T) *sql.DB {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func str(s string) *string { return &s }

func TestSharesAndFundamentalsCacheRespectTheCutoff(t *testing.T) {
	d := openTemp(t)
	must(t, SaveShares(d, map[string]float64{"OLD": 10, "NEW": 20}, "2026-01-01"))
	must(t, SaveShares(d, map[string]float64{"NEW": 25}, "2026-06-01"))
	got, err := FreshShares(d, "2026-03-01")
	must(t, err)
	if !reflect.DeepEqual(got, map[string]float64{"NEW": 25}) {
		t.Fatalf("FreshShares: %v", got)
	}
	n, err := DeleteSharesBefore(d, "2026-03-01")
	must(t, err)
	if n != 1 {
		t.Errorf("DeleteSharesBefore borró %d, quiero 1", n)
	}

	must(t, SaveFundamentals(d, map[string]string{"A": `{"v":1}`, "B": `{"v":2}`}, "2026-01-01"))
	must(t, SaveFundamentals(d, map[string]string{"B": `{"v":3}`}, "2026-06-01"))
	fresh, err := FreshFundamentals(d, "2026-03-01")
	must(t, err)
	if !reflect.DeepEqual(fresh, map[string]string{"B": `{"v":3}`}) {
		t.Fatalf("FreshFundamentals: %v", fresh)
	}
	n, err = DeleteFundamentalsBefore(d, "2026-03-01")
	must(t, err)
	if n != 1 {
		t.Errorf("DeleteFundamentalsBefore borró %d, quiero 1", n)
	}
}

func TestConstituentsReplaceAndRead(t *testing.T) {
	d := openTemp(t)
	must(t, ReplaceHistory(d, []HistoryRow{{"2020-02-01", "B,C"}, {"2020-01-01", "A,B"}}))
	must(t, ReplaceHistory(d, []HistoryRow{{"2021-02-01", "B,C"}, {"2021-01-01", "A,B"}}))
	h, err := History(d)
	must(t, err)
	if len(h) != 2 || h[0].Date != "2021-01-01" || h[1].Tickers != "B,C" {
		t.Fatalf("History: %+v", h)
	}

	must(t, ReplaceCurrent(d, []string{"A", "B", "A"}))
	cur, err := Current(d)
	must(t, err)
	if len(cur) != 2 {
		t.Fatalf("Current: %v", cur)
	}

	must(t, ReplaceChanges(d, []IndexChange{
		{Date: "2026-03-01", Added: str("X"), Removed: str("Y")},
		{Date: "2026-02-01", Added: str("Z")},
		{Date: "2025-12-01", Removed: str("W")},
	}))
	ch, err := ChangesAfter(d, "2026-01-01")
	must(t, err)
	want := []ChangeAfter{{"2026-02-01", "Z", ""}, {"2026-03-01", "X", "Y"}}
	if !reflect.DeepEqual(ch, want) {
		t.Fatalf("ChangesAfter: %+v", ch)
	}
}

func TestPicksAreKeyedByMonthsAndCap(t *testing.T) {
	d := openTemp(t)
	mc := 5e9
	pk := func(rank int, tk string) Pick {
		return Pick{Rank: rank, Ticker: tk, ReturnLookback: 0.1, Price: 10, MarketCap: &mc}
	}
	must(t, ReplacePicks(d, "2026-09-01T10:00:00", "2026-09-01", 4, 0, []Pick{pk(1, "A"), pk(2, "B")}, []Pick{pk(3, "C")}))
	must(t, ReplacePicks(d, "2026-09-01T10:00:00", "2026-09-01", 4, 10, []Pick{pk(1, "X")}, nil))
	must(t, ReplacePicks(d, "2026-10-01T10:00:00", "2026-10-01", 4, 0, []Pick{{Rank: 1, Ticker: "D", Price: 7}}, []Pick{pk(2, "E")}))
	must(t, ReplacePicks(d, "2026-10-01T11:00:00", "2026-10-01", 4, 0, []Pick{{Rank: 1, Ticker: "F", Price: 8}}, nil))

	day, prev, err := PreviousPicks(d, "2026-10-01", 4, 0)
	must(t, err)
	if day != "2026-09-01" || !reflect.DeepEqual(prev, []string{"A", "B"}) {
		t.Errorf("PreviousPicks cap 0: %q %v", day, prev)
	}
	if _, prev, _ := PreviousPicks(d, "2026-10-01", 4, 10); !reflect.DeepEqual(prev, []string{"X"}) {
		t.Errorf("PreviousPicks cap 10: %v", prev)
	}
	if day, prev, _ := PreviousPicks(d, "2026-09-01", 4, 0); day != "" || prev != nil {
		t.Errorf("sin anterior: %q %v", day, prev)
	}
	if a, err := AnchorDate(d, 4, 0); err != nil || a != "2026-09-01" {
		t.Errorf("AnchorDate: %q %v", a, err)
	}
	if a, _ := AnchorDate(d, 6, 0); a != "" {
		t.Errorf("AnchorDate de otro plazo: %q", a)
	}
	if at, err := LatestPickRunAt(d); err != nil || at != "2026-10-01T11:00:00" {
		t.Errorf("LatestPickRunAt: %q %v", at, err)
	}

	rows, err := PicksOfDay(d, "2026-09-01")
	must(t, err)
	if len(rows) != 3 || rows[0].Ticker != "X" && rows[0].Ticker != "A" || rows[0].MarketCap == nil {
		t.Fatalf("PicksOfDay: %+v", rows)
	}
	capOf := map[string]float64{}
	for _, r := range rows {
		capOf[r.Ticker] = r.Cap
	}
	if capOf["A"] != 0 || capOf["X"] != 10 {
		t.Errorf("Cap: %v", capOf)
	}
	alts, err := Alternates(d, "2026-09-01T10:00:00", 4, 0)
	must(t, err)
	if len(alts) != 1 || alts[0].Ticker != "C" || alts[0].MarketCap == nil {
		t.Errorf("Alternates: %+v", alts)
	}

	by, err := LatestPicksByDate(d, 0, 4)
	must(t, err)
	if len(by) != 2 || by[0].AsOf != "2026-09-01" || len(by[0].Picks) != 2 ||
		by[1].AsOf != "2026-10-01" || len(by[1].Picks) != 1 || by[1].Picks[0].Ticker != "F" {
		t.Errorf("LatestPicksByDate: %+v", by)
	}
}

func TestPricesRoundTrip(t *testing.T) {
	d := openTemp(t)
	if last, err := LatestPriceDate(d); HasPrices(d) || err != nil || last != "" {
		t.Fatal("base vacía")
	}
	must(t, SavePrices(d, []model.PriceRow{
		{Ticker: "A", Date: "2026-01-02", Close: 10}, {Ticker: "A", Date: "2026-01-05", Close: 11},
		{Ticker: "B", Date: "2026-01-02", Close: 20}, {Ticker: "C", Date: "2025-12-01", Close: 30},
	}))
	must(t, SavePrices(d, []model.PriceRow{{Ticker: "A", Date: "2026-01-05", Close: 12}}))
	if last, err := LatestPriceDate(d); !HasPrices(d) || err != nil || last != "2026-01-05" {
		t.Error("HasPrices o LatestPriceDate")
	}
	last, err := LastDates(d)
	must(t, err)
	if last["A"] != "2026-01-05" || last["B"] != "2026-01-02" || last["C"] != "2025-12-01" {
		t.Errorf("LastDates: %v", last)
	}

	cl, err := ClosesOnOrBefore(d, []string{"A", "B", "ZZZ"}, "2026-01-04")
	must(t, err)
	if !reflect.DeepEqual(cl, map[string]float64{"A": 10, "B": 20}) {
		t.Errorf("ClosesOnOrBefore: %v", cl)
	}
	if cl, err := ClosesOnOrBefore(d, nil, "2026-01-04"); err != nil || len(cl) != 0 {
		t.Errorf("sin tickers: %v %v", cl, err)
	}

	since, err := StoredSince(d, "2026-01-01")
	must(t, err)
	if len(since) != 3 || since[[2]string{"A", "2026-01-05"}] != 12 {
		t.Errorf("StoredSince: %v", since)
	}
	all, err := PriceMatrix(d)
	must(t, err)
	from, err := PriceMatrixSince(d, "2026-01-01")
	must(t, err)
	if all.Rows() != 3 || all.Cols() != 3 || from.Rows() != 2 || from.Cols() != 2 {
		t.Errorf("matrices: %dx%d y %dx%d", all.Rows(), all.Cols(), from.Rows(), from.Cols())
	}

	n, err := DeletePricesBefore(d, "2026-01-01")
	must(t, err)
	if n != 1 {
		t.Errorf("DeletePricesBefore borró %d, quiero 1", n)
	}
	must(t, DeletePriceTickers(d, []string{"B"}))
	if got, _ := LastDates(d); len(got) != 1 {
		t.Errorf("tras borrar B: %v", got)
	}
	must(t, ReplacePrices(d, nil, nil))
	if HasPrices(d) {
		t.Error("ReplacePrices sin filas ni tickers a conservar debe vaciar la tabla")
	}
}

func TestReplacePricesKeepsOnlyTheRequestedTickers(t *testing.T) {
	d := openTemp(t)
	must(t, SavePrices(d, []model.PriceRow{{Ticker: "KEEP", Date: "2026-01-02", Close: 1}, {Ticker: "OLD", Date: "2026-01-02", Close: 2}, {Ticker: "NEW", Date: "2026-01-02", Close: 3}}))
	must(t, ReplacePrices(d, []model.PriceRow{{Ticker: "NEW", Date: "2026-01-02", Close: 30}, {Ticker: "NEW", Date: "2026-01-03", Close: 31}}, []string{"KEEP"}))
	got, err := LastDates(d)
	must(t, err)
	if !reflect.DeepEqual(got, map[string]string{"KEEP": "2026-01-02", "NEW": "2026-01-03"}) {
		t.Fatalf("LastDates = %v", got)
	}
	closes, err := ClosesOnOrBefore(d, []string{"KEEP", "NEW"}, "2026-01-02")
	must(t, err)
	if closes["KEEP"] != 1 || closes["NEW"] != 30 {
		t.Fatalf("cierres = %v", closes)
	}
}

func TestNoDataTickersExpire(t *testing.T) {
	d := openTemp(t)
	must(t, RememberNoData(d, []string{"GONE", "BACK"}, nil))
	must(t, RememberNoData(d, nil, []string{"BACK"}))
	known, err := KnownNoData(d, 30)
	must(t, err)
	if !reflect.DeepEqual(known, map[string]bool{"GONE": true}) {
		t.Errorf("KnownNoData: %v", known)
	}
	if k, _ := KnownNoData(d, 0); len(k) != 0 {
		t.Errorf("TTL 0: %v", k)
	}
	n, err := ForgetNoDataBefore(d, db.Today())
	must(t, err)
	if n != 1 {
		t.Errorf("ForgetNoDataBefore borró %d, quiero 1", n)
	}
}

func TestSaveOHLCVReplacesPerTickerAndTrims(t *testing.T) {
	d := openTemp(t)
	must(t, ReplaceOHLCV(d, []OHLCVRow{
		{Ticker: "A", Date: "2026-01-01", Close: 1}, {Ticker: "A", Date: "2026-01-05", Close: 2},
		{Ticker: "B", Date: "2026-01-05", Close: 9},
	}))
	must(t, SaveOHLCV(d, []OHLCVRow{{Ticker: "A", Date: "2026-01-06", Close: 3}}, "2026-01-03"))
	var a, b int
	must(t, d.QueryRow("SELECT COUNT(*) FROM ohlcv WHERE ticker = 'A'").Scan(&a))
	must(t, d.QueryRow("SELECT COUNT(*) FROM ohlcv WHERE ticker = 'B'").Scan(&b))
	if a != 1 || b != 1 {
		t.Errorf("filas A=%d (quiero 1: reemplazado), B=%d (quiero 1: intacto)", a, b)
	}
}

func TestOHLCVStoresNaNAsNull(t *testing.T) {
	d := openTemp(t)
	nan := math.NaN()
	must(t, ReplaceOHLCV(d, []OHLCVRow{
		{Ticker: "A", Date: "2026-01-02", Open: 1, High: 3, Low: 0.5, Close: 2, Volume: 100},
		{Ticker: "A", Date: "2026-01-03", Open: nan, High: nan, Low: nan, Close: 4, Volume: nan},
	}))
	must(t, ReplaceOHLCV(d, []OHLCVRow{
		{Ticker: "A", Date: "2026-01-02", Open: 1, High: 3, Low: 0.5, Close: 2, Volume: 100},
		{Ticker: "A", Date: "2026-01-03", Open: nan, High: nan, Low: nan, Close: 4, Volume: nan},
	}))
	f, err := LoadOHLCV(d)
	must(t, err)
	ja, _ := f.Close.Col("A")
	if f.Close.Rows() != 2 || f.Volume.At(0, ja) != 100 || !math.IsNaN(f.Volume.At(1, ja)) || !math.IsNaN(f.Open.At(1, ja)) {
		t.Errorf("LoadOHLCV: cierre %d filas, volumen %v / %v", f.Close.Rows(), f.Volume.At(0, ja), f.Volume.At(1, ja))
	}
	var n int
	must(t, d.QueryRow("SELECT COUNT(*) FROM ohlcv WHERE volume IS NULL").Scan(&n))
	if n != 1 {
		t.Errorf("filas con volumen NULL: %d, quiero 1", n)
	}
}

func TestLoadOHLCVTrimsSparseTail(t *testing.T) {
	d := openTemp(t)
	must(t, ReplaceOHLCV(d, []OHLCVRow{
		{Ticker: "A", Date: "2026-01-02", Open: 1, High: 3, Low: 0.5, Close: 2, Volume: 100},
		{Ticker: "B", Date: "2026-01-02", Open: 1, High: 3, Low: 0.5, Close: 2, Volume: 100},
		{Ticker: "C", Date: "2026-01-02", Open: 1, High: 3, Low: 0.5, Close: 2, Volume: 100},
		{Ticker: "A", Date: "2026-01-03", Open: 1, High: 3, Low: 0.5, Close: 2, Volume: 100},
	}))
	f, err := LoadOHLCV(d)
	must(t, err)
	if f.Close.Rows() != 1 {
		t.Errorf("filas %d, quiero 1: la fecha con un solo ticker de tres debe recortarse", f.Close.Rows())
	}
}

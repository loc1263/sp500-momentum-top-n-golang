// Pruebas del reporte: base vacía, selecciones actuales, rotación y seguimiento.
//
// Fecha: 2026-11-19

package report

import (
	"database/sql"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"topwx/internal/config"
	"topwx/internal/dateutil"
	"topwx/internal/db"
	"topwx/internal/repo"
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

func build(t *testing.T, d *sql.DB, cfg config.Config) *Report {
	t.Helper()
	r, err := Build(d, cfg, dateutil.MustParse("2024-09-05"))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestBuildReportWithEmptyDatabase(t *testing.T) {
	r := build(t, openTemp(t), config.Default())
	if r.RunDate != nil || len(r.Actual) != 0 {
		t.Fatalf("reporte: %+v", r)
	}
	js, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	json.Unmarshal(js, &back)
	if back["actual"].([]any) == nil || back["quant"] != nil || back["etfq"] != nil || back["etf"] != nil {
		t.Fatalf("JSON: %s", js)
	}
}

func insertPicks(t *testing.T, d *sql.DB, rows ...[]any) {
	t.Helper()
	for _, r := range rows {
		if _, err := d.Exec("INSERT INTO actual_picks VALUES (?,?,?,?,?,?,?,?,?)", r...); err != nil {
			t.Fatal(err)
		}
	}
}

func TestActualPicksTakeTheLatestRunOfEachUniverse(t *testing.T) {
	d := openTemp(t)
	insertPicks(t, d,
		[]any{"2024-09-01T10:00:00", "2024-08-30", 4, nil, 1, "OLD", 0.1, 1.0, 1e9},
		[]any{"2024-09-01T11:00:00", "2024-08-30", 4, nil, 1, "AAA", 0.9, 10.0, 5e9},
		[]any{"2024-09-01T11:00:00", "2024-08-30", 4, nil, 2, "BBB", 0.8, 20.0, nil},
		[]any{"2024-09-01T11:00:00", "2024-08-30", 4, 200.0, 1, "MEGA", 0.5, 30.0, 3e11})
	got, err := buildActual(d, dateutil.MustParse("2024-09-05"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Label != "índice completo" || got[1].Label != "mega-cap" ||
		got[0].Picks[0].Ticker != "AAA" || got[0].Picks[1].Ticker != "BBB" || got[0].AsOf != "2024-08-30" {
		t.Fatalf("got %+v", got)
	}
	if got[0].Picks[1].MarketCap != nil || *got[0].Picks[0].MarketCap != 5e9 {
		t.Fatal("market_cap nulo")
	}
}

func TestActualIncludesRotation(t *testing.T) {
	d := openTemp(t)
	insertPicks(t, d,
		[]any{"2024-08-29T10:00:00", "2024-08-29", 4, nil, 1, "AAA", 0.9, 10.0, nil},
		[]any{"2024-08-29T10:00:00", "2024-08-29", 4, nil, 2, "OLD", 0.8, 10.0, nil},
		[]any{"2024-08-30T10:00:00", "2024-08-30", 4, nil, 1, "AAA", 0.9, 10.0, nil},
		[]any{"2024-08-30T10:00:00", "2024-08-30", 4, nil, 2, "NEW", 0.8, 10.0, nil})
	got, _ := buildActual(d, dateutil.MustParse("2024-09-05"))
	if len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	a := got[0]
	if *a.PreviousAsOf != "2024-08-29" || !reflect.DeepEqual(*a.Changes, Changes{Entered: []string{"NEW"}, Exited: []string{"OLD"}, Kept: []string{"AAA"}}) ||
		*a.Anchor != "2024-08-29" || a.NextRebalance != "2024-12-01" {
		t.Fatalf("rotación: %+v", a)
	}
}

func TestActualWithoutPreviousRunHasNoChanges(t *testing.T) {
	d := openTemp(t)
	insertPicks(t, d, []any{"2024-08-30T10:00:00", "2024-08-30", 4, nil, 1, "AAA", 0.9, 10.0, nil})
	got, _ := buildActual(d, dateutil.MustParse("2024-09-05"))
	if got[0].PreviousAsOf != nil || got[0].Changes != nil {
		t.Fatalf("got %+v", got[0])
	}
}

func seedClosePrices(t *testing.T, d *sql.DB, rows ...[]any) {
	t.Helper()
	for _, r := range rows {
		if _, err := d.Exec("INSERT INTO prices VALUES (?,?,?)", r...); err != nil {
			t.Fatal(err)
		}
	}
}

func seedTrack(t *testing.T, d *sql.DB, asOf string, picks ...[2]any) {
	t.Helper()
	for i, p := range picks {
		insertPicks(t, d, []any{asOf + "T10:00:00", asOf, 4, nil, i + 1, p[0], 0.5, p[1], 1e9})
	}
}

func TestTrackingMeasuresOpenAndClosedSelections(t *testing.T) {
	d := openTemp(t)
	seedClosePrices(t, d,
		[]any{"AAA", "2024-01-02", 10.0}, []any{"AAA", "2024-05-02", 12.0}, []any{"AAA", "2024-07-01", 15.0},
		[]any{"BBB", "2024-01-02", 20.0}, []any{"BBB", "2024-05-02", 18.0}, []any{"BBB", "2024-07-01", 18.0})
	seedTrack(t, d, "2024-01-02", [2]any{"AAA", 10.0}, [2]any{"BBB", 20.0})
	seedTrack(t, d, "2024-06-03", [2]any{"AAA", 14.0}, [2]any{"BBB", 20.0})
	got, err := tracking(d, 0, 4)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %+v err %v", got, err)
	}
	opened, closed := got[0], got[1]
	if opened.AsOf != "2024-06-03" || opened.Closed || math.Abs(opened.Return-((15.0/14-1)+(18.0/20-1))/2) > 1e-12 {
		t.Fatalf("abierta: %+v", opened)
	}
	if closed.AsOf != "2024-01-02" || !closed.Closed || closed.Until != "2024-05-02" || math.Abs(closed.Return-(0.2-0.1)/2) > 1e-12 {
		t.Fatalf("cerrada: %+v", closed)
	}
}

func TestTrackingSkipsTheSelectionOfTheLastDayAndEmptyData(t *testing.T) {
	d := openTemp(t)
	if got, _ := tracking(d, 0, 4); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
	seedClosePrices(t, d, []any{"AAA", "2024-01-02", 10.0})
	seedTrack(t, d, "2024-01-02", [2]any{"AAA", 10.0})
	if got, _ := tracking(d, 0, 4); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestTermEndClampsToDay28(t *testing.T) {
	for _, c := range []struct{ from, want string }{{"2024-01-31", "2024-05-31"}, {"2024-10-31", "2025-02-28"}, {"2024-01-15", "2024-05-15"}} {
		if got := dateutil.Day(termEnd(dateutil.MustParse(c.from), 4)); got != c.want {
			t.Errorf("%s + 4 meses = %s, quiero %s", c.from, got, c.want)
		}
	}
}

func TestExportWritesJSON(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Default()
	cfg.Data.DBPath = filepath.Join(dir, "t.db")
	cfg.Output.ReportJSON = filepath.Join(dir, "x", "report.json")
	cfg.Output.HistoryFile = filepath.Join(dir, "history.json")
	cfg.Output.LogDir = dir
	d, err := db.Open(cfg.Data.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	insertPicks(t, d, []any{"2024-09-01T10:00:00", "2024-08-30", 3, nil, 1, "AAA", 0.9, 10.0, 5e9})
	d.Close()
	path, err := Export(cfg)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	var back struct {
		Actual []struct {
			Months int `json:"months"`
		} `json:"actual"`
		GeneratedAt string `json:"generated_at"`
	}
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Actual) != 1 || back.Actual[0].Months != 3 {
		t.Fatalf("JSON: %s", raw)
	}
	if _, err := time.Parse("2006-01-02T15:04:05", back.GeneratedAt); err != nil {
		t.Fatalf("generated_at = %q", back.GeneratedAt)
	}
}

func TestEtfqPayloadPassesThroughToTheReport(t *testing.T) {
	d, cfg := openTemp(t), config.Default()
	r, err := Build(d, cfg, time.Now())
	if err != nil || string(r.Etfq) != "null" {
		t.Fatalf("sin corrida guardada: %s %v", r.Etfq, err)
	}
	if err := repo.SaveLatestEtfq(d, "2024-08-30T10:00:00", "2024-08-30", json.RawMessage(`{"as_of":"2024-08-30","rows":[]}`)); err != nil {
		t.Fatal(err)
	}
	if r, err = Build(d, cfg, time.Now()); err != nil || string(r.Etfq) != `{"as_of":"2024-08-30","rows":[]}` {
		t.Fatalf("con corrida guardada: %s %v", r.Etfq, err)
	}
}

func TestActualIgnoresAnEarlierRunWithAnotherTermTheSameDay(t *testing.T) {
	d := openTemp(t)
	insertPicks(t, d,
		[]any{"2024-09-01T10:00:00", "2024-08-30", 4, nil, 1, "OLD", 0.1, 1.0, 1e9},
		[]any{"2024-09-01T11:00:00", "2024-08-30", 3, nil, 1, "NEW", 0.9, 10.0, 5e9})
	got, err := buildActual(d, dateutil.MustParse("2024-09-05"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Months != 3 || got[0].Picks[0].Ticker != "NEW" {
		t.Fatalf("got %+v", got)
	}
}

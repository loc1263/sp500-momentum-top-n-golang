// Package report arma el JSON que lee el sitio (topwx site) (Top actual + ETFs + modelo por score) con los últimos
// resultados guardados en SQLite.
//
// Fecha: 2026-11-19
package report

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/loc1263/gologx"
	"topwx/internal/actual"
	"topwx/internal/config"
	"topwx/internal/dateutil"
	"topwx/internal/db"
	"topwx/internal/history"
	"topwx/internal/market"
	"topwx/internal/repo"
)

type TrackPick struct {
	Ticker string  `json:"ticker"`
	Price  float64 `json:"price"`
	Now    float64 `json:"now"`
	Return float64 `json:"return"`
}

type Tracking struct {
	AsOf   string      `json:"as_of"`
	Until  string      `json:"until"`
	Days   int         `json:"days"`
	Closed bool        `json:"closed"`
	Picks  []TrackPick `json:"picks"`
	Return float64     `json:"return"`
}

type ActualPick struct {
	Rank      int      `json:"rank"`
	Ticker    string   `json:"ticker"`
	Return    float64  `json:"return"`
	Price     float64  `json:"price"`
	MarketCap *float64 `json:"market_cap"`
}

type Changes struct {
	Entered []string `json:"entered"`
	Exited  []string `json:"exited"`
	Kept    []string `json:"kept"`
}

type Actual struct {
	MinCapBillions *float64     `json:"min_cap_billions"`
	Label          string       `json:"label"`
	Months         int          `json:"months"`
	AsOf           string       `json:"as_of"`
	RunAt          string       `json:"run_at"`
	PreviousAsOf   *string      `json:"previous_as_of"`
	Changes        *Changes     `json:"changes"`
	Anchor         *string      `json:"anchor"`
	NextRebalance  string       `json:"next_rebalance"`
	Picks          []ActualPick `json:"picks"`
	Alternates     []ActualPick `json:"alternates"`
	Tracking       []Tracking   `json:"tracking"`
}

type Settings struct {
	TopN   int `json:"top_n"`
	Months int `json:"months"`
}

type Report struct {
	GeneratedAt string          `json:"generated_at"`
	RunDate     *string         `json:"run_date"`
	Settings    Settings        `json:"settings"`
	Actual      []Actual        `json:"actual"`
	Quant       json.RawMessage `json:"quant"`
	Etfq        json.RawMessage `json:"etfq"`
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func capPtr(cap float64) *float64 {
	if cap == 0 {
		return nil
	}
	return &cap
}

func termEnd(bought time.Time, months int) time.Time {
	total := bought.Year()*12 + int(bought.Month()) - 1 + months
	y, m := total/12, total%12+1
	if bought.Day() > time.Date(y, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC).Day() {
		return dateutil.Date(y, time.Month(m), 28)
	}
	return dateutil.Date(y, time.Month(m), bought.Day())
}

func tracking(d *sql.DB, cap float64, months int) ([]Tracking, error) {
	lastStr, err := repo.LatestPriceDate(d)
	if err != nil {
		return nil, err
	}
	if lastStr == "" {
		return []Tracking{}, nil
	}
	lastDay, err := dateutil.Parse(lastStr)
	if err != nil {
		return nil, err
	}
	byDate, err := repo.LatestPicksByDate(d, cap, months)
	if err != nil {
		return nil, err
	}
	out := []Tracking{}
	for i := len(byDate) - 1; i >= 0; i-- {
		entry := byDate[i]
		bought, err := dateutil.Parse(entry.AsOf)
		if err != nil {
			return nil, err
		}
		end := termEnd(bought, months)
		closed := !end.After(lastDay)
		if end.After(lastDay) {
			end = lastDay
		}
		if !end.After(bought) {
			continue
		}
		tickers := make([]string, len(entry.Picks))
		for k, p := range entry.Picks {
			tickers[k] = p.Ticker
		}
		closes, err := repo.ClosesOnOrBefore(d, tickers, dateutil.Day(end))
		if err != nil {
			return nil, err
		}
		var picks []TrackPick
		sum := 0.0
		for _, p := range entry.Picks {
			now, ok := closes[p.Ticker]
			if !ok || p.Price == 0 {
				continue
			}
			r := now/p.Price - 1
			picks = append(picks, TrackPick{p.Ticker, p.Price, now, r})
			sum += r
		}
		if len(picks) > 0 {
			out = append(out, Tracking{AsOf: entry.AsOf, Until: dateutil.Day(end), Days: dateutil.DaysBetween(bought, end),
				Closed: closed, Picks: picks, Return: sum / float64(len(picks))})
		}
	}
	return out, nil
}

func changesOf(c actual.Changes) *Changes {
	return &Changes{Entered: c.Entered, Exited: c.Exited, Kept: c.Kept}
}

func buildActual(d *sql.DB, today time.Time) ([]Actual, error) {
	lastRunAt, err := repo.LatestPickRunAt(d)
	if err != nil || lastRunAt == "" {
		return []Actual{}, err
	}
	rows, err := repo.PicksOfDay(d, lastRunAt[:10])
	if err != nil {
		return nil, err
	}
	type key struct {
		cap    float64
		months int
	}
	// Por universo se muestra solo la corrida más reciente: si el plazo cambió el mismo día, la anterior no debe seguir apareciendo.
	latest := map[key]string{}
	newest := map[float64]string{}
	for _, r := range rows {
		if r.RunAt > newest[r.Cap] {
			newest[r.Cap] = r.RunAt
		}
	}
	for _, r := range rows {
		if r.RunAt == newest[r.Cap] {
			latest[key{r.Cap, r.Months}] = r.RunAt
		}
	}
	keys := make([]key, 0, len(latest))
	for k := range latest {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool {
		if keys[a].cap != keys[b].cap {
			return keys[a].cap < keys[b].cap
		}
		return keys[a].months < keys[b].months
	})
	out := []Actual{}
	for _, k := range keys {
		runAt := latest[k]
		var mine []repo.PickRow
		for _, r := range rows {
			if r.RunAt == runAt && r.Cap == k.cap && r.Months == k.months {
				mine = append(mine, r)
			}
		}
		prevAsOf, prev, err := repo.PreviousPicks(d, mine[0].AsOf, k.months, k.cap)
		if err != nil {
			return nil, err
		}
		anchor, err := repo.AnchorDate(d, k.months, k.cap)
		if err != nil {
			return nil, err
		}
		alts, err := repo.Alternates(d, runAt, k.months, k.cap)
		if err != nil {
			return nil, err
		}
		track, err := tracking(d, k.cap, k.months)
		if err != nil {
			return nil, err
		}
		a := Actual{MinCapBillions: capPtr(k.cap), Label: market.Label(k.cap), Months: k.months, AsOf: mine[0].AsOf, RunAt: runAt,
			PreviousAsOf: strPtr(prevAsOf), Anchor: strPtr(anchor), Tracking: track, Picks: []ActualPick{}, Alternates: []ActualPick{}}
		tickers := make([]string, len(mine))
		for i, r := range mine {
			tickers[i] = r.Ticker
			a.Picks = append(a.Picks, ActualPick{r.Rank, r.Ticker, r.ReturnLookback, r.Price, r.MarketCap})
		}
		if prevAsOf != "" {
			a.Changes = changesOf(actual.DiffPicks(prev, tickers))
		}
		if anchor != "" {
			next, err := actual.NextRebalance(anchor, k.months, today)
			if err != nil {
				return nil, err
			}
			a.NextRebalance = dateutil.Day(next)
		}
		for _, p := range alts {
			a.Alternates = append(a.Alternates, ActualPick{p.Rank, p.Ticker, p.ReturnLookback, p.Price, p.MarketCap})
		}
		out = append(out, a)
	}
	return out, nil
}

func Build(d *sql.DB, cfg config.Config, today time.Time) (*Report, error) {
	lastRunAt, err := repo.LatestPickRunAt(d)
	if err != nil {
		return nil, err
	}
	runDay := ""
	if len(lastRunAt) >= 10 {
		runDay = lastRunAt[:10]
	}
	act, err := buildActual(d, today)
	if err != nil {
		return nil, err
	}
	quant, err := repo.LatestQuant(d)
	if err != nil {
		return nil, err
	}
	if quant == nil {
		quant = json.RawMessage("null")
	}
	etfq, err := repo.LatestEtfq(d)
	if err != nil {
		return nil, err
	}
	if etfq == nil {
		etfq = json.RawMessage("null")
	}
	return &Report{
		GeneratedAt: time.Now().Format("2006-01-02T15:04:05"), RunDate: strPtr(runDay),
		Settings: Settings{TopN: cfg.Actual.TopN, Months: cfg.Actual.Months},
		Actual:   act, Quant: quant, Etfq: etfq,
	}, nil
}

func Export(cfg config.Config) (string, error) {
	d, err := db.Open(cfg.Data.DBPath)
	if err != nil {
		return "", err
	}
	defer d.Close()
	if err := history.Save(cfg, d); err != nil {
		return "", err
	}
	rep, err := Build(d, cfg, dateutil.Today())
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(rep); err != nil {
		return "", err
	}
	path := cfg.Output.ReportJSON
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, bytes.TrimRight(buf.Bytes(), "\n"), 0o644); err != nil {
		return "", err
	}
	abs, _ := filepath.Abs(path)
	gologx.Infof("JSON para el sitio guardado: %s (%d Top actual)", abs, len(rep.Actual))
	return path, nil
}

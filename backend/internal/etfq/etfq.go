// Package etfq es la sección de ETFs por gestora: los ETFs de iShares, Vanguard, SPDR (State Street), Invesco y Schwab con su
// calidad (costos y liquidez), sin backtest.
//
// Reutiliza el cálculo del score de momentum de package etf
// (etf.ScoreEtfs, con los plazos, la referencia libre de riesgo y la volatilidad mínima de [etfq]). Todo sale de Yahoo Finance:
// la lista de cada gestora, el TER y el AUM vienen del screener (filtrado por fundFamily) y la categoría de Info.
//
// Fecha: 2026-11-19
package etfq

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/loc1263/gohoo"

	"topwx/internal/config"
	"topwx/internal/console"
	"topwx/internal/dateutil"
	"topwx/internal/db"
	"topwx/internal/errs"
	"topwx/internal/etf"
	"topwx/internal/logx"
	"topwx/internal/market"
	"topwx/internal/model"
	"topwx/internal/pricecache"
	"topwx/internal/repo"
	"topwx/internal/yahoo"
)

const NoCategory = "Sin categoría"

type Fund struct {
	Ticker string
	Name   string
	Issuer string
	TER    *float64
	AUM    *float64
}

func FetchFamily(ctx context.Context, y *yahoo.Client, family config.Family) ([]Fund, error) {
	label := family.Label
	if label == "" {
		label = family.Name
	}
	var out []Fund
	for offset := 0; ; {
		res, err := y.Screen(ctx, gohoo.ScreenParams{
			Query:     gohoo.And(gohoo.Eq("fundfamilyname", family.Name), gohoo.Eq("region", "us")),
			QuoteType: "ETF", Offset: offset, Size: gohoo.ScreenMaxSize, SortField: "fundnetassets",
		})
		if err != nil {
			return nil, err
		}
		for _, q := range res.Quotes {
			if f, ok := fundOf(q, label); ok {
				out = append(out, f)
			}
		}
		offset += len(res.Quotes)
		if len(res.Quotes) == 0 || offset >= res.Total {
			return out, nil
		}
	}
}

func fundOf(q gohoo.ScreenQuote, issuer string) (Fund, bool) {
	ticker := strings.ToUpper(strings.TrimSpace(q.Symbol))
	if ticker == "" {
		return Fund{}, false
	}
	name := q.LongName
	if name == "" {
		name = q.ShortName
	}
	f := Fund{Ticker: ticker, Name: name, Issuer: issuer}
	if v, ok := gohoo.AsFloat(q.Raw["netExpenseRatio"]); ok && v >= 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
		f.TER = &v
	}
	if v, ok := gohoo.AsFloat(q.Raw["netAssets"]); ok && v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
		f.AUM = &v
	}
	return f, true
}

func LoadFunds(ctx context.Context, y *yahoo.Client, families []config.Family) ([]Fund, map[string]int) {
	var funds []Fund
	seen := map[string]bool{}
	listed := map[string]int{}
	for _, fam := range families {
		list, err := FetchFamily(ctx, y, fam)
		label := fam.Label
		if label == "" {
			label = fam.Name
		}
		if err != nil || len(list) == 0 {
			logx.Warnf(errs.GesNoFamily.Msg("%s (%q): %v"), label, fam.Name, errOrEmpty(err))
			continue
		}
		for _, f := range list {
			if !seen[f.Ticker] {
				seen[f.Ticker] = true
				funds = append(funds, f)
				listed[label]++
			}
		}
		logx.Infof("ETFs por gestora: %s: %d ETFs", label, listed[label])
	}
	return funds, listed
}

func errOrEmpty(err error) any {
	if err != nil {
		return err
	}
	return "Yahoo no devolvió ETFs"
}

func FetchCategories(ctx context.Context, y *yahoo.Client, tickers []string, workers int) map[string]string {
	results := gohoo.ParallelMap(ctx, tickers, workers, func(ctx context.Context, ticker string) (string, error) {
		info, err := y.Info(ctx, ticker)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(gohoo.AsString(info["category"])), nil
	})
	out := map[string]string{}
	for i, r := range results {
		if r.Err == nil && r.Value != "" {
			out[tickers[i]] = r.Value
		}
	}
	return out
}

type Options struct {
	TopN int
}

func Run(ctx context.Context, cfg config.Config, y *yahoo.Client, opt Options) error {
	q := cfg.Etfq
	topN := opt.TopN
	if topN == 0 {
		topN = q.TopN
	}
	horizons := append([]int(nil), q.HorizonsMonths...)
	sort.Ints(horizons)

	funds, listed := LoadFunds(ctx, y, q.Families)
	if len(funds) == 0 {
		return errs.GesEmpty.Errorf("Ninguna gestora devolvió ETFs.")
	}
	logx.Infof("ETFs por gestora: %d ETFs | plazos %v meses", len(funds), horizons)

	endDay := dateutil.Today()
	tickers := make([]string, len(funds))
	for i, f := range funds {
		tickers[i] = f.Ticker
	}
	days := horizons[len(horizons)-1]*31 + 60
	dl := &market.Downloader{Y: y, Workers: cfg.Data.SharesWorkers}
	prices, err := recentPrices(ctx, cfg, y, dl, tickers, endDay, days)
	if err != nil {
		return err
	}
	prices = prices.Slice(0, sort.Search(prices.Rows(), func(i int) bool { return prices.Dates[i].After(endDay) })).TrimEmptyTail().DropAllNaN()
	if prices.Rows() == 0 {
		return errs.GesEmpty.Errorf("Yahoo no devolvió precios.")
	}

	riskFree := strings.ToUpper(q.RiskFreeTicker)
	scores, excluded := etf.ScoreEtfs(prices, horizons, cfg.Actual.TradingDaysPerMonth, riskFree, q.MinVol)
	if len(scores.Rows) == 0 {
		return errs.GesEmpty.Errorf("Ningún ETF tiene historia suficiente para el plazo más largo.")
	}
	if riskFree != "" && scores.RiskFree == "" {
		logx.Warnf(errs.EtfNoRiskFree.Msg("La referencia libre de riesgo %s no está disponible: el score se calcula sin restarla"), riskFree)
	}
	logx.Infof("ETFs por gestora: %d rankeados, %d sin historia suficiente o con huecos, %d de tipo efectivo", len(scores.Rows), len(excluded), len(scores.CashLike))

	d, err := db.Open(cfg.Data.DBPath)
	if err != nil {
		return err
	}
	defer d.Close()
	ranked := make([]string, len(scores.Rows))
	for i, r := range scores.Rows {
		ranked[i] = r.Ticker
	}
	categories, err := resolveCategories(ctx, d, y, ranked, q.CategoryTTLDays, cfg.Data.SharesWorkers)
	if err != nil {
		return err
	}

	payload := Assemble(funds, scores, categories, listed, Params{Config: q, Horizons: horizons, NotRanked: len(excluded) + len(scores.CashLike)},
		dateutil.Day(prices.Dates[prices.Rows()-1]), time.Now().Format("2006-01-02T15:04:05"))
	raw, err := payload.JSON()
	if err != nil {
		return err
	}
	if err := repo.SaveLatestEtfq(d, payload.GeneratedAt, payload.AsOf, raw); err != nil {
		return err
	}
	present(payload, topN)
	return nil
}

// recentPrices arma la matriz de cierres ajustados de los últimos days días desde la caché de precios compartida. Los huecos del chart
// diario de Yahoo (el último cierre en null) se completan con barras horarias, como en la descarga directa.
func recentPrices(ctx context.Context, cfg config.Config, y *yahoo.Client, dl *market.Downloader, tickers []string, endDay time.Time, days int) (*model.Prices, error) {
	pc := pricecache.New(cfg, y)
	years := (days + 364) / 365
	res := gohoo.ParallelMap(ctx, tickers, cfg.Data.SharesWorkers, func(ctx context.Context, t string) (pricecache.Chart, error) {
		return pc.Get(ctx, t, years)
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	pc.LogSummary("ETFs por gestora")
	from, to := dateutil.Day(endDay.AddDate(0, 0, -days)), dateutil.Day(endDay.AddDate(0, 0, 1))
	var rows []model.PriceRow
	var failed []string
	for i, r := range res {
		if r.Err != nil {
			logx.Debugf("%s: sin datos de precios (%v)", tickers[i], r.Err)
			failed = append(failed, tickers[i])
			continue
		}
		for k, d := range r.Value.Dates {
			if d >= from && d < to {
				rows = append(rows, model.PriceRow{Ticker: tickers[i], Date: d, Close: r.Value.Adj[k]})
			}
		}
	}
	if len(failed) > 0 {
		logx.Infof("ETFs por gestora: %d ETFs sin precios en Yahoo", len(failed))
	}
	rows = dl.FillGaps(ctx, rows, endDay.AddDate(0, 0, 1))
	return model.FromRows(rows), nil
}

func resolveCategories(ctx context.Context, d *sql.DB, y *yahoo.Client, tickers []string, ttlDays, workers int) (map[string]string, error) {
	saved, err := repo.EtfqCategories(d)
	if err != nil {
		return nil, err
	}
	oldest := dateutil.Today().AddDate(0, 0, -ttlDays)
	out := map[string]string{}
	var todo []string
	noCategory := 0
	for _, t := range tickers {
		if s, ok := saved[t]; ok {
			if day, err := dateutil.Parse(s[1]); err == nil && !day.Before(oldest) {
				// Una categoría vacía guardada es «Yahoo no la tiene»: no se vuelve a pedir hasta que venza el TTL.
				if s[0] == "" {
					noCategory++
				} else {
					out[t] = s[0]
				}
				continue
			}
		}
		todo = append(todo, t)
	}
	if noCategory > 0 {
		logx.Debugf("ETFs por gestora: %d ETFs sin categoría en Yahoo (consultados hace menos de %d días)", noCategory, ttlDays)
	}
	if len(todo) > 0 {
		fresh := FetchCategories(ctx, y, todo, workers)
		toSave := maps.Clone(fresh)
		var missing []string
		for _, t := range todo {
			if c, ok := fresh[t]; ok {
				out[t] = c
			} else if s, ok := saved[t]; ok && s[0] != "" {
				out[t] = s[0]
			} else {
				missing = append(missing, t)
				toSave[t] = ""
			}
		}
		if err := repo.SaveEtfqCategories(d, toSave); err != nil {
			return nil, err
		}
		if len(missing) > 0 {
			logx.Warnf(errs.GesNoCategory.Msg("%d ETFs sin categoría: %s"), len(missing), strings.Join(missing[:min(len(missing), 15)], ", "))
		}
		logx.Infof("ETFs por gestora: categoría de %d ETFs descargada (%d ya estaban guardadas)", len(fresh), len(tickers)-len(todo))
	}
	return out, nil
}

func present(p Payload, topN int) {
	console.Banner(fmt.Sprintf("ETFS POR GESTORA - momentum y calidad (%d rankeados)", len(p.Rows)), 100)
	console.Line("Datos al cierre del " + p.AsOf)
	var parts []string
	for _, is := range p.Issuers {
		parts = append(parts, fmt.Sprintf("%s %d", is.Name, is.Funds))
	}
	console.Line("ETFs listados: " + strings.Join(parts, " | "))
	s := p.Settings
	console.Linef("Score final = %s%% momentum + %s%% calidad (TER y AUM dentro de su categoría). Elegibles: TER <= %s%% y AUM >= US$ %s M. Top %d:\n",
		trim((1-s.QualityWeight)*100), trim(s.QualityWeight*100), trim(s.MaxTER), trim(s.MinAumMillions), topN)
	var rows [][]string
	for _, r := range p.Rows {
		if r.Rank == nil || *r.Rank > topN {
			continue
		}
		rows = append(rows, []string{strconv.Itoa(*r.Rank), r.Ticker, r.Issuer, r.Category, fmt.Sprintf("%.1f", *r.Final),
			fmt.Sprintf("%.1f", *r.Momentum), fmt.Sprintf("%.1f", *r.Quality), optional(r.TER, "%.2f%%", 1), optional(r.AUM, "%.1f B", 1e-9)})
	}
	console.Table([]string{"#", "Ticker", "Gestora", "Categoría", "Final", "Momentum", "Calidad", "TER", "AUM"}, rows, 4)
	excluded := 0
	for _, r := range p.Rows {
		if len(r.Excluded) > 0 {
			excluded++
		}
	}
	console.Linef("\nFuera del ranking final por el filtro de TER o AUM: %d. Sin historia suficiente, con huecos o de tipo efectivo: %d.", excluded, p.NotRanked)
}

func trim(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func optional(v *float64, format string, scale float64) string {
	if v == nil {
		return "n/d"
	}
	return fmt.Sprintf(format, *v*scale)
}

// Reconstruye los cierres diarios que Yahoo deja en null en el chart diario de un ticker (con las barras horarias sí vienen).
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-02

package market

import (
	"context"
	"math"
	"sort"
	"time"

	"github.com/loc1263/gohoo"

	"github.com/loc1263/gologx"
	"topwx/internal/dateutil"
	"topwx/internal/model"
)

// maxGapDays acota qué se considera un hueco de datos y no un ticker que dejó de cotizar.
const maxGapDays = 14

type lastClose struct {
	day string
	adj float64
}

// FillGaps completa en rows los huecos finales de los tickers rezagados respecto del día más reciente (ver fillTrailingGaps) y devuelve
// las filas con los cierres agregados. to es el fin exclusivo del rango pedido.
func (dl *Downloader) FillGaps(ctx context.Context, rows []model.PriceRow, to time.Time) []model.PriceRow {
	res := FetchResult{Rows: rows}
	dl.fillTrailingGaps(ctx, &res, to)
	return res.Rows
}

// fillTrailingGaps completa los tickers cuyo último cierre diario es anterior al más reciente del lote. Cada día faltante toma el
// último cierre horario, escalado para continuar la serie ajustada (el ajuste por dividendos del chart diario no existe en el horario).
func (dl *Downloader) fillTrailingGaps(ctx context.Context, res *FetchResult, to time.Time) {
	last := map[string]lastClose{}
	newest := ""
	for _, r := range res.Rows {
		if l, ok := last[r.Ticker]; !ok || r.Date > l.day {
			last[r.Ticker] = lastClose{r.Date, r.Close}
		}
		newest = max(newest, r.Date)
	}
	if newest == "" {
		return
	}
	n, err := dateutil.Parse(newest)
	if err != nil {
		return
	}
	limit := dateutil.Day(n.AddDate(0, 0, -maxGapDays))
	var todo []string
	for t, l := range last {
		if l.day < newest && l.day >= limit {
			todo = append(todo, t)
		}
	}
	if len(todo) == 0 {
		return
	}
	sort.Strings(todo)
	out := gohoo.ParallelMap(ctx, todo, dl.Workers, func(ctx context.Context, t string) ([]model.PriceRow, error) {
		l := last[t]
		d, err := dateutil.Parse(l.day)
		if err != nil {
			return nil, err
		}
		chart, err := dl.Y.ChartRange(ctx, t, gohoo.ChartParams{Start: d, End: to.AddDate(0, 0, 1), Interval: "1h"})
		if err != nil {
			return nil, err
		}
		byDay := map[string]float64{}
		for _, b := range chart.Bars {
			if !math.IsNaN(b.AdjClose) {
				byDay[dateutil.Day(b.Date())] = b.AdjClose
			}
		}
		ratio := 1.0
		if h := byDay[l.day]; h > 0 {
			ratio = l.adj / h
		}
		var rows []model.PriceRow
		for day, c := range byDay {
			if day > l.day && day <= newest && day < dateutil.Day(to) {
				rows = append(rows, model.PriceRow{Ticker: t, Date: day, Close: c * ratio})
			}
		}
		sort.Slice(rows, func(a, b int) bool { return rows[a].Date < rows[b].Date })
		return rows, nil
	})
	filled := 0
	for k, r := range out {
		if r.Err != nil {
			gologx.Debugf("%s: no se pudo completar el hueco de precios: %v", todo[k], r.Err)
			continue
		}
		if len(r.Value) > 0 {
			filled++
			gologx.Debugf("%s: %d cierres diarios completados desde barras horarias (%s a %s)", todo[k], len(r.Value),
				r.Value[0].Date, r.Value[len(r.Value)-1].Date)
		}
		res.Rows = append(res.Rows, r.Value...)
	}
	if filled > 0 {
		gologx.Infof("Precios: %d tickers con huecos en el chart diario de Yahoo completados con barras horarias", filled)
	}
}

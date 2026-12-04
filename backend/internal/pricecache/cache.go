// Acceso a la caché de precios: Get entrega el historial de un instrumento bajando de Yahoo solo lo que falta.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package pricecache

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/loc1263/gohoo"

	"github.com/loc1263/gologx"
	"topwx/internal/config"
	"topwx/internal/yahoo"
)

// Cache es el almacén de historiales en disco de la corrida. Es seguro para uso concurrente.
type Cache struct {
	y      *yahoo.Client
	dir    string
	years  int
	maxAge time.Duration
	now    func() time.Time

	fresh, incr, full atomic.Int64
}

// New arma la caché según [price_cache]. Con la carpeta vacía no guarda nada y cada Get baja el historial completo.
func New(cfg config.Config, y *yahoo.Client) *Cache {
	pc := cfg.PriceCache
	return &Cache{y: y, dir: pc.Dir, years: pc.Years, maxAge: time.Duration(pc.MaxAgeMinutes) * time.Minute, now: time.Now}
}

// Get entrega los últimos years años del instrumento. Lo guardado se usa tal cual si se bajó hace menos de max_age_minutes; si es más
// viejo se piden los días nuevos y se suman; si el pasado cambió, no hay nada guardado o lo guardado no alcanza hacia atrás, se baja
// completo. Se descarga siempre la ventana más larga entre years y [price_cache] years, para que otra sección con más años no
// obligue a bajarlo de nuevo.
func (c *Cache) Get(ctx context.Context, ticker string, years int) (Chart, error) {
	now := c.now()
	window := max(c.years, years)
	need := now.AddDate(-years, 0, 0).Format(time.DateOnly)
	keepFrom := now.AddDate(-window, 0, 0)

	path := ""
	if c.dir != "" {
		path = chartPath(c.dir, ticker)
		if old, ok := loadChart(path); ok && old.From != "" && old.From <= need {
			if c.maxAge > 0 && now.Sub(old.Fetched) < c.maxAge {
				c.fresh.Add(1)
				return old.since(need), nil
			}
			if start, ok := old.overlapStart(); ok {
				res, err := c.y.ChartRange(ctx, ticker, gohoo.ChartParams{Start: start, Interval: "1d"})
				if err != nil {
					return Chart{}, err
				}
				if merged, ok := extend(old, res, keepFrom, now); ok {
					c.incr.Add(1)
					c.save(path, ticker, merged)
					return merged.since(need), nil
				}
				gologx.Debugf("Precios: %s cambió su historial (split o dividendo); se baja completo", ticker)
			}
		}
	}
	res, err := c.y.ChartRange(ctx, ticker, gohoo.ChartParams{Start: keepFrom, Interval: "1d"})
	if err != nil {
		return Chart{}, err
	}
	ch := chartOf(res, keepFrom, now)
	if len(ch.Dates) == 0 {
		return Chart{}, fmt.Errorf("respuesta sin precios")
	}
	c.full.Add(1)
	if path != "" {
		c.save(path, ticker, ch)
	}
	return ch.since(need), nil
}

func (c *Cache) save(path, ticker string, ch Chart) {
	if err := saveChart(path, ch); err != nil {
		gologx.Debugf("Precios: no se pudo guardar el historial de %s: %v", ticker, err)
	}
}

// LogSummary deja en el log lo que hizo la caché desde el último resumen: instrumentos servidos desde disco, completados con días
// nuevos y bajados completos.
func (c *Cache) LogSummary(section string) {
	fresh, incr, full := c.fresh.Swap(0), c.incr.Swap(0), c.full.Swap(0)
	if c.dir != "" {
		gologx.Infof("%s: precios: %d desde la caché, %d completados con días nuevos, %d bajados completos", section, fresh, incr, full)
	}
}

// Validación de los valores de la configuración: rechaza los que harían fallar una corrida con un pánico o un resultado absurdo
// (por ejemplo batch_size = 0 o months = 0) y lo dice con la clave y el valor, antes de empezar a descargar.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package config

import (
	"fmt"
	"math"
	"strings"
	"time"

	"topwx/internal/errs"
)

// problems acumula los errores de validación como «[sección] clave: motivo (valor)».
type problems []string

func (p *problems) add(section, key, why string, value any) {
	*p = append(*p, fmt.Sprintf("[%s] %s: %s (valor: %v)", section, key, why, value))
}

func (p *problems) positive(section, key string, v float64) {
	if !(v > 0) || math.IsInf(v, 0) {
		p.add(section, key, "debe ser mayor que 0", v)
	}
}

func (p *problems) atLeast0(section, key string, v float64) {
	if !(v >= 0) || math.IsInf(v, 0) {
		p.add(section, key, "no puede ser negativo", v)
	}
}

func (p *problems) fraction(section, key string, v float64) {
	if !(v >= 0 && v <= 1) {
		p.add(section, key, "debe estar entre 0 y 1", v)
	}
}

func (p *problems) filled(section, key, v string) {
	if strings.TrimSpace(v) == "" {
		p.add(section, key, "no puede estar vacío", v)
	}
}

func (p *problems) date(section, key, v string) {
	if v == "" {
		return
	}
	if _, err := time.Parse("2006-01-02", v); err != nil {
		p.add(section, key, "debe tener el formato AAAA-MM-DD", v)
	}
}

// Validate revisa los valores de toda la configuración y devuelve un único error con todo lo que está mal.
func (c Config) Validate() error {
	var p problems
	d := c.Data
	p.positive("data", "history_years", d.HistoryYears)
	p.filled("data", "db_path", d.DBPath)
	p.positive("data", "http_timeout", float64(d.HTTPTimeout))
	p.positive("data", "historical_timeout", float64(d.HistoricalTimeout))
	p.positive("data", "batch_size", float64(d.BatchSize))
	p.positive("data", "shares_workers", float64(d.SharesWorkers))
	p.atLeast0("data", "price_overlap_days", float64(d.PriceOverlapDays))
	p.atLeast0("data", "stale_days", float64(d.StaleDays))
	p.atLeast0("data", "price_drift_tolerance", d.PriceDriftTolerance)
	p.atLeast0("data", "runs_keep_days", float64(d.RunsKeepDays))
	p.atLeast0("data", "shares_ttl_days", float64(d.SharesTTLDays))
	p.atLeast0("data", "no_data_ttl_days", float64(d.NoDataTTLDays))

	b := c.Backtest
	p.date("backtest", "start_date", b.StartDate)
	p.date("backtest", "end_date", b.EndDate)
	if b.StartDate == "" {
		p.positive("backtest", "backtest_years", b.BacktestYears)
	}
	for _, y := range b.PeriodsYears {
		p.positive("backtest", "periods_years", y)
	}
	p.positive("backtest", "months", float64(b.Months))
	p.positive("backtest", "initial_capital", b.InitialCapital)
	p.positive("backtest", "top_n", float64(b.TopN))
	if !(b.Commission >= 0 && b.Commission < 1) {
		p.add("backtest", "commission", "debe ser una fracción menor que 1 (0,0005 = 0,05%)", b.Commission)
	}
	p.atLeast0("backtest", "alternates", float64(b.Alternates))
	p.positive("backtest", "trading_days_per_month", float64(b.TradingDaysPerMonth))
	if len(c.Simulation.Months) == 0 {
		p.add("simulation", "months", "debe tener al menos un plazo", c.Simulation.Months)
	}
	for _, m := range c.Simulation.Months {
		p.positive("simulation", "months", float64(m))
	}

	e := c.Etfq
	if len(e.HorizonsMonths) == 0 {
		p.add("etfq", "horizons_months", "debe tener al menos un plazo", e.HorizonsMonths)
	}
	for _, h := range e.HorizonsMonths {
		p.positive("etfq", "horizons_months", float64(h))
	}
	p.atLeast0("etfq", "min_vol", e.MinVol)
	p.positive("etfq", "top_n", float64(e.TopN))
	p.atLeast0("etfq", "max_ter", e.MaxTER)
	p.atLeast0("etfq", "min_aum_millions", e.MinAumMillions)
	p.fraction("etfq", "quality_weight", e.QualityWeight)
	if n := len(e.QualityWeights); n != 0 && n != 2 {
		p.add("etfq", "quality_weights", "debe tener 2 pesos (TER y AUM)", e.QualityWeights)
	}
	for _, w := range e.QualityWeights {
		p.atLeast0("etfq", "quality_weights", w)
	}
	p.atLeast0("etfq", "category_ttl_days", float64(e.CategoryTTLDays))

	q := c.Quant
	p.positive("quant", "top_n", float64(q.TopN))
	p.positive("quant", "vol_target", q.VolTarget)
	p.positive("quant", "w_step", q.WStep)
	p.atLeast0("quant", "w_min", q.WMin)
	if q.WMin > q.WMax {
		p.add("quant", "w_max", "no puede ser menor que w_min", q.WMax)
	}
	if !(q.SectorMax > 0 && q.SectorMax <= 1) {
		p.add("quant", "sector_max", "debe ser una fracción mayor que 0 y hasta 1", q.SectorMax)
	}
	p.fraction("quant", "mu_shrink", q.MuShrink)
	p.atLeast0("quant", "fundamentals_ttl_days", float64(q.FundamentalsTTLDays))

	ev := c.Evaluator
	p.filled("evaluator", "output", ev.Output)
	p.atLeast0("evaluator", "peers", float64(ev.Peers))
	p.fraction("evaluator", "min_coverage", ev.MinCoverage)

	v := c.Visor
	p.filled("visor", "output", v.Output)
	p.atLeast0("visor", "cap_min_billions", v.CapMinBillions)
	p.atLeast0("visor", "cap_mega_billions", v.CapMegaBillions)
	p.atLeast0("visor", "veteran_years", float64(v.VeteranYears))
	p.atLeast0("visor", "veteran_cap_min_billions", v.VeteranCapMinB)
	p.atLeast0("visor", "etf_top", float64(v.EtfTop))
	p.atLeast0("visor", "etf_aum_min_millions", v.EtfAumMinMillions)
	p.fraction("visor", "min_coverage", v.MinCoverage)

	ds := c.Desviacion
	p.filled("desviacion", "output_dir", ds.OutputDir)
	if ds.Years < 1 {
		p.add("desviacion", "years", "debe ser al menos 1", ds.Years)
	}
	p.fraction("desviacion", "min_coverage", ds.MinCoverage)

	p.atLeast0("universe", "min_cap_billions", c.Universe.MinCapBillions)
	for _, l := range c.Universe.SweepMinCapBillions {
		p.atLeast0("universe", "sweep_min_cap_billions", l)
	}

	if len(p) == 0 {
		return nil
	}
	return errs.CfgInvalid.Errorf("%d valores inválidos en la configuración:\n  %s", len(p), strings.Join(p, "\n  "))
}

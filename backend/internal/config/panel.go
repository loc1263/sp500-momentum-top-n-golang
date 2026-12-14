// Configuración de la sección Panel SP500 (topwx panel): precios, SEC, fundamentales, indicadores y carteras 13F. Los valores por
// defecto, incluida la lista de métricas XBRL y de gestores, viven en panel.toml (incrustado) para no duplicarlos en config.toml.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package config

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

//go:embed panel.toml
var panelDefaults string

// SecUserAgentEnv es la variable de entorno con el contacto que exige la SEC («Nombre correo@dominio.com»).
const SecUserAgentEnv = "SEC_USER_AGENT"

// SecUserAgentPlaceholder es el valor de fábrica de [panel.sec] user_agent: no sirve para identificarse ante la SEC.
const SecUserAgentPlaceholder = "Nombre Apellido correo@example.com"

type Panel struct {
	OutputDir       string         `toml:"output_dir" json:"output_dir"`
	ConstituentsURL string         `toml:"constituents_url" json:"constituents_url"`
	MaxFailed       int            `toml:"max_failed" json:"max_failed"`
	Prices          PanelPrices    `toml:"prices" json:"prices"`
	Sec             PanelSec       `toml:"sec" json:"sec"`
	Fundamentals    Fundamentals   `toml:"fundamentals" json:"fundamentals"`
	Indicators      Indicators     `toml:"indicators" json:"indicators"`
	Portfolios      PanelPortfolio `toml:"portfolios" json:"portfolios"`
	Screening       PanelScreening `toml:"screening" json:"screening"`
	Alerts          PanelAlerts    `toml:"alerts" json:"alerts"`
	Risk            PanelRisk      `toml:"risk" json:"risk"`
	Quality         []MetricGroup  `toml:"quality" json:"quality"`
	Value           []MetricGroup  `toml:"value" json:"value"`
	Holdings        PanelHoldings  `toml:"holdings" json:"holdings"`
}

type PanelScreening struct {
	MinSectorCompanies  int     `toml:"min_sector_companies" json:"min_sector_companies"`
	TopGeneral          int     `toml:"top_general" json:"top_general"`
	TopPerSector        int     `toml:"top_per_sector" json:"top_per_sector"`
	QualityWeight       float64 `toml:"quality_weight" json:"quality_weight"`
	ValueWeight         float64 `toml:"value_weight" json:"value_weight"`
	MinQualityGroups    int     `toml:"min_quality_groups" json:"min_quality_groups"`
	MinValueGroups      int     `toml:"min_value_groups" json:"min_value_groups"`
	StabilityQuarters   int     `toml:"stability_quarters" json:"stability_quarters"`
	MinStabilityQuarter int     `toml:"min_stability_quarters" json:"min_stability_quarters"`
}

type PanelAlerts struct {
	PEMin            float64 `toml:"pe_min" json:"pe_min"`
	FCFYieldMax      float64 `toml:"fcf_yield_max" json:"fcf_yield_max"`
	RevenueGrowthMax float64 `toml:"revenue_growth_max" json:"revenue_growth_max"`
	ROEMax           float64 `toml:"roe_max" json:"roe_max"`
	PELowFCFNeg      float64 `toml:"pe_low_fcf_negative" json:"pe_low_fcf_negative"`
}

type PanelRisk struct {
	Index               string  `toml:"index" json:"index"`
	RiskFreeMode        string  `toml:"risk_free_mode" json:"risk_free_mode"`
	RiskFreeSymbol      string  `toml:"risk_free_symbol" json:"risk_free_symbol"`
	RiskFreeFixed       float64 `toml:"risk_free_fixed" json:"risk_free_fixed"`
	TradingDaysYear     int     `toml:"trading_days_year" json:"trading_days_year"`
	MinSessions         int     `toml:"min_sessions" json:"min_sessions"`
	MinHistoryShare     float64 `toml:"min_history_share" json:"min_history_share"`
	DailyAlertThreshold float64 `toml:"daily_alert_threshold" json:"daily_alert_threshold"`
	ExtremesCount       int     `toml:"extremes_count" json:"extremes_count"`
}

// MetricGroup agrupa métricas cuyos percentiles se promedian; el puntaje de un eje es el promedio de sus grupos.
type MetricGroup struct {
	Name    string   `toml:"name" json:"name"`
	Metrics []Metric `toml:"metrics" json:"metrics"`
}

type Metric struct {
	Column         string   `toml:"column" json:"column"`
	HigherIsBetter bool     `toml:"higher_is_better" json:"higher_is_better"`
	NotApplicable  []string `toml:"not_applicable" json:"not_applicable"`
	PositiveOnly   bool     `toml:"positive_only" json:"positive_only"`
}

// PanelHoldings son los umbrales del análisis de carteras y el emparejamiento de emisores de los 13F con el S&P 500.
type PanelHoldings struct {
	ChangeTolerance float64           `toml:"change_tolerance" json:"change_tolerance"`
	MaxAgeDays      int               `toml:"max_age_days" json:"max_age_days"`
	ConsensusTop    int               `toml:"consensus_top" json:"consensus_top"`
	NameWidth13F    int               `toml:"name_width_13f" json:"name_width_13f"`
	Suffixes        []string          `toml:"suffixes" json:"suffixes"`
	Alias           map[string]string `toml:"alias" json:"alias"`
	Abbreviations   map[string]string `toml:"abbreviations" json:"abbreviations"`
}

type PanelPrices struct {
	Years      int      `toml:"years" json:"years"`
	Workers    int      `toml:"workers" json:"workers"`
	References []string `toml:"references" json:"references"`
}

type PanelSec struct {
	UserAgent   string   `toml:"user_agent" json:"-"`
	TickersURL  string   `toml:"tickers_url" json:"tickers_url"`
	FactsURL    string   `toml:"facts_url" json:"facts_url"`
	Forms       []string `toml:"forms" json:"forms"`
	Years       int      `toml:"years" json:"years"`
	Workers     int      `toml:"workers" json:"workers"`
	Retries     int      `toml:"retries" json:"retries"`
	RetryWaitMs int      `toml:"retry_wait_ms" json:"retry_wait_ms"`
	IntervalMs  int      `toml:"interval_ms" json:"interval_ms"`
	TimeoutS    int      `toml:"timeout_s" json:"timeout_s"`
}

// Contact devuelve el contacto para la SEC: la variable de entorno manda sobre config.toml; vacío si sigue el marcador.
func (s PanelSec) Contact() string {
	if v := strings.TrimSpace(os.Getenv(SecUserAgentEnv)); v != "" {
		return v
	}
	if v := strings.TrimSpace(s.UserAgent); v != "" && v != SecUserAgentPlaceholder {
		return v
	}
	return ""
}

// Fundamentals define la tabla ancha de fundamentales: los períodos por duración y las métricas con sus conceptos XBRL.
type Fundamentals struct {
	Periods []FundPeriod `toml:"periods" json:"periods"`
	Metrics []FundMetric `toml:"metrics" json:"metrics"`
}

// FundPeriod se identifica por la duración en días de los hechos de flujo.
type FundPeriod struct {
	Name    string `toml:"name" json:"name"`
	MinDays int    `toml:"min_days" json:"min_days"`
	MaxDays int    `toml:"max_days" json:"max_days"`
}

// Rango plausible de miembros del S&P 500 (hoy ~503): una lista fuera de él indica una fuente alterada o rota, y se descarta antes de
// reemplazar lo ya guardado.
const (
	IndexMinMembers = 400
	IndexMaxMembers = 600
)

// CheckIndexSize falla si n no es un tamaño plausible del índice; fuente nombra la lista revisada.
func CheckIndexSize(n int, fuente string) error {
	if n < IndexMinMembers || n > IndexMaxMembers {
		return fmt.Errorf("%s trae %d símbolos; se esperaban entre %d y %d, se descarta", fuente, n, IndexMinMembers, IndexMaxMembers)
	}
	return nil
}

// IndexMaxChange es la fracción máxima de la lista anterior que puede cambiar entre dos corridas (altas más bajas): el índice rota unas
// 20 empresas al año, así que un cambio mayor indica una fuente alterada o rota.
const IndexMaxChange = 0.10

// CheckIndexChange compara la lista nueva con la guardada en la corrida anterior. Solo juzga si la anterior es una lista completa
// (tamaño plausible): una corrida parcial (--symbols, --limit) deja menos símbolos y no sirve de referencia.
func CheckIndexChange(prev, cur []string, fuente string) error {
	if CheckIndexSize(len(prev), "") != nil {
		return nil
	}
	antes := make(map[string]bool, len(prev))
	for _, s := range prev {
		antes[s] = true
	}
	cambios := 0
	for _, s := range cur {
		if antes[s] {
			delete(antes, s)
		} else {
			cambios++
		}
	}
	cambios += len(antes)
	if max := int(float64(len(prev)) * IndexMaxChange); cambios > max {
		return fmt.Errorf("%s cambió en %d símbolos respecto de la corrida anterior (máximo %d), se descarta", fuente, cambios, max)
	}
	return nil
}

// Tipos de métrica: flow es un acumulado en un lapso (resultados, flujo de caja) y stock un valor en una fecha (balance).
const (
	KindFlow  = "flow"
	KindStock = "stock"
)

// FundMetric: los conceptos se prueban en orden y se usa el primero que tenga dato para cada período.
type FundMetric struct {
	Name     string   `toml:"name" json:"name"`
	Kind     string   `toml:"kind" json:"kind"`
	Taxonomy string   `toml:"taxonomy" json:"taxonomy"`
	Unit     string   `toml:"unit" json:"unit"`
	Concepts []string `toml:"concepts" json:"concepts"`
}

type Indicators struct {
	Decimals        int        `toml:"decimals" json:"decimals"`
	YearDays        int        `toml:"year_days" json:"year_days"`
	ToleranceDays   int        `toml:"tolerance_days" json:"tolerance_days"`
	SharesTolerance float64    `toml:"shares_tolerance" json:"shares_tolerance"`
	PSMin           float64    `toml:"ps_min" json:"ps_min"`
	PSMax           float64    `toml:"ps_max" json:"ps_max"`
	TradingDaysYear int        `toml:"trading_days_year" json:"trading_days_year"`
	HorizonsMonths  []int      `toml:"horizons_months" json:"horizons_months"`
	Positions       []Position `toml:"positions" json:"positions"`
}

// Position ubica cada trimestre fiscal: el tipo de período acumulado y cuántos días antes del cierre del año fiscal termina.
type Position struct {
	Period     string `toml:"period" json:"period"`
	DaysBefore int    `toml:"days_before" json:"days_before"`
}

type PanelPortfolio struct {
	Quarters       int       `toml:"quarters" json:"quarters"`
	Workers        int       `toml:"workers" json:"workers"`
	MinMedianPrice float64   `toml:"min_median_price" json:"min_median_price"`
	SubmissionsURL string    `toml:"submissions_url" json:"submissions_url"`
	IndexURL       string    `toml:"index_url" json:"index_url"`
	FileURL        string    `toml:"file_url" json:"file_url"`
	Managers       []Manager `toml:"managers" json:"managers"`
}

type Manager struct {
	Name   string `toml:"name" json:"name"`
	Person string `toml:"person" json:"person"`
	CIK    int64  `toml:"cik" json:"cik"`
}

// defaultPanel lee panel.toml; un error aquí es un defecto del binario y lo cubre TestPanelDefaultsLoad.
func defaultPanel() Panel {
	var c struct {
		Panel Panel `toml:"panel"`
	}
	if _, err := toml.Decode(panelDefaults, &c); err != nil {
		panic(fmt.Sprintf("panel.toml incrustado inválido: %v", err))
	}
	return c.Panel
}

func (p *problems) validatePanel(c Panel) {
	p.filled("panel", "output_dir", c.OutputDir)
	p.filled("panel", "constituents_url", c.ConstituentsURL)
	p.https("panel", "constituents_url", c.ConstituentsURL)
	p.https("panel.sec", "tickers_url", c.Sec.TickersURL)
	p.https("panel.sec", "facts_url", c.Sec.FactsURL)
	p.https("panel.portfolios", "submissions_url", c.Portfolios.SubmissionsURL)
	p.https("panel.portfolios", "index_url", c.Portfolios.IndexURL)
	p.https("panel.portfolios", "file_url", c.Portfolios.FileURL)
	p.atLeast0("panel", "max_failed", float64(c.MaxFailed))
	if c.Prices.Years < 1 {
		p.add("panel.prices", "years", "debe ser al menos 1", c.Prices.Years)
	}
	if c.Prices.Workers < 1 {
		p.add("panel.prices", "workers", "debe ser al menos 1", c.Prices.Workers)
	}
	if c.Sec.Years < 1 {
		p.add("panel.sec", "years", "debe ser al menos 1", c.Sec.Years)
	}
	if c.Sec.Workers < 1 {
		p.add("panel.sec", "workers", "debe ser al menos 1", c.Sec.Workers)
	}
	if c.Sec.Retries < 1 {
		p.add("panel.sec", "retries", "debe ser al menos 1", c.Sec.Retries)
	}
	p.atLeast0("panel.sec", "interval_ms", float64(c.Sec.IntervalMs))
	p.positive("panel.sec", "timeout_s", float64(c.Sec.TimeoutS))
	if len(c.Sec.Forms) == 0 {
		p.add("panel.sec", "forms", "no puede estar vacía", c.Sec.Forms)
	}
	if len(c.Fundamentals.Periods) == 0 || len(c.Fundamentals.Metrics) == 0 {
		p.add("panel.fundamentals", "periods/metrics", "no pueden estar vacías", "")
	}
	names := map[string]bool{}
	for _, m := range c.Fundamentals.Metrics {
		if names[m.Name] {
			p.add("panel.fundamentals.metrics", "name", "repetida", m.Name)
		}
		names[m.Name] = true
		if m.Kind != KindFlow && m.Kind != KindStock {
			p.add("panel.fundamentals.metrics", "kind", "debe ser flow o stock", m.Name+": "+m.Kind)
		}
		if len(m.Concepts) == 0 {
			p.add("panel.fundamentals.metrics", "concepts", "no puede estar vacía", m.Name)
		}
	}
	periods := map[string]bool{}
	for _, pe := range c.Fundamentals.Periods {
		periods[pe.Name] = true
	}
	if len(c.Indicators.Positions) == 0 {
		p.add("panel.indicators", "positions", "no puede estar vacía", "")
	}
	for _, pos := range c.Indicators.Positions {
		if !periods[pos.Period] {
			p.add("panel.indicators.positions", "period", "no existe en [panel.fundamentals.periods]", pos.Period)
		}
	}
	if n := len(c.Indicators.Positions); n > 0 && c.Indicators.Positions[n-1].DaysBefore != 0 {
		p.add("panel.indicators.positions", "days_before", "la última posición (cierre del año) debe tener 0", c.Indicators.Positions[n-1].DaysBefore)
	}
	p.fraction("panel.indicators", "shares_tolerance", c.Indicators.SharesTolerance)
	if c.Indicators.TradingDaysYear < 2 {
		p.add("panel.indicators", "trading_days_year", "debe ser al menos 2", c.Indicators.TradingDaysYear)
	}
	if c.Portfolios.Quarters < 1 {
		p.add("panel.portfolios", "quarters", "debe ser al menos 1", c.Portfolios.Quarters)
	}
	s := c.Screening
	if s.MinSectorCompanies < 1 || s.StabilityQuarters < 2 || s.MinStabilityQuarter < 2 || s.MinStabilityQuarter > s.StabilityQuarters {
		p.add("panel.screening", "min_sector_companies/stability_quarters", "valores fuera de rango", s)
	}
	p.atLeast0("panel.screening", "quality_weight", s.QualityWeight)
	p.atLeast0("panel.screening", "value_weight", s.ValueWeight)
	if len(c.Quality) == 0 || len(c.Value) == 0 {
		p.add("panel", "quality/value", "los ejes no pueden quedar sin grupos", "")
	}
	if c.Risk.TradingDaysYear < 2 || c.Risk.MinSessions < 2 {
		p.add("panel.risk", "trading_days_year/min_sessions", "deben ser al menos 2", c.Risk)
	}
	if c.Risk.RiskFreeMode != "irx" && c.Risk.RiskFreeMode != "fixed" {
		p.add("panel.risk", "risk_free_mode", "debe ser irx o fixed", c.Risk.RiskFreeMode)
	}
	p.atLeast0("panel.holdings", "change_tolerance", c.Holdings.ChangeTolerance)
	if c.Holdings.ConsensusTop < 1 || c.Holdings.NameWidth13F < 1 || c.Holdings.MaxAgeDays < 0 {
		p.add("panel.holdings", "consensus_top/name_width_13f/max_age_days", "valores fuera de rango", c.Holdings.ConsensusTop)
	}
	if c.Portfolios.Workers < 1 {
		p.add("panel.portfolios", "workers", "debe ser al menos 1", c.Portfolios.Workers)
	}
}

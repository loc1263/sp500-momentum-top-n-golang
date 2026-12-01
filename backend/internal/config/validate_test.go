// Pruebas de la validación de la configuración: los valores por defecto son válidos y cada regla rechaza lo suyo.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package config

import (
	"strings"
	"testing"
)

func TestDefaultsAreValid(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRejectsInvalidValuesAndListsAllOfThem(t *testing.T) {
	_, _, err := Load(write(t, "[data]\nbatch_size = 0\n[backtest]\nmonths = 0\ncommission = 1.5\n[desviacion]\nmin_coverage = 2\n"))
	if err == nil || !strings.Contains(err.Error(), "TOP-CFG-005") {
		t.Fatalf("err = %v", err)
	}
	for _, want := range []string{"4 valores inválidos", "[data] batch_size", "[backtest] months", "[backtest] commission", "[desviacion] min_coverage"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("falta %q en: %v", want, err)
		}
	}
}

func TestValidateRules(t *testing.T) {
	cases := map[string]func(*Config){
		"[data] shares_workers":             func(c *Config) { c.Data.SharesWorkers = 0 },
		"[backtest] top_n":                  func(c *Config) { c.Backtest.TopN = -1 },
		"[backtest] start_date":             func(c *Config) { c.Backtest.StartDate = "01/02/2020" },
		"[simulation] months":               func(c *Config) { c.Simulation.Months = nil },
		"[etfq] horizons_months":            func(c *Config) { c.Etfq.HorizonsMonths = nil },
		"[etfq] quality_weights":            func(c *Config) { c.Etfq.QualityWeights = []float64{1} },
		"[quant] w_max":                     func(c *Config) { c.Quant.WMin, c.Quant.WMax = 0.3, 0.2 },
		"[quant] sector_max":                func(c *Config) { c.Quant.SectorMax = 0 },
		"[desviacion] years":                func(c *Config) { c.Desviacion.Years = 0 },
		"[universe] sweep_min_cap_billions": func(c *Config) { c.Universe.SweepMinCapBillions = []float64{0, -5} },
	}
	for want, mutate := range cases {
		c := Default()
		mutate(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v", want, err)
		}
	}
	c := Default()
	c.Backtest.StartDate, c.Backtest.BacktestYears = "2020-01-01", 0
	if err := c.Validate(); err != nil {
		t.Errorf("con start_date explícito backtest_years no se usa: %v", err)
	}
}

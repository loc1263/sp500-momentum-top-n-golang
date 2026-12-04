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
	_, _, err := Load(write(t, "[data]\nbatch_size = 0\n[actual]\nmonths = 0\ntop_n = -1\n[desviacion]\nmin_coverage = 2\n"))
	if err == nil || !strings.Contains(err.Error(), "TOP-CFG-005") {
		t.Fatalf("err = %v", err)
	}
	for _, want := range []string{"4 valores inválidos", "[data] batch_size", "[actual] months", "[actual] top_n", "[desviacion] min_coverage"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("falta %q en: %v", want, err)
		}
	}
}

func TestValidateRules(t *testing.T) {
	cases := map[string]func(*Config){
		"[data] shares_workers":             func(c *Config) { c.Data.SharesWorkers = 0 },
		"[actual] top_n":                    func(c *Config) { c.Actual.TopN = -1 },
		"[etfq] horizons_months":            func(c *Config) { c.Etfq.HorizonsMonths = nil },
		"[etfq] quality_weights":            func(c *Config) { c.Etfq.QualityWeights = []float64{1} },
		"[quant] w_max":                     func(c *Config) { c.Quant.WMin, c.Quant.WMax = 0.3, 0.2 },
		"[quant] sector_max":                func(c *Config) { c.Quant.SectorMax = 0 },
		"[desviacion] years":                func(c *Config) { c.Desviacion.Years = 0 },
		"[sector] top":                      func(c *Config) { c.Sector.Top = 12 },
		"[data] historical_url":             func(c *Config) { c.Data.HistoricalURL = "http://ejemplo.org/a.csv" },
		"[panel] constituents_url":          func(c *Config) { c.Panel.ConstituentsURL = "http://ejemplo.org/a.csv" },
		"[panel.sec] facts_url":             func(c *Config) { c.Panel.Sec.FactsURL = "ftp://ejemplo.org/{cik}.json" },
		"[sector] years":                    func(c *Config) { c.Sector.Years = 1 },
		"[universe] sweep_min_cap_billions": func(c *Config) { c.Universe.SweepMinCapBillions = []float64{0, -5} },
	}
	for want, mutate := range cases {
		c := Default()
		mutate(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v", want, err)
		}
	}
}

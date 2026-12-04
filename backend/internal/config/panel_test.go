// Pruebas de la configuración del Panel SP500: valores por defecto incrustados, sobrescritura desde config.toml y config.local.toml, y
// el contacto de la SEC.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPanelDefaultsLoad(t *testing.T) {
	p := Default().Panel
	if len(p.Fundamentals.Metrics) < 30 || len(p.Fundamentals.Periods) != 4 || len(p.Indicators.Positions) != 4 || len(p.Portfolios.Managers) < 10 {
		t.Fatalf("panel.toml incompleto: %d métricas, %d períodos, %d posiciones, %d gestores",
			len(p.Fundamentals.Metrics), len(p.Fundamentals.Periods), len(p.Indicators.Positions), len(p.Portfolios.Managers))
	}
	if err := Default().Validate(); err != nil {
		t.Fatalf("los valores por defecto no validan: %v", err)
	}
	if p.Sec.UserAgent != SecUserAgentPlaceholder {
		t.Errorf("el valor de fábrica del contacto debe ser el marcador: %q", p.Sec.UserAgent)
	}
}

func TestCheckIndexSize(t *testing.T) {
	for _, n := range []int{IndexMinMembers, 503, IndexMaxMembers} {
		if err := CheckIndexSize(n, "x"); err != nil {
			t.Errorf("%d debía aceptarse: %v", n, err)
		}
	}
	for _, n := range []int{0, 3, IndexMinMembers - 1, IndexMaxMembers + 1} {
		if err := CheckIndexSize(n, "x"); err == nil {
			t.Errorf("%d debía rechazarse", n)
		}
	}
}

func TestCheckIndexChange(t *testing.T) {
	lista := func(desde, n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = "S" + strconv.Itoa(desde+i)
		}
		return out
	}
	prev := lista(0, 500)
	if err := CheckIndexChange(prev, lista(5, 500), "x"); err != nil {
		t.Errorf("5 altas y 5 bajas son una rotación normal: %v", err)
	}
	if err := CheckIndexChange(prev, lista(40, 500), "x"); err == nil {
		t.Error("40 altas y 40 bajas (16 %) debían rechazarse")
	}
	if err := CheckIndexChange(lista(0, 20), lista(100, 500), "x"); err != nil {
		t.Errorf("una lista previa parcial no sirve de referencia: %v", err)
	}
	if err := CheckIndexChange(nil, lista(0, 500), "x"); err != nil {
		t.Errorf("sin lista previa no hay con qué comparar: %v", err)
	}
}

func TestPanelSecContact(t *testing.T) {
	t.Setenv(SecUserAgentEnv, "")
	s := Default().Panel.Sec
	if s.Contact() != "" {
		t.Errorf("con el marcador no hay contacto: %q", s.Contact())
	}
	s.UserAgent = "Ana Pérez ana@example.org"
	if s.Contact() != "Ana Pérez ana@example.org" {
		t.Errorf("contact = %q", s.Contact())
	}
	t.Setenv(SecUserAgentEnv, "  Luis Test luis@example.org ")
	if s.Contact() != "Luis Test luis@example.org" {
		t.Errorf("la variable de entorno manda: %q", s.Contact())
	}
}

func TestPanelOverrideAndLocalFile(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(main, []byte("[panel]\nmax_failed = 9\n[panel.sec]\ninterval_ms = 200\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, LocalFile), []byte("[panel.sec]\nuser_agent = \"Local Dev local@example.org\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := Load(main)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Panel.MaxFailed != 9 || cfg.Panel.Sec.IntervalMs != 200 || cfg.Panel.Sec.Workers != 8 {
		t.Errorf("override por clave: %+v", cfg.Panel.Sec)
	}
	if cfg.Panel.Sec.UserAgent != "Local Dev local@example.org" || len(cfg.Panel.Fundamentals.Metrics) < 30 {
		t.Errorf("config.local.toml o los defaults de panel.toml: %+v", cfg.Panel.Sec)
	}
}

func TestPanelRejectsUnknownKeysInLocalFile(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "config.toml")
	_ = os.WriteFile(main, []byte(""), 0o644)
	_ = os.WriteFile(filepath.Join(dir, LocalFile), []byte("[panel.sec]\nuseragent = \"x\"\n"), 0o644)
	if _, _, err := Load(main); err == nil || !strings.Contains(err.Error(), "[panel.sec]") {
		t.Errorf("err = %v", err)
	}
}

func TestPanelValidateRules(t *testing.T) {
	cases := map[string]func(*Config){
		"[panel.prices] years":                     func(c *Config) { c.Panel.Prices.Years = 0 },
		"[panel.sec] workers":                      func(c *Config) { c.Panel.Sec.Workers = 0 },
		"[panel.fundamentals.metrics] kind":        func(c *Config) { c.Panel.Fundamentals.Metrics[0].Kind = "otro" },
		"[panel.indicators.positions] period":      func(c *Config) { c.Panel.Indicators.Positions[0].Period = "X" },
		"[panel.indicators.positions] days_before": func(c *Config) { c.Panel.Indicators.Positions[3].DaysBefore = 5 },
		"[panel.portfolios] quarters":              func(c *Config) { c.Panel.Portfolios.Quarters = 0 },
	}
	for want, mutate := range cases {
		c := Default()
		mutate(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v", want, err)
		}
	}
}

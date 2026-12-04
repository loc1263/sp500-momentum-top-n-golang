// Universos del canal: S&P 500 (Wikipedia), ETF (los de la sección «ETFs por gestora») e IPSA (lista fija incluida en el binario) y su
// capitalización de mercado.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package desviacion

import (
	"context"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/loc1263/gohoo"

	"github.com/loc1263/gologx"
	"topwx/internal/config"
	"topwx/internal/db"
	"topwx/internal/etfq"
	"topwx/internal/market"
	"topwx/internal/repo"
	"topwx/internal/yahoo"
)

//go:embed ipsa_lista.csv
var listaIPSA string

// Empresa es un instrumento del universo; Sector lleva la categoría en los ETF. MCap es NaN si no hay dato.
type Empresa struct {
	Ticker, YF, Name, Sector string
	MCap                     float64
}

// Universo describe un conjunto de instrumentos y cómo se ordena y presenta su ranking.
type Universo struct {
	ID     string
	Label  string
	Moneda string
	// ETF ordena por z logarítmico y no pide capitalización.
	ETF   bool
	lista func(ctx context.Context, cfg config.Config) ([]Empresa, error)
}

// Universos son los tres que publica el sitio, en el orden en que se muestran.
var Universos = []Universo{
	{ID: "sp500", Label: "S&P 500", Moneda: "USD", lista: listaSP500},
	{ID: "etf", Label: "ETF", Moneda: "USD", ETF: true, lista: listaETFGestoras},
	{ID: "ipsa", Label: "IPSA (Chile)", Moneda: "CLP", lista: func(context.Context, config.Config) ([]Empresa, error) {
		return parseLista(listaIPSA, true)
	}},
}

// listaETFGestoras toma los ETF del último reporte de «ETFs por gestora» (topwx etfq), con su categoría de Yahoo.
func listaETFGestoras(_ context.Context, cfg config.Config) ([]Empresa, error) {
	d, err := db.Open(cfg.Data.DBPath)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	raw, err := repo.LatestEtfq(d)
	if err != nil {
		return nil, err
	}
	return empresasETF(raw)
}

// empresasETF convierte el reporte guardado de etfq en la lista del universo; sin reporte pide correr topwx etfq.
func empresasETF(raw json.RawMessage) ([]Empresa, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("no hay reporte de ETFs por gestora: corre topwx etfq (o el pipeline) antes")
	}
	var p etfq.Payload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("el reporte de ETFs por gestora no es válido: %w", err)
	}
	out := make([]Empresa, 0, len(p.Rows))
	for _, r := range p.Rows {
		out = append(out, Empresa{Ticker: r.Ticker, YF: r.Ticker, Name: r.Name, Sector: r.Category, MCap: math.NaN()})
	}
	return out, nil
}

// parseLista lee una lista fija (ticker, nombre, sector); los tickers de Santiago conservan el sufijo .SN.
func parseLista(texto string, santiago bool) ([]Empresa, error) {
	filas, err := csv.NewReader(strings.NewReader(texto)).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Empresa
	for _, r := range filas[1:] {
		if len(r) < 3 {
			continue
		}
		yf := r[0]
		if !santiago {
			yf = strings.ReplaceAll(yf, ".", "-")
		}
		out = append(out, Empresa{Ticker: r[0], YF: yf, Name: r[1], Sector: r[2], MCap: math.NaN()})
	}
	return out, nil
}

// listaSP500 lee la tabla vigente de Wikipedia: símbolo, nombre y sector GICS.
func listaSP500(_ context.Context, cfg config.Config) ([]Empresa, error) {
	d := cfg.Data
	page, err := market.GetText(d.WikipediaURL, d.UserAgent, time.Duration(d.HTTPTimeout)*time.Second)
	if err != nil {
		return nil, err
	}
	tables, err := market.ParseTables(strings.NewReader(page))
	if err != nil {
		return nil, err
	}
	for _, t := range tables {
		if len(t.Rows) == 0 {
			continue
		}
		cab := t.Rows[0].Cells
		sym, nom, sec := slices.Index(cab, "Symbol"), slices.Index(cab, "Security"), slices.Index(cab, "GICS Sector")
		if sym < 0 || nom < 0 || sec < 0 {
			continue
		}
		var out []Empresa
		for _, r := range t.Rows[1:] {
			if r.Header || len(r.Cells) <= max(sym, nom, sec) || r.Cells[sym] == "" {
				continue
			}
			tk := r.Cells[sym]
			out = append(out, Empresa{Ticker: tk, YF: strings.ReplaceAll(tk, ".", "-"), Name: r.Cells[nom], Sector: r.Cells[sec], MCap: math.NaN()})
		}
		if len(out) > 0 {
			return out, nil
		}
	}
	return nil, fmt.Errorf("no se encontró la tabla del S&P 500 (Symbol, Security, GICS Sector) en Wikipedia")
}

// capitalizaciones pide las cotizaciones por lotes y completa MCap; los que no responden quedan en NaN.
func capitalizaciones(ctx context.Context, y *yahoo.Client, emp []Empresa) {
	idx := map[string]int{}
	for i, e := range emp {
		idx[e.YF] = i
	}
	for i := 0; i < len(emp); i += gohoo.QuoteBatchSize {
		fin := min(i+gohoo.QuoteBatchSize, len(emp))
		syms := make([]string, 0, fin-i)
		for _, e := range emp[i:fin] {
			syms = append(syms, e.YF)
		}
		qs, err := y.Quotes(ctx, syms)
		if err != nil {
			gologx.Debugf("Desviación: cotizaciones %d-%d: %v", i, fin, err)
		}
		for _, q := range qs {
			if j, ok := idx[q.Symbol]; ok && q.MarketCap > 0 {
				emp[j].MCap = q.MarketCap
			}
		}
	}
}

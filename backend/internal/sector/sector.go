// Corrida de Sectores: baja los precios diarios de los 11 ETF sectoriales SPDR y del SPY, calcula la señal de rotación mensual y el
// seguimiento de tendencia, y escribe el JSON que lee topwx site.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package sector

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/loc1263/gohoo"

	"github.com/loc1263/gologx"
	"topwx/internal/config"
	"topwx/internal/errs"
	"topwx/internal/pricecache"
	"topwx/internal/yahoo"
)

// Bench es el benchmark de comparación.
const Bench = "SPY"

// Tickers son los 11 sectores SPDR. XLRE existe desde 2015 y XLC desde 2018: antes de cumplir los meses de la señal no entran al ranking.
var Tickers = []string{"XLB", "XLC", "XLE", "XLF", "XLI", "XLK", "XLP", "XLRE", "XLU", "XLV", "XLY"}

// Nombres son los sectores que representa cada ETF.
var Nombres = map[string]string{
	"XLB": "Materiales", "XLC": "Comunicaciones", "XLE": "Energía", "XLF": "Financieros",
	"XLI": "Industriales", "XLK": "Tecnología", "XLP": "Consumo básico", "XLRE": "Inmobiliario",
	"XLU": "Servicios públicos", "XLV": "Salud", "XLY": "Consumo discrecional",
}

// Payload es el JSON de la página: el seguimiento de tendencia más la señal mensual.
type Payload struct {
	Generado string `json:"generado"`
	Tendencia
	Senal Senal `json:"senal"`
}

// Run baja los precios, calcula y guarda el resultado en cfg.Sector.Output.
func Run(ctx context.Context, cfg config.Config, y *yahoo.Client) (*Payload, error) {
	diarias, err := descargar(ctx, cfg, y)
	if err != nil {
		return nil, err
	}
	p, err := calcular(cfg.Sector, diarias)
	if err != nil {
		return nil, errs.SecCalculo.Errorf("%v", err)
	}
	if err := escribir(cfg.Sector.Output, p); err != nil {
		return nil, err
	}
	gologx.Infof("Sectores: %d sectores al cierre del %s, señal del cierre %s: %s", len(p.Sectores), p.Ultima, p.Senal.Cierre, p.Senal.accion())
	return p, nil
}

// accion resume la señal para el log.
func (s Senal) accion() string {
	if s.Rotar {
		return s.Actual + " -> " + s.Nueva
	}
	return "mantener " + s.Actual
}

// Table devuelve la tabla que imprime el comando al terminar: datos al cierre, sectores y señal.
func (p *Payload) Table() ([]string, [][]string) {
	return []string{"Datos al", "Sectores", "Señal del cierre", "Acción"},
		[][]string{{p.Ultima, strconv.Itoa(len(p.Sectores)), p.Senal.Cierre, p.Senal.accion()}}
}

func descargar(ctx context.Context, cfg config.Config, y *yahoo.Client) (map[string]Serie, error) {
	todos := append([]string{Bench}, Tickers...)
	gologx.Infof("Sectores: bajando %d años de precios diarios de %d ETF...", cfg.Sector.Years, len(todos))
	pc := pricecache.New(cfg, y)
	res := gohoo.ParallelMap(ctx, todos, cfg.Data.SharesWorkers, func(ctx context.Context, tk string) (Serie, error) {
		ch, err := pc.Get(ctx, tk, cfg.Sector.Years)
		if err != nil {
			return nil, err
		}
		s := make(Serie, len(ch.Dates))
		for i, d := range ch.Dates {
			s[d] = ch.Adj[i]
		}
		return s, nil
	})
	pc.LogSummary("Sectores")
	diarias := map[string]Serie{}
	var sinDatos []string
	for i, r := range res {
		if r.Err != nil || len(r.Value) == 0 {
			gologx.Debugf("Sectores: sin precios de %s: %v", todos[i], r.Err)
			sinDatos = append(sinDatos, todos[i])
			continue
		}
		diarias[todos[i]] = r.Value
	}
	if len(sinDatos) > 0 {
		sort.Strings(sinDatos)
		gologx.Warnf(errs.SecSinDatos.Msg("sin precios de %d de %d ETF: %s"), len(sinDatos), len(todos), strings.Join(sinDatos, ", "))
	}
	if diarias[Bench] == nil {
		return nil, errs.SecPocos.Errorf("sin precios del benchmark %s", Bench)
	}
	if conDatos := len(diarias) - 1; float64(conDatos) < cfg.Sector.MinCoverage*float64(len(Tickers)) {
		return nil, errs.SecPocos.Errorf("solo %d de %d sectores tienen datos (mínimo %.0f%%)", conDatos, len(Tickers), cfg.Sector.MinCoverage*100)
	}
	return diarias, nil
}

// calcular arma el resultado a partir de los precios diarios; separado de la descarga para poder probarlo.
func calcular(c config.Sector, diarias map[string]Serie) (*Payload, error) {
	t, err := calcularTendencia(Tickers, Bench, diarias)
	if err != nil {
		return nil, err
	}
	s, err := calcularSenal(Tickers, Bench, diarias, c.Lookback, c.Top)
	if err != nil {
		return nil, err
	}
	return &Payload{Generado: ahora().Format("2006-01-02 15:04"), Tendencia: t, Senal: s}, nil
}

// escribir reemplaza el archivo de una vez; ante un error a medio camino no queda un JSON a medias.
func escribir(path string, p *Payload) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".nuevo"
	if err := os.WriteFile(tmp, bytes.TrimRight(buf.Bytes(), "\n"), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

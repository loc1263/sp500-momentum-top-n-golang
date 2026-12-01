// Corrida del canal de desviación estándar: baja los precios de cada universo, calcula ambos canales y escribe los JSON del sitio.
//
// Por universo deja <dir>/<id>/index.json (tabla) y <dir>/<id>/series/<TICKER>.json (gráfico de cada instrumento).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package desviacion

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/loc1263/gohoo"

	"topwx/internal/config"
	"topwx/internal/errs"
	"topwx/internal/logx"
	"topwx/internal/yahoo"
)

// Payload es index.json de un universo.
type Payload struct {
	Generado string `json:"generado"`
	ID       string `json:"id"`
	Label    string `json:"label"`
	Moneda   string `json:"moneda"`
	ETF      bool   `json:"etf"`
	N        int    `json:"N"`
	Rows     []Fila `json:"rows"`
}

// Resultado de un universo ya calculado.
type Resultado struct {
	Payload Payload
	Series  map[string]*Serie
}

type precios struct {
	fechas []string
	px     []float64
}

// Run procesa los universos; si uno falla se avisa y se sigue con los demás, y solo es error que ninguno quede listo.
func Run(ctx context.Context, cfg config.Config, y *yahoo.Client) error {
	dir := cfg.Desviacion.OutputDir
	listos := 0
	for _, u := range Universos {
		r, err := calcularUniverso(ctx, cfg, y, u)
		if err != nil {
			logx.Warnf(errs.DesUniverso.Msg("%s: %v"), u.Label, err)
			continue
		}
		if err := escribir(filepath.Join(dir, u.ID), r); err != nil {
			return err
		}
		listos++
		logx.Infof("Desviación: %s: %d instrumentos guardados en %s", u.Label, len(r.Payload.Rows), filepath.Join(dir, u.ID))
	}
	if listos == 0 {
		return errs.DesTodos.Errorf("no se pudo calcular ningún universo")
	}
	return nil
}

func calcularUniverso(ctx context.Context, cfg config.Config, y *yahoo.Client, u Universo) (*Resultado, error) {
	emp, err := u.lista(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("lista del universo: %w", err)
	}
	if len(emp) == 0 {
		return nil, fmt.Errorf("lista vacía")
	}
	if !u.ETF {
		capitalizaciones(ctx, y, emp)
	}
	logx.Infof("Desviación: %s: bajando %d años de precios de %d instrumentos...", u.Label, cfg.Desviacion.Years, len(emp))
	desde := time.Now().AddDate(-cfg.Desviacion.Years, 0, 0)
	res := gohoo.ParallelMap(ctx, emp, cfg.Data.SharesWorkers, func(ctx context.Context, e Empresa) (precios, error) {
		r, err := y.ChartRange(ctx, e.YF, gohoo.ChartParams{Start: desde, Interval: "1d"})
		if err != nil {
			return precios{}, err
		}
		var p precios
		for _, b := range r.AutoAdjusted() {
			if math.IsNaN(b.Close) {
				continue
			}
			p.fechas = append(p.fechas, b.Time.Format(time.DateOnly))
			p.px = append(p.px, b.Close)
		}
		return p, nil
	})

	filas := []Fila{}
	series := map[string]*Serie{}
	var sinDatos, cortos, invalidos []string
	for i, r := range res {
		e := emp[i]
		if r.Err != nil {
			logx.Debugf("Desviación: sin precios de %s: %v", e.Ticker, r.Err)
			sinDatos = append(sinDatos, e.Ticker)
			continue
		}
		n := min(SesionesLargo, len(r.Value.px))
		if n < MinSesiones {
			cortos = append(cortos, e.Ticker)
			continue
		}
		f, s := Calcular(e, r.Value.fechas, r.Value.px, n)
		if !f.Valida() {
			invalidos = append(invalidos, e.Ticker)
			continue
		}
		filas = append(filas, f)
		series[e.Ticker] = s
	}
	if len(sinDatos) > 0 {
		sort.Strings(sinDatos)
		logx.Warnf(errs.DesSinDatos.Msg("%s: sin precios de %d de %d instrumentos: %s"), u.Label, len(sinDatos), len(emp), strings.Join(sinDatos, ", "))
	}
	if len(cortos) > 0 {
		logx.Infof("Desviación: %s: omitidos por tener menos de %d sesiones: %s", u.Label, MinSesiones, strings.Join(cortos, ", "))
	}
	if len(invalidos) > 0 {
		logx.Infof("Desviación: %s: omitidos por precio plano o no positivo (sin canal calculable): %s", u.Label, strings.Join(invalidos, ", "))
	}
	if conDatos := len(emp) - len(sinDatos); float64(conDatos) < cfg.Desviacion.MinCoverage*float64(len(emp)) {
		return nil, errs.DesPocos.Errorf("solo %d de %d instrumentos tienen datos (mínimo %.0f%%)", conDatos, len(emp), cfg.Desviacion.MinCoverage*100)
	}
	if len(filas) == 0 {
		return nil, fmt.Errorf("ningún instrumento con %d sesiones o más", MinSesiones)
	}
	ordenar(filas, u.ETF)
	return &Resultado{Series: series, Payload: Payload{
		Generado: time.Now().Format("2006-01-02 15:04"), ID: u.ID, Label: u.Label, Moneda: u.Moneda, ETF: u.ETF, N: SesionesLargo, Rows: filas,
	}}, nil
}

// ordenar deja primero al instrumento más barato respecto de su canal y numera el ranking. En los ETF (índices exponenciales)
// la referencia es el z logarítmico.
func ordenar(filas []Fila, porLog bool) {
	sort.SliceStable(filas, func(i, j int) bool {
		if porLog {
			return filas[i].ZLog < filas[j].ZLog
		}
		return filas[i].Z < filas[j].Z
	})
	for i := range filas {
		filas[i].Rank = i + 1
	}
}

// escribir reemplaza <dir> por el resultado nuevo; ante un error a medio camino no queda una mezcla de corridas.
func escribir(dir string, r *Resultado) error {
	tmp := dir + ".nuevo"
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(tmp, "index.json"), r.Payload); err != nil {
		return err
	}
	for t, s := range r.Series {
		if err := writeJSON(filepath.Join(tmp, "series", t+".json"), s); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return os.Rename(tmp, dir)
}

func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, bytes.TrimRight(buf.Bytes(), "\n"), 0o644)
}

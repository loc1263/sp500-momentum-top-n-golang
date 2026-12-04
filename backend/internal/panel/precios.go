// Etapa de precios: baja de Yahoo Finance los precios diarios (Close sin ajustar y AdjClose con dividendos) y los splits de las empresas
// del S&P 500, más las referencias de mercado (el índice y la tasa de las letras del Tesoro).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"context"
	"encoding/csv"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/loc1263/gohoo"

	"topwx/internal/config"
	"topwx/internal/errs"
	"topwx/internal/logx"
	"topwx/internal/pricecache"
	"topwx/internal/yahoo"
)

const decimalesPrecio = 4

// serie son los precios de un símbolo: una fila por sesión con cierre, y los splits como razón (nuevas por cada vieja acción).
type serie struct {
	fechas []string
	close  []float64
	adj    []float64
	splits [][2]string // fecha, razón
}

// seriePrecios convierte el historial de la caché de precios; ya viene sin las sesiones con cierre o cierre ajustado incompletos.
func seriePrecios(ch pricecache.Chart) serie {
	s := serie{fechas: ch.Dates, close: ch.Close, adj: ch.Adj}
	for d, ratio := range ch.Splits {
		s.splits = append(s.splits, [2]string{d, strconv.FormatFloat(ratio, 'f', -1, 64)})
	}
	sort.Slice(s.splits, func(i, j int) bool { return s.splits[i][0] < s.splits[j][0] })
	return s
}

func descargarSerie(ctx context.Context, pc *pricecache.Cache, cfg config.Config, simbolo string) (serie, error) {
	ch, err := pc.Get(ctx, simboloYahoo(simbolo), cfg.Panel.Prices.Years)
	if err != nil {
		return serie{}, err
	}
	return seriePrecios(ch), nil
}

// maxAvisosAtrasados es cuántos símbolos desactualizados se detallan uno a uno; si hay más se resumen en un solo aviso.
const maxAvisosAtrasados = 10

// fechaModa es la fecha de último precio más frecuente (en un empate, la más reciente). Un símbolo adelantado o atrasado no mueve la
// referencia, a diferencia del máximo, que marcaría como atrasado a todo el resto.
func fechaModa(fechas []string) string {
	n := map[string]int{}
	moda := ""
	for _, f := range fechas {
		n[f]++
		if n[f] > n[moda] || (n[f] == n[moda] && f > moda) {
			moda = f
		}
	}
	return moda
}

func fmtPrecio(x float64) string { return strconv.FormatFloat(x, 'f', decimalesPrecio, 64) }

// Precios corre la etapa y escribe precios, splits, referencias y empresas.
func Precios(ctx context.Context, cfg config.Config, y *yahoo.Client, o Opciones) (Informe, error) {
	inicio := time.Now()
	es, err := empresas(ctx, cfg, o)
	if err != nil {
		return Informe{}, fmt.Errorf("lista de empresas: %w", err)
	}
	pc := cfg.Panel.Prices
	if o.Anios > 0 {
		pc.Years = o.Anios
		cfg.Panel.Prices = pc
	}
	syms := simbolos(es)
	logx.Infof("Panel: precios: %d símbolos, %d años, %d goroutines", len(syms), pc.Years, pc.Workers)
	cache := pricecache.New(cfg, y)
	res := gohoo.ParallelMap(ctx, syms, pc.Workers, func(ctx context.Context, s string) (serie, error) { return descargarSerie(ctx, cache, cfg, s) })

	type par struct {
		simbolo string
		s       serie
	}
	var ok []par
	var fallidos []string
	for i, r := range res {
		if r.Err != nil {
			m := fmt.Sprintf("%s: %v", syms[i], r.Err)
			logx.Debugf("Panel: precios: %s", m)
			fallidos = append(fallidos, m)
			continue
		}
		logx.Debugf("Panel: precios: %s: %d filas, %d splits", syms[i], len(r.Value.fechas), len(r.Value.splits))
		ok = append(ok, par{syms[i], r.Value})
	}
	sort.Strings(fallidos)
	if len(fallidos) > cfg.Panel.MaxFailed {
		return Informe{}, errs.PanPocos.Errorf("precios: %d símbolos fallidos (máximo %d), p. ej. %s", len(fallidos), cfg.Panel.MaxFailed, fallidos[0])
	}
	if len(fallidos) > 0 {
		logx.Warnf(errs.PanSinDatos.Msg("precios: %d símbolos sin datos: %v"), len(fallidos), fallidos)
	}

	// Referencias: si alguna falla, el análisis usa su alternativa y queda un aviso.
	var refs []par
	var avisos []string
	for _, r := range pc.References {
		s, err := descargarSerie(ctx, cache, cfg, r)
		if err != nil {
			m := fmt.Sprintf("referencia %s: %v", r, err)
			logx.Warnf(errs.PanSinDatos.Msg("%s"), m)
			avisos = append(avisos, m)
			continue
		}
		refs = append(refs, par{r, s})
	}

	sort.Slice(ok, func(i, j int) bool { return ok[i].simbolo < ok[j].simbolo })
	nFilas, nSplits := 0, 0
	rutaPrecios, rutaSplits := o.Ruta(cfg, FilePrecios), o.Ruta(cfg, FileSplits)
	if err := escribirCSV(rutaPrecios, func(w *csv.Writer) error {
		_ = w.Write([]string{"Symbol", "Date", "Close", "AdjClose"})
		for _, p := range ok {
			for i, d := range p.s.fechas {
				if err := w.Write([]string{p.simbolo, d, fmtPrecio(p.s.close[i]), fmtPrecio(p.s.adj[i])}); err != nil {
					return err
				}
			}
			nFilas += len(p.s.fechas)
		}
		return nil
	}); err != nil {
		return Informe{}, err
	}
	if err := escribirCSV(rutaSplits, func(w *csv.Writer) error {
		_ = w.Write([]string{"Symbol", "Date", "Ratio"})
		for _, p := range ok {
			for _, sp := range p.s.splits {
				if err := w.Write([]string{p.simbolo, sp[0], sp[1]}); err != nil {
					return err
				}
			}
			nSplits += len(p.s.splits)
		}
		return nil
	}); err != nil {
		return Informe{}, err
	}
	rutaRefs := o.Ruta(cfg, FileReferencias)
	if err := escribirCSV(rutaRefs, func(w *csv.Writer) error {
		_ = w.Write([]string{"Symbol", "Date", "Close", "AdjClose"})
		for _, p := range refs {
			for i, d := range p.s.fechas {
				if err := w.Write([]string{p.simbolo, d, fmtPrecio(p.s.close[i]), fmtPrecio(p.s.adj[i])}); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return Informe{}, err
	}
	rutaEmpresas := o.Ruta(cfg, FileEmpresas)
	if err := guardarEmpresas(rutaEmpresas, es); err != nil {
		return Informe{}, err
	}

	// Un símbolo cuyo último precio es anterior al de la mayoría (p. ej. sin cierres tras un split) queda desactualizado.
	ultimas := make([]string, len(ok))
	for i, p := range ok {
		ultimas[i] = p.s.fechas[len(p.s.fechas)-1]
	}
	referencia := fechaModa(ultimas)
	var atrasados []string
	for i, p := range ok {
		if ultimas[i] < referencia {
			atrasados = append(atrasados, fmt.Sprintf("%s: último precio %s, el resto llega al %s", p.simbolo, ultimas[i], referencia))
		}
	}
	if len(atrasados) > maxAvisosAtrasados {
		atrasados = []string{fmt.Sprintf("%d símbolos con el último precio anterior al %s, p. ej. %s", len(atrasados), referencia, atrasados[0])}
	}
	for _, m := range atrasados {
		logx.Warnf(errs.PanDato.Msg("%s"), m)
		avisos = append(avisos, m)
	}
	cache.LogSummary("Panel")
	logx.Infof("Panel: precios: %s filas en %s, %s splits en %s, %d fallidos", miles(nFilas), rutaPrecios, miles(nSplits), rutaSplits, len(fallidos))
	return Informe{
		Etapa: "precios", Procesados: len(ok), Fallidos: fallidos, Avisos: avisos, Duracion: time.Since(inicio),
		Detalle: []string{
			fmt.Sprintf("%s filas → %s", miles(nFilas), rutaPrecios),
			fmt.Sprintf("%s splits → %s", miles(nSplits), rutaSplits),
			fmt.Sprintf("%s empresas con sector → %s", miles(len(es)), rutaEmpresas),
			fmt.Sprintf("%d referencias de mercado → %s", len(refs), rutaRefs),
		},
	}, nil
}

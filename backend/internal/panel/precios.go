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
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/loc1263/gohoo"

	"topwx/internal/config"
	"topwx/internal/errs"
	"topwx/internal/logx"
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

// seriePrecios convierte la respuesta de Yahoo. Se omiten las sesiones sin cierre o sin cierre ajustado (datos incompletos); el
// recuento queda en el log del llamador.
func seriePrecios(r *gohoo.ChartResult) serie {
	var s serie
	for _, b := range r.Bars {
		if math.IsNaN(b.Close) || math.IsNaN(b.AdjClose) {
			continue
		}
		s.fechas = append(s.fechas, b.Time.UTC().Format(fecha))
		s.close = append(s.close, b.Close)
		s.adj = append(s.adj, b.AdjClose)
	}
	for d, ratio := range r.Splits {
		s.splits = append(s.splits, [2]string{d, strconv.FormatFloat(ratio, 'f', -1, 64)})
	}
	sort.Slice(s.splits, func(i, j int) bool { return s.splits[i][0] < s.splits[j][0] })
	return s
}

func descargarSerie(ctx context.Context, y *yahoo.Client, cfg config.Config, simbolo string) (serie, error) {
	r, err := y.ChartRange(ctx, simboloYahoo(simbolo), gohoo.ChartParams{Range: fmt.Sprintf("%dy", cfg.Panel.Prices.Years), Interval: "1d"})
	if err != nil {
		return serie{}, err
	}
	s := seriePrecios(r)
	if len(s.fechas) == 0 {
		return serie{}, fmt.Errorf("respuesta sin precios")
	}
	return s, nil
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
	res := gohoo.ParallelMap(ctx, syms, pc.Workers, func(ctx context.Context, s string) (serie, error) { return descargarSerie(ctx, y, cfg, s) })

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
		s, err := descargarSerie(ctx, y, cfg, r)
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

	// Un símbolo cuyo último precio es anterior al del resto (p. ej. sin cierres tras un split) queda desactualizado.
	masReciente := ""
	for _, p := range ok {
		if u := p.s.fechas[len(p.s.fechas)-1]; u > masReciente {
			masReciente = u
		}
	}
	for _, p := range ok {
		if u := p.s.fechas[len(p.s.fechas)-1]; u < masReciente {
			m := fmt.Sprintf("%s: último precio %s, el resto llega al %s", p.simbolo, u, masReciente)
			logx.Warnf(errs.PanDato.Msg("%s"), m)
			avisos = append(avisos, m)
		}
	}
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

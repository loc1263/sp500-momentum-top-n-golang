// Etapa de indicadores: calcula, sin descargar nada, los indicadores por trimestre fiscal y la valoración actual de cada empresa a
// partir de los archivos de las etapas de precios y SEC.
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
	"strings"
	"time"

	"github.com/loc1263/gologx"
	"topwx/internal/config"
	"topwx/internal/errs"
)

func formatear(x float64, f formato, decimales int) string {
	if esNaN(x) {
		return ""
	}
	if f == monto {
		return strconv.FormatFloat(x, 'f', 0, 64)
	}
	return strconv.FormatFloat(x, 'f', decimales, 64)
}

// Indicadores corre la etapa y escribe sp500_indicadores.csv y sp500_valoracion.csv.
func Indicadores(_ context.Context, cfg config.Config, o Opciones) (Informe, error) {
	inicio := time.Now()
	ind := cfg.Panel.Indicators
	gologx.Infof("Panel: indicadores: lectura de los archivos de entrada")

	col, grupos, err := leerFundamentales(o.Ruta(cfg, FileFundamentales))
	if err != nil {
		return Informe{}, errs.PanFaltaEntrada.Errorf("%v", err)
	}
	trimestre, ok := periodoPorNombre(cfg.Panel.Fundamentals.Periods, ind.Positions[0].Period)
	if !ok {
		return Informe{}, fmt.Errorf("el primer período de [panel.indicators] positions no existe en [panel.fundamentals] periods")
	}
	acc, err := leerAcciones(o.Ruta(cfg, FileAcciones), trimestre)
	if err != nil {
		return Informe{}, errs.PanFaltaEntrada.Errorf("%v", err)
	}
	precios, err := leerPrecios(o.Ruta(cfg, FilePrecios))
	if err != nil {
		return Informe{}, errs.PanFaltaEntrada.Errorf("%v", err)
	}
	splits, err := leerSplits(o.Ruta(cfg, FileSplits))
	if err != nil {
		return Informe{}, errs.PanFaltaEntrada.Errorf("%v", err)
	}
	e := &entradasValoracion{col: col, precios: precios, splits: splits, acc: acc}
	gologx.Infof("Panel: indicadores: %d símbolos con fundamentales", len(grupos))

	var valoraciones []*valoracion
	var omitidos []string
	var sinCap [][]string
	nPeriodos := 0
	rutaInd, rutaVal := o.Ruta(cfg, FileIndicadores), o.Ruta(cfg, FileValoracion)
	err = escribirCSV(rutaInd, func(w *csv.Writer) error {
		cab := []string{"Symbol", "PeriodEnd", "FiscalPeriod"}
		for _, c := range columnasIndicadores {
			cab = append(cab, c.nombre)
		}
		_ = w.Write(cab)
		for _, g := range grupos {
			calculados := calcularPeriodos(ind, col, g.filas)
			for _, p := range calculados {
				fila := []string{g.simbolo, p.fin.Format(fecha), p.nombre}
				for _, c := range columnasIndicadores {
					fila = append(fila, formatear(p.v.get(c.nombre), c.fmt, ind.Decimals))
				}
				if err := w.Write(fila); err != nil {
					return err
				}
			}
			nPeriodos += len(calculados)
			gologx.Debugf("Panel: indicadores: %s: %d períodos", g.simbolo, len(calculados))
			var v *valoracion
			if len(calculados) > 0 {
				v = valorar(ind, e, g.simbolo, g.filas, calculados[len(calculados)-1])
			}
			if v == nil {
				gologx.Debugf("Panel: indicadores: %s: omitido de la valoración (sin año fiscal completo o sin precios)", g.simbolo)
				omitidos = append(omitidos, g.simbolo)
				continue
			}
			// Solo se avisa lo que deja la capitalización vacía; «sin_verificar» es informativo.
			if b := v.cabecera[3]; b == accionesInconsistente || b == accionesSinAcciones {
				sinCap = append(sinCap, []string{g.simbolo, b})
			} else {
				gologx.Debugf("Panel: indicadores: %s: verificación de acciones %s", g.simbolo, b)
			}
			valoraciones = append(valoraciones, v)
		}
		return nil
	})
	if err != nil {
		return Informe{}, err
	}
	if len(valoraciones) == 0 {
		return Informe{}, fmt.Errorf("sin datos para la valoración")
	}
	verificacion := map[string]int{}
	err = escribirCSV(rutaVal, func(w *csv.Writer) error {
		cab := []string{"Symbol", "PriceDate", "PeriodEnd", "SharesCheck"}
		for _, c := range valoraciones[0].campos {
			cab = append(cab, c.nombre)
		}
		_ = w.Write(cab)
		for _, v := range valoraciones {
			fila := append([]string(nil), v.cabecera...)
			for _, c := range v.campos {
				fila = append(fila, formatear(c.x, c.fmt, ind.Decimals))
			}
			if err := w.Write(fila); err != nil {
				return err
			}
			verificacion[v.cabecera[3]]++
		}
		return nil
	})
	if err != nil {
		return Informe{}, err
	}

	claves := make([]string, 0, len(verificacion))
	for k := range verificacion {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	partes := make([]string, len(claves))
	for i, k := range claves {
		partes[i] = fmt.Sprintf("%s %d", k, verificacion[k])
	}
	resumen := strings.Join(partes, " · ")
	gologx.Infof("Panel: indicadores: %s períodos en %s, %d valoraciones en %s", miles(nPeriodos), rutaInd, len(valoraciones), rutaVal)
	gologx.Infof("Panel: indicadores: verificación de acciones: %s", resumen)
	gologx.WarnTable([]string{"Símbolo", "Verificación de acciones"}, sinCap,
		errs.PanDato.Msg("%d empresas sin capitalización por la verificación de acciones"), len(sinCap))
	if len(omitidos) > 0 {
		gologx.Warnf(errs.PanDato.Msg("%d omitidos de la valoración (sin año fiscal completo o sin precios): %s"), len(omitidos), strings.Join(omitidos, ", "))
	}
	return Informe{
		Etapa: "indicadores", Procesados: len(valoraciones), Duracion: time.Since(inicio),
		Detalle: []string{
			fmt.Sprintf("%s períodos → %s", miles(nPeriodos), rutaInd),
			fmt.Sprintf("%s valoraciones → %s", miles(len(valoraciones)), rutaVal),
			"verificación de acciones: " + resumen,
		},
	}, nil
}

func periodoPorNombre(ps []config.FundPeriod, nombre string) (config.FundPeriod, bool) {
	for _, p := range ps {
		if p.Name == nombre {
			return p, true
		}
	}
	return config.FundPeriod{}, false
}

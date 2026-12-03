// Tabla ancha de fundamentales por empresa y período a partir de companyfacts: una fila por (fecha de cierre, período) y una
// columna por métrica. Un dato ausente queda vacío; nunca se rellena ni se deriva.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"sort"
	"time"

	"topwx/internal/config"
)

// periodoDe clasifica un hecho de flujo por su duración en días; -1 si no corresponde a ningún período configurado.
func periodoDe(periodos []config.FundPeriod, inicio, fin string) int {
	a, err1 := time.Parse(fecha, inicio)
	b, err2 := time.Parse(fecha, fin)
	if err1 != nil || err2 != nil {
		return -1
	}
	dias := int(b.Sub(a).Hours() / 24)
	for i, p := range periodos {
		if dias >= p.MinDays && dias <= p.MaxDays {
			return i
		}
	}
	return -1
}

type celdaFlujo struct {
	fin string
	p   int
}

// tablaFundamentales arma las filas (Symbol, CIK, PeriodEnd, PeriodType y una columna por métrica, en el orden de la configuración).
// Los períodos que terminan antes del corte quedarían incompletos: sus informes originales no se descargan.
func tablaFundamentales(simbolo, cik string, d *companyFacts, cfg config.Panel, formularios map[string]bool, corte string) [][]string {
	f := cfg.Fundamentals
	flujos := map[celdaFlujo][]string{}
	saldos := map[string][]string{}
	for m, metrica := range f.Metrics {
		for _, concepto := range metrica.Concepts {
			hechos := d.Facts[metrica.Taxonomy][concepto].Units[metrica.Unit]
			if len(hechos) == 0 {
				continue
			}
			for _, h := range ultimos(hechos, formularios, corte) {
				var celdas []string
				switch {
				case metrica.Kind == config.KindFlow && h.Start != "":
					p := periodoDe(f.Periods, h.Start, h.End)
					if p < 0 {
						continue
					}
					k := celdaFlujo{h.End, p}
					if flujos[k] == nil {
						flujos[k] = make([]string, len(f.Metrics))
					}
					celdas = flujos[k]
				case metrica.Kind == config.KindStock && h.Start == "":
					if saldos[h.End] == nil {
						saldos[h.End] = make([]string, len(f.Metrics))
					}
					celdas = saldos[h.End]
				default:
					continue
				}
				if celdas[m] == "" {
					celdas[m], _ = h.numero()
				}
			}
		}
	}

	claves := make([]celdaFlujo, 0, len(flujos))
	for k := range flujos {
		if k.fin >= corte {
			claves = append(claves, k)
		}
	}
	sort.Slice(claves, func(i, j int) bool {
		if claves[i].fin != claves[j].fin {
			return claves[i].fin < claves[j].fin
		}
		return claves[i].p < claves[j].p
	})
	filas := make([][]string, 0, len(claves))
	for _, k := range claves {
		fila := append(make([]string, 0, 4+len(f.Metrics)), simbolo, cik, k.fin, f.Periods[k.p].Name)
		for m, metrica := range f.Metrics {
			v := ""
			if metrica.Kind == config.KindFlow {
				v = flujos[k][m]
			} else if s := saldos[k.fin]; s != nil {
				v = s[m]
			}
			fila = append(fila, v)
		}
		filas = append(filas, fila)
	}
	return filas
}

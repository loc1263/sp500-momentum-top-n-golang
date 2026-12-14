// Screening por calidad y valor: percentiles de cada métrica dentro del sector, agrupados en dos ejes (calidad y valor); el puntaje es
// el promedio ponderado de los ejes. Un dato ausente no recibe percentil y no entra en los promedios.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"topwx/internal/config"
)

// filaScreening es una empresa con sus métricas, percentiles y puntajes.
type filaScreening struct {
	Empresa
	fechaPrecio    time.Time
	acciones       string
	ultimoPeriodo  time.Time
	n              map[string]float64 // métricas de valoración, del último trimestre y derivadas
	pct            map[string]float64 // percentiles de cada métrica y promedios de cada grupo (clave Grupo_<nombre>)
	calidad, valor float64
	puntaje        float64
	alertas        []string
	rankGlobal     float64
	rankSector     float64
	empresasSector float64
}

// percentil es el percentil (0-100) de cada valor entre los de su sector; mayor = mejor. Con menos de minSector datos válidos en el
// sector se compara contra todo el universo.
func percentil(valores []float64, sectores []string, minSector int) []float64 {
	grupos := map[string][]int{}
	for i, s := range sectores {
		grupos[s] = append(grupos[s], i)
	}
	pSector := make([]float64, len(valores))
	nSector := make([]int, len(valores))
	for _, idx := range grupos {
		sub := make([]float64, len(idx))
		for k, i := range idx {
			sub[k] = valores[i]
		}
		rangos, n := rangoPromedio(sub), cuenta(sub)
		for k, i := range idx {
			nSector[i] = n
			pSector[i] = (rangos[k] - 0.5) / float64(n)
		}
	}
	rangosUniverso, nUniverso := rangoPromedio(valores), cuenta(valores)
	out := make([]float64, len(valores))
	for i, v := range valores {
		if esNaN(v) {
			out[i] = nan
			continue
		}
		p := pSector[i]
		if nSector[i] < minSector {
			p = (rangosUniverso[i] - 0.5) / float64(nUniverso)
		}
		out[i] = p * 100
	}
	return out
}

func percentilMetrica(filas []*filaScreening, m config.Metric, minSector int) []float64 {
	v := make([]float64, len(filas))
	sectores := make([]string, len(filas))
	for i, f := range filas {
		x := f.n[m.Column]
		if m.PositiveOnly && !(x > 0) {
			x = nan
		}
		if slices.Contains(m.NotApplicable, f.Sector) {
			x = nan
		}
		if !m.HigherIsBetter {
			x = -x
		}
		v[i], sectores[i] = x, f.Sector
	}
	return percentil(v, sectores, minSector)
}

// puntajeEje calcula el puntaje del eje (promedio de sus grupos) y guarda en cada fila los percentiles de cada métrica y de cada grupo.
func puntajeEje(filas []*filaScreening, grupos []config.MetricGroup, minSector, minGrupos int) []float64 {
	porGrupo := make([][]float64, len(grupos))
	for g, grupo := range grupos {
		pcts := make([][]float64, len(grupo.Metrics))
		for m, metrica := range grupo.Metrics {
			pcts[m] = percentilMetrica(filas, metrica, minSector)
			for i, f := range filas {
				f.pct[metrica.Column] = pcts[m][i]
			}
		}
		porGrupo[g] = make([]float64, len(filas))
		for i, f := range filas {
			fila := make([]float64, len(pcts))
			for m := range pcts {
				fila[m] = pcts[m][i]
			}
			porGrupo[g][i] = media(fila)
			f.pct["Grupo_"+grupo.Name] = porGrupo[g][i]
		}
	}
	eje := make([]float64, len(filas))
	for i := range filas {
		fila := make([]float64, len(grupos))
		for g := range grupos {
			fila[g] = porGrupo[g][i]
		}
		eje[i] = nan
		if cuenta(fila) >= minGrupos {
			eje[i] = media(fila)
		}
	}
	return eje
}

// calcularScreening arma el ranking: una fila por empresa con valoración, ordenadas de mayor a menor puntaje (sin puntaje al final).
func calcularScreening(d *datos, cfg config.Panel) []*filaScreening {
	sc := cfg.Screening
	var filas []*filaScreening
	for _, e := range d.empresas {
		v, ok := d.val[e.Simbolo]
		if !ok {
			continue
		}
		f := &filaScreening{Empresa: e, fechaPrecio: v.fechaPrecio, acciones: v.acciones, n: map[string]float64{}, pct: map[string]float64{}}
		for k, x := range v.n {
			f.n[k] = x
		}
		if u := d.ultimoPeriodo(e.Simbolo); u != nil {
			f.ultimoPeriodo = u.periodEnd
			for k, x := range u.n {
				f.n[k] = x
			}
		}
		filas = append(filas, f)
	}
	calidad := puntajeEje(filas, cfg.Quality, sc.MinSectorCompanies, sc.MinQualityGroups)
	valor := puntajeEje(filas, cfg.Value, sc.MinSectorCompanies, sc.MinValueGroups)
	maxFecha := fechaPrecioModa(filas)
	puntajes := make([]float64, len(filas))
	for i, f := range filas {
		f.calidad, f.valor = calidad[i], valor[i]
		f.puntaje = sc.QualityWeight*calidad[i] + sc.ValueWeight*valor[i]
		puntajes[i] = f.puntaje
		f.alertas = alertasDe(f, maxFecha, cfg.Alerts)
	}
	global := rangoMinDesc(puntajes)
	porSector := map[string][]int{}
	for i, f := range filas {
		porSector[f.Sector] = append(porSector[f.Sector], i)
	}
	for _, idx := range porSector {
		sub := make([]float64, len(idx))
		for k, i := range idx {
			sub[k] = puntajes[i]
		}
		rangos, n := rangoMinDesc(sub), float64(cuenta(sub))
		for k, i := range idx {
			filas[i].rankSector, filas[i].empresasSector = rangos[k], n
		}
	}
	for i, f := range filas {
		f.rankGlobal = global[i]
	}
	sort.SliceStable(filas, func(a, b int) bool {
		pa, pb := filas[a].puntaje, filas[b].puntaje
		switch {
		case esNaN(pa):
			return false
		case esNaN(pb):
			return true
		}
		return pa > pb
	})
	return filas
}

// fechaPrecioModa es la fecha de precio más frecuente (en un empate, la más reciente): la referencia para marcar un precio como
// desactualizado, que no se mueve porque un solo símbolo esté adelantado.
func fechaPrecioModa(filas []*filaScreening) time.Time {
	n := map[time.Time]int{}
	var moda time.Time
	for _, f := range filas {
		n[f.fechaPrecio]++
		if n[f.fechaPrecio] > n[moda] || (n[f.fechaPrecio] == n[moda] && f.fechaPrecio.After(moda)) {
			moda = f.fechaPrecio
		}
	}
	return moda
}

func porcentaje(x float64) string { return fmt.Sprintf("%.0f%%", x*100) }

// alertasDe lista los valores extremos de una empresa, para revisarlos antes de confiar en el puntaje.
func alertasDe(f *filaScreening, maxFecha time.Time, a config.PanelAlerts) []string {
	var out []string
	pe := f.n["PE"]
	if pe > 0 && pe < a.PEMin {
		out = append(out, fmt.Sprintf("P/E < %gx", a.PEMin))
	}
	if pe > 0 && pe < a.PELowFCFNeg && f.n["FCFYield"] < 0 {
		out = append(out, "P/E bajo con FCF negativo")
	}
	if f.n["FCFYield"] > a.FCFYieldMax {
		out = append(out, "FCF yield > "+porcentaje(a.FCFYieldMax))
	}
	if f.n["Crec_Ingresos_TTM"] > a.RevenueGrowthMax {
		out = append(out, "crec. ingresos > "+porcentaje(a.RevenueGrowthMax))
	}
	if f.n["ROE"] > a.ROEMax {
		out = append(out, "ROE > "+porcentaje(a.ROEMax))
	}
	if f.acciones == accionesSinVerificar {
		out = append(out, "acciones s/verificar")
	}
	if f.acciones == accionesDiluido {
		out = append(out, "acciones: promedio diluido")
	}
	if f.fechaPrecio.Before(maxFecha) {
		out = append(out, "precio desactualizado")
	}
	return out
}

// DatosDudosos indica si alguna alerta es un valor extremo (y no un aviso de acciones o de precio): esa empresa no debe encabezar un ranking.
func DatosDudosos(alertas []string) bool {
	for _, a := range alertas {
		if !alertasInformativas[a] && a != "precio desactualizado" {
			return true
		}
	}
	return false
}

func textoAlertas(a []string) string { return strings.Join(a, " · ") }

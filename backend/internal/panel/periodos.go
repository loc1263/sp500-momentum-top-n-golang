// Trimestres fiscales, TTM, márgenes, retornos, apalancamiento y crecimiento por empresa. Todo se obtiene de los acumulados
// reportados (Q, 6M, 9M, FY): trimestre = acumulado − acumulado anterior y TTM = FY previo − acumulado previo + acumulado actual.
// No se interpola ni se estima: un dato que falta deja vacío el resultado que depende de él (NaN).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"math"
	"sort"
	"time"

	"topwx/internal/config"
)

type formato int

const (
	monto  formato = iota // sin decimales
	ratioF                // con los decimales de [panel.indicators] decimals
)

type columnaInd struct {
	nombre string
	fmt    formato
}

// columnasIndicadores son las columnas de sp500_indicadores.csv, en orden. Los montos van en USD.
var columnasIndicadores = []columnaInd{
	{"Revenue_Q", monto}, {"GrossProfit_Q", monto}, {"OperatingIncome_Q", monto}, {"NetIncome_Q", monto}, {"OperatingCashFlow_Q", monto},
	{"FCF_Q", monto}, {"Revenue_TTM", monto}, {"GrossProfit_TTM", monto}, {"OperatingIncome_TTM", monto}, {"EBITDA_TTM", monto},
	{"NetIncome_TTM", monto}, {"OperatingCashFlow_TTM", monto}, {"CapEx_TTM", monto}, {"FCF_TTM", monto}, {"DividendsPaid_TTM", monto},
	{"ShareRepurchases_TTM", monto}, {"TotalDebt", monto}, {"NetDebt", monto}, {"GrossMargin", ratioF}, {"OperatingMargin", ratioF},
	{"EBITDAMargin", ratioF}, {"NetMargin", ratioF}, {"PretaxMargin", ratioF}, {"FCFMargin", ratioF}, {"ROE", ratioF}, {"ROA", ratioF},
	{"AssetTurnover", ratioF}, {"CurrentRatio", ratioF}, {"DebtToEquity", ratioF}, {"LiabilitiesToAssets", ratioF}, {"EquityToAssets", ratioF},
	{"NetDebtToEBITDA", ratioF}, {"InterestCoverage", ratioF}, {"EffectiveTaxRate", ratioF}, {"Revenue_YoY", ratioF},
	{"OperatingIncome_YoY", ratioF}, {"NetIncome_YoY", ratioF},
}

// valores guarda solo los resultados finitos; una clave ausente es un dato desconocido.
type valores map[string]float64

func (v valores) poner(clave string, x float64) {
	if !esNaN(x) && !math.IsInf(x, 0) {
		v[clave] = x
	}
}

func (v valores) get(clave string) float64 {
	if x, ok := v[clave]; ok {
		return x
	}
	return nan
}

// ratio solo existe si el denominador es positivo; con denominador nulo o negativo el ratio no tiene sentido.
func ratio(n, d float64) float64 {
	if esNaN(n) || !(d > 0) {
		return nan
	}
	return n / d
}

// variacion solo existe si la base es positiva.
func variacion(actual, previo float64) float64 {
	if esNaN(actual) || !(previo > 0) {
		return nan
	}
	return actual/previo - 1
}

// primero devuelve el primer valor que no falta.
func primero(xs ...float64) float64 {
	for _, x := range xs {
		if !esNaN(x) {
			return x
		}
	}
	return nan
}

// sumar y restar propagan el dato ausente.
func restar(a, b float64) float64 { return a - b }

type periodoFiscal struct {
	fin    time.Time
	nombre string
	v      valores
}

func ordinal0(t time.Time) int { return t.YearDay() - 1 }

func dias(a, b time.Time) int { return int(math.Round(a.Sub(b).Hours() / 24)) }

func sumarDias(t time.Time, n int) time.Time { return t.AddDate(0, 0, n) }

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// cierresFiscales deja las fechas de cierre del año fiscal. Algunas empresas (p. ej. Amazon) presentan en cada 10-Q flujos de 12
// meses móviles, que aparecen como períodos anuales en fechas que no son de cierre: se conservan solo los que caen en el cierre
// más frecuente (con un margen de tolerancia días) y, a igualdad, el más reciente.
func cierresFiscales(fechas []time.Time, tolerancia int) []time.Time {
	sort.Slice(fechas, func(i, j int) bool { return fechas[i].Before(fechas[j]) })
	uniq := fechas[:0:0]
	for _, f := range fechas {
		if n := len(uniq); n == 0 || !uniq[n-1].Equal(f) {
			uniq = append(uniq, f)
		}
	}
	fechas = uniq
	if len(fechas) == 0 {
		return fechas
	}
	cerca := func(a, b time.Time) bool {
		d := absInt(ordinal0(a) - ordinal0(b))
		return min(d, 366-d) <= tolerancia
	}
	habitual, mejor := fechas[0], -1
	for _, f := range fechas {
		n := 0
		for _, g := range fechas {
			if cerca(f, g) {
				n++
			}
		}
		if n > mejor || (n == mejor && f.After(habitual)) {
			habitual, mejor = f, n
		}
	}
	out := fechas[:0:0]
	for _, g := range fechas {
		if cerca(habitual, g) {
			out = append(out, g)
		}
	}
	return out
}

// calcularPeriodos ubica cada trimestre fiscal respecto del cierre del año fiscal y calcula trimestrales, TTM y ratios.
func calcularPeriodos(cfg config.Indicators, col map[string]int, filas []filaF) []periodoFiscal {
	pos := cfg.Positions
	ultimo := len(pos) - 1
	m := func(n string) int { return col[n] }
	opt := func(n string) (int, bool) { c, ok := col[n]; return c, ok }

	// Los períodos anuales con estado de resultados son los candidatos a cierre fiscal; si ninguno lo tiene (datos incompletos) se
	// consideran todos.
	conResultados := []int{m("Revenue"), m("OperatingIncome"), m("PretaxIncome")}
	if c, ok := opt("NetInterestIncome"); ok {
		conResultados = append(conResultados, c)
	}
	var candidatos, todosAnuales []time.Time
	for _, f := range filas {
		if f.tipo != pos[ultimo].Period {
			continue
		}
		todosAnuales = append(todosAnuales, f.fin)
		for _, c := range conResultados {
			if !esNaN(f.v[c]) {
				candidatos = append(candidatos, f.fin)
				break
			}
		}
	}
	if len(candidatos) == 0 {
		candidatos = todosAnuales
	}
	cierres := cierresFiscales(candidatos, cfg.ToleranceDays)
	if len(cierres) == 0 {
		return nil
	}
	// Un año fiscal más, sin cierre aún, para ubicar los trimestres ya reportados.
	anclas := append(append([]time.Time(nil), cierres...), sumarDias(cierres[len(cierres)-1], cfg.YearDays))

	ancla := make([][]*filaF, len(anclas))
	for i, e := range anclas {
		ancla[i] = make([]*filaF, len(pos))
		for p := range pos {
			objetivo := sumarDias(e, -pos[p].DaysBefore)
			mejorD := -1
			for k := range filas {
				f := &filas[k]
				if f.tipo != pos[p].Period {
					continue
				}
				d := absInt(dias(f.fin, objetivo))
				if d <= cfg.ToleranceDays && (mejorD < 0 || d < mejorD) {
					mejorD, ancla[i][p] = d, f
				}
			}
		}
	}

	// Año fiscal inmediatamente anterior, solo si es contiguo.
	previa := func(i int) int {
		j := i - 1
		if j < 0 || absInt(dias(anclas[i], anclas[j])-cfg.YearDays) > cfg.ToleranceDays {
			return -1
		}
		return j
	}
	ytd := func(i, p, c int) float64 {
		if f := ancla[i][p]; f != nil {
			return f.v[c]
		}
		return nan
	}
	// Q2 y Q3 usan el dato trimestral reportado si existe; si no, la diferencia de acumulados. Así una reexpresión entre informes no
	// distorsiona los estados de resultados.
	trim := func(i, p, c int) float64 {
		if p == 0 {
			return ytd(i, p, c)
		}
		if p < ultimo && ancla[i][p] != nil {
			for k := range filas {
				x := &filas[k]
				if x.tipo == pos[0].Period && x.fin.Equal(ancla[i][p].fin) {
					if !esNaN(x.v[c]) {
						return x.v[c]
					}
					break
				}
			}
		}
		return restar(ytd(i, p, c), ytd(i, p-1, c))
	}
	ttm := func(i, p, c int) float64 {
		if p == ultimo {
			return ytd(i, p, c)
		}
		j := previa(i)
		if j < 0 {
			return nan
		}
		return ytd(j, ultimo, c) - ytd(j, p, c) + ytd(i, p, c)
	}

	cIng := m("Revenue")
	cInt, okInt := opt("NetInterestIncome")
	cNoInt, okNoInt := opt("NoninterestIncome")
	alternativa := func(f func(c int) float64) float64 {
		if x := f(cIng); !esNaN(x) {
			return x
		}
		if okInt && okNoInt {
			return f(cInt) + f(cNoInt)
		}
		return nan
	}
	ingTrim := func(i, p int) float64 { return alternativa(func(c int) float64 { return trim(i, p, c) }) }
	ingTTM := func(i, p int) float64 { return alternativa(func(c int) float64 { return ttm(i, p, c) }) }

	var salida []periodoFiscal
	for i := range anclas {
		for p := range pos {
			f := ancla[i][p]
			if f == nil {
				continue
			}
			v := valores{}
			j := previa(i)

			ingresosQ := ingTrim(i, p)
			utilidadOpQ := trim(i, p, m("OperatingIncome"))
			utilidadQ := trim(i, p, m("NetIncome"))
			flujoQ := trim(i, p, m("OperatingCashFlow"))
			v.poner("Revenue_Q", ingresosQ)
			v.poner("GrossProfit_Q", trim(i, p, m("GrossProfit")))
			v.poner("OperatingIncome_Q", utilidadOpQ)
			v.poner("NetIncome_Q", utilidadQ)
			v.poner("OperatingCashFlow_Q", flujoQ)
			v.poner("FCF_Q", flujoQ-trim(i, p, m("CapEx")))

			ingresos := ingTTM(i, p)
			bruta := ttm(i, p, m("GrossProfit"))
			utilidadOp := ttm(i, p, m("OperatingIncome"))
			ebitda := utilidadOp + ttm(i, p, m("DepreciationAmortization"))
			utilidad := ttm(i, p, m("NetIncome"))
			flujo := ttm(i, p, m("OperatingCashFlow"))
			capex := ttm(i, p, m("CapEx"))
			fcf := flujo - capex
			v.poner("Revenue_TTM", ingresos)
			v.poner("GrossProfit_TTM", bruta)
			v.poner("OperatingIncome_TTM", utilidadOp)
			v.poner("EBITDA_TTM", ebitda)
			v.poner("NetIncome_TTM", utilidad)
			v.poner("OperatingCashFlow_TTM", flujo)
			v.poner("CapEx_TTM", capex)
			v.poner("FCF_TTM", fcf)
			v.poner("DividendsPaid_TTM", ttm(i, p, m("DividendsPaid")))
			v.poner("ShareRepurchases_TTM", ttm(i, p, m("ShareRepurchases")))

			activos := f.v[m("TotalAssets")]
			patrimonio := f.v[m("StockholdersEquity")]
			saldo := func(nombre string) float64 {
				if c, ok := col[nombre]; ok {
					return f.v[c]
				}
				return nan
			}
			// Deuda total: largo plazo y porción corriente sin contarla dos veces (el concepto «total» ya la incluye) más los
			// arrendamientos financieros.
			largo, corriente := saldo("LongTermDebtNoncurrent"), saldo("DebtCurrent")
			var largoPlazo float64
			if !esNaN(largo) && !esNaN(corriente) {
				largoPlazo = largo + corriente
			} else {
				largoPlazo = primero(saldo("LongTermDebtTotal"), largo, corriente)
			}
			arrendamiento := saldo("FinanceLeaseLiability")
			deuda := nan
			if !esNaN(largoPlazo) || !esNaN(arrendamiento) {
				deuda = zeroSiNaN(largoPlazo) + zeroSiNaN(arrendamiento)
			}
			efectivo := f.v[m("Cash")]
			deudaNeta := deuda - efectivo
			v.poner("TotalDebt", deuda)
			v.poner("NetDebt", deudaNeta)
			v.poner("GrossMargin", ratio(bruta, ingresos))
			v.poner("OperatingMargin", ratio(utilidadOp, ingresos))
			v.poner("EBITDAMargin", ratio(ebitda, ingresos))
			v.poner("NetMargin", ratio(utilidad, ingresos))
			v.poner("FCFMargin", ratio(fcf, ingresos))
			v.poner("PretaxMargin", ratio(ttm(i, p, m("PretaxIncome")), ingresos))
			v.poner("ROE", ratio(utilidad, patrimonio))
			v.poner("ROA", ratio(utilidad, activos))
			v.poner("AssetTurnover", ratio(ingresos, activos))
			v.poner("CurrentRatio", ratio(f.v[m("CurrentAssets")], f.v[m("CurrentLiabilities")]))
			v.poner("DebtToEquity", ratio(deuda, patrimonio))
			v.poner("LiabilitiesToAssets", ratio(f.v[m("TotalLiabilities")], activos))
			v.poner("EquityToAssets", ratio(patrimonio, activos))
			v.poner("NetDebtToEBITDA", ratio(deudaNeta, ebitda))
			v.poner("InterestCoverage", ratio(utilidadOp, ttm(i, p, m("InterestExpense"))))
			v.poner("EffectiveTaxRate", ratio(ttm(i, p, m("IncomeTax")), ttm(i, p, m("PretaxIncome"))))
			if j >= 0 {
				v.poner("Revenue_YoY", variacion(ingresosQ, ingTrim(j, p)))
				v.poner("OperatingIncome_YoY", variacion(utilidadOpQ, trim(j, p, m("OperatingIncome"))))
				v.poner("NetIncome_YoY", variacion(utilidadQ, trim(j, p, m("NetIncome"))))
			}
			salida = append(salida, periodoFiscal{fin: f.fin, nombre: "Q" + itoa(p+1), v: v})
		}
	}
	return salida
}

func zeroSiNaN(x float64) float64 {
	if esNaN(x) {
		return 0
	}
	return x
}

func itoa(n int) string { return string(rune('0' + n)) }

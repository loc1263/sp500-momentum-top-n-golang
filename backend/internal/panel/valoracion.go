// Valoración actual: acciones en circulación, capitalización, múltiplos y estadísticas de precio. Un símbolo sin año fiscal completo o
// sin precios no se valora, y una capitalización sin respaldo queda vacía (nunca estimada).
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

// factorSplits es el factor acumulado de todos los splits posteriores a desde. No hay límite superior: Yahoo ajusta los precios por
// todos sus splits, incluso uno posterior a la última barra con precio (ocurre cuando faltan los precios tras el split).
func factorSplits(splits []split, desde time.Time) float64 {
	f := 1.0
	for _, s := range splits {
		if s.fecha.After(desde) {
			f *= s.ratio
		}
	}
	return f
}

// Verificación de acciones (SharesCheck).
const (
	accionesOK            = "ok"
	accionesSinVerificar  = "sin_verificar"
	accionesInconsistente = "inconsistente"
	accionesDiluido       = "promedio_diluido"
	accionesSinAcciones   = "sin_acciones"
)

type accionesPortada struct {
	cruda, ajustada float64
	balance         float64 // NaN si no hay
}

// decidirAcciones elige la fuente del total de acciones, en la base actual de splits. La portada manda si algún otro dato la
// respalda: el balance (sin ajustar, de la misma presentación) o el promedio diluido. El balance a veces cuenta las acciones emitidas
// y no las en circulación, así que el promedio diluido es un segundo testigo independiente. Sin portada se usa el promedio diluido,
// marcado como tal. El resultado es NaN cuando no hay acciones confiables.
func decidirAcciones(p *accionesPortada, diluidas float64, tolerancia float64) (string, float64) {
	cercanas := func(a, b float64) bool { return math.Abs(a/b-1) <= tolerancia }
	// Algunas empresas informan el promedio diluido en miles o millones de acciones aunque la unidad diga «shares»; para verificar la
	// portada también se acepta el dato reescalado (nunca se usa así como fuente única).
	coincideDiluidas := func(a, d float64) bool {
		for _, k := range []float64{1, 1e3, 1e6} {
			if cercanas(a, d*k) {
				return true
			}
		}
		return false
	}
	if p != nil {
		conBalance := !esNaN(p.balance)
		conDiluidas := !esNaN(diluidas)
		okBalance := conBalance && cercanas(p.cruda, p.balance)
		okDiluidas := conDiluidas && coincideDiluidas(p.ajustada, diluidas)
		switch {
		case okBalance || okDiluidas:
			return accionesOK, p.ajustada
		case !conBalance && !conDiluidas:
			return accionesSinVerificar, p.ajustada
		default:
			return accionesInconsistente, nan
		}
	}
	if !esNaN(diluidas) {
		return accionesDiluido, diluidas
	}
	return accionesSinAcciones, nan
}

// sumaDistinta suma los valores distintos (uno por clase de acción) y descarta repeticiones.
func sumaDistinta(valores []float64) float64 {
	v := append([]float64(nil), valores...)
	sort.Float64s(v)
	suma := 0.0
	for i, x := range v {
		if i == 0 || x != v[i-1] {
			suma += x
		}
	}
	return suma
}

// accionesRecientes devuelve las acciones de la portada del informe más reciente, su fecha de presentación y las del balance de la
// misma presentación (NaN si no hay).
func accionesRecientes(portadas []portada, balances map[clavePresentacion][]valorFecha, simbolo string) (total float64, presentado time.Time, balance float64, ok bool) {
	if len(portadas) == 0 {
		return 0, time.Time{}, nan, false
	}
	mejor := portadas[0]
	for _, p := range portadas[1:] {
		if !menorPortada(p, mejor) {
			mejor = p
		}
	}
	var vs []float64
	for _, c := range portadas {
		if c.fin.Equal(mejor.fin) && c.accession == mejor.accession {
			vs = append(vs, c.valor)
		}
	}
	balance = nan
	if b := balances[clavePresentacion{simbolo, mejor.accession}]; len(b) > 0 {
		fin := b[0].fin
		for _, x := range b[1:] {
			if x.fin.After(fin) {
				fin = x.fin
			}
		}
		var bs []float64
		for _, x := range b {
			if x.fin.Equal(fin) {
				bs = append(bs, x.valor)
			}
		}
		balance = sumaDistinta(bs)
	}
	return sumaDistinta(vs), mejor.presentado, balance, true
}

// patrimonioEn es el patrimonio de la primera fila de fundamentales con esa fecha de cierre que lo informe (cualquier tipo de período).
func patrimonioEn(col map[string]int, filas []filaF, fin time.Time) float64 {
	for _, f := range filas {
		if f.fin.Equal(fin) && !esNaN(f.v[col["StockholdersEquity"]]) {
			return f.v[col["StockholdersEquity"]]
		}
	}
	return nan
}

type valoracion struct {
	cabecera []string // Symbol, PriceDate, PeriodEnd, SharesCheck
	campos   []campoVal
}

// entradasValoracion son las lecturas que comparten todos los símbolos.
type entradasValoracion struct {
	col     map[string]int
	precios map[string]*preciosSimbolo
	splits  map[string][]split
	acc     acciones
}

// valorar valora un símbolo con el último período disponible y el precio más reciente; nil si no tiene precios.
func valorar(cfg config.Indicators, e *entradasValoracion, simbolo string, filas []filaF, ultimo periodoFiscal) *valoracion {
	serie := e.precios[simbolo]
	if serie == nil || len(serie.fechas) == 0 {
		return nil
	}
	n := len(serie.fechas)
	fechaPrecio, precio := serie.fechas[n-1], serie.close[n-1]

	// El precio está ajustado por splits; las acciones, a la fecha de su informe: se llevan a la base actual.
	var port *accionesPortada
	if cobertura, presentado, balance, ok := accionesRecientes(e.acc.portadas[simbolo], e.acc.balances, simbolo); ok {
		port = &accionesPortada{cruda: cobertura, ajustada: cobertura * factorSplits(e.splits[simbolo], presentado), balance: balance}
	}
	diluidas := nan
	if d, ok := e.acc.diluidas[simbolo]; ok {
		diluidas = d.valor * factorSplits(e.splits[simbolo], d.presentado)
	}
	bandera, acciones := decidirAcciones(port, diluidas, cfg.SharesTolerance)
	g := ultimo.v.get
	// Sin portada se usa el promedio diluido, que no es un dato verificado: se exige un P/S verosímil.
	if bandera == accionesDiluido {
		ingresos := g("Revenue_TTM")
		if ingresos > 0 {
			if ps := acciones * precio / ingresos; ps < cfg.PSMin || ps > cfg.PSMax {
				bandera, acciones = accionesInconsistente, nan
			}
		}
	}
	cap := acciones * precio
	ev := cap + g("NetDebt")
	campos := []campoVal{
		{"Price", precio, ratioF},
		{"Shares", acciones, monto},
		{"MarketCap", cap, monto},
		{"PE", ratio(cap, g("NetIncome_TTM")), ratioF},
		{"PS", ratio(cap, g("Revenue_TTM")), ratioF},
		{"PB", ratio(cap, patrimonioEn(e.col, filas, ultimo.fin)), ratioF},
		{"EV", ev, monto},
		{"EV_EBITDA", ratio(ev, g("EBITDA_TTM")), ratioF},
		{"FCFYield", ratio(g("FCF_TTM"), cap), ratioF},
		{"DividendYield", ratio(g("DividendsPaid_TTM"), cap), ratioF},
		{"BuybackYield", ratio(g("ShareRepurchases_TTM"), cap), ratioF},
	}
	campos = append(campos, estadisticasPrecio(cfg, serie)...)
	return &valoracion{
		cabecera: []string{simbolo, fechaPrecio.Format(fecha), ultimo.fin.Format(fecha), bandera},
		campos:   campos,
	}
}

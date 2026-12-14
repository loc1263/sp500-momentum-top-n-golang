// Riesgo y retorno: retorno anualizado, volatilidad, Sharpe, caída máxima, beta y correlaciones. Los retornos diarios no cruzan huecos
// de datos: si falta una sesión, el retorno de esa sesión y el de la siguiente quedan vacíos.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"fmt"
	"math"
	"sort"

	"topwx/internal/config"
)

// retornosDiarios es el cambio porcentual entre sesiones consecutivas del conjunto de fechas.
func retornosDiarios(px []float64) []float64 {
	r := make([]float64, len(px))
	r[0] = nan
	for i := 1; i < len(px); i++ {
		r[i] = px[i]/px[i-1] - 1
	}
	return r
}

// serie son los valores no vacíos de una columna con el índice de su fecha.
type puntoSerie struct {
	i int
	x float64
}

func sinNaN(xs []float64) []puntoSerie {
	var out []puntoSerie
	for i, x := range xs {
		if !esNaN(x) {
			out = append(out, puntoSerie{i, x})
		}
	}
	return out
}

func valoresDe(ps []puntoSerie) []float64 {
	out := make([]float64, len(ps))
	for i, p := range ps {
		out[i] = p.x
	}
	return out
}

// cagr es el retorno anual compuesto entre la primera y la última sesión con dato.
func cagr(ps []puntoSerie, fechas []string) float64 {
	if len(ps) < 2 || !(ps[0].x > 0) {
		return nan
	}
	a, _ := parseFecha(fechas[ps[0].i])
	b, _ := parseFecha(fechas[ps[len(ps)-1].i])
	anios := float64(dias(b, a)) / 365.25
	if !(anios > 0) {
		return nan
	}
	return math.Pow(ps[len(ps)-1].x/ps[0].x, 1/anios) - 1
}

// curvaCaida es la distancia al máximo previo en cada sesión con dato.
func curvaCaida(ps []puntoSerie) []float64 {
	out := make([]float64, len(ps))
	maximo := math.Inf(-1)
	for i, p := range ps {
		maximo = math.Max(maximo, p.x)
		out[i] = p.x/maximo - 1
	}
	return out
}

func caidaMaxima(ps []puntoSerie) float64 {
	if len(ps) == 0 {
		return nan
	}
	m := 0.0
	for _, c := range curvaCaida(ps) {
		m = math.Min(m, c)
	}
	return m
}

func retornoVentana(ps []puntoSerie, sesiones int) float64 {
	if len(ps) <= sesiones {
		return nan
	}
	return ps[len(ps)-1].x/ps[len(ps)-1-sesiones].x - 1
}

// beta y correlación frente al mercado sobre las sesiones en común; sin 30 sesiones o con mercado plano quedan vacías.
func beta(r, mercado []float64) (float64, float64) {
	x, y := pares(r, mercado)
	if len(x) < 30 || varMuestral(y) == 0 {
		return nan, nan
	}
	return covMuestral(x, y) / varMuestral(y), corr(x, y)
}

// referencia es el mercado contra el que se miden la beta y la correlación, y la tasa libre de riesgo del Sharpe.
type referencia struct {
	nombre     string
	mercado    []float64 // retornos diarios alineados a las fechas del conjunto
	indice     []float64 // nivel en base 100, para graficar
	tasaLibre  float64
	fuenteTasa string
}

// calcularReferencia usa el índice de [panel.risk] si tiene sesiones suficientes; si no, el promedio simple de todas las acciones. La
// tasa libre sale del promedio del período de la tasa configurada y, si falta, de la fija.
func calcularReferencia(d *datos, fechas []string, ret map[string][]float64, r config.PanelRisk) referencia {
	var ref referencia
	n := len(fechas)
	nivel := d.refs[r.Index]
	if len(nivel) > r.MinSessions {
		pos := map[string]int{}
		for i, f := range fechas {
			pos[f] = i
		}
		ref.mercado, ref.indice = make([]float64, n), make([]float64, n)
		for i := range ref.mercado {
			ref.mercado[i], ref.indice[i] = nan, nan
		}
		var previo, primero float64
		for k, f := range d.refFecha {
			x, ok := nivel[f]
			if !ok {
				continue
			}
			if primero == 0 {
				primero = x
			}
			if i, ok := pos[f]; ok {
				ref.indice[i] = x / primero * 100
				if k > 0 && previo != 0 {
					ref.mercado[i] = x/previo - 1
				}
			}
			previo = x
		}
		ref.nombre = fmt.Sprintf("S&P 500 (%s)", r.Index)
	} else {
		ref.mercado, ref.indice = make([]float64, n), make([]float64, n)
		acum := 100.0
		for i := range ref.mercado {
			col := make([]float64, 0, len(d.simbolos))
			for _, s := range d.simbolos {
				col = append(col, ret[s][i])
			}
			ref.mercado[i] = media(col)
			acum *= 1 + zeroSiNaN(ref.mercado[i])
			ref.indice[i] = acum
		}
		ref.nombre = "promedio simple del universo"
	}
	ref.tasaLibre, ref.fuenteTasa = r.RiskFreeFixed, fmt.Sprintf("fija (%.1f%%)", r.RiskFreeFixed*100)
	if r.RiskFreeMode == "irx" {
		if serie := d.refs[r.RiskFreeSymbol]; len(serie) > 0 {
			var xs []float64
			for _, f := range d.refFecha {
				if x, ok := serie[f]; ok {
					xs = append(xs, x)
				}
			}
			ref.tasaLibre, ref.fuenteTasa = media(xs)/100, r.RiskFreeSymbol+", promedio del período"
		}
	}
	return ref
}

// estRiesgo son las estadísticas de riesgo y retorno de un símbolo.
type estRiesgo struct {
	Empresa
	sesiones                                       int
	retorno1A, retorno3A, cagr, vol, vol1A, sharpe float64
	maxDD, calmar, beta, corrMercado               float64
	movExtremos                                    int
}

func estadisticasRiesgo(d *datos, fechas []string, r config.PanelRisk) ([]*estRiesgo, referencia, map[string][]float64) {
	k := r.TradingDaysYear
	ret := make(map[string][]float64, len(d.simbolos))
	for _, s := range d.simbolos {
		ret[s] = retornosDiarios(d.ajustado[s])
	}
	ref := calcularReferencia(d, fechas, ret, r)
	info := map[string]Empresa{}
	for _, e := range d.empresas {
		info[e.Simbolo] = e
	}
	var out []*estRiesgo
	for _, s := range d.simbolos {
		p := sinNaN(d.ajustado[s])
		rs := valoresDe(sinNaN(ret[s]))
		b, c := beta(ret[s], ref.mercado)
		crec := cagr(p, fechas)
		e := &estRiesgo{Empresa: info[s], sesiones: len(p)}
		e.Simbolo = s
		e.vol, e.vol1A = nan, nan
		if len(rs) > 2 {
			e.vol = desvMuestral(rs) * math.Sqrt(float64(k))
		}
		if len(rs) > k {
			e.vol1A = desvMuestral(rs[len(rs)-k:]) * math.Sqrt(float64(k))
		}
		dd := caidaMaxima(p)
		e.retorno1A, e.retorno3A = retornoVentana(p, k), retornoVentana(p, 3*k)
		e.cagr, e.maxDD, e.beta, e.corrMercado = crec, dd, b, c
		e.sharpe, e.calmar = nan, nan
		if e.vol > 0 {
			e.sharpe = (crec - ref.tasaLibre) / e.vol
		}
		if dd < 0 {
			e.calmar = crec / math.Abs(dd)
		}
		for _, x := range rs {
			if math.Abs(x) > r.DailyAlertThreshold {
				e.movExtremos++
			}
		}
		// Con pocas sesiones las métricas anuales no son confiables.
		if e.sesiones < r.MinSessions {
			e.retorno1A, e.retorno3A, e.cagr, e.vol, e.vol1A, e.sharpe, e.calmar, e.beta, e.corrMercado = nan, nan, nan, nan, nan, nan, nan, nan, nan
		}
		// El CAGR de una acción con historia más corta que la del conjunto cubre otra ventana y distorsiona Sharpe y Calmar.
		if float64(e.sesiones) < r.MinHistoryShare*float64(len(fechas)) {
			e.cagr, e.sharpe, e.calmar = nan, nan, nan
		}
		out = append(out, e)
	}
	return out, ref, ret
}

// resumenSector es la mediana de las estadísticas de las empresas de cada sector.
type resumenSector struct {
	sector                   string
	empresas                 int
	cagr, vol, sharpe, maxDD float64
	beta                     float64
}

func calcularResumenSector(est []*estRiesgo) []resumenSector {
	por := map[string][]*estRiesgo{}
	for _, e := range est {
		if e.Sector != "" {
			por[e.Sector] = append(por[e.Sector], e)
		}
	}
	sectores := make([]string, 0, len(por))
	for s := range por {
		sectores = append(sectores, s)
	}
	sort.Strings(sectores)
	out := make([]resumenSector, len(sectores))
	for i, s := range sectores {
		col := func(f func(*estRiesgo) float64) float64 {
			xs := make([]float64, len(por[s]))
			for j, e := range por[s] {
				xs[j] = f(e)
			}
			return mediana(xs)
		}
		out[i] = resumenSector{s, len(por[s]), col(func(e *estRiesgo) float64 { return e.cagr }), col(func(e *estRiesgo) float64 { return e.vol }),
			col(func(e *estRiesgo) float64 { return e.sharpe }), col(func(e *estRiesgo) float64 { return e.maxDD }), col(func(e *estRiesgo) float64 { return e.beta })}
	}
	return out
}

// correlacionSectores es la correlación entre los retornos diarios promedio de cada sector.
func correlacionSectores(d *datos, est []*estRiesgo, ret map[string][]float64, n int) ([]string, [][]float64) {
	sectorDe := map[string]string{}
	for _, e := range est {
		sectorDe[e.Simbolo] = e.Sector
	}
	grupos := map[string][]string{}
	for _, s := range d.simbolos {
		if sec := sectorDe[s]; sec != "" {
			grupos[sec] = append(grupos[sec], s)
		}
	}
	sectores := make([]string, 0, len(grupos))
	for s := range grupos {
		sectores = append(sectores, s)
	}
	sort.Strings(sectores)
	serie := make([][]float64, len(sectores))
	for i, sec := range sectores {
		serie[i] = make([]float64, n)
		for t := 0; t < n; t++ {
			col := make([]float64, 0, len(grupos[sec]))
			for _, s := range grupos[sec] {
				col = append(col, ret[s][t])
			}
			serie[i][t] = media(col)
		}
	}
	m := make([][]float64, len(sectores))
	for i := range m {
		m[i] = make([]float64, len(sectores))
		for j := range m[i] {
			m[i][j] = corr(serie[i], serie[j])
		}
	}
	return sectores, m
}

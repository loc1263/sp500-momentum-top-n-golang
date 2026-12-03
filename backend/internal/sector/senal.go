// Señal de rotación mensual: ranking por retorno de los últimos meses cerrados y posición del modelo.
//
// La posición del modelo es la que salió del cierre anterior (la que se mantiene este mes) y la nueva, la del último cierre. Como la
// selección no depende de los costos ni del capital, alcanza con rankear dos cierres y no hace falta simular el histórico.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package sector

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// ahora es la hora de referencia; las pruebas la reemplazan por una fecha fija.
var ahora = func() time.Time { return time.Now().UTC() }

var nombresMes = [12]string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// Candidato es un ETF con el retorno de la ventana de la señal.
type Candidato struct {
	Tk  string  `json:"tk"`
	Ret float64 `json:"ret"`
}

// Senal indica qué dice el último mes cerrado.
type Senal struct {
	Estrategia  string      `json:"estrategia"`
	Top         int         `json:"top"`
	Cierre      string      `json:"cierre"`
	Ranking     []Candidato `json:"ranking"`
	Actual      string      `json:"actual"` // posición del modelo (la del cierre anterior)
	Nueva       string      `json:"nueva"`  // posición que corresponde según el ranking
	Rotar       bool        `json:"rotar"`
	Revision    string      `json:"revision"`
	RevisionMes string      `json:"revision_mes"`
}

// mensuales deja el último precio de cada mes cerrado ("AAAA-MM"); el mes en curso está incompleto y se descarta.
func mensuales(diaria Serie, hoy time.Time) Serie {
	limite := hoy.Format("2006-01")
	ultimo := map[string]string{}
	for d := range diaria {
		if len(d) < 10 || d[:7] >= limite {
			continue
		}
		if d > ultimo[d[:7]] {
			ultimo[d[:7]] = d
		}
	}
	s := Serie{}
	for m, d := range ultimo {
		s[m] = diaria[d]
	}
	return s
}

// ranking lista (ticker, retorno de la ventana) de mejor a peor al cierre del mes de índice i.
func ranking(tickers, meses []string, mens map[string]Serie, i, ventana int) []Candidato {
	cs := []Candidato{}
	for _, tk := range tickers {
		p0, ok0 := mens[tk][meses[i-ventana]]
		p1, ok1 := mens[tk][meses[i]]
		if ok0 && ok1 && p0 > 0 && !math.IsNaN(p0) && !math.IsNaN(p1) {
			cs = append(cs, Candidato{tk, p1/p0 - 1})
		}
	}
	sort.SliceStable(cs, func(a, b int) bool {
		if cs[a].Ret != cs[b].Ret {
			return cs[a].Ret > cs[b].Ret
		}
		return cs[a].Tk < cs[b].Tk
	})
	return cs
}

// posicion une los tickers de los top primeros del ranking, ordenados: "XLB+XLE".
func posicion(cs []Candidato, top int) string {
	tks := []string{}
	for _, c := range cs[:min(top, len(cs))] {
		tks = append(tks, c.Tk)
	}
	sort.Strings(tks)
	return strings.Join(tks, "+")
}

// calcularSenal rankea los dos últimos meses cerrados sobre el calendario del benchmark.
func calcularSenal(tickers []string, bench string, diarias map[string]Serie, lookback, top int) (Senal, error) {
	hoy := ahora()
	mens := map[string]Serie{}
	for tk, s := range diarias {
		mens[tk] = mensuales(s, hoy)
	}
	meses := make([]string, 0, len(mens[bench]))
	for m := range mens[bench] {
		meses = append(meses, m)
	}
	sort.Strings(meses)
	n := len(meses)
	if n < lookback+2 {
		return Senal{}, fmt.Errorf("la señal necesita %d meses cerrados y hay %d", lookback+2, n)
	}
	nuevo := ranking(tickers, meses, mens, n-1, lookback)
	previo := ranking(tickers, meses, mens, n-2, lookback)
	if len(nuevo) < top || len(previo) < top {
		return Senal{}, fmt.Errorf("la señal necesita al menos %d sectores con %d meses de historia", top, lookback)
	}
	actual, nueva := posicion(previo, top), posicion(nuevo, top)
	proxima := time.Date(hoy.Year(), hoy.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	return Senal{
		Estrategia:  fmt.Sprintf("retorno de %d meses", lookback),
		Top:         top,
		Cierre:      meses[n-1],
		Ranking:     nuevo[:min(5, len(nuevo))],
		Actual:      actual,
		Nueva:       nueva,
		Rotar:       actual != nueva,
		Revision:    proxima.Format(time.DateOnly),
		RevisionMes: fmt.Sprintf("%s de %d", nombresMes[hoy.Month()-1], hoy.Year()),
	}, nil
}

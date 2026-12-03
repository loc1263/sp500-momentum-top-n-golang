// Retornos, volatilidad, caída máxima y rango de 52 semanas a partir de la serie de precios de un símbolo.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"fmt"
	"math"
	"sort"
	"time"

	"topwx/internal/config"
)

type campoVal struct {
	nombre string
	x      float64
	fmt    formato
}

// restarMeses resta meses de calendario sin desbordar al mes siguiente: 31 de marzo menos un mes es 28 o 29 de febrero.
func restarMeses(t time.Time, meses int) time.Time {
	y, m, d := t.Date()
	primero := time.Date(y, m-time.Month(meses), 1, 0, 0, 0, 0, time.UTC)
	ultimo := primero.AddDate(0, 1, -1).Day()
	return time.Date(primero.Year(), primero.Month(), min(d, ultimo), 0, 0, 0, 0, time.UTC)
}

// estadisticasPrecio calcula los retornos por horizonte (con AdjClose), la volatilidad de 1 año, la caída máxima y el rango de 52
// semanas (con Close).
func estadisticasPrecio(cfg config.Indicators, s *preciosSimbolo) []campoVal {
	n := len(s.fechas)
	ultima := s.fechas[n-1]
	var campos []campoVal
	for _, h := range cfg.HorizonsMonths {
		objetivo := restarMeses(ultima, h)
		k := sort.Search(n, func(i int) bool { return s.fechas[i].After(objetivo) })
		// Si la historia empieza unos días después del objetivo se usa el primer dato.
		i := -1
		if k > 0 {
			i = k - 1
		} else if dias(s.fechas[0], objetivo) <= cfg.ToleranceDays {
			i = 0
		}
		x := nan
		if i >= 0 {
			x = s.adj[n-1]/s.adj[i] - 1
		}
		campos = append(campos, campoVal{fmt.Sprintf("Return_%dM", h), x, ratioF})
	}
	ventana := cfg.TradingDaysYear
	vol := nan
	if n > ventana {
		r := make([]float64, 0, ventana)
		for i := n - ventana; i < n; i++ {
			r = append(r, math.Log(s.adj[i]/s.adj[i-1]))
		}
		media := 0.0
		for _, x := range r {
			media += x
		}
		media /= float64(len(r))
		v := 0.0
		for _, x := range r {
			v += (x - media) * (x - media)
		}
		v /= float64(len(r) - 1)
		vol = math.Sqrt(v) * math.Sqrt(float64(ventana))
	}
	maximo, caida := -math.MaxFloat64, 0.0
	for _, x := range s.adj {
		maximo = math.Max(maximo, x)
		caida = math.Min(caida, x/maximo-1)
	}
	anio := s.close[max(0, n-ventana):]
	alto, bajo := -math.MaxFloat64, math.MaxFloat64
	for _, x := range anio {
		alto, bajo = math.Max(alto, x), math.Min(bajo, x)
	}
	ultimoClose := s.close[n-1]
	return append(campos,
		campoVal{"Volatility_1Y", vol, ratioF},
		campoVal{"MaxDrawdown", caida, ratioF},
		campoVal{"High52w", alto, ratioF},
		campoVal{"Low52w", bajo, ratioF},
		campoVal{"PctFromHigh52w", ultimoClose/alto - 1, ratioF},
		campoVal{"PctFromLow52w", ultimoClose/bajo - 1, ratioF},
	)
}

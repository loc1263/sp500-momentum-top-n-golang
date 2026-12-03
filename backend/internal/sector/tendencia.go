// Seguimiento de tendencia por sector: retornos recientes, estado y cambio frente a hace 5 y 20 días.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package sector

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

const (
	ventanaSemana = 5  // días hábiles de una semana, y de cuánto se mira hacia atrás
	ventanaMes    = 20 // días hábiles de un mes
	ventanaMedia  = 50 // días de la media móvil que define "en tendencia"
	atrasMes      = 20 // cuántos días atrás se mide la segunda comparación
	umbralCambio  = 0.002
)

// Serie es el precio ajustado por día, con clave "AAAA-MM-DD".
type Serie = map[string]float64

// Flecha de cambio del retorno mensual frente a hace 5 días.
const (
	Sube  = "sube"
	Baja  = "baja"
	Igual = "igual"
)

// Estado es la situación de un ETF sectorial hoy y hace 5 días.
type Estado struct {
	Tk             string  `json:"tk"`
	Nombre         string  `json:"nombre"`
	Precio         float64 `json:"precio"`
	Ret5           float64 `json:"ret5"`
	Ret5Ant        float64 `json:"ret5_ant"`
	Ret20          float64 `json:"ret20"`
	Ret20Ant       float64 `json:"ret20_ant"`
	Ret5Hace20     float64 `json:"ret5_hace20"`
	Ret20Hace20    float64 `json:"ret20_hace20"`
	EnTendencia    bool    `json:"en_tendencia"`
	EnTendenciaAnt bool    `json:"en_tendencia_ant"`
	Cambio         string  `json:"cambio"`
}

// SerieSector son los precios de un ETF alineados a Tendencia.Fechas; null donde no hay dato.
type SerieSector struct {
	Tk     string     `json:"tk"`
	Nombre string     `json:"nombre"`
	Px     []*float64 `json:"px"`
}

// Referencia es el benchmark con los mismos retornos que un sector.
type Referencia struct {
	Tk          string     `json:"tk"`
	Ret5        float64    `json:"ret5"`
	Ret20       float64    `json:"ret20"`
	Ret5Hace20  float64    `json:"ret5_hace20"`
	Ret20Hace20 float64    `json:"ret20_hace20"`
	Px          []*float64 `json:"px"`
}

// Tendencia reúne la tabla de sectores y las series para graficar.
type Tendencia struct {
	Ultima     string        `json:"ultima"`
	Referencia string        `json:"referencia"` // el día de hace 5 días
	Fechas     []string      `json:"fechas"`
	Series     []SerieSector `json:"series"`
	Sectores   []Estado      `json:"sectores"` // del mejor al peor retorno de 20 días
	Omitidos   []string      `json:"omitidos,omitempty"`
	Bench      *Referencia   `json:"bench,omitempty"` // nil si no hay datos suficientes del benchmark
}

// calcularTendencia arma el seguimiento de los tickers, con bench como referencia, sobre el calendario que forman sus fechas. Un
// ticker sin historia suficiente (50 días más los 5 de comparación) queda en Omitidos.
func calcularTendencia(tickers []string, bench string, datos map[string]Serie) (Tendencia, error) {
	vistas := map[string]bool{}
	for _, tk := range append([]string{bench}, tickers...) {
		for d := range datos[tk] {
			vistas[d] = true
		}
	}
	fechas := make([]string, 0, len(vistas))
	for d := range vistas {
		fechas = append(fechas, d)
	}
	sort.Strings(fechas)
	n := len(fechas)
	if n < ventanaMedia+ventanaSemana {
		return Tendencia{}, errors.New("no hay datos suficientes para el seguimiento")
	}
	ult, ref := n-1, n-1-ventanaSemana

	columna := func(tk string) []float64 {
		col := make([]float64, n)
		for i, d := range fechas {
			v, ok := datos[tk][d]
			if !ok {
				v = math.NaN()
			}
			col[i] = v
		}
		return col
	}
	t := Tendencia{Ultima: fechas[ult], Referencia: fechas[ref], Fechas: fechas}
	colBench := columna(bench)
	if h, ok := retornos(colBench, ult); ok {
		if m, ok := retornos(colBench, ult-atrasMes); ok {
			t.Bench = &Referencia{bench, h.ret5, h.ret20, m.ret5, m.ret20, serieJSON(bench, colBench).Px}
		}
	}
	for _, tk := range tickers {
		col := columna(tk)
		e, ok := estado(tk, col, ult, ref)
		if !ok {
			t.Omitidos = append(t.Omitidos, tk)
			continue
		}
		t.Sectores = append(t.Sectores, e)
		t.Series = append(t.Series, serieJSON(tk, col))
	}
	if len(t.Sectores) == 0 {
		return Tendencia{}, fmt.Errorf("ningún sector tiene historia suficiente (%v)", t.Omitidos)
	}
	sort.SliceStable(t.Sectores, func(a, b int) bool {
		if t.Sectores[a].Ret20 != t.Sectores[b].Ret20 {
			return t.Sectores[a].Ret20 > t.Sectores[b].Ret20
		}
		return t.Sectores[a].Tk < t.Sectores[b].Tk
	})
	return t, nil
}

func estado(tk string, col []float64, ult, ref int) (Estado, bool) {
	hoy, okHoy := medidas(col, ult)
	antes, okAntes := medidas(col, ref)
	mes, okMes := retornos(col, ult-atrasMes)
	if !okHoy || !okAntes || !okMes {
		return Estado{}, false
	}
	cambio := Igual
	switch d := hoy.ret20 - antes.ret20; {
	case d > umbralCambio:
		cambio = Sube
	case d < -umbralCambio:
		cambio = Baja
	}
	return Estado{
		Tk: tk, Nombre: Nombres[tk], Precio: col[ult],
		Ret5: hoy.ret5, Ret5Ant: antes.ret5,
		Ret20: hoy.ret20, Ret20Ant: antes.ret20,
		Ret5Hace20: mes.ret5, Ret20Hace20: mes.ret20,
		EnTendencia: hoy.sobreMedia, EnTendenciaAnt: antes.sobreMedia,
		Cambio: cambio,
	}, true
}

type retornoPar struct{ ret5, ret20 float64 }

type medida struct {
	retornoPar
	sobreMedia bool // el precio está sobre su media de ventanaMedia días
}

// retornos da los retornos de 5 y 20 días al cierre del día i.
func retornos(col []float64, i int) (retornoPar, bool) {
	if i-ventanaMes < 0 || i >= len(col) {
		return retornoPar{}, false
	}
	a, b, c := col[i], col[i-ventanaSemana], col[i-ventanaMes]
	if math.IsNaN(a) || math.IsNaN(b) || math.IsNaN(c) {
		return retornoPar{}, false
	}
	return retornoPar{a/b - 1, a/c - 1}, true
}

// medidas calcula lo que se ve al cierre del día i; ok es false si falta algún precio de las ventanas.
func medidas(col []float64, i int) (m medida, ok bool) {
	if i-ventanaMedia+1 < 0 {
		return m, false
	}
	suma := 0.0
	for _, v := range col[i-ventanaMedia+1 : i+1] {
		if math.IsNaN(v) {
			return m, false
		}
		suma += v
	}
	r, ok := retornos(col, i)
	if !ok {
		return m, false
	}
	m.retornoPar = r
	m.sobreMedia = col[i] > suma/ventanaMedia
	return m, true
}

// serieJSON redondea a 4 decimales para que el archivo pese poco.
func serieJSON(tk string, col []float64) SerieSector {
	px := make([]*float64, len(col))
	for i, v := range col {
		if !math.IsNaN(v) {
			r := math.Round(v*1e4) / 1e4
			px[i] = &r
		}
	}
	return SerieSector{tk, Nombres[tk], px}
}

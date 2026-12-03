// Estadística básica sobre series con datos ausentes (NaN), con la misma semántica de pandas: los NaN se omiten y, sin datos
// suficientes, el resultado queda vacío.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"math"
	"sort"
	"strconv"
)

func validos(xs []float64) []float64 {
	out := make([]float64, 0, len(xs))
	for _, x := range xs {
		if !esNaN(x) {
			out = append(out, x)
		}
	}
	return out
}

// media omite los NaN; NaN si no queda ninguno.
func media(xs []float64) float64 {
	n, s := 0, 0.0
	for _, x := range xs {
		if !esNaN(x) {
			s += x
			n++
		}
	}
	if n == 0 {
		return nan
	}
	return s / float64(n)
}

// varMuestral es la varianza con ddof = 1 sobre los valores válidos; NaN con menos de 2.
func varMuestral(xs []float64) float64 {
	v := validos(xs)
	if len(v) < 2 {
		return nan
	}
	m := media(v)
	s := 0.0
	for _, x := range v {
		s += (x - m) * (x - m)
	}
	return s / float64(len(v)-1)
}

func desvMuestral(xs []float64) float64 { return math.Sqrt(varMuestral(xs)) }

func mediana(xs []float64) float64 {
	v := validos(xs)
	if len(v) == 0 {
		return nan
	}
	sort.Float64s(v)
	if n := len(v); n%2 == 1 {
		return v[n/2]
	} else {
		return (v[n/2-1] + v[n/2]) / 2
	}
}

// covMuestral y corr usan solo los pares sin NaN.
func pares(a, b []float64) ([]float64, []float64) {
	var x, y []float64
	for i := range a {
		if !esNaN(a[i]) && !esNaN(b[i]) {
			x, y = append(x, a[i]), append(y, b[i])
		}
	}
	return x, y
}

func covMuestral(a, b []float64) float64 {
	x, y := pares(a, b)
	if len(x) < 2 {
		return nan
	}
	mx, my := media(x), media(y)
	s := 0.0
	for i := range x {
		s += (x[i] - mx) * (y[i] - my)
	}
	return s / float64(len(x)-1)
}

func corr(a, b []float64) float64 {
	x, y := pares(a, b)
	if len(x) < 2 {
		return nan
	}
	mx, my := media(x), media(y)
	sxy, sxx, syy := 0.0, 0.0, 0.0
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 || syy == 0 {
		return nan
	}
	return sxy / math.Sqrt(sxx*syy)
}

// rangoPromedio da el rango (desde 1) de cada valor con el promedio en los empates; los NaN quedan NaN.
func rangoPromedio(vals []float64) []float64 {
	idx := make([]int, 0, len(vals))
	for i, v := range vals {
		if !esNaN(v) {
			idx = append(idx, i)
		}
	}
	sort.SliceStable(idx, func(a, b int) bool { return vals[idx[a]] < vals[idx[b]] })
	out := make([]float64, len(vals))
	for i := range out {
		out[i] = nan
	}
	for i := 0; i < len(idx); {
		j := i
		for j < len(idx) && vals[idx[j]] == vals[idx[i]] {
			j++
		}
		r := float64(i+1+j) / 2 // promedio de los rangos i+1 .. j
		for k := i; k < j; k++ {
			out[idx[k]] = r
		}
		i = j
	}
	return out
}

// rangoMinDesc da el rango de mayor a menor con el mínimo en los empates (1 + valores estrictamente mayores).
func rangoMinDesc(vals []float64) []float64 {
	out := make([]float64, len(vals))
	for i, v := range vals {
		if esNaN(v) {
			out[i] = nan
			continue
		}
		r := 1
		for _, w := range vals {
			if !esNaN(w) && w > v {
				r++
			}
		}
		out[i] = float64(r)
	}
	return out
}

// redondear redondea a dec decimales con el valor exacto de la representación binaria, igual que round() de Python.
func redondear(x float64, dec int) float64 {
	r, err := strconv.ParseFloat(strconv.FormatFloat(x, 'f', dec, 64), 64)
	if err != nil {
		return x
	}
	return r
}

// fp devuelve un puntero redondeado para el JSON; nil (null) si el dato falta o no es finito.
func fp(x float64, dec int) *float64 {
	if esNaN(x) || math.IsInf(x, 0) {
		return nil
	}
	r := redondear(x, dec)
	return &r
}

func cuenta(xs []float64) int { return len(validos(xs)) }

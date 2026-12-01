// Canal de desviación estándar: regresión lineal del precio, bandas a ±1..±4σ y cálculo de la fila y la serie de cada instrumento.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package desviacion

import "math"

const (
	// SesionesLargo y SesionesCorto son las ventanas del canal de ~10 y ~5 años.
	SesionesLargo = 2500
	SesionesCorto = 1250
	// MinSesiones deja fuera a los instrumentos con muy poca historia.
	MinSesiones = 500
	// paso submuestrea la serie del gráfico: un punto por semana.
	paso = 5
)

// Fila es una línea de la tabla; las etiquetas json son las claves que lee la página.
type Fila struct {
	Rank        int      `json:"rank"`
	Ticker      string   `json:"ticker"`
	Name        string   `json:"name"`
	Sector      string   `json:"sector"`
	McapBn      *float64 `json:"mcap_bn"`
	Close       float64  `json:"close"`
	Mid         float64  `json:"mid"`
	SD          float64  `json:"sd"`
	Z           float64  `json:"z"`
	Banda       string   `json:"banda"`
	M3          float64  `json:"m3"`
	M4          float64  `json:"m4"`
	DistM3Pct   *float64 `json:"dist_m3_pct"`
	DistM4Pct   *float64 `json:"dist_m4_pct"`
	Z5          float64  `json:"z5"`
	Banda5      string   `json:"banda5"`
	M35         float64  `json:"m3_5"`
	M45         float64  `json:"m4_5"`
	Slope5YrPct float64  `json:"slope5_yr_pct"`
	ZLog        float64  `json:"z_log"`
	SlopeYrPct  float64  `json:"slope_yr_pct"`
	Bajista     bool     `json:"bajista"`
	Sesiones    int      `json:"sesiones"`
	HistCorta   bool     `json:"historia_corta"`
	LastDate    string   `json:"last_date"`
}

// Serie son los datos del gráfico de un instrumento: precios semanales y los coeficientes de cada regresión (x = índice de sesión).
type Serie struct {
	D   []string  `json:"d"`
	X   []int     `json:"x"`
	C   []float64 `json:"c"`
	A   float64   `json:"a"`
	B   float64   `json:"b"`
	SD  float64   `json:"sd"`
	S5  int       `json:"s5"`
	A5  float64   `json:"a5"`
	B5  float64   `json:"b5"`
	SD5 float64   `json:"sd5"`
}

// Regresion ajusta y = a + b·x (x = 0..n-1) en forma cerrada; sd usa ddof=1 como el indicador.
func Regresion(y []float64) (a, b, sd float64) {
	n := float64(len(y))
	var media float64
	for _, v := range y {
		media += v
	}
	media /= n
	var sxy, sxx float64
	for i, v := range y {
		xc := float64(i) - (n-1)/2
		sxy += xc * (v - media)
		sxx += xc * xc
	}
	b = sxy / sxx
	a = media - b*(n-1)/2
	var ss float64
	for i, v := range y {
		r := v - (a + b*float64(i))
		ss += r * r
	}
	return a, b, math.Sqrt(ss / (n - 1))
}

// Banda indica en qué tramo del canal cae el z.
func Banda(z float64) string {
	switch {
	case z <= -4:
		return "≤ -4σ"
	case z <= -3:
		return "-3σ a -4σ"
	case z <= -2:
		return "-2σ a -3σ"
	case z <= -1:
		return "-1σ a -2σ"
	case z < 1:
		return "-1σ a +1σ"
	case z < 2:
		return "+1σ a +2σ"
	case z < 3:
		return "+2σ a +3σ"
	}
	return "≥ +3σ"
}

// Valida indica si todos los números de la fila son finitos; un precio plano (σ = 0) o no positivo (log) da NaN o infinito, que JSON no admite.
func (f Fila) Valida() bool {
	for _, v := range []float64{f.Close, f.Mid, f.SD, f.Z, f.M3, f.M4, f.Z5, f.M35, f.M45, f.Slope5YrPct, f.ZLog, f.SlopeYrPct} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func redondear(v float64, dec int) float64 {
	p := math.Pow10(dec)
	return math.Round(v*p) / p
}

func opcional(v float64, dec int) *float64 {
	r := redondear(v, dec)
	return &r
}

// Calcular arma la fila y la serie de e con sus últimas n sesiones (n ≥ MinSesiones). mcap en moneda local, NaN si no hay dato.
func Calcular(e Empresa, fechas []string, px []float64, n int) (Fila, *Serie) {
	fechas, y := fechas[len(fechas)-n:], px[len(px)-n:]
	last := y[n-1]
	a, b, sd := Regresion(y)
	mid := a + b*float64(n-1)
	z := (last - mid) / sd

	ly := make([]float64, n)
	for i, v := range y {
		ly[i] = math.Log(v)
	}
	la, lb, lsd := Regresion(ly)
	zl := (math.Log(last) - (la + lb*float64(n-1))) / lsd

	m3, m4 := mid-3*sd, mid-4*sd
	m5 := min(SesionesCorto, n)
	a5, b5, sd5 := Regresion(y[n-m5:])
	mid5 := a5 + b5*float64(m5-1)
	z5 := (last - mid5) / sd5

	f := Fila{
		Ticker: e.Ticker, Name: e.Name, Sector: e.Sector,
		Close: redondear(last, 2), Mid: redondear(mid, 2), SD: redondear(sd, 2), Z: redondear(z, 2), Banda: Banda(z),
		M3: redondear(m3, 2), M4: redondear(m4, 2),
		Z5: redondear(z5, 2), Banda5: Banda(z5), M35: redondear(mid5-3*sd5, 2), M45: redondear(mid5-4*sd5, 2),
		Slope5YrPct: redondear(b5*252/mid5*100, 1), ZLog: redondear(zl, 2), SlopeYrPct: redondear(b*252/mid*100, 1),
		Bajista: b < 0, Sesiones: n, HistCorta: n < SesionesLargo, LastDate: fechas[n-1],
	}
	if !math.IsNaN(e.MCap) {
		f.McapBn = opcional(e.MCap/1e9, 1)
	}
	if m3 > 0 {
		f.DistM3Pct = opcional((m3/last-1)*100, 1)
	}
	if m4 > 0 {
		f.DistM4Pct = opcional((m4/last-1)*100, 1)
	}

	k := []int{}
	for i := 0; i < n; i += paso {
		k = append(k, i)
	}
	if k[len(k)-1] != n-1 {
		k = append(k, n-1)
	}
	sr := &Serie{X: k, A: redondear(a, 4), B: redondear(b, 6), SD: redondear(sd, 4),
		S5: n - m5, A5: redondear(a5, 4), B5: redondear(b5, 6), SD5: redondear(sd5, 4)}
	for _, i := range k {
		sr.D = append(sr.D, fechas[i])
		sr.C = append(sr.C, redondear(y[i], 2))
	}
	return f, sr
}

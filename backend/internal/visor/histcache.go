// Caché de historial del Visor: guarda en disco el cierre ajustado de cada instrumento y en cada corrida solo pide los días nuevos.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package visor

import (
	"compress/gzip"
	"encoding/json"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/loc1263/gohoo"
)

const (
	// overlapDays es cuánto se retrocede desde la última fecha guardada al pedir los días nuevos. Esas barras repetidas son las
	// que se comparan con lo guardado para saber si Yahoo reescribió el pasado.
	overlapDays = 7
	// overlapTol es la diferencia relativa tolerada en el cierre ajustado de una barra repetida. Un dividendo o un split desplazan
	// todo el pasado por mucho más que esto; lo que queda por debajo es ruido de redondeo de Yahoo.
	overlapTol = 1e-5
)

// cachedChart es el historial guardado de un instrumento: cierre ajustado por fecha y dividendos por fecha de pago.
type cachedChart struct {
	Dates []string           `json:"dates"`
	Close []float64          `json:"close"`
	Divs  map[string]float64 `json:"divs,omitempty"`
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9.\-]`)

func chartPath(dir, ticker string) string {
	return filepath.Join(dir, unsafeName.ReplaceAllString(ticker, "_")+".json.gz")
}

func loadChart(path string) (cachedChart, bool) {
	f, err := os.Open(path)
	if err != nil {
		return cachedChart{}, false
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return cachedChart{}, false
	}
	defer zr.Close()
	var c cachedChart
	if err := json.NewDecoder(zr).Decode(&c); err != nil || len(c.Dates) == 0 || len(c.Dates) != len(c.Close) {
		return cachedChart{}, false
	}
	return c, true
}

func saveChart(path string, c cachedChart) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	zw := gzip.NewWriter(f)
	err = json.NewEncoder(zw).Encode(c)
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// chartOf arma el historial a guardar a partir de una descarga completa.
func chartOf(res *gohoo.ChartResult) cachedChart {
	s := SeriesOf(res.Bars)
	return cachedChart{Dates: s.Dates, Close: s.Close, Divs: res.Dividends}
}

func (c cachedChart) series() Series { return Series{Dates: c.Dates, Close: c.Close} }

// overlapStart es la fecha desde la que se piden los días nuevos.
func (c cachedChart) overlapStart() (time.Time, bool) {
	last, err := time.Parse(time.DateOnly, c.Dates[len(c.Dates)-1])
	if err != nil {
		return time.Time{}, false
	}
	return last.AddDate(0, 0, -overlapDays), true
}

// extend agrega a old las barras de res, que parten unos días antes de la última fecha guardada. Devuelve ok=false si el pasado
// cambió (split, dividendo o ajuste de Yahoo) o si no hay forma de comprobarlo: entonces hay que bajar el historial completo.
//
// La última fecha guardada no se compara: puede ser una barra de una rueda abierta que aún cambia. Las anteriores, en cambio, son
// cierres definitivos y solo difieren si Yahoo recalculó el ajuste.
func extend(old cachedChart, res *gohoo.ChartResult, keepFrom time.Time) (cachedChart, bool) {
	if len(res.Splits) > 0 {
		return cachedChart{}, false
	}
	nw := SeriesOf(res.Bars)
	if len(nw.Dates) == 0 {
		return cachedChart{}, false
	}
	prev := make(map[string]float64, len(old.Dates))
	for i, d := range old.Dates {
		prev[d] = old.Close[i]
	}
	last := old.Dates[len(old.Dates)-1]
	compared := 0
	for i, d := range nw.Dates {
		if d >= last {
			continue
		}
		if p, ok := prev[d]; ok {
			compared++
			if math.Abs(nw.Close[i]-p) > overlapTol*p {
				return cachedChart{}, false
			}
		}
	}
	if compared == 0 {
		return cachedChart{}, false
	}

	out := cachedChart{Divs: map[string]float64{}}
	maps.Copy(out.Divs, old.Divs)
	maps.Copy(out.Divs, res.Dividends)
	for i, d := range old.Dates {
		if d >= nw.Dates[0] {
			break
		}
		out.Dates, out.Close = append(out.Dates, d), append(out.Close, old.Close[i])
	}
	out.Dates, out.Close = append(out.Dates, nw.Dates...), append(out.Close, nw.Close...)
	return out.trim(keepFrom), true
}

// trim descarta lo anterior a from para que el archivo no crezca con las corridas.
func (c cachedChart) trim(from time.Time) cachedChart {
	cut := from.Format(time.DateOnly)
	i := 0
	for i < len(c.Dates) && c.Dates[i] < cut {
		i++
	}
	c.Dates, c.Close = c.Dates[i:], c.Close[i:]
	for d := range c.Divs {
		if d < cut {
			delete(c.Divs, d)
		}
	}
	return c
}

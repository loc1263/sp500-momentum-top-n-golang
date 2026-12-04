// Caché de precios diarios por instrumento, compartida por todas las secciones: guarda en disco el cierre, el cierre ajustado, los
// dividendos y los splits, y en cada corrida pide a Yahoo solo los días nuevos (o nada, si lo guardado es reciente).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package pricecache

import (
	"compress/gzip"
	"encoding/json"
	"io"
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

// Chart es el historial guardado de un instrumento. Close es el cierre sin ajustar por dividendos y Adj el ajustado; Divs y Splits
// van por fecha. From es el inicio de la ventana pedida a Yahoo (no la primera barra: un instrumento joven empieza después).
type Chart struct {
	Dates   []string           `json:"dates"`
	Close   []float64          `json:"close"`
	Adj     []float64          `json:"adj"`
	Divs    map[string]float64 `json:"divs,omitempty"`
	Splits  map[string]float64 `json:"splits,omitempty"`
	From    string             `json:"from"`
	Fetched time.Time          `json:"fetched"`
}

// maxChartBytes acota lo que se descomprime de un archivo de precios: un .json.gz alterado no debe agotar la memoria.
const maxChartBytes = 64 << 20

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9.\-]`)

func chartPath(dir, ticker string) string {
	return filepath.Join(dir, unsafeName.ReplaceAllString(ticker, "_")+".json.gz")
}

func loadChart(path string) (Chart, bool) {
	f, err := os.Open(path)
	if err != nil {
		return Chart{}, false
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return Chart{}, false
	}
	defer zr.Close()
	var c Chart
	if err := json.NewDecoder(io.LimitReader(zr, maxChartBytes)).Decode(&c); err != nil || len(c.Dates) == 0 || len(c.Dates) != len(c.Close) || len(c.Dates) != len(c.Adj) {
		return Chart{}, false
	}
	return c, true
}

// saveChart escribe en un temporal propio y renombra: procesos que coincidan sobre un mismo ticker no se pisan a medias.
func saveChart(path string, c Chart) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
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
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// chartOf arma el historial a guardar a partir de una respuesta de Yahoo. Se omiten las barras sin cierre, sin cierre ajustado o con
// el ajustado no positivo.
func chartOf(res *gohoo.ChartResult, from, now time.Time) Chart {
	c := Chart{Divs: res.Dividends, Splits: res.Splits, From: from.Format(time.DateOnly), Fetched: now}
	for _, b := range res.Bars {
		if math.IsNaN(b.Close) || math.IsNaN(b.AdjClose) || b.AdjClose <= 0 {
			continue
		}
		c.Dates = append(c.Dates, b.Time.Format(time.DateOnly))
		c.Close = append(c.Close, b.Close)
		c.Adj = append(c.Adj, b.AdjClose)
	}
	return c
}

// overlapStart es la fecha desde la que se piden los días nuevos.
func (c Chart) overlapStart() (time.Time, bool) {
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
func extend(old Chart, res *gohoo.ChartResult, keepFrom, now time.Time) (Chart, bool) {
	if len(res.Splits) > 0 {
		return Chart{}, false
	}
	nw := chartOf(res, keepFrom, now)
	if len(nw.Dates) == 0 {
		return Chart{}, false
	}
	prev := make(map[string]float64, len(old.Dates))
	for i, d := range old.Dates {
		prev[d] = old.Adj[i]
	}
	last := old.Dates[len(old.Dates)-1]
	compared := 0
	for i, d := range nw.Dates {
		if d >= last {
			continue
		}
		if p, ok := prev[d]; ok {
			compared++
			if math.Abs(nw.Adj[i]-p) > overlapTol*p {
				return Chart{}, false
			}
		}
	}
	if compared == 0 {
		return Chart{}, false
	}

	out := Chart{Divs: map[string]float64{}, Splits: old.Splits, From: keepFrom.Format(time.DateOnly), Fetched: now}
	maps.Copy(out.Divs, old.Divs)
	maps.Copy(out.Divs, res.Dividends)
	for i, d := range old.Dates {
		if d >= nw.Dates[0] {
			break
		}
		out.Dates, out.Close, out.Adj = append(out.Dates, d), append(out.Close, old.Close[i]), append(out.Adj, old.Adj[i])
	}
	out.Dates, out.Close, out.Adj = append(out.Dates, nw.Dates...), append(out.Close, nw.Close...), append(out.Adj, nw.Adj...)
	return out.since(out.From), true
}

// since devuelve el historial desde la fecha from (inclusive), con los dividendos y splits de ese tramo.
func (c Chart) since(from string) Chart {
	i := 0
	for i < len(c.Dates) && c.Dates[i] < from {
		i++
	}
	c.Dates, c.Close, c.Adj = c.Dates[i:], c.Close[i:], c.Adj[i:]
	c.Divs, c.Splits = tail(c.Divs, from), tail(c.Splits, from)
	return c
}

func tail(m map[string]float64, from string) map[string]float64 {
	if len(m) == 0 {
		return m
	}
	out := make(map[string]float64, len(m))
	for d, v := range m {
		if d >= from {
			out[d] = v
		}
	}
	return out
}

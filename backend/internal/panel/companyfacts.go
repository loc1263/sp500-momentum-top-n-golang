// Datos XBRL de companyfacts de la SEC: lectura y filtro de los hechos que usan los fundamentales y el recuento de acciones.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
)

// companyFacts es el JSON de la SEC: taxonomía -> concepto -> unidad -> hechos.
type companyFacts struct {
	Facts map[string]map[string]struct {
		Units map[string][]hecho `json:"units"`
	} `json:"facts"`
}

type hecho struct {
	Start string          `json:"start"`
	End   string          `json:"end"`
	Val   json.RawMessage `json:"val"`
	Accn  string          `json:"accn"`
	Form  string          `json:"form"`
	Filed string          `json:"filed"`
}

// numero devuelve el valor como texto si el hecho es numérico. Los enteros conservan su texto; los decimales se normalizan a la
// representación más corta.
func (h hecho) numero() (string, bool) {
	v := bytes.TrimSpace(h.Val)
	if len(v) == 0 || (v[0] != '-' && (v[0] < '0' || v[0] > '9')) {
		return "", false
	}
	if bytes.ContainsAny(v, ".eE") {
		f, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return "", false
		}
		return strconv.FormatFloat(f, 'f', -1, 64), true
	}
	return string(v), true
}

// ultimos conserva, por cada (inicio, fin), el hecho presentado más recientemente (reexpresiones); solo numéricos de los formularios
// pedidos y presentados desde el corte. Salen ordenados por fin e inicio.
func ultimos(hechos []hecho, formularios map[string]bool, corte string) []hecho {
	type clave struct{ inicio, fin string }
	por := map[clave]hecho{}
	for _, h := range hechos {
		if !formularios[h.Form] || h.Filed < corte {
			continue
		}
		if _, ok := h.numero(); !ok {
			continue
		}
		k := clave{h.Start, h.End}
		if p, ok := por[k]; ok && (p.Filed > h.Filed || (p.Filed == h.Filed && p.Accn >= h.Accn)) {
			continue
		}
		por[k] = h
	}
	out := make([]hecho, 0, len(por))
	for _, h := range por {
		out = append(out, h)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].End != out[j].End {
			return out[i].End < out[j].End
		}
		return out[i].Start < out[j].Start
	})
	return out
}

// Conceptos de acciones que usa la valoración: la portada del informe (dei), el balance y el promedio ponderado diluido.
const (
	conceptoPortada = "EntityCommonStockSharesOutstanding"
	conceptoBalance = "CommonStockSharesOutstanding"
	conceptoDiluida = "WeightedAverageNumberOfDilutedSharesOutstanding"
)

// filaAccion es un hecho de acciones tal como lo presentó la empresa (sin deduplicar: la valoración elige por presentación).
type filaAccion struct {
	Concepto, Inicio, Fin, Valor, Presentado, Accession string
}

// acciones extrae los hechos de acciones (unidad shares) de los formularios pedidos y presentados desde el corte.
func (d *companyFacts) acciones(formularios map[string]bool, corte string) []filaAccion {
	var out []filaAccion
	taxonomias := make([]string, 0, len(d.Facts))
	for t := range d.Facts {
		taxonomias = append(taxonomias, t)
	}
	sort.Strings(taxonomias)
	for _, t := range taxonomias {
		for _, concepto := range []string{conceptoBalance, conceptoDiluida, conceptoPortada} {
			c, ok := d.Facts[t][concepto]
			if !ok {
				continue
			}
			for _, h := range c.Units["shares"] {
				if !formularios[h.Form] || h.Filed < corte {
					continue
				}
				v, ok := h.numero()
				if !ok {
					continue
				}
				out = append(out, filaAccion{concepto, h.Start, h.End, v, h.Filed, h.Accn})
			}
		}
	}
	return out
}

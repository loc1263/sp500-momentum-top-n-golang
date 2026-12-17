// Tabla completa del evaluador para la página: las mismas filas y columnas del Excel, con el color de cada celda y los encabezados
// destacados en verde, en public/tablas/evaluador-completo.json.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-17

package site

import (
	"strings"

	"topwx/internal/xlsx"
)

const fullTableFile = tablasDir + "/evaluador-completo.json"

type fullHead struct {
	T string `json:"t"`
	G bool   `json:"g,omitempty"`
}

// fullCell: t texto, n número (alinea a la derecha) y k nivel de color (good, warn, bad).
type fullCell struct {
	T string `json:"t"`
	N bool   `json:"n,omitempty"`
	K string `json:"k,omitempty"`
}

type fullTable struct {
	Head []fullHead   `json:"head"`
	Rows [][]fullCell `json:"rows"`
}

var toneClass = map[xlsx.Tone]string{xlsx.Good: "good", xlsx.Warn: "warn", xlsx.Bad: "bad"}

// numSuffix es el texto que el Excel agrega al número según su formato.
var numSuffix = map[string]string{`0.0"%"`: " %", `0.00"×"`: "×", `0.0" años"`: " años"}

var numDigits = map[string]int{`0.0"%"`: 1, `0.00"×"`: 2, `0.0" años"`: 1, "#,##0": 0, "0.00": 2}

func fullCellOf(c xlsx.Cell) fullCell {
	out := fullCell{K: toneClass[c.Tone]}
	switch v := c.Value.(type) {
	case string:
		out.T = v
	case float64:
		d, ok := numDigits[c.Format]
		if !ok {
			d = 2
		}
		sign := ""
		if v < 0 {
			sign = "-"
		}
		out.T, out.N = sign+esNum(v, d)+numSuffix[c.Format], true
	}
	return out
}

func newFullTable(sh xlsx.Sheet) fullTable {
	t := fullTable{}
	for _, c := range sh.Rows[0] {
		s, _ := c.Value.(string)
		t.Head = append(t.Head, fullHead{T: strings.TrimSpace(s), G: c.Tone == xlsx.HeadGreen})
	}
	for _, r := range sh.Rows[1:] {
		row := make([]fullCell, len(r))
		for i, c := range r {
			row[i] = fullCellOf(c)
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}

// Página del Visor: Go arma la estructura (pestañas y encabezados con sus filtros) y, por sección, un JSON con los valores crudos y las
// celdas ya formateadas (public/visor/<sección>.json). visor.js baja la sección que se ve y pinta solo la página actual, así el HTML
// no lleva cientos de filas.
//
// Fecha: 2026-11-19

package site

import (
	"fmt"
	"strings"

	"topwx/internal/visor"
)

// visorPage es el contenido propio del Visor (la cáscara va aparte, en shell).
type visorPage struct {
	Date     string
	Sections []sectionView
}

type sectionView struct {
	ID    string
	Label string
	Count int
	Cols  []colView
}

type colView struct {
	Name  string
	Label string
	Text  bool
	Kind  string // «select» (vs_spy), «text» o «range»
}

// visorCell es una celda ya formateada: texto, clase de color y, si corresponde, enlace y título.
type visorCell struct {
	T string `json:"t"`
	C string `json:"c,omitempty"`
	H string `json:"h,omitempty"`
	N string `json:"n,omitempty"`
}

// visorSectionData es public/visor/<sección>.json: valores crudos para filtrar y ordenar, y las celdas de cada fila para pintarlas.
type visorSectionData struct {
	ID     string        `json:"id"`
	Cols   []string      `json:"cols"`
	Text   []bool        `json:"text"`
	Search []int         `json:"search"`
	Rows   [][]any       `json:"rows"`
	Cells  [][]visorCell `json:"cells"`
}

func newVisorPage(p visor.Payload) (visorPage, []visorSectionData, error) {
	pg := visorPage{Date: p.Date}
	var data []visorSectionData
	for _, s := range p.Sections {
		sv := sectionView{ID: s.ID, Label: s.Label, Count: len(s.Rows)}
		sd := visorSectionData{ID: s.ID, Cols: s.Cols, Search: s.Search, Rows: s.Rows}
		for _, c := range s.Cols {
			kind := "range"
			switch {
			case c == "vs_spy":
				kind = "select"
			case isText(c):
				kind = "text"
			}
			sv.Cols = append(sv.Cols, colView{Name: c, Label: label(c), Text: isText(c), Kind: kind})
			sd.Text = append(sd.Text, isText(c))
		}
		for i, r := range s.Rows {
			if len(r) != len(s.Cols) {
				return visorPage{}, nil, fmt.Errorf("sección %s: la fila %d tiene %d celdas y hay %d columnas", s.ID, i, len(r), len(s.Cols))
			}
			cells := make([]visorCell, len(s.Cols))
			for j, col := range s.Cols {
				text := format(s, col, r[j])
				cell := visorCell{T: text, C: strings.TrimSpace(cellClass(s, col, r[j]) + " " + alignClass(col))}
				switch col {
				case "ticker":
					cell.H = tickerURL(s.ID, text)
				case "nombre":
					cell.N = text
				}
				cells[j] = cell
			}
			sd.Cells = append(sd.Cells, cells)
		}
		pg.Sections = append(pg.Sections, sv)
		data = append(data, sd)
	}
	return pg, data, nil
}

func alignClass(col string) string {
	switch {
	case col == "nombre":
		return "name"
	case !isText(col):
		return "r"
	}
	return ""
}

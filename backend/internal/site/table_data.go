// Filas de las tablas grandes (Modelo por score, ETFs por gestora y Evaluador) en public/tablas/<nombre>.json: la página lleva solo
// los encabezados y filtros, y table.js baja las filas y pinta únicamente la página actual (como el Visor), en vez de cargar cientos
// de filas dentro del HTML.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package site

import (
	"os"
	"path/filepath"
)

// tablasDir es la carpeta de public/ con las filas de cada tabla.
const tablasDir = "tablas"

// lazyCell es una celda en el JSON de filas; las claves cortas las lee table.js y equivalen a los campos de cellView:
// c Class, t Text, i Title, h Href, v V (valor para ordenar), x Ext, s Strong, d Dot, p PillLevel, w Views y m HTML.
type lazyCell struct {
	C string `json:"c,omitempty"`
	T string `json:"t"`
	I string `json:"i,omitempty"`
	H string `json:"h,omitempty"`
	V string `json:"v,omitempty"`
	X bool   `json:"x,omitempty"`
	S bool   `json:"s,omitempty"`
	D string `json:"d,omitempty"`
	P string `json:"p,omitempty"`
	W string `json:"w,omitempty"`
	M string `json:"m,omitempty"`
}

// lazyRow es una fila en el JSON: c Class, h Href (clic en la fila), q Search, a Attrs (valores a filtrar) y k las celdas.
type lazyRow struct {
	C string            `json:"c,omitempty"`
	H string            `json:"h,omitempty"`
	Q string            `json:"q,omitempty"`
	A map[string]string `json:"a,omitempty"`
	K []lazyCell        `json:"k"`
}

func lazyRows(rows []trow) []lazyRow {
	out := make([]lazyRow, len(rows))
	for i, r := range rows {
		cells := make([]lazyCell, len(r.Cells))
		for j, c := range r.Cells {
			cells[j] = lazyCell{C: c.Class, T: c.Text, I: c.Title, H: c.Href, V: c.V, X: c.Ext, S: c.Strong, D: c.Dot, P: c.PillLevel, W: c.Views, M: string(c.HTML)}
		}
		out[i] = lazyRow{C: r.Class, H: r.Href, Q: r.Search, A: r.Attrs, K: cells}
	}
	return out
}

// tableRows escribe las filas de la tabla name en public/tablas/name.json.
func (b *builder) tableRows(name string, rows []trow) error {
	return b.writePublic(tablasDir+"/"+name+".json", struct {
		Rows []lazyRow `json:"rows"`
	}{lazyRows(rows)})
}

// resetTables borra las filas que dejó una corrida anterior.
func (b *builder) resetTables() error {
	return os.RemoveAll(filepath.Join(b.public, tablasDir))
}

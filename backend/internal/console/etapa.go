// Resumen de una etapa de corrida: título, tabla con lo generado, notas sangradas.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package console

import (
	"regexp"
	"strings"

	"github.com/loc1263/gologx"
	"github.com/loc1263/gologx/ui"
)

const (
	arrow   = " → "
	noteTag = "  · "

	bannerWidth = 70
)

var leadingNumber = regexp.MustCompile(`^[\d.,]+ `)

// Etapa imprime el título en un recuadro, como las demás secciones, y debajo una tabla con lo generado (cantidad, concepto y archivo). El detalle que no apunta a un archivo
// va como notas; los avisos de la etapa salen como líneas [WARN] del log.
func Etapa(title string, detalle []string) {
	gologx.Banner(title, bannerWidth)
	const qtyHeader = "Cantidad"
	qtyW := len(qtyHeader)
	var rows [][]string
	var notes []string
	for _, d := range detalle {
		left, file, ok := strings.Cut(d, arrow)
		if !ok {
			notes = append(notes, d)
			continue
		}
		qty := ""
		if m := leadingNumber.FindString(left); m != "" {
			qty, left = m[:len(m)-1], left[len(m):]
		}
		qtyW = max(qtyW, ui.VisibleLen(qty))
		rows = append(rows, []string{qty, left, file})
	}
	if len(rows) > 0 {
		for _, r := range rows {
			r[0] = ui.PadLeft(r[0], qtyW)
		}
		gologx.Table([]string{ui.PadLeft(qtyHeader, qtyW), "Concepto", "Archivo"}, rows, 3)
	}
	printList(noteTag, notes)
	gologx.EndBlock()
}

// printList escribe cada texto tras su etiqueta; si no cabe en una línea, continúa bajo el inicio de su texto.
func printList(tag string, items []string) {
	indent := strings.Repeat(" ", ui.VisibleLen(tag))
	for _, item := range items {
		for _, l := range ui.Wrap(tag+item, ui.MaxWidth, &indent) {
			gologx.Println(l)
		}
	}
}

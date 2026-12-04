// Resumen de una etapa de corrida: título, detalle con cifras y flechas alineadas, y avisos sangrados.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package console

import (
	"regexp"
	"strings"

	"topwx/internal/ui"
)

const (
	arrow     = " → "
	noticeTag = "  aviso: "
)

var leadingNumber = regexp.MustCompile(`^[\d.,]+ `)

// Etapa imprime el título y debajo el detalle: las cifras del inicio quedan alineadas a la derecha y las flechas (→) en una misma
// columna. Los avisos van tras «aviso:» y, si no caben en una línea, continúan bajo el inicio de su texto.
func Etapa(title string, detalle, avisos []string) {
	on := useColor()
	Line(ui.Style(on, ui.Bold, title))
	numW := 0
	for _, d := range detalle {
		if m := leadingNumber.FindString(d); m != "" {
			numW = max(numW, len(m)-1)
		}
	}
	left, right := make([]string, len(detalle)), make([]string, len(detalle))
	hasArrow := make([]bool, len(detalle))
	leftW := 0
	for i, d := range detalle {
		if m := leadingNumber.FindString(d); m != "" {
			d = ui.PadLeft(m[:len(m)-1], numW) + d[len(m)-1:]
		}
		left[i], right[i], hasArrow[i] = strings.Cut(d, arrow)
		if hasArrow[i] {
			leftW = max(leftW, ui.VisibleLen(left[i]))
		}
	}
	for i := range detalle {
		line := "  " + left[i]
		if hasArrow[i] {
			line = "  " + ui.PadRight(left[i], leftW) + arrow + right[i]
		}
		Line(line)
	}
	indent := strings.Repeat(" ", len(noticeTag))
	for _, a := range avisos {
		for i, l := range ui.Wrap(noticeTag+a, ui.MaxWidth, &indent) {
			if i == 0 {
				l = strings.Replace(l, "aviso:", ui.Style(on, ui.Yellow, "aviso:"), 1)
			}
			Println(l)
		}
	}
}

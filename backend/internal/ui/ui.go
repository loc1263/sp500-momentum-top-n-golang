// Package ui es la salida de terminal del proyecto: estilos, títulos y tablas sobre pterm, y el ajuste de texto por ancho. Es el único
// paquete que importa pterm; el resto del código pide aquí el formato en vez de escribir secuencias ANSI.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03
package ui

import (
	"io"
	"os"
	"strings"
	"sync"

	"github.com/pterm/pterm"
)

// Tone es el énfasis de un texto.
type Tone int

const (
	Plain Tone = iota
	Dim
	Bold
	Cyan
	Green
	Yellow
	Red
)

var styles = map[Tone]*pterm.Style{
	Dim:    pterm.NewStyle(pterm.FgGray),
	Bold:   pterm.NewStyle(pterm.Bold),
	Cyan:   pterm.NewStyle(pterm.FgCyan),
	Green:  pterm.NewStyle(pterm.FgGreen),
	Yellow: pterm.NewStyle(pterm.FgYellow),
	Red:    pterm.NewStyle(pterm.FgRed),
}

var (
	colorMu    sync.Mutex
	colorCache = map[*os.File]bool{}
)

// Enabled indica si la salida va a una terminal que admite colores (y NO_COLOR no está definido).
func Enabled(stream *os.File) bool {
	colorMu.Lock()
	defer colorMu.Unlock()
	if v, ok := colorCache[stream]; ok {
		return v
	}
	on := isTerminal(stream) && os.Getenv("NO_COLOR") == ""
	if on {
		enableVT(stream)
	}
	colorCache[stream] = on
	return on
}

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// Style aplica el tono al texto si on es verdadero; si no, lo devuelve igual.
func Style(on bool, t Tone, text string) string {
	if !on || t == Plain {
		return text
	}
	return styles[t].Sprint(text)
}

// Paint aplica el tono solo si el stream es una terminal con colores.
func Paint(stream *os.File, t Tone, text string) string { return Style(Enabled(stream), t, text) }

// Rule es una línea de signos igual para separar bloques.
func Rule(on bool, width int) string { return Style(on, Green, strings.Repeat("=", width)) }

// Section escribe un título entre dos líneas de signos igual.
func Section(w io.Writer, on bool, title string, width int) {
	rule := Rule(on, width)
	pterm.Fprintln(w, rule)
	pterm.Fprintln(w, Style(on, Green, title))
	pterm.Fprintln(w, rule)
}

// Table dibuja una tabla con encabezado. Las columnas desde rightFrom van alineadas a la derecha; tone, si no es nil, elige el color
// de cada celda. El ancho total se ajusta a MaxWidth recortando las columnas más anchas.
func Table(w io.Writer, on bool, headers []string, rows [][]string, rightFrom int, tone func(cell string) Tone) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len([]rune(h))
	}
	for _, r := range rows {
		for i := 0; i < len(headers) && i < len(r); i++ {
			widths[i] = max(widths[i], len([]rune(r[i])))
		}
	}
	widths = FitWidths(widths, 3, MaxWidth, 8)

	cell := func(cells []string, i int, paint bool) string {
		c := ""
		if i < len(cells) {
			c = cells[i]
		}
		c = Truncate(c, widths[i])
		padded := PadRight(c, widths[i])
		if i >= rightFrom {
			padded = PadLeft(c, widths[i])
		}
		if paint && tone != nil {
			padded = Style(on, tone(strings.TrimSpace(c)), padded)
		}
		return padded
	}
	data := make(pterm.TableData, 0, len(rows)+1)
	for ri := -1; ri < len(rows); ri++ {
		cells, paint := headers, false
		if ri >= 0 {
			cells, paint = rows[ri], true
		}
		line := make([]string, len(headers))
		for i := range headers {
			line[i] = cell(cells, i, paint)
		}
		data = append(data, line)
	}
	// pterm trae estilos propios por defecto: se fijan siempre para que sin color la salida sea texto plano.
	head, sep := pterm.NewStyle(), pterm.NewStyle()
	if on {
		head, sep = styles[Bold], styles[Dim]
	}
	t := pterm.DefaultTable.WithHasHeader().WithData(data).WithSeparator(" │ ").WithHeaderRowSeparator("─").
		WithHeaderStyle(head).WithSeparatorStyle(sep).WithHeaderRowSeparatorStyle(sep)
	out, err := t.Srender()
	if err != nil {
		return
	}
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		if !strings.Contains(l, "\x1b") {
			lines[i] = strings.TrimRight(l, " ")
		}
	}
	pterm.Fprint(w, strings.Join(lines, "\n"))
}

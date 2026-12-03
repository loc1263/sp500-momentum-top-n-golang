// Package console es la salida por terminal: tablas de texto y resúmenes de cada tipo de corrida.
//
// Fecha: 2026-11-19
package console

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"topwx/internal/logx"
	"topwx/internal/market"
	"topwx/internal/numfmt"
	"topwx/internal/termfmt"
)

var Out io.Writer = os.Stdout

var signedPercent = regexp.MustCompile(`^[+-]\d[\d,]*(\.\d+)?%$`)

func useColor() bool { return Out == io.Writer(os.Stdout) && logx.ColorEnabled(os.Stdout) }

func Println(args ...any) { fmt.Fprintln(Out, args...) }

func Line(text string) {
	for _, l := range termfmt.WrapDefault(text) {
		fmt.Fprintln(Out, l)
	}
}

func Linef(format string, args ...any) { Line(fmt.Sprintf(format, args...)) }

func Banner(text string, width int) {
	frame := strings.Repeat("=", width)
	if useColor() {
		frame = termfmt.Color(frame, termfmt.Green)
	}
	fmt.Fprintln(Out, "\n"+frame)
	if useColor() && len([]rune(text)) <= termfmt.MaxWidth {
		text = termfmt.Color(text, termfmt.Bold)
	}
	Line(text)
	fmt.Fprintln(Out, frame)
}

func paintCell(cell, padded string) string {
	c := strings.TrimSpace(cell)
	if signedPercent.MatchString(c) {
		v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSuffix(c, "%"), ",", ""), 64)
		if err == nil && v != 0 {
			if strings.HasPrefix(c, "+") {
				return termfmt.Color(padded, termfmt.Green)
			}
			return termfmt.Color(padded, termfmt.Red)
		}
	}
	return padded
}

func Table(headers []string, rows [][]string, rightFrom int) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len([]rune(h))
	}
	for _, r := range rows {
		for i := 0; i < len(headers) && i < len(r); i++ {
			widths[i] = max(widths[i], len([]rune(r[i])))
		}
	}
	widths = termfmt.FitWidths(widths, 3, termfmt.MaxWidth, 8)
	colored := useColor()

	line := func(cells []string, paint bool) string {
		parts := make([]string, len(headers))
		for i := range headers {
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			cell = termfmt.Truncate(cell, widths[i])
			padded := termfmt.PadRight(cell, widths[i])
			if i >= rightFrom {
				padded = termfmt.PadLeft(cell, widths[i])
			}
			if paint && colored {
				padded = paintCell(cell, padded)
			}
			parts[i] = padded
		}
		return strings.Join(parts, " | ")
	}
	head := line(headers, false)
	if colored {
		head = termfmt.Color(head, termfmt.Bold)
	}
	fmt.Fprintln(Out, head)
	seps := make([]string, len(widths))
	for i, w := range widths {
		seps[i] = strings.Repeat("-", w)
	}
	fmt.Fprintln(Out, strings.Join(seps, "-+-"))
	for _, r := range rows {
		fmt.Fprintln(Out, line(r, true))
	}
}

func Actual(topN, months int, minCapB float64, asOf string, windowStart string, windowRows int, headers []string,
	rows [][]string, weight float64, notes []string, alternates [][]string) {
	Banner(fmt.Sprintf("TOP %d S&P 500%s - últimos %d meses", topN, market.Title(minCapB), months), 70)
	Linef("Datos al cierre del %s (ventana %s a %s, %d ruedas)", asOf, windowStart, asOf, windowRows)
	if minCapB != 0 {
		Linef("Universo: %s (cap. aprox. >= US$ %s B)", market.Label(minCapB), numfmt.G(minCapB))
	}
	Line("")
	Table(headers, rows, 1)
	Linef("\n→ Ponderación igual: %.1f%% cada una. Se rebalancea cada %d meses.", weight, months)
	for _, n := range notes {
		Line(n)
	}
	if len(alternates) > 0 {
		Line("\nSuplentes (puestos siguientes, como reemplazo posible de alguna acción del top):")
		Table(headers, alternates, 1)
	}
}

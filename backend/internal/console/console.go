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

	"topwx/internal/market"
	"topwx/internal/numfmt"
	"topwx/internal/ui"
)

var Out io.Writer = os.Stdout

var signedPercent = regexp.MustCompile(`^[+-]\d[\d,]*(\.\d+)?%$`)

func useColor() bool { return Out == io.Writer(os.Stdout) && ui.Enabled(os.Stdout) }

func Println(args ...any) { fmt.Fprintln(Out, args...) }

func Line(text string) {
	for _, l := range ui.WrapDefault(text) {
		fmt.Fprintln(Out, l)
	}
}

func Linef(format string, args ...any) { Line(fmt.Sprintf(format, args...)) }

func Banner(text string, width int) {
	on := useColor()
	fmt.Fprintln(Out)
	ui.Section(Out, on, text, width)
}

// cellTone colorea los porcentajes con signo: verde si suben y rojo si bajan.
func cellTone(cell string) ui.Tone {
	if signedPercent.MatchString(cell) {
		if v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSuffix(cell, "%"), ",", ""), 64); err == nil && v != 0 {
			if strings.HasPrefix(cell, "+") {
				return ui.Green
			}
			return ui.Red
		}
	}
	return ui.Plain
}

// Table dibuja una tabla; las columnas desde rightFrom van alineadas a la derecha.
func Table(headers []string, rows [][]string, rightFrom int) {
	ui.Table(Out, useColor(), headers, rows, rightFrom, cellTone)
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

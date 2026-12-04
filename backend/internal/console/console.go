// Package console es la salida por terminal propia de topwx: el resumen del Top actual y el de cada etapa del Panel. Lo genérico
// (líneas, tablas, secciones) vive en gologx.
//
// Fecha: 2026-11-19
package console

import (
	"fmt"

	"github.com/loc1263/gologx"
	"topwx/internal/market"
	"topwx/internal/numfmt"
)

func Actual(topN, months int, minCapB float64, asOf string, windowStart string, windowRows int, headers []string,
	rows [][]string, weight float64, notes []string, alternates [][]string) {
	gologx.Banner(fmt.Sprintf("TOP %d S&P 500%s - últimos %d meses", topN, market.Title(minCapB), months), 70)
	gologx.Linef("Datos al cierre del %s (ventana %s a %s, %d ruedas)", asOf, windowStart, asOf, windowRows)
	if minCapB != 0 {
		gologx.Linef("Universo: %s (cap. aprox. >= US$ %s B)", market.Label(minCapB), numfmt.G(minCapB))
	}
	gologx.Line("")
	gologx.Table(headers, rows, 1)
	gologx.Linef("→ Ponderación igual: %.1f%% cada una. Se rebalancea cada %d meses.", weight, months)
	for _, n := range notes {
		gologx.Line(n)
	}
	if len(alternates) > 0 {
		gologx.Line("Suplentes (puestos siguientes, como reemplazo posible de alguna acción del top):")
		gologx.Table(headers, alternates, 1)
	}
}

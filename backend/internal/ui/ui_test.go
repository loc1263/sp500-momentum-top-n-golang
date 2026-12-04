// Pruebas de la capa de terminal: estilos con y sin color, tabla alineada y recorte al ancho máximo.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package ui

import (
	"bytes"
	"strings"
	"testing"
)

func TestStyleIsPlainWhenOff(t *testing.T) {
	if got := Style(false, Red, "x"); got != "x" {
		t.Errorf("sin color: %q", got)
	}
	if got := Style(true, Plain, "x"); got != "x" {
		t.Errorf("tono Plain: %q", got)
	}
	if got := Style(true, Red, "x"); !strings.Contains(got, "\x1b[") || VisibleLen(got) != 1 {
		t.Errorf("con color: %q", got)
	}
}

func TestTablePlainHasNoEscapes(t *testing.T) {
	var buf bytes.Buffer
	Table(&buf, false, []string{"A", "B"}, [][]string{{"x", "1"}, {"yy", "22"}}, 1, func(string) Tone { return Red })
	if strings.Contains(buf.String(), "\x1b") {
		t.Errorf("la tabla sin color trae secuencias: %q", buf.String())
	}
	want := "A  │  B\n───────\nx  │  1\nyy │ 22\n"
	if !strings.Contains(buf.String(), "x  │  1") || !strings.Contains(buf.String(), "yy │ 22") {
		t.Errorf("tabla = %q, quiero algo como %q", buf.String(), want)
	}
}

func TestTableColorsCellsWhenOn(t *testing.T) {
	var buf bytes.Buffer
	Table(&buf, true, []string{"A"}, [][]string{{"+1.0%"}}, 0, func(string) Tone { return Green })
	if !strings.Contains(buf.String(), "\x1b[32m") {
		t.Errorf("la celda debía ir en verde: %q", buf.String())
	}
}

func TestSectionFramesTitle(t *testing.T) {
	var buf bytes.Buffer
	Section(&buf, false, "TÍTULO", 10)
	if buf.String() != "==========\nTÍTULO\n==========\n" {
		t.Errorf("marco: %q", buf.String())
	}
}

// Pruebas de la página Sectores: el JSON del backend llega como cuerpo de la página y, sin él, se avisa qué comando correr.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package site

import (
	"strings"
	"testing"

	"topwx/internal/sector"
)

func TestSectorPasaElPayloadAlCuerpo(t *testing.T) {
	out := t.TempDir()
	p := &sector.Payload{Generado: "2026-12-03 10:00"}
	p.Ultima = "2026-12-03"
	p.Senal = sector.Senal{Cierre: "2026-11", Actual: "XLB+XLE", Nueva: "XLB+XLE"}
	if _, err := Build(Inputs{Sector: p}, out); err != nil {
		t.Fatal(err)
	}
	wantAll(t, "sector", page(t, out, "sector"), `"Page":"sector"`, `"ultima":"2026-12-03"`, `"cierre":"2026-11"`, `"Href":"sector.html","Active":true`)
}

func TestSectorSinDatosAvisaQueComando(t *testing.T) {
	out := t.TempDir()
	if _, err := Build(Inputs{}, out); err != nil {
		t.Fatal(err)
	}
	if got := page(t, out, "sector"); !strings.Contains(got, "topwx sector") {
		t.Errorf("sin aviso del comando: %s", got)
	}
}

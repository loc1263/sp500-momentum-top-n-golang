// Pruebas de las listas de los universos: ETF desde el reporte de etfq e IPSA desde su lista fija.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package desviacion

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEmpresasETFDesdeElReporte(t *testing.T) {
	raw := json.RawMessage(`{"rows":[{"ticker":"IVV","name":"iShares Core S&P 500","category":"Large Blend"},{"ticker":"VTI","name":"Vanguard Total","category":"Sin categoría"}]}`)
	emp, err := empresasETF(raw)
	if err != nil || len(emp) != 2 {
		t.Fatalf("emp=%v err=%v", emp, err)
	}
	if e := emp[0]; e.Ticker != "IVV" || e.YF != "IVV" || e.Sector != "Large Blend" || e.MCap == e.MCap {
		t.Errorf("fila inesperada: %+v", e)
	}
}

func TestEmpresasETFSinReporte(t *testing.T) {
	if _, err := empresasETF(nil); err == nil || !strings.Contains(err.Error(), "topwx etfq") {
		t.Errorf("sin aviso del comando: %v", err)
	}
	if _, err := empresasETF(json.RawMessage(`{`)); err == nil {
		t.Error("un JSON roto debía fallar")
	}
}

func TestListaIPSAConservaElSufijo(t *testing.T) {
	emp, err := parseLista(listaIPSA, true)
	if err != nil || len(emp) == 0 {
		t.Fatalf("emp=%d err=%v", len(emp), err)
	}
	for _, e := range emp {
		if !strings.HasSuffix(e.YF, ".SN") {
			t.Errorf("%s perdió el sufijo: %s", e.Ticker, e.YF)
		}
	}
}

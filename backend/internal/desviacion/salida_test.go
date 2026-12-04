// Pruebas de la salida del canal de desviación: orden del ranking y escritura atómica de los JSON de un universo.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package desviacion

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestOrdenarRanksCheapestFirstByZOrByLogZ(t *testing.T) {
	filas := []Fila{{Ticker: "A", Z: 1, ZLog: -2}, {Ticker: "B", Z: -1, ZLog: 3}, {Ticker: "C", Z: 0, ZLog: 0}}
	ordenar(filas, false)
	if filas[0].Ticker != "B" || filas[1].Ticker != "C" || filas[2].Ticker != "A" {
		t.Errorf("por z: %v", []string{filas[0].Ticker, filas[1].Ticker, filas[2].Ticker})
	}
	for i, f := range filas {
		if f.Rank != i+1 {
			t.Errorf("ranking de %s: %d", f.Ticker, f.Rank)
		}
	}
	ordenar(filas, true)
	if filas[0].Ticker != "A" || filas[2].Ticker != "B" {
		t.Errorf("por z logarítmico: %v", []string{filas[0].Ticker, filas[1].Ticker, filas[2].Ticker})
	}
}

func TestEscribirReplacesTheUniverseFolderWithIndexAndSeries(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "sp500")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "viejo.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Resultado{
		Payload: Payload{ID: "sp500", Label: "S&P <500>", N: 1, Rows: []Fila{{Rank: 1, Ticker: "AAPL"}}},
		Series:  map[string]*Serie{"AAPL": {D: []string{"2026-01-02"}, C: []float64{100}}},
	}
	if err := escribir(dir, r); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "viejo.json")); !os.IsNotExist(err) {
		t.Error("el resultado anterior no debe sobrevivir")
	}
	if _, err := os.Stat(dir + ".nuevo"); !os.IsNotExist(err) {
		t.Error("no debe quedar la carpeta temporal")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p Payload
	if err := json.Unmarshal(raw, &p); err != nil || p.Label != "S&P <500>" || len(p.Rows) != 1 {
		t.Errorf("index.json: %v %+v", err, p)
	}
	if !json.Valid(raw) {
		t.Error("el JSON debe ser válido")
	}
	if _, err := os.Stat(filepath.Join(dir, "series", "AAPL.json")); err != nil {
		t.Errorf("falta la serie: %v", err)
	}
}

func TestWriteJSONFailsOnUnserializableValues(t *testing.T) {
	if err := writeJSON(filepath.Join(t.TempDir(), "x.json"), make(chan int)); err == nil {
		t.Error("un canal no se puede serializar")
	}
}

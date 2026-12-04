// Pruebas de la lectura de los archivos intermedios del Panel: fundamentales, precios, splits y hechos de acciones.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package panel

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"topwx/internal/config"
)

func escribirTexto(t *testing.T, nombre, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), nombre)
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestLeerPreciosGroupsBySymbolAndSkipsUnparseableRows(t *testing.T) {
	ruta := escribirTexto(t, "p.csv", "Symbol,Date,Close,AdjClose\nAAPL,2026-01-02,10,9\nAAPL,2026-01-03,x,9\nMSFT,2026-01-02,20,19\nAAPL,2026-01-05,11,10\n")
	mapa, err := leerPrecios(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(mapa) != 2 || len(mapa["AAPL"].fechas) != 2 || mapa["AAPL"].adj[1] != 10 || mapa["MSFT"].close[0] != 20 {
		t.Errorf("precios: %+v", mapa["AAPL"])
	}
	if _, err := leerPrecios(escribirTexto(t, "m.csv", "Symbol,Date,Close,AdjClose\nAAPL,no-fecha,1,1\n")); err == nil || !strings.Contains(err.Error(), "fecha inválida") {
		t.Errorf("fecha inválida: %v", err)
	}
	if _, err := leerPrecios(filepath.Join(t.TempDir(), "no.csv")); err == nil {
		t.Error("sin archivo debe fallar")
	}
}

func TestLeerSplitsKeepsEachSymbolsRatios(t *testing.T) {
	ruta := escribirTexto(t, "s.csv", "Symbol,Date,Ratio\nNVDA,2024-06-10,10\nNVDA,2021-07-20,4\nAAPL,2020-08-31,x\n")
	mapa, err := leerSplits(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(mapa) != 1 || len(mapa["NVDA"]) != 2 || mapa["NVDA"][0].ratio != 10 {
		t.Errorf("splits: %+v", mapa)
	}
	if _, err := leerSplits(escribirTexto(t, "m.csv", "Symbol,Date,Ratio\nNVDA,mal,2\n")); err == nil {
		t.Error("fecha inválida debe fallar")
	}
}

func TestLeerFundamentalesRequiresColumnsAndGroupsConsecutiveRows(t *testing.T) {
	cab := "Symbol,Name,PeriodEnd,Type," + strings.Join(requeridas, ",")
	fila := func(sim, fin, tipo, primero string) string {
		vals := make([]string, len(requeridas))
		vals[0] = primero
		return strings.Join(append([]string{sim, sim + " Inc", fin, tipo}, vals...), ",")
	}
	ruta := escribirTexto(t, "f.csv", cab+"\n"+fila("AAPL", "2025-09-30", "annual", "100")+"\n"+fila("AAPL", "2024-09-30", "annual", "90")+"\n"+fila("MSFT", "2025-06-30", "annual", "")+"\n")
	col, grupos, err := leerFundamentales(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if col["Revenue"] != 4 || len(grupos) != 2 || len(grupos[0].filas) != 2 || grupos[1].simbolo != "MSFT" {
		t.Errorf("grupos: %+v col=%v", grupos, col["Revenue"])
	}
	if got := grupos[0].filas[0].v[col["Revenue"]]; got != 100 {
		t.Errorf("valor leído: %v", got)
	}
	if !math.IsNaN(grupos[1].filas[0].v[col["Revenue"]]) {
		t.Error("un valor vacío debe quedar en NaN")
	}

	if _, _, err := leerFundamentales(escribirTexto(t, "x.csv", "Symbol,Name,PeriodEnd,Type,Revenue\n")); err == nil || !strings.Contains(err.Error(), "falta la columna") {
		t.Errorf("columnas faltantes: %v", err)
	}
	if _, _, err := leerFundamentales(escribirTexto(t, "y.csv", cab+"\n"+fila("AAPL", "mal", "annual", "1")+"\n")); err == nil {
		t.Error("fecha inválida debe fallar")
	}
}

func TestLeerAccionesSeparatesCoverBalanceAndDilutedFacts(t *testing.T) {
	cab := "Symbol,Concept,Start,End,Value,Filed,Accession\n"
	ruta := escribirTexto(t, "a.csv", cab+
		"AAPL,"+conceptoPortada+",,2026-01-15,15000,2026-01-20,0001\n"+
		"AAPL,"+conceptoBalance+",,2025-12-31,14900,2026-01-20,0001\n"+
		"AAPL,"+conceptoBalance+",2025-10-01,2025-12-31,1,2026-01-20,0001\n"+
		"AAPL,"+conceptoDiluida+",2025-10-01,2025-12-31,15100,2026-01-20,0001\n"+
		"AAPL,"+conceptoDiluida+",2025-01-01,2025-12-31,15000,2026-01-20,0002\n"+
		"AAPL,"+conceptoPortada+",,2026-01-15,sin_numero,2026-01-20,0003\n")
	a, err := leerAcciones(ruta, config.FundPeriod{Name: "trimestral", MinDays: 80, MaxDays: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.portadas["AAPL"]) != 1 || a.portadas["AAPL"][0].valor != 15000 {
		t.Errorf("portadas: %+v", a.portadas)
	}
	if got := a.balances[clavePresentacion{"AAPL", "0001"}]; len(got) != 1 || got[0].valor != 14900 {
		t.Errorf("balance (solo el de fecha, sin período): %+v", got)
	}
	if d, ok := a.diluidas["AAPL"]; !ok || d.valor != 15100 {
		t.Errorf("diluida (solo el período trimestral): %+v", a.diluidas)
	}
	if _, err := leerAcciones(filepath.Join(t.TempDir(), "no.csv"), config.FundPeriod{}); err == nil {
		t.Error("sin archivo debe fallar")
	}
}

// Pruebas de las utilidades de archivos y formato del Panel: CSV intermedios, JSON de salida, tablas por columna y cifras.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package panel

import (
	"encoding/csv"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"topwx/internal/config"
)

func TestMilesUsesDotsAsThousandsSeparator(t *testing.T) {
	cases := map[int]string{0: "0", 999: "999", 1000: "1.000", 620527: "620.527", 1234567: "1.234.567"}
	for n, want := range cases {
		if got := miles(n); got != want {
			t.Errorf("miles(%d) = %q, quiero %q", n, got, want)
		}
	}
}

func TestFormatearUsesWholeNumbersForAmountsAndDecimalsForRatios(t *testing.T) {
	if got := formatear(math.NaN(), monto, 2); got != "" {
		t.Errorf("NaN: %q", got)
	}
	if got := formatear(1234.56, monto, 2); got != "1235" {
		t.Errorf("monto: %q", got)
	}
	if got := formatear(0.123456, ratioF, 3); got != "0.123" {
		t.Errorf("razón: %q", got)
	}
	if got := fmtPrecio(12.3456789); !strings.HasPrefix(got, "12.34") {
		t.Errorf("precio: %q", got)
	}
}

func TestOpcionesNombreAddsPartialSuffix(t *testing.T) {
	if got := (Opciones{}).nombre("web"); got != "web" {
		t.Errorf("completo: %q", got)
	}
	if got := (Opciones{Limite: 5}).nombre("web"); got != "web_parcial" {
		t.Errorf("parcial: %q", got)
	}
}

func TestEscribirCSVWritesAtomicallyAndCleansUpOnError(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "sub", "datos.csv")
	err := escribirCSV(ruta, func(w *csv.Writer) error { return w.Write([]string{"a", "b"}) })
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(ruta); string(b) != "a,b\n" {
		t.Errorf("contenido: %q", b)
	}
	if _, err := os.Stat(ruta + ".part"); !os.IsNotExist(err) {
		t.Error("no debe quedar el archivo parcial")
	}

	boom := errors.New("boom")
	ruta2 := filepath.Join(t.TempDir(), "malo.csv")
	err = escribirCSV(ruta2, func(w *csv.Writer) error { return boom })
	if !errors.Is(err, boom) {
		t.Errorf("el error de la función debe propagarse: %v", err)
	}
	if _, err := os.Stat(ruta2); !os.IsNotExist(err) {
		t.Error("una escritura fallida no debe dejar el archivo final")
	}
	if _, err := os.Stat(ruta2 + ".part"); !os.IsNotExist(err) {
		t.Error("una escritura fallida no debe dejar el archivo parcial")
	}
}

func TestLeerCSVAndLeerTabla(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := leerCSV(filepath.Join(dir, "no.csv"), "precios"); err == nil || !strings.Contains(err.Error(), "precios") {
		t.Errorf("sin archivo debe nombrar la etapa que lo genera: %v", err)
	}
	if _, err := leerTabla(filepath.Join(dir, "no.csv"), "sec"); err == nil || !strings.Contains(err.Error(), "sec") {
		t.Errorf("leerTabla sin archivo: %v", err)
	}

	ruta := filepath.Join(dir, "t.csv")
	if err := os.WriteFile(ruta, []byte("Symbol,Fecha,Valor,Otro\nAAPL,2026-01-02,1.5,x\nMSFT,2026-01-03,abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, c, err := leerCSV(ruta, "precios")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if rec, err := r.Read(); err != nil || rec[0] != "Symbol" {
		t.Errorf("primera fila: %v %v", rec, err)
	}

	tb, err := leerTabla(ruta, "precios")
	if err != nil {
		t.Fatal(err)
	}
	if len(tb.filas) != 2 {
		t.Fatalf("filas: %d", len(tb.filas))
	}
	f1, f2 := tb.filas[0], tb.filas[1]
	if tb.texto(f1, "Symbol") != "AAPL" || tb.texto(f1, "NoExiste") != "" {
		t.Error("texto por columna")
	}
	if tb.texto(f2, "Otro") != "" {
		t.Error("una columna que la fila no trae sale vacía")
	}
	if tb.num(f1, "Valor") != 1.5 || !math.IsNaN(tb.num(f2, "Valor")) {
		t.Error("num: número válido y NaN para texto")
	}
	if got := tb.columnasNumericas("Symbol", "Fecha"); !slices.Equal(got, []string{"Otro", "Valor"}) {
		t.Errorf("columnasNumericas: %v", got)
	}

	vacio := filepath.Join(dir, "vacio.csv")
	_ = os.WriteFile(vacio, nil, 0o644)
	if _, err := leerTabla(vacio, "x"); err == nil {
		t.Error("un archivo sin cabecera debe fallar")
	}
}

func TestEscribirJSONDoesNotEscapeHTMLAndReemplazarDirSwapsFolders(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "a", "b.json")
	if err := escribirJSON(ruta, map[string]string{"k": "a<b&c>"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(ruta); string(b) != `{"k":"a<b&c>"}` {
		t.Errorf("json: %q", b)
	}
	if err := escribirJSON(ruta, make(chan int)); err == nil {
		t.Error("un valor no serializable debe fallar")
	}

	viejo, nuevo := filepath.Join(dir, "web"), filepath.Join(dir, "web.tmp")
	_ = os.MkdirAll(viejo, 0o755)
	_ = os.WriteFile(filepath.Join(viejo, "viejo.txt"), []byte("v"), 0o644)
	_ = os.MkdirAll(nuevo, 0o755)
	_ = os.WriteFile(filepath.Join(nuevo, "nuevo.txt"), []byte("n"), 0o644)
	if err := reemplazarDir(viejo, nuevo); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(viejo, "nuevo.txt")); err != nil {
		t.Error("la carpeta nueva debe quedar en el lugar de la vieja")
	}
	if _, err := os.Stat(filepath.Join(viejo, "viejo.txt")); !os.IsNotExist(err) {
		t.Error("no debe quedar nada de la carpeta vieja")
	}
	if err := removerDir(viejo); err != nil {
		t.Error(err)
	}
}

func TestFechaTextoAlinearAndSeriesHelpers(t *testing.T) {
	if fechaTexto(time.Time{}) != nil {
		t.Error("fecha cero es null")
	}
	if got := fechaTexto(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)); got == nil || *got != "2026-12-03" {
		t.Errorf("fecha: %v", got)
	}
	got := alinear([]float64{1.234, math.NaN(), math.Inf(1)}, 1)
	if got[0] == nil || *got[0] != 1.2 || got[1] != nil || got[2] != nil {
		t.Errorf("alinear: %v", got)
	}

	ps := sinNaN([]float64{1, math.NaN(), 3})
	if len(ps) != 2 || ps[1].i != 2 {
		t.Errorf("sinNaN: %v", ps)
	}
	if got := valoresDe(ps); !slices.Equal(got, []float64{1, 3}) {
		t.Errorf("valoresDe: %v", got)
	}
}

func TestPeriodoPorNombre(t *testing.T) {
	ps := []config.FundPeriod{{Name: "anual", MinDays: 300, MaxDays: 400}, {Name: "trimestral", MinDays: 80, MaxDays: 100}}
	if p, ok := periodoPorNombre(ps, "trimestral"); !ok || p.MinDays != 80 {
		t.Errorf("trimestral: %v %v", p, ok)
	}
	if _, ok := periodoPorNombre(ps, "mensual"); ok {
		t.Error("un período desconocido no existe")
	}
}

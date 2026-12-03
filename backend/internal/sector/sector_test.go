// Pruebas de Sectores: seguimiento de tendencia, señal de rotación mensual y archivo de salida.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package sector

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"topwx/internal/config"
)

// serie arma n días hábiles consecutivos desde start con el precio dado por f(i).
func serie(start time.Time, n int, f func(i int) float64) Serie {
	s := Serie{}
	d := start
	for i := 0; i < n; {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			s[d.Format(time.DateOnly)] = f(i)
			i++
		}
		d = d.AddDate(0, 0, 1)
	}
	return s
}

var inicio = time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)

func TestTendenciaEstadoYCambio(t *testing.T) {
	const n = 80
	datos := map[string]Serie{
		"SUBE": serie(inicio, n, func(i int) float64 { return 100 * math.Pow(1.01, float64(i)) }),
		"BAJA": serie(inicio, n, func(i int) float64 { return 100 * math.Pow(0.99, float64(i)) }),
		"GIRA": serie(inicio, n, func(i int) float64 {
			if i <= 72 {
				return float64(100 + i)
			}
			return 172 - 5*float64(i-72)
		}),
		"CORTO": serie(inicio, 30, func(int) float64 { return 100 }),
	}
	r, err := calcularTendencia([]string{"SUBE", "BAJA", "GIRA", "CORTO"}, "SUBE", datos)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Sectores) != 3 || len(r.Omitidos) != 1 || r.Omitidos[0] != "CORTO" {
		t.Fatalf("sectores = %d, omitidos = %v", len(r.Sectores), r.Omitidos)
	}
	por := map[string]Estado{}
	for _, s := range r.Sectores {
		por[s.Tk] = s
	}
	if s := por["SUBE"]; !s.EnTendencia || !s.EnTendenciaAnt || s.Ret20 <= 0 {
		t.Errorf("SUBE = %+v", s)
	}
	if s := por["BAJA"]; s.EnTendencia || s.EnTendenciaAnt || s.Ret20 >= 0 {
		t.Errorf("BAJA = %+v", s)
	}
	// GIRA subía hasta el día 72 y cae desde entonces: hace 5 días seguía en tendencia y hoy ya no
	if s := por["GIRA"]; s.EnTendencia || !s.EnTendenciaAnt || s.Cambio != Baja {
		t.Errorf("GIRA = %+v", s)
	}
	if r.Sectores[0].Ret20 < r.Sectores[len(r.Sectores)-1].Ret20 {
		t.Error("los sectores deben ir del mejor al peor retorno de 20 días")
	}
	if r.Ultima != r.Fechas[n-1] || r.Referencia != r.Fechas[n-1-ventanaSemana] {
		t.Errorf("fechas: %s / %s", r.Ultima, r.Referencia)
	}
}

func TestTendenciaRetornos(t *testing.T) {
	datos := map[string]Serie{"A": serie(inicio, 60, func(i int) float64 { return float64(100 + i) })}
	r, err := calcularTendencia([]string{"A"}, "A", datos)
	if err != nil {
		t.Fatal(err)
	}
	s := r.Sectores[0]
	if math.Abs(s.Ret5-(159.0/154-1)) > 1e-12 || math.Abs(s.Ret20-(159.0/139-1)) > 1e-12 {
		t.Errorf("ret5 = %v, ret20 = %v", s.Ret5, s.Ret20)
	}
	if math.Abs(s.Ret5Ant-(154.0/149-1)) > 1e-12 {
		t.Errorf("ret5 hace 5 días = %v", s.Ret5Ant)
	}
	if math.Abs(s.Ret5Hace20-(139.0/134-1)) > 1e-12 || math.Abs(s.Ret20Hace20-(139.0/119-1)) > 1e-12 {
		t.Errorf("hace 20 días: %v y %v", s.Ret5Hace20, s.Ret20Hace20)
	}
	if r.Bench == nil || math.Abs(r.Bench.Ret20-s.Ret20) > 1e-12 || math.Abs(r.Bench.Ret20Hace20-s.Ret20Hace20) > 1e-12 {
		t.Errorf("benchmark = %+v", r.Bench)
	}
	if s.Cambio != Baja { // el retorno de 20 días de una recta decrece
		t.Errorf("cambio = %s", s.Cambio)
	}
}

func TestTendenciaSinDatosSuficientes(t *testing.T) {
	if _, err := calcularTendencia([]string{"A"}, "A", map[string]Serie{"A": serie(inicio, 40, func(int) float64 { return 1 })}); err == nil {
		t.Error("debía fallar con pocos días")
	}
}

func TestMensualesDescartaElMesEnCurso(t *testing.T) {
	d := Serie{"2026-09-29": 1, "2026-09-30": 2, "2026-10-30": 3, "2026-11-02": 4, "2026-11-20": 5}
	m := mensuales(d, time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC))
	if len(m) != 2 || m["2026-09"] != 2 || m["2026-10"] != 3 {
		t.Errorf("mensuales = %v", m)
	}
}

// mensualesDe arma una serie diaria con un solo precio por mes, de 2025-01 a 2026-meses, con retorno mensual fijo por ticker.
func diariaMensual(meses int, pasos func(i int) float64) Serie {
	s := Serie{}
	for i := range meses {
		d := time.Date(2025, time.Month(1+i), 28, 0, 0, 0, 0, time.UTC)
		s[d.Format(time.DateOnly)] = pasos(i)
	}
	return s
}

func TestSenalMantenerYRotar(t *testing.T) {
	ahora = func() time.Time { return time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC) }
	defer func() { ahora = func() time.Time { return time.Now().UTC() } }()

	tickers := []string{"A", "B", "C", "D", "E"}
	const n = 16 // 2025-01 a 2026-04; los cerrados son hasta 2026-02 (14 meses)
	sube := func(f float64) func(int) float64 {
		return func(i int) float64 { return 100 * math.Pow(f, float64(i)) }
	}
	datos := map[string]Serie{
		"SPY": diariaMensual(n, sube(1.01)),
		"A":   diariaMensual(n, sube(1.05)),
		"B":   diariaMensual(n, sube(1.04)),
		"C":   diariaMensual(n, sube(1.03)),
		"D":   diariaMensual(n, sube(1.02)),
		"E":   diariaMensual(n, sube(0.99)),
	}
	s, err := calcularSenal(tickers, "SPY", datos, 12, 4)
	if err != nil {
		t.Fatal(err)
	}
	if s.Cierre != "2026-02" || s.Actual != "A+B+C+D" || s.Rotar || len(s.Ranking) != 5 || s.Ranking[0].Tk != "A" {
		t.Errorf("mantener: %+v", s)
	}
	if s.Revision != "2026-04-01" || s.RevisionMes != "marzo de 2026" {
		t.Errorf("revisión: %s / %s", s.Revision, s.RevisionMes)
	}

	// E se dispara en el último mes cerrado y desplaza a D del top 4
	datos["E"] = diariaMensual(n, func(i int) float64 {
		if i >= 13 {
			return 400
		}
		return 100
	})
	s, err = calcularSenal(tickers, "SPY", datos, 12, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Rotar || s.Actual != "A+B+C+D" || s.Nueva != "A+B+C+E" {
		t.Errorf("rotar: %+v", s)
	}
}

func TestSenalSinMesesSuficientes(t *testing.T) {
	ahora = func() time.Time { return time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC) }
	defer func() { ahora = func() time.Time { return time.Now().UTC() } }()
	datos := map[string]Serie{"SPY": diariaMensual(10, func(int) float64 { return 1 }), "A": diariaMensual(10, func(int) float64 { return 1 })}
	if _, err := calcularSenal([]string{"A"}, "SPY", datos, 12, 1); err == nil {
		t.Error("debía fallar con pocos meses")
	}
}

func TestCalcularYEscribir(t *testing.T) {
	ahora = func() time.Time { return time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC) }
	defer func() { ahora = func() time.Time { return time.Now().UTC() } }()

	inicio := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	datos := map[string]Serie{"SPY": serie(inicio, 480, func(i int) float64 { return 100 + float64(i)/4 })}
	for k, tk := range Tickers {
		datos[tk] = serie(inicio, 480, func(i int) float64 { return 100 + float64(i*(k+1))/10 })
	}
	p, err := calcular(config.Default().Sector, datos)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Sectores) != len(Tickers) || p.Bench == nil || p.Senal.Top != 4 {
		t.Fatalf("payload = %+v", p.Senal)
	}
	ruta := filepath.Join(t.TempDir(), "out", "sector.json")
	if err := escribir(ruta, p); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var vuelta Payload
	if err := json.Unmarshal(raw, &vuelta); err != nil || vuelta.Senal.Nueva != p.Senal.Nueva || len(vuelta.Fechas) != len(p.Fechas) {
		t.Errorf("no se leyó de vuelta: %v", err)
	}
}

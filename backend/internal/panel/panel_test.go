// Pruebas de las etapas de datos del Panel SP500: fundamentales, indicadores, valoración, 13F y opciones de la corrida. Parten de las
// pruebas del proyecto original (Rust) para que el comportamiento sea el mismo.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"context"
	"encoding/json"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"topwx/internal/config"
)

func d(a, m, dia int) time.Time { return time.Date(a, time.Month(m), dia, 0, 0, 0, 0, time.UTC) }

func cercano(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("got %v, quiero %v", got, want)
	}
}

func TestOpcionesRuta(t *testing.T) {
	cfg := config.Default()
	if got := (Opciones{}).Ruta(cfg, "precios.csv"); got != "output\\panel\\precios.csv" && got != "output/panel/precios.csv" {
		t.Errorf("completo = %s", got)
	}
	o := Opciones{Simbolos: []string{"AAPL"}}
	if !o.Parcial() || (Opciones{Limite: 3}).Parcial() == false || (Opciones{Anios: 2}).Parcial() {
		t.Error("Parcial() mal: solo --simbolos y --limite hacen parcial la corrida")
	}
	if got := o.Ruta(cfg, "precios.csv"); got != "output\\panel\\precios_parcial.csv" && got != "output/panel/precios_parcial.csv" {
		t.Errorf("parcial = %s", got)
	}
}

func TestElegirEtapas(t *testing.T) {
	if e, err := ElegirEtapas(nil); err != nil || !reflect.DeepEqual(e, Etapas) {
		t.Errorf("todas: %v %v", e, err)
	}
	if e, _ := ElegirEtapas([]string{"carteras", "sec"}); !reflect.DeepEqual(e, []string{"sec", "carteras"}) {
		t.Errorf("deben ir en el orden de ejecución: %v", e)
	}
	if _, err := ElegirEtapas([]string{"nada"}); err == nil {
		t.Error("una etapa desconocida debía fallar")
	}
}

func TestLeerEmpresasPorNombreDeColumna(t *testing.T) {
	csv := "Symbol,Security,GICS Sector,GICS Sub-Industry,Headquarters Location,Date added,CIK,Founded\n" +
		"MMM,3M,Industrials,Industrial Conglomerates,\"Saint Paul, Minnesota\",1957-03-04,66740,1902\n"
	e, err := leerEmpresas(csv)
	if err != nil || len(e) != 1 || e[0].Simbolo != "MMM" || e[0].Sector != "Industrials" || e[0].Subindustria != "Industrial Conglomerates" {
		t.Errorf("e = %+v err = %v", e, err)
	}
	if _, err := leerEmpresas("Symbol,Name\nA,B\n"); err == nil {
		t.Error("faltan columnas: debía fallar")
	}
}

func TestSimboloValido(t *testing.T) {
	for _, s := range []string{"AAPL", "BRK.B", "BF-B", "A"} {
		if !SimboloValido(s) {
			t.Errorf("%q debía ser válido", s)
		}
	}
	for _, s := range []string{"", "../x", "a/b", `a\b`, "aapl", ".A", "TOOLONGSYMBOL1", "A B"} {
		if SimboloValido(s) {
			t.Errorf("%q debía rechazarse", s)
		}
	}
	if _, err := leerEmpresas(`Symbol,Security,GICS Sector,GICS Sub-Industry
../../x,Mala,S,SI
`); err == nil {
		t.Error("un símbolo con separadores de ruta debía fallar")
	}
}

func TestLeerAcotado(t *testing.T) {
	if b, err := leerAcotado(strings.NewReader("abc"), 3); err != nil || string(b) != "abc" {
		t.Errorf("b = %q err = %v", b, err)
	}
	if _, err := leerAcotado(strings.NewReader("abcd"), 3); err == nil {
		t.Error("más del tope: debía fallar")
	}
}

func TestElegirEmpresas(t *testing.T) {
	todas := []Empresa{{Simbolo: "A", Sector: "S1"}, {Simbolo: "B", Sector: "S2"}}
	got := elegir(todas, Opciones{Simbolos: []string{"B", "ZZZ"}})
	if len(got) != 2 || got[0].Sector != "S2" || got[1].Simbolo != "ZZZ" || got[1].Sector != "" {
		t.Errorf("got = %+v", got)
	}
	if got := elegir(todas, Opciones{Limite: 1}); len(got) != 1 || got[0].Simbolo != "A" {
		t.Errorf("limite: %+v", got)
	}
	if simboloYahoo("BRK.B") != "BRK-B" || simboloSEC("BF.B") != "BF-B" {
		t.Error("normalización de símbolos")
	}
}

func hechoTest(inicio, fin, val, form, filed, accn string) hecho {
	return hecho{Start: inicio, End: fin, Val: json.RawMessage(val), Accn: accn, Form: form, Filed: filed}
}

func TestUltimosConservaLaVersionMasReciente(t *testing.T) {
	formularios := map[string]bool{"10-K": true, "10-Q": true}
	hechos := []hecho{
		hechoTest("2023-01-01", "2023-12-31", "100", "10-K", "2024-02-01", "A1"),
		hechoTest("2023-01-01", "2023-12-31", "110", "10-K", "2025-02-01", "A2"),
		hechoTest("2023-01-01", "2023-12-31", "999", "8-K", "2026-01-01", "A3"),
		hechoTest("2023-01-01", "2023-12-31", `"texto"`, "10-K", "2026-01-01", "A4"),
		hechoTest("2020-01-01", "2020-12-31", "1", "10-K", "2021-02-01", "A5"),
	}
	r := ultimos(hechos, formularios, "2022-01-01")
	if len(r) != 1 || string(r[0].Val) != "110" {
		t.Fatalf("r = %+v", r)
	}
}

func TestNumeroDelHecho(t *testing.T) {
	for val, want := range map[string]string{"391035000000": "391035000000", "6.080": "6.08", "-0.45": "-0.45", "1E3": "1000"} {
		if got, ok := (hecho{Val: json.RawMessage(val)}).numero(); !ok || got != want {
			t.Errorf("%s: got %q ok=%v, quiero %q", val, got, ok, want)
		}
	}
	for _, val := range []string{`"x"`, "null", "true", ""} {
		if _, ok := (hecho{Val: json.RawMessage(val)}).numero(); ok {
			t.Errorf("%q no es numérico", val)
		}
	}
}

func TestPeriodoSeClasificaPorDuracion(t *testing.T) {
	ps := config.Default().Panel.Fundamentals.Periods
	nombre := func(a, b string) string {
		if i := periodoDe(ps, a, b); i >= 0 {
			return ps[i].Name
		}
		return ""
	}
	for want, par := range map[string][2]string{"Q": {"2023-01-01", "2023-03-31"}, "6M": {"2023-01-01", "2023-06-30"}, "9M": {"2023-01-01", "2023-09-30"}, "FY": {"2023-01-01", "2023-12-31"}, "": {"2023-01-01", "2023-02-15"}} {
		if got := nombre(par[0], par[1]); got != want {
			t.Errorf("%v: got %q, quiero %q", par, got, want)
		}
	}
}

func TestTablaFundamentalesUneFlujosYSaldos(t *testing.T) {
	cfg := config.Default().Panel
	cfg.Fundamentals.Metrics = []config.FundMetric{
		{Name: "Revenue", Kind: config.KindFlow, Taxonomy: "us-gaap", Unit: "USD", Concepts: []string{"Revenues", "SalesRevenueNet"}},
		{Name: "Cash", Kind: config.KindStock, Taxonomy: "us-gaap", Unit: "USD", Concepts: []string{"CashAndCashEquivalents"}},
	}
	var datos companyFacts
	err := json.Unmarshal([]byte(`{"facts":{"us-gaap":{
	  "Revenues":{"units":{"USD":[
	    {"start":"2024-01-01","end":"2024-12-31","val":1000,"accn":"A1","form":"10-K","filed":"2025-02-01"},
	    {"start":"2024-01-01","end":"2024-03-31","val":200,"accn":"A2","form":"10-Q","filed":"2024-05-01"},
	    {"start":"2024-01-01","end":"2024-03-31","val":210,"accn":"A3","form":"10-Q","filed":"2025-05-01"}]}},
	  "SalesRevenueNet":{"units":{"USD":[{"start":"2024-01-01","end":"2024-06-30","val":450,"accn":"A4","form":"10-Q","filed":"2024-08-01"}]}},
	  "CashAndCashEquivalents":{"units":{"USD":[{"end":"2024-12-31","val":55,"accn":"A1","form":"10-K","filed":"2025-02-01"}]}}}}}`), &datos)
	if err != nil {
		t.Fatal(err)
	}
	filas := tablaFundamentales("X", "123", &datos, cfg, map[string]bool{"10-K": true, "10-Q": true}, "2024-01-01")
	want := [][]string{
		{"X", "123", "2024-03-31", "Q", "210", ""},
		{"X", "123", "2024-06-30", "6M", "450", ""},
		{"X", "123", "2024-12-31", "FY", "1000", "55"},
	}
	if !reflect.DeepEqual(filas, want) {
		t.Errorf("filas = %v", filas)
	}
}

func TestLaPortadaYElBalanceSeExtraenComoAcciones(t *testing.T) {
	var datos companyFacts
	err := json.Unmarshal([]byte(`{"facts":{
	  "dei":{"EntityCommonStockSharesOutstanding":{"units":{"shares":[{"end":"2026-01-15","val":100,"accn":"A1","form":"10-K","filed":"2026-01-30"}]}}},
	  "us-gaap":{"CommonStockSharesOutstanding":{"units":{"shares":[{"end":"2025-12-31","val":99,"accn":"A1","form":"10-K","filed":"2026-01-30"},
	                                                                {"end":"2025-12-31","val":98,"accn":"B1","form":"8-K","filed":"2026-01-30"}]}},
	            "OtroConcepto":{"units":{"shares":[{"end":"2025-12-31","val":1,"accn":"A1","form":"10-K","filed":"2026-01-30"}]}}}}}`), &datos)
	if err != nil {
		t.Fatal(err)
	}
	a := datos.acciones(map[string]bool{"10-K": true}, "2025-01-01")
	if len(a) != 2 || a[0].Concepto != conceptoBalance && a[1].Concepto != conceptoBalance {
		t.Errorf("a = %+v", a)
	}
}

// --- indicadores ---

var nombresTest = []string{
	"Revenue", "GrossProfit", "OperatingIncome", "NetIncome", "DepreciationAmortization", "OperatingCashFlow", "CapEx", "DividendsPaid",
	"ShareRepurchases", "InterestExpense", "IncomeTax", "PretaxIncome", "TotalAssets", "CurrentAssets", "CurrentLiabilities",
	"TotalLiabilities", "LongTermDebt", "Cash", "StockholdersEquity",
}

func colTest(extra ...string) map[string]int {
	col := map[string]int{}
	for i, n := range append(append([]string(nil), nombresTest...), extra...) {
		col[n] = i
	}
	return col
}

func filaTest(col map[string]int, fin time.Time, tipo string, ingresos float64) filaF {
	v := make([]float64, len(col))
	for i := range v {
		v[i] = nan
	}
	v[0] = ingresos
	return filaF{fin: fin, tipo: tipo, v: v}
}

func valorEn(r []periodoFiscal, fin time.Time, clave string) float64 {
	for _, p := range r {
		if p.fin.Equal(fin) {
			return p.v.get(clave)
		}
	}
	return nan
}

// dos años fiscales calendario con ingresos acumulados conocidos.
func resultadoTest() []periodoFiscal {
	col := colTest()
	filas := []filaF{
		filaTest(col, d(2022, 3, 31), "Q", 90), filaTest(col, d(2022, 6, 30), "6M", 190), filaTest(col, d(2022, 9, 30), "9M", 295), filaTest(col, d(2022, 12, 31), "FY", 400),
		filaTest(col, d(2023, 3, 31), "Q", 100), filaTest(col, d(2023, 6, 30), "6M", 210), filaTest(col, d(2023, 9, 30), "9M", 330), filaTest(col, d(2023, 12, 31), "FY", 460),
	}
	return calcularPeriodos(config.Default().Panel.Indicators, col, filas)
}

func TestTrimestresDerivadosDeAcumulados(t *testing.T) {
	r := resultadoTest()
	for fin, want := range map[time.Time]float64{d(2023, 3, 31): 100, d(2023, 6, 30): 110, d(2023, 9, 30): 120, d(2023, 12, 31): 130} {
		cercano(t, valorEn(r, fin, "Revenue_Q"), want)
	}
}

func TestTTMCombinaElAnioPrevioYElAcumuladoActual(t *testing.T) {
	r := resultadoTest()
	cercano(t, valorEn(r, d(2023, 9, 30), "Revenue_TTM"), 400-295+330)
	cercano(t, valorEn(r, d(2023, 12, 31), "Revenue_TTM"), 460)
	cercano(t, valorEn(r, d(2022, 12, 31), "Revenue_TTM"), 400)
}

func TestSinAnioPrevioNoHayTTMNiCrecimiento(t *testing.T) {
	r := resultadoTest()
	if !esNaN(valorEn(r, d(2022, 9, 30), "Revenue_TTM")) || !esNaN(valorEn(r, d(2022, 9, 30), "Revenue_YoY")) {
		t.Error("el primer año no tiene TTM ni interanual en Q1-Q3")
	}
}

func TestCrecimientoInteranualDelTrimestre(t *testing.T) {
	cercano(t, valorEn(resultadoTest(), d(2023, 9, 30), "Revenue_YoY"), 120.0/(295.0-190.0)-1)
}

func TestLaDeudaTotalNoCuentaDosVecesLaPorcionCorriente(t *testing.T) {
	extra := []string{"LongTermDebtNoncurrent", "LongTermDebtTotal", "DebtCurrent", "FinanceLeaseLiability"}
	col := colTest(extra...)
	deuda := func(datos map[string]float64) float64 {
		f := filaTest(col, d(2023, 12, 31), "FY", nan)
		for n, x := range datos {
			f.v[col[n]] = x
		}
		for _, p := range calcularPeriodos(config.Default().Panel.Indicators, col, []filaF{f}) {
			if x, ok := p.v["TotalDebt"]; ok {
				return x
			}
		}
		return nan
	}
	cercano(t, deuda(map[string]float64{"LongTermDebtNoncurrent": 100, "DebtCurrent": 20}), 120)
	// El concepto «total» ya incluye la porción corriente.
	cercano(t, deuda(map[string]float64{"LongTermDebtTotal": 150, "DebtCurrent": 20}), 150)
	cercano(t, deuda(map[string]float64{"LongTermDebtNoncurrent": 100}), 100)
	cercano(t, deuda(map[string]float64{"DebtCurrent": 20, "FinanceLeaseLiability": 10}), 30)
	cercano(t, deuda(map[string]float64{"LongTermDebtNoncurrent": 100, "FinanceLeaseLiability": 10}), 110)
	if !esNaN(deuda(nil)) {
		t.Error("sin datos la deuda debe quedar vacía, no en cero")
	}
}

func TestLosFlujosDe12MesesMovilesNoSonCierresFiscales(t *testing.T) {
	fechas := []time.Time{d(2023, 12, 31), d(2024, 12, 31), d(2025, 3, 31), d(2025, 6, 30), d(2025, 12, 31), d(2025, 9, 30), d(2026, 3, 31)}
	want := []time.Time{d(2023, 12, 31), d(2024, 12, 31), d(2025, 12, 31)}
	if got := cierresFiscales(fechas, 15); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	// 52/53 semanas: los cierres varían unos días y se conservan.
	if got := cierresFiscales([]time.Time{d(2025, 9, 27), d(2026, 9, 26)}, 15); len(got) != 2 {
		t.Errorf("got %v", got)
	}
	if got := cierresFiscales(nil, 15); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestRatioYVariacionExigenBasePositiva(t *testing.T) {
	cercano(t, ratio(10, 4), 2.5)
	cercano(t, ratio(-10, 4), -2.5)
	for _, x := range []float64{ratio(10, 0), ratio(10, -4), ratio(nan, 4), ratio(10, nan)} {
		if !esNaN(x) {
			t.Errorf("ratio debía quedar vacío: %v", x)
		}
	}
	cercano(t, variacion(120, 100), 0.2)
	if !esNaN(variacion(50, -100)) || !esNaN(variacion(50, 0)) {
		t.Error("la variación exige base positiva")
	}
}

// --- valoración ---

func TestFactorDeSplitsPosterioresALaFecha(t *testing.T) {
	splits := []split{{d(2022, 6, 6), 20}, {d(2024, 6, 10), 10}, {d(2026, 11, 20), 8}}
	for desde, want := range map[time.Time]float64{d(2022, 1, 1): 1600, d(2022, 6, 6): 80, d(2026, 10, 30): 8, d(2026, 11, 20): 1} {
		cercano(t, factorSplits(splits, desde), want)
	}
	cercano(t, factorSplits(nil, d(2022, 1, 1)), 1)
}

func TestLaPortadaSeAceptaSiElBalanceOElPromedioDiluidoLaRespaldan(t *testing.T) {
	const tol = 0.10
	caso := func(p *accionesPortada, dil float64) (string, float64) { return decidirAcciones(p, dil, tol) }
	if b, x := caso(&accionesPortada{100, 100, 104}, 50); b != "ok" || x != 100 {
		t.Errorf("el balance coincide: %s %v", b, x)
	}
	// El balance cuenta emitidas (el doble) pero el promedio diluido respalda la portada.
	if b, x := caso(&accionesPortada{37, 37, 74.5}, 37.6); b != "ok" || x != 37 {
		t.Errorf("diluido respalda: %s %v", b, x)
	}
	// Un split posterior: la portada ajustada se compara con el promedio diluido ajustado.
	if b, x := caso(&accionesPortada{142, 1136, nan}, 1232); b != "ok" || x != 1136 {
		t.Errorf("split: %s %v", b, x)
	}
	// Promedio diluido informado en millones (caso real: 708,3 frente a 705,8 millones en portada).
	if b, x := caso(&accionesPortada{705.8e6, 705.8e6, 1.66e9}, 708.3); b != "ok" || x != 705.8e6 {
		t.Errorf("millones: %s %v", b, x)
	}
	if b, x := caso(&accionesPortada{100, 100, nan}, nan); b != "sin_verificar" || x != 100 {
		t.Errorf("sin verificar: %s %v", b, x)
	}
	if b, x := caso(&accionesPortada{268, 268, 220}, 228); b != "inconsistente" || !esNaN(x) {
		t.Errorf("inconsistente: %s %v", b, x)
	}
	if b, x := caso(nil, 2573); b != "promedio_diluido" || x != 2573 {
		t.Errorf("diluido: %s %v", b, x)
	}
	if b, x := caso(nil, nan); b != "sin_acciones" || !esNaN(x) {
		t.Errorf("sin acciones: %s %v", b, x)
	}
}

func TestSumaDistintaDescartaRepetidos(t *testing.T) {
	cercano(t, sumaDistinta([]float64{5, 3, 5}), 8)
	cercano(t, sumaDistinta(nil), 0)
}

func TestAccionesDeLaPortadaMasReciente(t *testing.T) {
	portadas := []portada{
		{d(2026, 1, 15), d(2026, 1, 30), "A1", 100},
		{d(2026, 4, 15), d(2026, 4, 30), "A2", 90},
		{d(2026, 4, 15), d(2026, 4, 30), "A2", 10},
	}
	balances := map[clavePresentacion][]valorFecha{{"X", "A2"}: {{d(2026, 3, 31), 99}}}
	total, presentado, balance, ok := accionesRecientes(portadas, balances, "X")
	if !ok || total != 100 || !presentado.Equal(d(2026, 4, 30)) || balance != 99 {
		t.Errorf("got %v %v %v %v", total, presentado, balance, ok)
	}
	if _, _, _, ok := accionesRecientes(nil, balances, "X"); ok {
		t.Error("sin portadas no hay acciones")
	}
}

func TestRestarMesesNoDesbordaAlMesSiguiente(t *testing.T) {
	for _, c := range []struct {
		desde time.Time
		n     int
		want  time.Time
	}{
		{d(2026, 3, 31), 1, d(2026, 2, 28)},
		{d(2024, 3, 31), 1, d(2024, 2, 29)},
		{d(2026, 12, 3), 12, d(2025, 12, 3)},
		{d(2026, 1, 15), 3, d(2025, 10, 15)},
	} {
		if got := restarMeses(c.desde, c.n); !got.Equal(c.want) {
			t.Errorf("%v - %d meses = %v, quiero %v", c.desde, c.n, got, c.want)
		}
	}
}

func TestEstadisticasDePrecio(t *testing.T) {
	cfg := config.Default().Panel.Indicators
	s := &preciosSimbolo{}
	for i := 0; i < 400; i++ {
		s.fechas = append(s.fechas, d(2025, 1, 1).AddDate(0, 0, i))
		s.close = append(s.close, 100+float64(i))
		s.adj = append(s.adj, 100+float64(i))
	}
	campos := estadisticasPrecio(cfg, s)
	por := map[string]float64{}
	for _, c := range campos {
		por[c.nombre] = c.x
	}
	cercano(t, por["MaxDrawdown"], 0)
	cercano(t, por["High52w"], 499)
	cercano(t, por["PctFromHigh52w"], 0)
	if esNaN(por["Volatility_1Y"]) || esNaN(por["Return_1M"]) || esNaN(por["Return_12M"]) {
		t.Errorf("faltan estadísticas: %v", por)
	}
	// 60 meses no caben en 400 días: sin dato, no se inventa.
	if !esNaN(por["Return_60M"]) {
		t.Errorf("Return_60M = %v", por["Return_60M"])
	}
}

// --- 13F ---

const xmlSinPrefijo = `<?xml version="1.0" encoding="UTF-8"?>
<informationTable xmlns="http://www.sec.gov/edgar/document/thirteenf/informationtable">
  <infoTable>
    <nameOfIssuer>AT&amp;T INC</nameOfIssuer>
    <titleOfClass>COM</titleOfClass>
    <cusip>00206r102</cusip>
    <value>1500000</value>
    <shrsOrPrnAmt><sshPrnamt>70000</sshPrnamt><sshPrnamtType>SH</sshPrnamtType></shrsOrPrnAmt>
    <investmentDiscretion>DFND</investmentDiscretion>
  </infoTable>
  <infoTable>
    <nameOfIssuer>APPLE INC</nameOfIssuer>
    <titleOfClass>COM</titleOfClass>
    <cusip>037833100</cusip>
    <value>2500</value>
    <shrsOrPrnAmt><sshPrnamt>10</sshPrnamt><sshPrnamtType>SH</sshPrnamtType></shrsOrPrnAmt>
    <putCall>Put</putCall>
  </infoTable>
</informationTable>`

func TestLeerTabla13FDesescapaElTexto(t *testing.T) {
	p := leerTabla13F(xmlSinPrefijo)
	if len(p) != 2 || p[0].Emisor != "AT&T INC" || p[0].CUSIP != "00206R102" || p[0].Valor != 1500000 || p[0].Acciones != 70000 || p[0].Tipo != "SH" {
		t.Fatalf("p = %+v", p)
	}
	if p[1].PutCall != "Put" || p[0].PutCall != "" {
		t.Errorf("putCall: %+v", p)
	}
}

func TestLeerTabla13FIgnoraPrefijosYAtributos(t *testing.T) {
	xml := `<ns1:informationTable xmlns:ns1="x"><ns1:infoTable id="1">
	  <ns1:nameOfIssuer>COCA COLA CO</ns1:nameOfIssuer><ns1:cusip>191216100</ns1:cusip>
	  <ns1:value>34,400</ns1:value>
	  <ns1:shrsOrPrnAmt><ns1:sshPrnamt>400000000</ns1:sshPrnamt><ns1:sshPrnamtType>SH</ns1:sshPrnamtType></ns1:shrsOrPrnAmt>
	  </ns1:infoTable></ns1:informationTable>`
	p := leerTabla13F(xml)
	if len(p) != 1 || p[0].Emisor != "COCA COLA CO" || p[0].Valor != 34400 || p[0].Acciones != 400000000 {
		t.Errorf("p = %+v", p)
	}
	if len(leerTabla13F(`<edgarSubmission><formData/></edgarSubmission>`)) != 0 || len(leerTabla13F("")) != 0 {
		t.Error("sin posiciones debe devolver una lista vacía")
	}
}

func loteTest(datos [][4]string) *envio {
	e := &envio{}
	for _, x := range datos {
		e.Filings.Recent.Form = append(e.Filings.Recent.Form, x[0])
		e.Filings.Recent.Periodo = append(e.Filings.Recent.Periodo, x[1])
		e.Filings.Recent.Presentado = append(e.Filings.Recent.Presentado, x[2])
		e.Filings.Recent.Accession = append(e.Filings.Recent.Accession, x[3])
	}
	return e
}

func TestUltimasPresentacionesTomaLos13FHROriginales(t *testing.T) {
	e := loteTest([][4]string{
		{"13F-HR", "2026-09-30", "2026-11-14", "A3"}, {"8-K", "", "2026-10-01", "X"}, {"13F-HR/A", "2026-06-30", "2026-09-01", "A2b"},
		{"13F-HR", "2026-06-30", "2026-08-14", "A2"}, {"13F-HR", "2026-03-31", "2026-05-15", "A1"},
	})
	u := ultimasPresentaciones(e, 2)
	if len(u) != 2 || u[0].accession != "A3" || u[1].accession != "A2" {
		t.Errorf("u = %+v", u)
	}
	e = loteTest([][4]string{{"13F-HR", "2026-03-31", "2026-05-01", "viejo"}, {"13F-HR", "2026-03-31", "2026-05-20", "nuevo"}})
	if got := ultimasPresentaciones(e, 8); got[0].accession != "nuevo" {
		t.Errorf("gana el más reciente: %+v", got)
	}
}

func TestAgregarSumaTitulosRepetidosPeroNoMezclaOpciones(t *testing.T) {
	p := func(cusip string, valor, acciones uint64, pc string) posicion13F {
		return posicion13F{CUSIP: cusip, Valor: valor, Acciones: acciones, PutCall: pc}
	}
	a := agregar([]posicion13F{p("AAA", 10, 1, ""), p("BBB", 5, 5, ""), p("AAA", 30, 3, ""), p("AAA", 7, 7, "Put")})
	if len(a) != 3 || a[0].CUSIP != "AAA" || a[0].Valor != 40 || a[0].Acciones != 4 || a[2].PutCall != "Put" {
		t.Errorf("a = %+v", a)
	}
}

func TestUnidadesDelValor13F(t *testing.T) {
	pos := func(valor, acciones uint64) posicion13F {
		return posicion13F{Valor: valor, Acciones: acciones, Tipo: "SH"}
	}
	// Antes de 2023 el valor estaba siempre en miles.
	if k, miles := unidadesValor("2022-12-31", []posicion13F{pos(250, 1000), pos(100000, 1000)}, 2); k != 1000 || miles {
		t.Errorf("2022: %d %v", k, miles)
	}
	if k, miles := unidadesValor("2023-03-31", []posicion13F{pos(250000, 1000)}, 2); k != 1 || miles {
		t.Errorf("2023: %d %v", k, miles)
	}
	// Precios implícitos de 0,25 a 0,9 dólares: el valor viene en miles.
	if k, miles := unidadesValor("2026-09-30", []posicion13F{pos(250, 1000), pos(400, 1000), pos(900, 1000)}, 2); k != 1000 || !miles {
		t.Errorf("miles: %d %v", k, miles)
	}
	if k, miles := unidadesValor("2026-09-30", []posicion13F{pos(250000, 1000), pos(40000, 1000), pos(90000, 1000)}, 2); k != 1 || miles {
		t.Errorf("dólares: %d %v", k, miles)
	}
	// Las opciones no cuentan para el precio.
	opcion := pos(1, 1000)
	opcion.PutCall = "Put"
	if k, miles := unidadesValor("2026-09-30", []posicion13F{opcion, pos(250000, 1000)}, 2); k != 1 || miles {
		t.Errorf("opciones: %d %v", k, miles)
	}
	if k, miles := unidadesValor("2026-09-30", nil, 2); k != 1 || miles {
		t.Errorf("vacío: %d %v", k, miles)
	}
}

func TestSinContactoDeLaSECFallaAntesDeDescargarNada(t *testing.T) {
	t.Setenv(config.SecUserAgentEnv, "")
	for _, etapas := range [][]string{{"precios", "sec"}, {"carteras"}, Etapas} {
		_, err := Datos(context.Background(), config.Default(), nil, Opciones{}, etapas)
		if err == nil || !strings.Contains(err.Error(), "TOP-PAN-001") {
			t.Errorf("%v: err = %v", etapas, err)
		}
	}
}

func TestEmpresasGuardadasLeeLoQueEscribeGuardarEmpresas(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "sp500_empresas.csv")
	if err := guardarEmpresas(ruta, []Empresa{{Simbolo: "AAPL", Nombre: "Apple"}, {Simbolo: "BRK.B", Nombre: "Berkshire"}}); err != nil {
		t.Fatal(err)
	}
	got, err := empresasGuardadas(ruta)
	if err != nil || !reflect.DeepEqual(simbolos(got), []string{"AAPL", "BRK.B"}) {
		t.Errorf("got = %v err = %v", got, err)
	}
	if _, err := empresasGuardadas(filepath.Join(t.TempDir(), "no.csv")); err == nil {
		t.Error("un archivo inexistente debía dar error")
	}
}

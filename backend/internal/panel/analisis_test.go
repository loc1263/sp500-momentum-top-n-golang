// Pruebas del análisis del Panel SP500: percentiles del screening, riesgo y retorno, referencia de mercado, métricas derivadas y carteras
// de gestores (emparejamiento por nombre, cambios entre trimestres y consenso). Parten de las pruebas del proyecto original (Python).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"testing"
	"time"

	"topwx/internal/config"
)

func vals(xs ...float64) []float64 { return xs }

func TestPercentilDentroDelSector(t *testing.T) {
	v := vals(1, 2, 3, 10, 20, 30)
	sec := []string{"A", "A", "A", "B", "B", "B"}
	for i, want := range []float64{16.7, 50.0, 83.3, 16.7, 50.0, 83.3} {
		if got := redondear(percentil(v, sec, 3)[i], 1); got != want {
			t.Errorf("[%d] = %v, quiero %v", i, got, want)
		}
	}
}

func TestSectorPequenoSeCompararContraTodoElUniverso(t *testing.T) {
	got := percentil(vals(1, 2, 3, 4), []string{"A", "A", "B", "B"}, 5)
	for i, want := range []float64{12.5, 37.5, 62.5, 87.5} {
		cercano(t, got[i], want)
	}
}

func TestDatoAusenteNoRecibePercentil(t *testing.T) {
	if p := percentil(vals(1, nan, 3), []string{"A", "A", "A"}, 2); !esNaN(p[1]) {
		t.Errorf("p = %v", p)
	}
}

func filasTest(sectores []string, col string, xs []float64) []*filaScreening {
	var out []*filaScreening
	for i, s := range sectores {
		out = append(out, &filaScreening{Empresa: Empresa{Sector: s}, n: map[string]float64{col: xs[i]}, pct: map[string]float64{}})
	}
	return out
}

func TestMenorEsMejorInvierteElOrdenYLosNegativosNoCuentan(t *testing.T) {
	filas := filasTest([]string{"A", "A", "A", "A"}, "PE", vals(5, 10, 20, -3))
	p := percentilMetrica(filas, config.Metric{Column: "PE", HigherIsBetter: false, PositiveOnly: true}, 2)
	if !(p[0] > p[1] && p[1] > p[2]) || !esNaN(p[3]) {
		t.Errorf("p = %v", p)
	}
}

func TestMetricaNoAplicableAlSector(t *testing.T) {
	filas := filasTest([]string{"Financials", "Energy", "Energy"}, "X", vals(1, 2, 3))
	p := percentilMetrica(filas, config.Metric{Column: "X", HigherIsBetter: true, NotApplicable: []string{"Financials"}}, 2)
	if !esNaN(p[0]) {
		t.Errorf("p = %v", p)
	}
}

func TestRangosConEmpates(t *testing.T) {
	got := rangoPromedio(vals(10, 20, 20, nan, 30))
	if got[0] != 1 || got[1] != 2.5 || got[2] != 2.5 || !esNaN(got[3]) || got[4] != 4 {
		t.Errorf("promedio = %v", got)
	}
	d := rangoMinDesc(vals(5, 9, 9, nan, 1))
	if d[0] != 3 || d[1] != 1 || d[2] != 1 || !esNaN(d[3]) || d[4] != 4 {
		t.Errorf("min desc = %v", d)
	}
}

func TestAlertaPEBajoConFCFNegativo(t *testing.T) {
	a := config.Default().Panel.Alerts
	f := &filaScreening{n: map[string]float64{"PE": 6.4, "FCFYield": -0.006}, fechaPrecio: d(2026, 12, 3)}
	if got := alertasDe(f, d(2026, 12, 3), a); !reflect.DeepEqual(got, []string{"P/E bajo con FCF negativo"}) {
		t.Errorf("got %v", got)
	}
	f.n["FCFYield"] = 0.05
	if got := alertasDe(f, d(2026, 12, 3), a); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestDatosDudosos(t *testing.T) {
	if DatosDudosos([]string{"acciones: promedio diluido", "precio desactualizado"}) || DatosDudosos(nil) {
		t.Error("los avisos de acciones y de precio no hacen dudosa a la empresa")
	}
	if !DatosDudosos([]string{"precio desactualizado", "ROE > 100%"}) {
		t.Error("un valor extremo sí")
	}
}

func TestAlertasDeUnaEmpresa(t *testing.T) {
	f := &filaScreening{n: map[string]float64{"PE": 2, "FCFYield": 0.3, "Crec_Ingresos_TTM": 1.5, "ROE": 0.5}, acciones: accionesDiluido, fechaPrecio: d(2026, 12, 2)}
	got := alertasDe(f, d(2026, 12, 3), config.Default().Panel.Alerts)
	want := []string{"P/E < 5x", "FCF yield > 25%", "crec. ingresos > 100%", "acciones: promedio diluido", "precio desactualizado"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	if textoAlertas(want[:2]) != "P/E < 5x · FCF yield > 25%" {
		t.Error("separador de alertas")
	}
}

func serieTest(xs ...float64) []puntoSerie {
	out := make([]puntoSerie, len(xs))
	for i, x := range xs {
		out[i] = puntoSerie{i, x}
	}
	return out
}

func TestCaidaMaxima(t *testing.T) { cercano(t, caidaMaxima(serieTest(100, 120, 60, 90)), -0.5) }

func TestCAGRDeUnAnio(t *testing.T) {
	ps := []puntoSerie{{0, 100}, {1, 110}}
	got := cagr(ps, []string{"2021-01-01", "2022-01-01"})
	if math.Abs(got-0.10) > 0.005 {
		t.Errorf("cagr = %v", got)
	}
}

func TestBetaDeUnaSerieQueDuplicaAlMercado(t *testing.T) {
	m := make([]float64, 200)
	r := make([]float64, 200)
	x := 0.123
	for i := range m {
		x = math.Mod(x*9301+49297, 233280) / 233280 // generador determinista
		m[i] = (x - 0.5) / 50
		r[i] = 2 * m[i]
	}
	b, c := beta(r, m)
	cercano(t, b, 2)
	cercano(t, c, 1)
	if b, c := beta(r[:20], m[:20]); !esNaN(b) || !esNaN(c) {
		t.Error("con menos de 30 sesiones no hay beta")
	}
}

func TestRetornoDeVentana(t *testing.T) {
	cercano(t, retornoVentana(serieTest(10, 11, 12, 15), 2), 15.0/11-1)
	if !esNaN(retornoVentana(serieTest(10, 11), 5)) {
		t.Error("sin sesiones suficientes no hay retorno")
	}
}

func datosReferencia(refs map[string][]float64) (*datos, []string) {
	d := &datos{refs: map[string]map[string]float64{}, simbolos: []string{"A", "B"}, ajustado: map[string][]float64{}}
	var fechas []string
	for i := 0; i < 30; i++ {
		fechas = append(fechas, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i).Format(fecha))
	}
	d.ajustado["A"], d.ajustado["B"] = make([]float64, 30), make([]float64, 30)
	for i := range fechas {
		d.ajustado["A"][i] = 100 + float64(i)
		d.ajustado["B"][i] = 50 - float64(i)/3
	}
	for s, xs := range refs {
		d.refs[s] = map[string]float64{}
		for i, x := range xs {
			d.refs[s][fechas[i]] = x
		}
	}
	d.refFecha = fechas
	if len(refs) == 0 {
		d.refFecha = nil
	}
	return d, fechas
}

func retornosTest(d *datos) map[string][]float64 {
	ret := map[string][]float64{}
	for _, s := range d.simbolos {
		ret[s] = retornosDiarios(d.ajustado[s])
	}
	return ret
}

func TestConReferenciasUsaElIndiceYElPromedioDeLaTasa(t *testing.T) {
	gspc, irx := make([]float64, 30), make([]float64, 30)
	for i := range gspc {
		gspc[i], irx[i] = 4000+float64(i)*400/29, 4
	}
	d, fechas := datosReferencia(map[string][]float64{"^GSPC": gspc, "^IRX": irx})
	r := config.Default().Panel.Risk
	r.MinSessions = 10
	ref := calcularReferencia(d, fechas, retornosTest(d), r)
	if ref.nombre != "S&P 500 (^GSPC)" {
		t.Errorf("nombre = %s", ref.nombre)
	}
	cercano(t, ref.tasaLibre, 0.04)
	cercano(t, ref.indice[0], 100)
	cercano(t, ref.mercado[1], gspc[1]/4000-1)
	if !esNaN(ref.mercado[0]) {
		t.Error("la primera sesión no tiene retorno")
	}
}

func TestSinReferenciasUsaElPromedioDelUniversoYLaTasaFija(t *testing.T) {
	d, fechas := datosReferencia(nil)
	r := config.Default().Panel.Risk
	r.MinSessions = 10
	ref := calcularReferencia(d, fechas, retornosTest(d), r)
	if ref.nombre != "promedio simple del universo" || ref.tasaLibre != 0 || ref.fuenteTasa != "fija (0.0%)" {
		t.Errorf("ref = %+v", ref)
	}
}

func TestCrecimientoDe12MesesExigeElMismoPeriodoUnAnioAntes(t *testing.T) {
	fechas := []time.Time{d(2023, 3, 31), d(2023, 6, 30), d(2023, 9, 30), d(2023, 12, 31), d(2024, 3, 31)}
	ingresos, op, neto := vals(100, 105, 110, 120, 150), vals(10, 10, 10, 10, 15), vals(10, 10, 10, 10, 20)
	var filas []*indRow
	for i, f := range fechas {
		filas = append(filas, &indRow{periodEnd: f, n: map[string]float64{"Revenue_TTM": ingresos[i], "OperatingIncome_TTM": op[i], "NetIncome_TTM": neto[i],
			"NetIncome_Q": 1, "OperatingIncome_Q": 2, "Revenue_Q": 20}})
	}
	agregarDerivadas(filas, config.PanelScreening{StabilityQuarters: 4, MinStabilityQuarter: 3})
	for _, r := range filas[:4] {
		if !esNaN(r.n["Crec_Ingresos_TTM"]) {
			t.Error("sin el período de hace un año no hay crecimiento")
		}
	}
	cercano(t, filas[4].n["Crec_Ingresos_TTM"], 0.5)
	cercano(t, filas[4].n["Crec_Utilidad_TTM"], 1)
	cercano(t, filas[4].n["Estab_MargenOp"], 0)
	cercano(t, filas[4].n["Estab_MargenNeto"], 0)
	if !esNaN(filas[1].n["Estab_MargenOp"]) {
		t.Error("con menos trimestres que el mínimo no hay estabilidad")
	}
}

func TestResumenYCorrelacionDeSectores(t *testing.T) {
	est := []*estRiesgo{
		{Empresa: Empresa{Simbolo: "A", Sector: "S1"}, cagr: 0.1, vol: 0.2, sharpe: 1, maxDD: -0.2, beta: 1},
		{Empresa: Empresa{Simbolo: "B", Sector: "S1"}, cagr: 0.3, vol: 0.4, sharpe: 2, maxDD: -0.4, beta: 3},
		{Empresa: Empresa{Simbolo: "C", Sector: "S2"}, cagr: nan, vol: 0.1, sharpe: nan, maxDD: -0.1, beta: 0.5},
	}
	r := calcularResumenSector(est)
	if len(r) != 2 || r[0].sector != "S1" || r[0].empresas != 2 {
		t.Fatalf("r = %+v", r)
	}
	cercano(t, r[0].cagr, 0.2) // mediana de dos valores
	cercano(t, r[0].beta, 2)
	if !esNaN(r[1].cagr) {
		t.Error("sin datos la mediana queda vacía")
	}
}

// --- carteras ---

var empresasTest = []Empresa{
	{"AAPL", "Apple Inc.", "", ""}, {"GOOGL", "Alphabet Inc. (Class A)", "", ""}, {"GOOG", "Alphabet Inc. (Class C)", "", ""},
	{"KO", "Coca-Cola Company (The)", "", ""}, {"UBER", "Uber", "", ""}, {"TTWO", "Take-Two Interactive", "", ""},
	{"LYV", "Live Nation Entertainment", "", ""}, {"TGT", "Target", "", ""},
}

func emparejadorTest() *emparejador {
	return nuevoEmparejador(empresasTest, config.Default().Panel.Holdings)
}

func TestNormalizaAbreviaturasSufijosYPuntuacion(t *testing.T) {
	e := emparejadorTest()
	if e.normalizar("COCA COLA CO") != e.normalizar("Coca-Cola Company (The)") {
		t.Error("Coca-Cola")
	}
	if got := e.normalizar("BANK OF AMER CORP"); got != "BANK OF AMERICA" {
		t.Errorf("got %q", got)
	}
	if got := e.normalizar("ELEVANCE HEALTH INC FORMERLY ANTHEM"); got != "ELEVANCE HEALTH" {
		t.Errorf("got %q", got)
	}
}

func TestEmparejaConElSP500YLasClasesDeAlphabetComparteSimbolo(t *testing.T) {
	e := emparejadorTest()
	for bruto, want := range map[string]string{"APPLE INC": "AAPL", "ALPHABET INC": "GOOGL", "UBER TECHNOLOGIES INC": "UBER"} {
		if got := e.emparejar(bruto); got != want {
			t.Errorf("%s: got %q, quiero %q", bruto, got, want)
		}
	}
}

func TestAceptaNombresCortadosPorElAnchoDelFormulario(t *testing.T) {
	e := emparejadorTest()
	for bruto, want := range map[string]string{"TAKE-TWO INTERACTIVE SOFTWAR": "TTWO", "LIVE NATION ENTERTAINMENT IN": "LYV"} {
		if got := e.emparejar(bruto); got != want {
			t.Errorf("%s: got %q, quiero %q", bruto, got, want)
		}
	}
}

func TestNoEmparejaEmpresasDistintasConUnNombreParecido(t *testing.T) {
	e := emparejadorTest()
	for _, bruto := range []string{"TARGET HOSPITALITY CORP", "SIRIUSXM HOLDINGS INC"} {
		if got := e.emparejar(bruto); got != "" {
			t.Errorf("%s: no debía emparejar, dio %q", bruto, got)
		}
	}
}

func TestSlugYNombreVisible(t *testing.T) {
	if slugDe("Warren Buffett") != "warren-buffett" || slugDe(" Li  Lu ") != "li-lu" {
		t.Error("slug")
	}
	if nombreVisible("APPLE INC") != "Apple Inc" || nombreVisible("ESTADOS UNIDOS SA") != "Estados Unidos SA" || nombreVisible("Apple Inc.") != "Apple Inc." {
		t.Errorf("nombreVisible: %q %q", nombreVisible("APPLE INC"), nombreVisible("ESTADOS UNIDOS SA"))
	}
}

func filaC(emisor string, valor, acciones float64, clase, opcion, cusip string) filaCartera {
	return filaCartera{manager: "G", period: "2026-06-30", filed: "f", issuer: emisor, class: clase, putCall: opcion, shareType: "SH", value: valor, shares: acciones}
}

func agregadoTest(filas ...filaCartera) []posicionEmisor {
	nombres := map[string]string{}
	for _, e := range empresasTest {
		nombres[e.Simbolo] = e.Nombre
	}
	return agregarEmisores(filas, emparejadorTest(), nombres)
}

func TestUneLasClasesYExcluyeLasOpciones(t *testing.T) {
	got := agregadoTest(
		filaC("ALPHABET INC", 100, 10, "CAP STK CL A", "", "A"), filaC("ALPHABET INC", 50, 5, "CAP STK CL C", "", "C"),
		filaC("APPLE INC", 70, 7, "COM", "", "X"), filaC("APPLE INC", 999, 99, "COM", "Put", "X"),
	)
	if len(got) != 2 || got[0].ticker != "GOOGL" || got[0].valor != 150 || got[0].acciones != 15 || got[1].ticker != "AAPL" || got[1].valor != 70 {
		t.Errorf("got %+v", got)
	}
	if got[0].clases != "CAP STK CL A, CAP STK CL C" {
		t.Errorf("clases = %q", got[0].clases)
	}
}

func TestClasificaNuevasAumentadasReducidasVendidasYRespetaLosSplits(t *testing.T) {
	antes := agregadoTest(filaC("APPLE INC", 100, 100, "COM", "", "X"), filaC("COCA COLA CO", 50, 50, "COM", "", "X"),
		filaC("UBER TECHNOLOGIES INC", 10, 10, "COM", "", "X"), filaC("ESTADOS UNIDOS SA", 5, 5, "COM", "", "X"))
	ahora := agregadoTest(filaC("APPLE INC", 100, 400, "COM", "", "X"), filaC("COCA COLA CO", 80, 80, "COM", "", "X"),
		filaC("UBER TECHNOLOGIES INC", 4, 4, "COM", "", "X"), filaC("TARGET", 9, 9, "COM", "", "X"))
	fAnt, fAct := d(2026, 3, 31), d(2026, 6, 30)
	splits := map[string][]split{"AAPL": {{d(2026, 8, 1), 4}}}
	estados, _ := cambiosCartera(antes, ahora, splits, fAnt, fAct, 0.01)
	if estados["AAPL"].estado != estadoAumentada {
		t.Errorf("el split fuera del intervalo no cuenta: %v", estados["AAPL"])
	}
	splits["AAPL"][0].fecha = d(2026, 5, 1)
	estados, vendidas := cambiosCartera(antes, ahora, splits, fAnt, fAct, 0.01)
	if estados["AAPL"].estado != estadoIgual { // 100 acciones antes del split 4:1 = 400 ahora
		t.Errorf("AAPL = %v", estados["AAPL"])
	}
	for id, want := range map[string]string{"KO": estadoAumentada, "UBER": estadoReducida, "TGT": estadoNueva} {
		if estados[id].estado != want {
			t.Errorf("%s = %v, quiero %s", id, estados[id], want)
		}
	}
	if len(vendidas) != 1 || vendidas[0].Emisor != "Estados Unidos SA" || vendidas[0].Ticker != nil {
		t.Errorf("vendidas = %+v", vendidas)
	}
}

func tablaCarteras(filas [][]string) *tabla {
	cols := []string{"Manager", "CIK", "Period", "Filed", "Accession", "Issuer", "Class", "CUSIP", "Value", "Shares", "ShareType", "PutCall"}
	t := &tabla{col: map[string]int{}, filas: filas}
	for i, c := range cols {
		t.col[c] = i
	}
	return t
}

func TestConstruirEstructuraPesosYConsensoSinGestoresDesactualizados(t *testing.T) {
	f := func(gestor string, cik int, periodo, emisor string, valor, acciones int) []string {
		return []string{gestor, strconv.Itoa(cik), periodo, "f", "a", emisor, "COM", emisor[:5], strconv.Itoa(valor), strconv.Itoa(acciones), "SH", ""}
	}
	tc := tablaCarteras([][]string{
		f("A", 1, "2026-06-30", "APPLE INC", 60, 6), f("A", 1, "2026-06-30", "COCA COLA CO", 40, 4),
		f("A", 1, "2026-09-30", "APPLE INC", 80, 8), f("A", 1, "2026-09-30", "COCA COLA CO", 20, 2),
		f("B", 2, "2026-09-30", "APPLE INC", 50, 5),
		f("C", 3, "2024-03-31", "APPLE INC", 90, 9), // último 13F muy antiguo
	})
	cfg := config.Default().Panel
	cfg.Portfolios.Managers = []config.Manager{{Name: "A", Person: "Pa", CIK: 1}, {Name: "B", Person: "Pb", CIK: 2}, {Name: "C", Person: "Pc", CIK: 3}}
	res := construirCarteras(tc, empresasTest, nil, cfg)
	if _, err := json.Marshal(res.resumen); err != nil {
		t.Fatal(err) // todo serializable (sin NaN)
	}
	a := res.gestor["1"].Periodos
	ult := a[len(a)-1]
	suma := 0.0
	for _, p := range ult.Posiciones {
		suma += *p.Peso
	}
	cercano(t, suma, 1)
	if *ult.Posiciones[0].Ticker != "AAPL" || *ult.Posiciones[0].Estado != estadoAumentada || *ult.Posiciones[1].Estado != estadoReducida {
		t.Errorf("posiciones = %+v", ult.Posiciones)
	}
	if a[0].Posiciones[0].Estado != nil || a[0].Posiciones[0].Variacion != nil {
		t.Error("el primer trimestre no tiene estado ni variación")
	}
	vigente := map[string]bool{}
	for _, g := range res.resumen.Gestores {
		vigente[g.ID] = g.Vigente
	}
	if !vigente["1"] || vigente["3"] {
		t.Errorf("vigente = %v", vigente)
	}
	rep := res.resumen.Repetidas
	if len(rep) != 1 || *rep[0].Ticker != "AAPL" || rep[0].NGestores != 2 { // C no cuenta
		t.Errorf("repetidas = %+v", rep)
	}
	slugs := map[string]bool{}
	for _, g := range res.resumen.PorTicker["AAPL"] {
		slugs[g.Slug] = true
	}
	if !reflect.DeepEqual(slugs, map[string]bool{"pa": true, "pb": true}) {
		t.Errorf("por_ticker = %v", slugs)
	}
}

func TestLosJSONNuncaLlevanNaN(t *testing.T) {
	if fp(nan, 2) != nil || fp(math.Inf(1), 2) != nil {
		t.Error("NaN e infinito deben salir como null")
	}
	if got := *fp(1.2345678, 4); got != 1.2346 {
		t.Errorf("got %v", got)
	}
	// round() de Python redondea el valor binario exacto: 2.675 es en realidad 2.67499999...
	if got := *fp(2.675, 2); got != 2.67 {
		t.Errorf("got %v", got)
	}
}

func TestCAGRSinHistoriaCompletaNoSeMuestra(t *testing.T) {
	d, fechas := datosReferencia(nil)
	for i := 0; i < 20; i++ {
		d.ajustado["B"][i] = nan
	}
	r := config.Default().Panel.Risk
	r.MinSessions, r.MinHistoryShare = 5, 0.9
	est, _, _ := estadisticasRiesgo(d, fechas, r)
	for _, e := range est {
		largo := e.Simbolo == "A"
		if largo == esNaN(e.cagr) || largo == esNaN(e.sharpe) {
			t.Errorf("%s: cagr = %v, sharpe = %v", e.Simbolo, e.cagr, e.sharpe)
		}
	}
}

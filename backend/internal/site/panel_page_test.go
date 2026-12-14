// Pruebas de las páginas del Panel SP500: medianas por sector, comparables, ficha enriquecida, cartera por gestor y los avisos cuando
// faltan los datos.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"topwx/internal/panel"
)

func f64(x float64) *float64 { return &x }

func empresaTest(simbolo, sector, sub string, cap, puntaje float64) panel.EmpresaJSON {
	e := panel.EmpresaJSON{Simbolo: simbolo, Nombre: simbolo + " Inc", Sector: sector, Subindustria: sub, Alertas: []string{}, EmpresasSector: 3,
		PE: f64(cap / 10), ROE: f64(0.1), Beta: f64(1)}
	if cap > 0 {
		e.Capitalizacion = f64(cap)
	}
	if puntaje > 0 {
		e.Puntaje, e.Calidad, e.Valor, e.RankGlobal = f64(puntaje), f64(puntaje), f64(puntaje), f64(1)
	}
	return e
}

func escribirTest(t *testing.T, ruta string, v any) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// panelTest deja en dir un análisis mínimo: tres empresas de un sector y una de otro, 2 fechas y un gestor que tiene a AAA.
func panelTest(t *testing.T, conCarteras bool) string {
	dir := t.TempDir()
	empresas := []panel.EmpresaJSON{
		empresaTest("AAA", "Tech", "Software", 300, 90), empresaTest("BBB", "Tech", "Software", 100, 80),
		empresaTest("CCC", "Tech", "Hardware", 200, 0), empresaTest("DDD", "Salud", "Pharma", 50, 70),
	}
	meta := panel.MetaJSON{Version: panel.VersionContrato, FechaDatos: "2026-12-03", Empresas: 4, ConPuntaje: 3, TieneCartera: conCarteras,
		Fechas: []string{"2026-12-02", "2026-12-03"}, Sectores: []string{"Salud", "Tech"}}
	meta.Parametros.TopGeneral, meta.Parametros.TopPorSector, meta.Parametros.CantidadExtremos = 2, 1, 2
	escribirTest(t, filepath.Join(dir, "meta.json"), meta)
	escribirTest(t, filepath.Join(dir, "empresas.json"), empresas)
	escribirTest(t, filepath.Join(dir, "mercado.json"), panel.MercadoJSON{Indice: []*float64{f64(100), f64(101)}, Caida: []*float64{f64(0), f64(0)}})
	for _, e := range empresas {
		ficha := panel.FichaJSON{Simbolo: e.Simbolo}
		ficha.Precio.Cierre, ficha.Precio.Ajustado = []*float64{f64(1), f64(2)}, []*float64{f64(1), f64(2)}
		escribirTest(t, filepath.Join(dir, "fichas", e.Simbolo+".json"), ficha)
	}
	if conCarteras {
		g := panel.GestorResumenJSON{ID: "1", Slug: "ana", Nombre: "Fondo Ana", Persona: "Ana", Vigente: true, UltimoPeriodo: "2026-09-30"}
		c := panel.CarterasJSON{UltimoPeriodo: "2026-09-30", Gestores: []panel.GestorResumenJSON{g},
			PorTicker: map[string][]panel.GestorEnTickerJSON{"AAA": {{Slug: "luis", Persona: "Luis", Peso: f64(0.1)}, {Slug: "ana", Persona: "Ana", Peso: f64(0.3)}}}}
		escribirTest(t, filepath.Join(dir, "carteras.json"), c)
		escribirTest(t, filepath.Join(dir, "carteras", "1.json"), panel.GestorArchivoJSON{ID: "1", Slug: "ana", Vigente: true})
	}
	return dir
}

func construirPanel(t *testing.T, dir string) string {
	t.Helper()
	p, err := loadPanel(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if _, err := Build(Inputs{Panel: p}, out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPanelSinDatosAvisaQueComando(t *testing.T) {
	out := construirPanel(t, filepath.Join(t.TempDir(), "no-existe"))
	for _, p := range []string{"panel", "panel-screening", "panel-riesgo", "panel-empresas", "panel-carteras", "panel-ficha", "panel-cartera"} {
		if got := page(t, out, p); !strings.Contains(got, "topwx panel") || !strings.Contains(got, `"Page":"missing"`) {
			t.Errorf("%s sin aviso del comando: %.120s", p, got)
		}
	}
}

func TestPanelRechazaOtraVersionDelContrato(t *testing.T) {
	dir := panelTest(t, false)
	var m panel.MetaJSON
	if err := leerJSONArchivo(filepath.Join(dir, "meta.json"), &m); err != nil {
		t.Fatal(err)
	}
	m.Version = 99
	escribirTest(t, filepath.Join(dir, "meta.json"), m)
	if _, err := loadPanel(dir); err == nil || !strings.Contains(err.Error(), "versión 99") {
		t.Errorf("err = %v", err)
	}
}

func TestPanelArmaLasPaginasYLosArchivosDeDatos(t *testing.T) {
	out := construirPanel(t, panelTest(t, true))
	wantAll(t, "panel", page(t, out, "panel"), `"Page":"panel"`, `"fecha_datos":"2026-12-03"`, `"Href":"panel.html","Active":true`, `"simbolo":"AAA"`)
	// Screening: solo las empresas con puntaje, ordenadas, el top general recortado y el top de cada sector.
	scr := page(t, out, "panel-screening")
	wantAll(t, "screening", scr, `"con_puntaje":3`, `"sin_puntaje":[{"simbolo":"CCC"`, `"sector":"Salud","total":3`)
	if strings.Index(scr, `"simbolo":"AAA"`) > strings.Index(scr, `"simbolo":"BBB"`) {
		t.Error("el ranking debe ir de mayor a menor puntaje")
	}
	wantAll(t, "riesgo", page(t, out, "panel-riesgo"), `"Page":"panel-riesgo"`)
	wantAll(t, "empresas", page(t, out, "panel-empresas"), `"simbolo":"DDD"`)
	wantAll(t, "carteras", page(t, out, "panel-carteras"), `"vigentes":1`)
	if strings.Contains(page(t, out, "panel-carteras"), "por_ticker") {
		t.Error("el índice por ticker va en la ficha de cada empresa, no en la página")
	}
	// Las pestañas de detalle resaltan la de su lista.
	wantAll(t, "ficha", page(t, out, "panel-ficha"), `"Href":"panel-empresas.html","Active":true`)
	wantAll(t, "cartera", page(t, out, "panel-cartera"), `"Href":"panel-carteras.html","Active":true`)
	for _, f := range []string{"panel/fechas.json", "panel/empresas.json", "panel/fichas/AAA.json", "panel/carteras/ana.json"} {
		if got := pub(t, out, f); got == "" {
			t.Errorf("falta %s", f)
		}
	}
}

func TestPanelFichaConMedianasComparablesYGestores(t *testing.T) {
	out := construirPanel(t, panelTest(t, true))
	var f panelFicha
	if err := json.Unmarshal([]byte(pub(t, out, "panel/fichas/AAA.json")), &f); err != nil {
		t.Fatal(err)
	}
	// Mediana del sector Tech: P/E de 30, 10 y 20.
	if m := f.MedianaSector["pe"]; m == nil || *m != 20 {
		t.Errorf("mediana pe = %v", m)
	}
	// Menos de 6 de la misma subindustria: se compara con todo el sector, por capitalización.
	var got []string
	for _, c := range f.Comparables {
		got = append(got, c.Simbolo)
	}
	if strings.Join(got, ",") != "AAA,CCC,BBB" {
		t.Errorf("comparables = %v", got)
	}
	if len(f.Gestores) != 2 || f.Gestores[0].Slug != "ana" {
		t.Errorf("los gestores van de mayor a menor peso: %+v", f.Gestores)
	}
	if f.Empresa.Simbolo != "AAA" || len(f.Precio.Cierre) != 2 {
		t.Errorf("ficha = %+v", f)
	}
}

func TestPanelSinCarterasSoloAvisaEnEsasPaginas(t *testing.T) {
	out := construirPanel(t, panelTest(t, false))
	if got := page(t, out, "panel-carteras"); !strings.Contains(got, "topwx panel carteras") || !strings.Contains(got, `"Page":"missing"`) {
		t.Errorf("sin aviso: %.150s", got)
	}
	wantAll(t, "panel", page(t, out, "panel"), `"Page":"panel"`)
}

func TestComparablesIncluyenSiempreLaEmpresa(t *testing.T) {
	var sector []panel.EmpresaJSON
	for i := 0; i < 12; i++ {
		e := empresaTest("S"+string(rune('A'+i)), "Tech", "Software", float64(1000-i), 50)
		sector = append(sector, e)
	}
	pequena := empresaTest("ZZZ", "Tech", "Software", 1, 50)
	sector = append(sector, pequena)
	got := comparables(pequena, sector)
	if len(got) != 10 || got[9].Simbolo != "ZZZ" || got[0].Simbolo != "SA" {
		t.Errorf("la última plaza es de la empresa: %v ... %v", got[0].Simbolo, got[9].Simbolo)
	}
}

func TestMedianaPtr(t *testing.T) {
	if m := medianaPtr([]*float64{f64(3), nil, f64(1), f64(2)}); m == nil || *m != 2 {
		t.Errorf("impar: %v", m)
	}
	if m := medianaPtr([]*float64{f64(1), f64(2), f64(3), f64(4)}); m == nil || *m != 2.5 {
		t.Errorf("par: %v", m)
	}
	if medianaPtr([]*float64{nil}) != nil || medianaPtr(nil) != nil {
		t.Error("sin datos no hay mediana")
	}
}

func TestRankingLimpioSeparaLosDatosExtremos(t *testing.T) {
	e := func(s string, alertas ...string) panel.EmpresaJSON { return panel.EmpresaJSON{Simbolo: s, Alertas: alertas} }
	con := []panel.EmpresaJSON{e("AAA", "ROE > 100%"), e("BBB"), e("CCC", "precio desactualizado"), e("DDD", "P/E < 5x"), e("EEE")}
	top, revisar := rankingLimpio(con, 2)
	if len(top) != 2 || top[0].Simbolo != "BBB" || top[1].Simbolo != "CCC" {
		t.Errorf("top = %v", top)
	}
	if len(revisar) != 1 || revisar[0].Simbolo != "AAA" {
		t.Errorf("revisar = %v", revisar)
	}
}

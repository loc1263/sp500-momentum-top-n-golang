// Pruebas de las páginas del sitio: Visor, Home, ETFs, evaluador (listado y empresa) y About, a partir de JSON de ejemplo,
// más el formato es-AR y la cáscara común.
//
// Fecha: 2026-11-19

package site

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"topwx/internal/evaluator"
)

func ptr[T any](v T) *T { return &v }

const reportJSON = `{
 "generated_at":"2026-11-18T20:30:04","run_date":"2026-11-18",
 "settings":{"top_n":4,"months":4},
 "actual":[
  {"min_cap_billions":null,"label":"índice completo","months":4,"as_of":"2026-11-18","previous_as_of":null,"changes":null,"anchor":"2026-10-01","next_rebalance":"2027-02-01",
   "picks":[{"rank":1,"ticker":"AAPL","return":0.25,"price":200.5,"market_cap":3e12}],
   "alternates":[{"rank":2,"ticker":"MSFT","return":-0.1,"price":400,"market_cap":null}],
   "tracking":[{"as_of":"2026-10-01","until":"2026-11-18","days":48,"closed":false,"picks":[{"ticker":"AAPL","price":1,"now":2,"return":0.05}],"return":0.05}]},
  {"min_cap_billions":200,"label":"mega-cap","months":4,"as_of":"2026-11-18","previous_as_of":"2026-10-01","changes":{"entered":["NVDA"],"exited":[],"kept":["AAPL"]},
   "picks":[],"alternates":[],"tracking":[]}
 ],
 "etfq":{"as_of":"2026-11-18","horizons":[3,12],"risk_free":"VUSB",
  "settings":{"max_ter":0.5,"min_aum_millions":100,"quality_weight":0.25,"ter_weight":4,"aum_weight":1},
  "issuers":[{"name":"iShares","funds":2,"ranked":2,"scored":1}],"not_ranked":3,
  "rows":[
   {"rank":1,"ticker":"IVV","name":"iShares <Core>","issuer":"iShares","category":"Large Blend","group_size":5,"returns":{"3":0.05,"12":0.2},"ter":0.03,"aum":5e11,"quality":80,"momentum":90,"final":87,"excluded":[]},
   {"rank":null,"ticker":"XYZ","name":"Xyz","issuer":"iShares","category":"Árbol","group_size":1,"returns":{"3":-0.02},"ter":0.9,"aum":5e7,"excluded":["ter","aum"]}
  ]}
}`

const evaluatorJSON = `{
 "generated_at":"2026-11-18T20:29:00",
 "universes":[{"id":"sp500","label":"S&P 500","currency":"USD","count":2}],
 "sections":[
  {"id":"prof","title":"Rentabilidad","why":"Porque sí","labels":["Bien","Atención","Alerta"]},
  {"id":"peers","title":"Vs. competidores","intro":"Intro","why":"w","labels":["Mejor","Similar","Peor"]}
 ],
 "metrics":{"roe":{"name":"ROE","unit":"pct","why":"Rentabilidad del capital"}},
 "companies":[
  {"ticker":"BRK-B","name":"Berkshire <Hathaway>","universe":"sp500","sector":"Financial","currency":"USD","price":450.5,"market_cap":1e12,"verdict":"good",
   "categories":[
    {"id":"prof","verdict":"good","years":["2021","2022","2023","2024"],"metrics":[{"id":"roe","v":18.2,"l":"good","s":[10,12.5,null,18.2],"lo":0,"hi":30,"n":"Nota"}]},
    {"id":"peers","verdict":"na"}
   ]},
  {"ticker":"ZZZ","name":"Zzz","universe":"sp500","price":null,"market_cap":null,"verdict":"na","categories":[]}
 ]
}`

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantAll(t *testing.T, page, html string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(html, w) {
			t.Errorf("%s no contiene %q", page, w)
		}
	}
}

func buildAll(t *testing.T) string {
	t.Helper()
	src, out := t.TempDir(), t.TempDir()
	v := sample()
	in, err := LoadInputs(Paths{
		Visor:     writeVisor(t, src, v),
		Report:    writeFile(t, src, "report.json", reportJSON),
		Evaluator: writeFile(t, src, "evaluator.json", evaluatorJSON),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Build(in, out); err != nil {
		t.Fatal(err)
	}
	return out
}

// page lee el JSON de una página (public/data) y pub, un archivo de public/, de la app Vue que dejó Build en out.
func page(t *testing.T, out, name string) string { return read(t, out, "public/data/"+name+".json") }
func pub(t *testing.T, out, name string) string  { return read(t, out, "public/"+name) }

func TestBuildPaginas(t *testing.T) {
	out := buildAll(t)
	for _, f := range []string{"public/data/index.json", "public/data/visor.json", "public/data/etfq.json", "public/data/evaluador.json", "public/data/empresa.json", "public/data/about.json", "public/data/grafo.json", "public/data/desviacion.json",
		"public/empresas/BRK-B.json", "public/evaluador.xlsx"} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(f))); err != nil {
			t.Errorf("falta %s: %v", f, err)
		}
	}

	visor := page(t, out, "visor")
	wantAll(t, "visor", visor,
		`"Label":"Acciones","Count":2`, `"Date":"2026-11-18"`, `"Kind":"select"`,
		`"DocTitle":"Momentum y Scores · Visor de acciones y ETFs"`, `"Href":"visor.html","Active":true`, "Corrida del 2026-11-18.", "Herramienta de análisis, no una recomendación de inversión.")
	for _, no := range []string{"Berkshire", "5122"} {
		if strings.Contains(visor, no) {
			t.Errorf("la página del Visor no debe llevar las filas (%q): van en public/visor/<sección>.json", no)
		}
	}
	wantAll(t, "visor/acciones", pub(t, out, "visor/acciones.json"),
		"https://stockanalysis.com/stocks/brk.b/", `"c":"pos r"`, "5122", "12.345", "Berkshire <Hathaway> & Co", `"rows":[["BRK-B"`, `"search":[0,1]`, `"text":[true,true,false,false,false,true]`)
	wantAll(t, "visor/etf", pub(t, out, "visor/etf.json"), "https://stockanalysis.com/etf/voo/", `"id":"etf"`)

	wantAll(t, "index", page(t, out, "index"),
		`"Title":"Top 4 del S&P 500"`, `{"Value":"0","Label":"índice completo"`, `{"Value":"200","Label":"mega-cap","Selected":true}`, "+25,0%", "3.000", "200,50", "100,0%",
		`"FirstRun":true`, `"Previous":"2026-10-01"`, `"Entered":"NVDA"`, `"Alternates":[{`, "-10,0%", `"Tracking":[{`, "en curso",
		`"From":`, `"Href":"index.html","Active":true`)

	etfq := page(t, out, "etfq")
	wantAll(t, "etfq", etfq,
		"Ret. 3m", "Ret. 12m", `"Árbol"`, `"AriaSort":"ascending"`, "Score final = 75% momentum + 25% calidad", `"RiskFree":"VUSB"`, `"NotRanked":3`)
	wantAll(t, "tablas/etfq", pub(t, out, "tablas/etfq.json"),
		"iShares <Core>", `"scored":"0"`, `"scored":"1"`, `"v":"87"`, "TER > 0,50% y AUM < 100 M", "+5,0%", "-2,0%", "n/d", "500,0 B")

	evaluador := page(t, out, "evaluador")
	wantAll(t, "evaluador", evaluador,
		"Pares", "2 de S&P 500", `{"Value":"good","Label":"Bien","Selected":false}`, "Sólida y barata", `"Date":"2026-11-18"`)
	wantAll(t, "tablas/evaluador", pub(t, out, "tablas/evaluador.json"),
		`"h":"empresa.html#BRK-B"`, `"q":"brk-b berkshire <hathaway>"`, `"d":"good"`, `"p":"good"`, `"t":"Bien"`, "1.000 B USD", `"solid":"0"`, `"cheap":"0"`, `"c":"muted","t":"—"`)

	wantAll(t, "tablas/evaluador-completo", pub(t, out, "tablas/evaluador-completo.json"),
		`"head":[{"t":"Ticker"}`, `{"t":"Veredicto · Rentabilidad","g":true}`, `"k":"good"`, `"n":true`)

	book := pub(t, out, "evaluador.xlsx")
	zr, err := zip.NewReader(strings.NewReader(book), int64(len(book)))
	if err != nil {
		t.Fatalf("evaluador.xlsx no es un zip válido: %v", err)
	}
	var sheet string
	for _, f := range zr.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			sheet = string(b)
		}
	}
	wantAll(t, "evaluador.xlsx", sheet, `<dimension ref="A1:`, "Berkshire &lt;Hathaway&gt;", "<v>18.2</v>", "ZZZ", "Rentabilidad · ROE (%)")
	for _, f := range zr.File {
		if f.Name == "xl/styles.xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			wantAll(t, "evaluador.xlsx (estilos)", string(b), "FFC6E0B4") // encabezado de «Veredicto · Rentabilidad» en verde claro
		}
	}

	wantAll(t, "empresa", page(t, out, "empresa"), `"Page":"empresa"`, `"Href":"evaluador.html"`)

	datos := pub(t, out, "empresas/BRK-B.json") + pub(t, out, "empresas/ZZZ.json")
	wantAll(t, "empresas/<TICKER>.json", datos,
		`"Ticker":"BRK-B"`, `"Ticker":"ZZZ"`, "<svg viewBox", "18,2 %", "peers-none", "Berkshire <Hathaway>",
		`"Left":"18.2"`, "Nota", "Precio 450,50 USD", "Capitalización 1.000 B USD", "Sin sector", "Precio n/d")
	if _, err := os.Stat(filepath.Join(out, "public", "empresas.js")); err == nil {
		t.Error("empresas.js ya no se genera")
	}

	wantAll(t, "about", page(t, out, "about"), `"Limits":[`, `"About":{"Label":"About","Href":"about.html","Active":true}`)
}

func TestBuildSinJSON(t *testing.T) {
	out := t.TempDir()
	if _, err := Build(Inputs{}, out); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index", "visor", "etfq", "evaluador", "quant", "about"} {
		wantAll(t, f, page(t, out, f), "Ejecute topwx", `"Page":"missing"`)
	}
}

func TestLoadInputs(t *testing.T) {
	dir := t.TempDir()
	in, err := LoadInputs(Paths{Visor: filepath.Join(dir, "a.json"), Report: filepath.Join(dir, "b.json"), Evaluator: filepath.Join(dir, "c.json")})
	if err != nil || in.Visor != nil || in.Report != nil || in.Etfq != nil || in.Evaluator != nil {
		t.Errorf("sin archivos: %+v, %v", in, err)
	}
	in, err = LoadInputs(Paths{Report: writeFile(t, dir, "report.json", reportJSON)})
	if err != nil || in.Report == nil || in.Etfq == nil || len(in.Etfq.Rows) != 2 {
		t.Errorf("con reporte: %+v, %v", in, err)
	}
	if _, err := LoadInputs(Paths{Visor: writeFile(t, dir, "roto.json", "no es json")}); err == nil {
		t.Error("esperaba un error con un JSON roto")
	}
}

func TestVisorFilaIncompleta(t *testing.T) {
	p := sample()
	p.Sections[0].Rows[0] = []any{"AAPL"}
	if _, err := Build(Inputs{Visor: &p}, t.TempDir()); err == nil {
		t.Error("esperaba un error por una fila con menos celdas que columnas")
	}
}

func TestFormatosEs(t *testing.T) {
	str := map[string]string{
		esNum(1234.567, 2):                         "1.234,57",
		esNum(1234, 0):                             "1.234",
		esNum(999, 0):                              "999",
		esNum(-1234.5, 1):                          "-1.234,5",
		pctFrac(ptr(0.123), 1):                     "+12,3%",
		pctFrac(ptr(-0.05), 1):                     "-5,0%",
		pctFrac(nil, 1):                            "n/d",
		share(0.25, 0):                             "25%",
		aum(ptr(1.5e9)):                            "1,5 B",
		aum(ptr(4.5e8)):                            "450 M",
		aum(nil):                                   "n/d",
		billions(ptr(3e12)):                        "3.000",
		money(ptr(5e11), "USD"):                    "500 B USD",
		money(ptr(1.234e9), ""):                    "1,2 B",
		money(ptr(-3e6), ""):                       "-3,0 M",
		money(ptr(12345.0), ""):                    "12.345",
		price(ptr(450.5), "USD"):                   "450,50 USD",
		price(nil, ""):                             "n/d",
		signClass(ptr(1.0)) + signClass(ptr(-1.0)): "posneg",
	}
	for got, want := range str {
		if got != want {
			t.Errorf("got %q, quiero %q", got, want)
		}
	}
}

func TestFormatMetric(t *testing.T) {
	cases := []struct {
		m    evaluator.Metric
		def  evaluator.MetricDef
		want string
	}{
		{evaluator.Metric{ID: "roe", Value: ptr(18.24)}, evaluator.MetricDef{Unit: "pct"}, "18,2 %"},
		{evaluator.Metric{ID: "target_upside", Value: ptr(5.0)}, evaluator.MetricDef{Unit: "pct"}, "+5,0 %"},
		{evaluator.Metric{ID: "pe", Value: ptr(2.5)}, evaluator.MetricDef{Unit: "x"}, "2,50×"},
		{evaluator.Metric{ID: "pb", Value: ptr(3.14)}, evaluator.MetricDef{Unit: "years"}, "3,1 años"},
		{evaluator.Metric{ID: "cash", Value: ptr(-2e9), Label: "Caja neta"}, evaluator.MetricDef{Unit: "money"}, "2,0 B USD"},
		{evaluator.Metric{ID: "x", Text: "texto propio"}, evaluator.MetricDef{Unit: "pct"}, "texto propio"},
		{evaluator.Metric{ID: "x"}, evaluator.MetricDef{Unit: "pct"}, "n/d"},
		{evaluator.Metric{ID: "x", Value: ptr(1.0)}, evaluator.MetricDef{}, "1,00"},
	}
	for _, c := range cases {
		if got := formatMetric(c.m, c.def, "USD"); got != c.want {
			t.Errorf("formatMetric(%+v) = %q, quiero %q", c.m, got, c.want)
		}
	}
}

func TestPillText(t *testing.T) {
	labels := [3]string{"Mejor", "Similar", "Peor"}
	for _, c := range []struct {
		level evaluator.Level
		own   string
		want  string
	}{
		{evaluator.Good, "", "Mejor"}, {evaluator.Bad, "", "Peor"}, {evaluator.Info, "", "Informativo"}, {evaluator.NA, "", "Sin datos"}, {evaluator.Warn, "Caja neta", "Caja neta"},
	} {
		if got := pillText(c.level, c.own, labels); got != c.want {
			t.Errorf("pillText(%s, %q) = %q, quiero %q", c.level, c.own, got, c.want)
		}
	}
}

func TestSparkSVG(t *testing.T) {
	svg := sparkSVG([]*float64{ptr(-1.0), nil, ptr(2.0)}, []string{"2022", "2023", "2024"}, "ROE")
	wantAll(t, "svg", svg, "<polyline", "<circle", `class="zero"`, "<title>2024: 2,0</title>", "<span>2023</span>")
	if got := sparkSVG([]*float64{ptr(1.0)}, []string{"2024"}, "x"); got != "" {
		t.Errorf("con un solo punto esperaba vacío, obtuve %q", got)
	}
}

func TestOrdenYArchivos(t *testing.T) {
	if collateEs("Árbol", "Zebra") >= 0 || collateEs("ñu", "nz") <= 0 || collateEs("a", "B") >= 0 {
		t.Error("collateEs no ordena como localeCompare('es')")
	}
	for in, want := range map[string]string{"BRK-B": "BRK-B", "a/b c": "A_B_C", "BF.B": "BF.B"} {
		if got := companyKey(in); got != want {
			t.Errorf("companyKey(%q) = %q, quiero %q", in, got, want)
		}
	}
}

func TestShell(t *testing.T) {
	sh := newShell("visor", Meta{TopN: 4}, "2026-11-18 20:29:17", nil)
	if len(sh.Groups) != 9 {
		t.Errorf("grupos = %d", len(sh.Groups))
	}
	if sh.Home.Active || sh.Home.Href != "index.html" || sh.About.Href != "about.html" {
		t.Errorf("Home = %+v, About = %+v", sh.Home, sh.About)
	}
	if !strings.Contains(sh.Footer, "Generado el 2026-11-18 20:29:17.") || !strings.Contains(sh.Footer, "Herramienta de análisis, no una recomendación de inversión.") {
		t.Errorf("pie inesperado: %s", sh.Footer)
	}
	if got := newShell("actual", Meta{TopN: 4}, "", nil); got.Title != "Top 4 del S&P 500" || !got.Home.Active {
		t.Errorf("Home con reporte: %+v", got)
	}
	if got := newShell("actual", Meta{}, "", nil).Title; got != "Top N del S&P 500" {
		t.Errorf("título de Home sin reporte = %q", got)
	}
	if got := newShell("about", Meta{RunDate: "2026-11-18"}, "", nil); !got.About.Active || strings.Contains(got.Sub, "Corrida") {
		t.Errorf("About: %+v", got)
	}
	if got := newShell("etfq", Meta{}, "", nil).Groups[1].Links[0].Href; got != "etfq.html" {
		t.Errorf("enlace de ETFs = %q", got)
	}
	if got := newShell("quant", Meta{}, "", nil).Groups[2].Links[0].Href; got != "quant.html" {
		t.Errorf("enlace de Quant = %q", got)
	}
}

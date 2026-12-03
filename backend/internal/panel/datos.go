// Carga de los archivos de las etapas de datos para el análisis (screening, riesgo y carteras) y cálculo de las métricas derivadas:
// crecimiento de los últimos 12 meses y estabilidad del margen operativo.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"time"

	"topwx/internal/config"
)

// tabla es un CSV leído completo, con acceso por nombre de columna.
type tabla struct {
	col   map[string]int
	filas [][]string
}

func leerTabla(ruta, etapa string) (*tabla, error) {
	archivo, err := os.Open(ruta)
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer %s (corre antes la etapa %s): %w", ruta, etapa, err)
	}
	defer archivo.Close()
	r := newCSVReader(archivo)
	cab, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ruta, err)
	}
	t := &tabla{col: make(map[string]int, len(cab))}
	for i, h := range cab {
		t.col[h] = i
	}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return t, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ruta, err)
		}
		t.filas = append(t.filas, rec)
	}
}

func (t *tabla) texto(f []string, c string) string {
	if i, ok := t.col[c]; ok && i < len(f) {
		return f[i]
	}
	return ""
}

func (t *tabla) num(f []string, c string) float64 {
	if x, err := strconv.ParseFloat(t.texto(f, c), 64); err == nil {
		return x
	}
	return nan
}

// columnasNumericas son las columnas de una tabla salvo las de texto y fecha dadas.
func (t *tabla) columnasNumericas(excluir ...string) []string {
	skip := map[string]bool{}
	for _, e := range excluir {
		skip[e] = true
	}
	var out []string
	for c := range t.col {
		if !skip[c] {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

type valRow struct {
	fechaPrecio time.Time
	periodEnd   time.Time
	acciones    string
	n           map[string]float64
}

type indRow struct {
	periodEnd time.Time
	fiscal    string
	n         map[string]float64
}

// datos son todas las entradas del análisis. Los precios se alinean a las fechas del conjunto (unión de las sesiones de todos los
// símbolos); un símbolo sin dato en una fecha queda en NaN, sin rellenar.
type datos struct {
	empresas []Empresa
	nombres  map[string]string
	val      map[string]*valRow
	ind      map[string][]*indRow
	fechas   []time.Time
	simbolos []string // columnas de precios, en orden alfabético
	cierre   map[string][]float64
	ajustado map[string][]float64
	refs     map[string]map[string]float64 // símbolo de referencia -> fecha -> Close
	refFecha []string                      // fechas de las referencias, ascendentes
	splits   map[string][]split
	carteras *tabla // nil si no se descargaron
}

func cargarDatos(cfg config.Config, o Opciones) (*datos, error) {
	d := &datos{nombres: map[string]string{}, val: map[string]*valRow{}, ind: map[string][]*indRow{}, refs: map[string]map[string]float64{}}

	te, err := leerTabla(o.Ruta(cfg, FileEmpresas), "precios")
	if err != nil {
		return nil, err
	}
	for _, f := range te.filas {
		e := Empresa{te.texto(f, "Symbol"), te.texto(f, "Name"), te.texto(f, "Sector"), te.texto(f, "SubIndustry")}
		d.empresas = append(d.empresas, e)
		d.nombres[e.Simbolo] = e.Nombre
	}

	tv, err := leerTabla(o.Ruta(cfg, FileValoracion), "indicadores")
	if err != nil {
		return nil, err
	}
	colsVal := tv.columnasNumericas("Symbol", "PriceDate", "PeriodEnd", "SharesCheck")
	for _, f := range tv.filas {
		r := &valRow{acciones: tv.texto(f, "SharesCheck"), n: map[string]float64{}}
		r.fechaPrecio, _ = parseFecha(tv.texto(f, "PriceDate"))
		r.periodEnd, _ = parseFecha(tv.texto(f, "PeriodEnd"))
		for _, c := range colsVal {
			r.n[c] = tv.num(f, c)
		}
		// Rendimiento al accionista: dividendos más recompras; vacío solo si faltan ambos.
		div, rec := r.n["DividendYield"], r.n["BuybackYield"]
		if esNaN(div) && esNaN(rec) {
			r.n["RendimientoAccionista"] = nan
		} else {
			r.n["RendimientoAccionista"] = zeroSiNaN(div) + zeroSiNaN(rec)
		}
		d.val[tv.texto(f, "Symbol")] = r
	}

	ti, err := leerTabla(o.Ruta(cfg, FileIndicadores), "indicadores")
	if err != nil {
		return nil, err
	}
	colsInd := ti.columnasNumericas("Symbol", "PeriodEnd", "FiscalPeriod")
	for _, f := range ti.filas {
		r := &indRow{fiscal: ti.texto(f, "FiscalPeriod"), n: map[string]float64{}}
		r.periodEnd, _ = parseFecha(ti.texto(f, "PeriodEnd"))
		for _, c := range colsInd {
			r.n[c] = ti.num(f, c)
		}
		s := ti.texto(f, "Symbol")
		d.ind[s] = append(d.ind[s], r)
	}
	for s := range d.ind {
		sort.SliceStable(d.ind[s], func(i, j int) bool { return d.ind[s][i].periodEnd.Before(d.ind[s][j].periodEnd) })
		agregarDerivadas(d.ind[s], cfg.Panel.Screening)
	}

	if err := d.cargarPrecios(cfg, o); err != nil {
		return nil, err
	}
	if d.splits, err = leerSplits(o.Ruta(cfg, FileSplits)); err != nil {
		return nil, err
	}
	// Las carteras son opcionales: sin ellas el sitio omite esa sección.
	if tc, err := leerTabla(o.Ruta(cfg, FileCarteras), "carteras"); err == nil {
		d.carteras = tc
	}
	return d, nil
}

// agregarDerivadas calcula, por símbolo, el crecimiento de los últimos 12 meses y la estabilidad del margen. Un año atrás son 4
// trimestres fiscales, y solo vale si las fechas distan cerca de un año.
func agregarDerivadas(filas []*indRow, s config.PanelScreening) {
	bases := [][2]string{{"Crec_Ingresos_TTM", "Revenue_TTM"}, {"Crec_UtilidadOp_TTM", "OperatingIncome_TTM"}, {"Crec_Utilidad_TTM", "NetIncome_TTM"}}
	for i, f := range filas {
		mismo := false
		if i >= 4 {
			sep := dias(f.periodEnd, filas[i-4].periodEnd)
			mismo = sep >= 340 && sep <= 390
		}
		for _, b := range bases {
			f.n[b[0]] = nan
			if mismo {
				if previo := filas[i-4].n[b[1]]; previo > 0 {
					f.n[b[0]] = f.n[b[1]]/previo - 1
				}
			}
		}
	}
	// Desviación estándar del margen trimestral en la ventana configurada (menor = más estable).
	for _, par := range [][2]string{{"Estab_MargenOp", "OperatingIncome_Q"}, {"Estab_MargenNeto", "NetIncome_Q"}} {
		margen := make([]float64, len(filas))
		for i, f := range filas {
			margen[i] = nan
			if ing := f.n["Revenue_Q"]; ing > 0 {
				margen[i] = f.n[par[1]] / ing
			}
		}
		for i, f := range filas {
			f.n[par[0]] = nan
			ventana := margen[max(0, i-s.StabilityQuarters+1) : i+1]
			if cuenta(ventana) >= s.MinStabilityQuarter {
				f.n[par[0]] = desvMuestral(ventana)
			}
		}
	}
}

func (d *datos) cargarPrecios(cfg config.Config, o Opciones) error {
	tp, err := leerTabla(o.Ruta(cfg, FilePrecios), "precios")
	if err != nil {
		return err
	}
	vistas := map[string]bool{}
	for _, f := range tp.filas {
		vistas[tp.texto(f, "Date")] = true
	}
	fs := make([]string, 0, len(vistas))
	for f := range vistas {
		fs = append(fs, f)
	}
	sort.Strings(fs)
	pos := make(map[string]int, len(fs))
	for i, f := range fs {
		pos[f] = i
		t, _ := parseFecha(f)
		d.fechas = append(d.fechas, t)
	}
	d.cierre, d.ajustado = map[string][]float64{}, map[string][]float64{}
	nuevaColumna := func() []float64 {
		c := make([]float64, len(fs))
		for i := range c {
			c[i] = nan
		}
		return c
	}
	for _, f := range tp.filas {
		s := tp.texto(f, "Symbol")
		if d.cierre[s] == nil {
			d.cierre[s], d.ajustado[s] = nuevaColumna(), nuevaColumna()
			d.simbolos = append(d.simbolos, s)
		}
		i := pos[tp.texto(f, "Date")]
		d.cierre[s][i], d.ajustado[s][i] = tp.num(f, "Close"), tp.num(f, "AdjClose")
	}
	sort.Strings(d.simbolos)

	// Referencias (índice y tasa): pueden faltar y el análisis usa su alternativa.
	if tr, err := leerTabla(o.Ruta(cfg, FileReferencias), "precios"); err == nil {
		fechasRef := map[string]bool{}
		for _, f := range tr.filas {
			s, dt := tr.texto(f, "Symbol"), tr.texto(f, "Date")
			if d.refs[s] == nil {
				d.refs[s] = map[string]float64{}
			}
			if x := tr.num(f, "Close"); !esNaN(x) {
				d.refs[s][dt] = x
				fechasRef[dt] = true
			}
		}
		for f := range fechasRef {
			d.refFecha = append(d.refFecha, f)
		}
		sort.Strings(d.refFecha)
	}
	return nil
}

// ultimoPeriodo es el último trimestre fiscal reportado de un símbolo; nil si no tiene indicadores.
func (d *datos) ultimoPeriodo(simbolo string) *indRow {
	if f := d.ind[simbolo]; len(f) > 0 {
		return f[len(f)-1]
	}
	return nil
}

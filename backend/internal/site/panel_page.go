// Páginas del Panel SP500: lee los JSON que dejó topwx panel (empresas, mercado, fichas y carteras) y arma lo que pintan las vistas de Vue:
// el cuerpo de cada página (tablas ya recortadas, puntos de los gráficos y parámetros), la ficha de cada empresa con las medianas de su
// sector, sus comparables y los gestores que la tienen, y la cartera de cada gestor. Todo lo que Astro calculaba al compilar el sitio
// se calcula aquí.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package site

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"topwx/internal/panel"
)

const (
	panelDir      = "panel"
	panelSinDatos = "Sin datos del Panel SP500. Ejecute topwx panel (o el pipeline) en backend/ y vuelva a generar el sitio."
	panelSinCart  = "Sin carteras de gestores. Ejecute topwx panel carteras analisis (o el pipeline) en backend/ y vuelva a generar el sitio."
)

// panelData son los JSON del análisis, leídos de [panel] output_dir/web. Las fichas y las carteras de gestor se leen una por una al armar
// el sitio, para no tener los cientos de series de precios en memoria a la vez.
type panelData struct {
	dir      string
	Meta     panel.MetaJSON
	Empresas []panel.EmpresaJSON
	Mercado  panel.MercadoJSON
	Carteras *panel.CarterasJSON // nil si no hay carteras
}

func leerJSONArchivo(ruta string, v any) error {
	raw, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s no es un JSON válido: %w", ruta, err)
	}
	return nil
}

// loadPanel lee el análisis; devuelve nil si todavía no existe (esas páginas avisan qué comando correr) y error si está roto o es de
// otra versión del contrato.
func loadPanel(dir string) (*panelData, error) {
	if dir == "" {
		return nil, nil
	}
	p := &panelData{dir: dir}
	if err := leerJSONArchivo(filepath.Join(dir, "meta.json"), &p.Meta); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	if p.Meta.Version != panel.VersionContrato {
		return nil, fmt.Errorf("el contrato del Panel SP500 es de la versión %d y el sitio espera la %d: vuelva a correr topwx panel", p.Meta.Version, panel.VersionContrato)
	}
	if err := leerJSONArchivo(filepath.Join(dir, "empresas.json"), &p.Empresas); err != nil {
		return nil, err
	}
	if err := leerJSONArchivo(filepath.Join(dir, "mercado.json"), &p.Mercado); err != nil {
		return nil, err
	}
	if p.Meta.TieneCartera {
		p.Carteras = &panel.CarterasJSON{}
		if err := leerJSONArchivo(filepath.Join(dir, "carteras.json"), p.Carteras); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// ---- Filas recortadas: cada tabla lleva solo las columnas que muestra.

type panelFilaScreening struct {
	Rank            *float64 `json:"rank"`
	Simbolo         string   `json:"simbolo"`
	Nombre          string   `json:"nombre"`
	Sector          string   `json:"sector"`
	Capitalizacion  *float64 `json:"capitalizacion"`
	Calidad         *float64 `json:"calidad"`
	Valor           *float64 `json:"valor"`
	Puntaje         *float64 `json:"puntaje"`
	ROE             *float64 `json:"roe"`
	MargenOperativo *float64 `json:"margen_operativo"`
	DeudaNetaEBITDA *float64 `json:"deuda_neta_ebitda"`
	CrecIngresos    *float64 `json:"crec_ingresos"`
	PE              *float64 `json:"pe"`
	EVEBITDA        *float64 `json:"ev_ebitda"`
	FCFYield        *float64 `json:"fcf_yield"`
	Alertas         []string `json:"alertas"`
}

func filaScreening(e panel.EmpresaJSON) panelFilaScreening {
	return panelFilaScreening{e.RankGlobal, e.Simbolo, e.Nombre, e.Sector, e.Capitalizacion, e.Calidad, e.Valor, e.Puntaje, e.ROE, e.MargenOperativo,
		e.DeudaNetaEBITDA, e.CrecIngresos, e.PE, e.EVEBITDA, e.FCFYield, e.Alertas}
}

func filasScreening(es []panel.EmpresaJSON) []panelFilaScreening {
	out := make([]panelFilaScreening, len(es))
	for i, e := range es {
		out[i] = filaScreening(e)
	}
	return out
}

type panelFilaRiesgo struct {
	Simbolo     string   `json:"simbolo"`
	Nombre      string   `json:"nombre"`
	Sector      string   `json:"sector"`
	Retorno1A   *float64 `json:"retorno_1a"`
	CAGR        *float64 `json:"cagr"`
	Vol         *float64 `json:"vol"`
	Sharpe      *float64 `json:"sharpe"`
	MaxDD       *float64 `json:"max_dd"`
	Beta        *float64 `json:"beta"`
	CorrMercado *float64 `json:"corr_mercado"`
}

func filasRiesgo(es []panel.EmpresaJSON) []panelFilaRiesgo {
	out := make([]panelFilaRiesgo, len(es))
	for i, e := range es {
		out[i] = panelFilaRiesgo{e.Simbolo, e.Nombre, e.Sector, e.Retorno1A, e.CAGR, e.Vol, e.Sharpe, e.MaxDD, e.Beta, e.CorrMercado}
	}
	return out
}

type panelFilaComparable struct {
	Simbolo         string   `json:"simbolo"`
	Nombre          string   `json:"nombre"`
	Capitalizacion  *float64 `json:"capitalizacion"`
	PE              *float64 `json:"pe"`
	EVEBITDA        *float64 `json:"ev_ebitda"`
	FCFYield        *float64 `json:"fcf_yield"`
	ROE             *float64 `json:"roe"`
	MargenOperativo *float64 `json:"margen_operativo"`
	CrecIngresos    *float64 `json:"crec_ingresos"`
	Calidad         *float64 `json:"calidad"`
	Valor           *float64 `json:"valor"`
	Puntaje         *float64 `json:"puntaje"`
}

type panelFilaEmpresa struct {
	Simbolo        string   `json:"simbolo"`
	Nombre         string   `json:"nombre"`
	Sector         string   `json:"sector"`
	Capitalizacion *float64 `json:"capitalizacion"`
	Precio         *float64 `json:"precio"`
	PE             *float64 `json:"pe"`
	ROE            *float64 `json:"roe"`
	Retorno1A      *float64 `json:"retorno_1a"`
	Vol            *float64 `json:"vol"`
	Sharpe         *float64 `json:"sharpe"`
	Calidad        *float64 `json:"calidad"`
	Valor          *float64 `json:"valor"`
	Puntaje        *float64 `json:"puntaje"`
}

// ---- Cuerpos de página

type panelParametros struct {
	PesoCalidad     float64  `json:"peso_calidad"`
	PesoValor       float64  `json:"peso_valor"`
	GruposCalidad   []string `json:"grupos_calidad"`
	GruposValor     []string `json:"grupos_valor"`
	TasaLibre       *float64 `json:"tasa_libre_riesgo"`
	DiasBolsaAnio   int      `json:"dias_bolsa_anio"`
	MinSesiones     int      `json:"min_sesiones"`
	UmbralAlerta    float64  `json:"umbral_alerta_diaria"`
	TopGeneral      int      `json:"top_general"`
	TopPorSector    int      `json:"top_por_sector"`
	CantidadExtremo int      `json:"cantidad_extremos"`
}

func parametros(m panel.MetaJSON) panelParametros {
	p := m.Parametros
	return panelParametros{p.PesoCalidad, p.PesoValor, p.GruposCalidad, p.GruposValor, p.TasaLibreRiesgo, p.DiasBolsaAnio, p.MinSesiones,
		p.UmbralAlertaDiar, p.TopGeneral, p.TopPorSector, p.CantidadExtremos}
}

type panelResumen struct {
	FechaDatos string               `json:"fecha_datos"`
	Desde      string               `json:"desde"`
	Empresas   int                  `json:"empresas"`
	ConPuntaje int                  `json:"con_puntaje"`
	Sectores   int                  `json:"sectores"`
	Sesiones   int                  `json:"sesiones"`
	Top        []panelFilaScreening `json:"top"`
	// Revisar son las empresas que estarían en el Top pero tienen datos extremos; quedan fuera del ranking hasta comprobarlas.
	Revisar    []panelFilaScreening `json:"revisar"`
	SinPuntaje []panelSinPuntaje    `json:"sin_puntaje"`
}

// panelSinPuntaje es una empresa del índice sin puntaje y el motivo.
type panelSinPuntaje struct {
	Simbolo string `json:"simbolo"`
	Motivo  string `json:"motivo"`
}

type panelPuntoCalidadValor struct {
	Simbolo string   `json:"simbolo"`
	Nombre  string   `json:"nombre"`
	Sector  string   `json:"sector"`
	Valor   *float64 `json:"valor"`
	Calidad *float64 `json:"calidad"`
}

type panelSectorTop struct {
	Sector string               `json:"sector"`
	Total  int                  `json:"total"`
	Filas  []panelFilaScreening `json:"filas"`
}

type panelScreening struct {
	Parametros panelParametros          `json:"parametros"`
	Sectores   []string                 `json:"sectores"`
	FechaDatos string                   `json:"fecha_datos"`
	ConPuntaje int                      `json:"con_puntaje"`
	Puntos     []panelPuntoCalidadValor `json:"puntos"`
	Top        []panelFilaScreening     `json:"top"`
	PorSector  []panelSectorTop         `json:"por_sector"`
	SinPuntaje []panelSinPuntaje        `json:"sin_puntaje"`
	Revisar    []panelFilaScreening     `json:"revisar"`
}

type panelPuntoRiesgo struct {
	Simbolo string   `json:"simbolo"`
	Nombre  string   `json:"nombre"`
	Sector  string   `json:"sector"`
	Vol     *float64 `json:"vol"`
	CAGR    *float64 `json:"cagr"`
	Sharpe  *float64 `json:"sharpe"`
	MaxDD   *float64 `json:"max_dd"`
}

type panelMovimientoExtremo struct {
	Simbolo     string `json:"simbolo"`
	Nombre      string `json:"nombre"`
	MovExtremos int    `json:"mov_extremos"`
}

type panelRiesgo struct {
	Parametros   panelParametros           `json:"parametros"`
	Sectores     []string                  `json:"sectores"`
	FechaDatos   string                    `json:"fecha_datos"`
	Empresas     int                       `json:"empresas"`
	Referencia   panelReferencia           `json:"referencia"`
	Puntos       []panelPuntoRiesgo        `json:"puntos"`
	Fechas       []string                  `json:"fechas"`
	Indice       []*float64                `json:"indice"`
	Caida        []*float64                `json:"caida"`
	Mejores      []panelFilaRiesgo         `json:"mejores"`
	Peores       []panelFilaRiesgo         `json:"peores"`
	PorSector    []panel.SectorResumenJSON `json:"por_sector"`
	Correlacion  panelCorrelacion          `json:"correlacion"`
	NMovimientos int                       `json:"n_movimientos"`
	Movimientos  []panelMovimientoExtremo  `json:"movimientos"`
}

type panelReferencia struct {
	Nombre     string   `json:"nombre"`
	TasaLibre  *float64 `json:"tasa_libre"`
	FuenteTasa string   `json:"fuente_tasa"`
}

type panelCorrelacion struct {
	Sectores []string     `json:"sectores"`
	Matriz   [][]*float64 `json:"matriz"`
}

type panelEmpresas struct {
	Sectores []string           `json:"sectores"`
	Filas    []panelFilaEmpresa `json:"filas"`
}

// panelCarteras es el cuerpo de la página de carteras: el resumen sin el índice por ticker (que va en la ficha de cada empresa).
type panelCarteras struct {
	UltimoPeriodo string                    `json:"ultimo_periodo"`
	Vigentes      int                       `json:"vigentes"`
	Gestores      []panel.GestorResumenJSON `json:"gestores"`
	Repetidas     []panel.RepetidaJSON      `json:"repetidas"`
	Compras       []panel.MovimientoJSON    `json:"compras"`
	Ventas        []panel.MovimientoJSON    `json:"ventas"`
}

func cmpPtr(a, b *float64) float64 {
	x, y := -1e308, -1e308
	if a != nil {
		x = *a
	}
	if b != nil {
		y = *b
	}
	return x - y
}

// sinPuntaje lista las empresas sin puntaje con la causa: sin capitalización, sin valor o sin calidad.
func (p *panelData) sinPuntaje() []panelSinPuntaje {
	out := []panelSinPuntaje{}
	for _, e := range p.Empresas {
		if e.Puntaje != nil {
			continue
		}
		motivo := "faltan datos de valor y de calidad"
		switch {
		case e.Capitalizacion == nil:
			motivo = "sin capitalización (varias clases de acciones o acciones inconsistentes)"
		case e.Valor == nil:
			motivo = "sin valor: faltan múltiplos válidos"
		case e.Calidad == nil:
			motivo = "sin calidad: faltan fundamentales"
		}
		out = append(out, panelSinPuntaje{e.Simbolo, motivo})
	}
	return out
}

// rankingLimpio devuelve las n primeras empresas sin datos extremos y, aparte, las de datos extremos que estaban por delante de la última.
func rankingLimpio(con []panel.EmpresaJSON, n int) (top, revisar []panel.EmpresaJSON) {
	for _, e := range con {
		if len(top) == n {
			break
		}
		if panel.DatosDudosos(e.Alertas) {
			revisar = append(revisar, e)
		} else {
			top = append(top, e)
		}
	}
	return top, revisar
}

func (p *panelData) resumen() panelResumen {
	var con []panel.EmpresaJSON
	for _, e := range p.Empresas {
		if e.Puntaje != nil {
			con = append(con, e)
		}
	}
	sort.SliceStable(con, func(i, j int) bool { return *con[i].Puntaje > *con[j].Puntaje })
	top, revisar := rankingLimpio(con, 10)
	r := panelResumen{FechaDatos: p.Meta.FechaDatos, Empresas: p.Meta.Empresas, ConPuntaje: p.Meta.ConPuntaje, Sectores: len(p.Meta.Sectores), Sesiones: len(p.Meta.Fechas),
		Top: filasScreening(top), Revisar: filasScreening(revisar), SinPuntaje: p.sinPuntaje()}
	if len(p.Meta.Fechas) > 0 {
		r.Desde = p.Meta.Fechas[0]
	}
	return r
}

func (p *panelData) screening() panelScreening {
	con := []panel.EmpresaJSON{}
	for _, e := range p.Empresas {
		if e.Puntaje != nil {
			con = append(con, e)
		}
	}
	sort.SliceStable(con, func(i, j int) bool { return *con[i].Puntaje > *con[j].Puntaje })
	s := panelScreening{Parametros: parametros(p.Meta), Sectores: p.Meta.Sectores, FechaDatos: p.Meta.FechaDatos, ConPuntaje: len(con), SinPuntaje: p.sinPuntaje()}
	s.Puntos = []panelPuntoCalidadValor{}
	for _, e := range con {
		if e.Calidad != nil && e.Valor != nil {
			s.Puntos = append(s.Puntos, panelPuntoCalidadValor{e.Simbolo, e.Nombre, e.Sector, e.Valor, e.Calidad})
		}
	}
	top, revisar := rankingLimpio(con, p.Meta.Parametros.TopGeneral)
	s.Top, s.Revisar = filasScreening(top), filasScreening(revisar)
	s.PorSector = []panelSectorTop{}
	for _, sector := range p.Meta.Sectores {
		var d []panel.EmpresaJSON
		for _, e := range con {
			if e.Sector == sector {
				d = append(d, e)
			}
		}
		if len(d) == 0 {
			continue
		}
		s.PorSector = append(s.PorSector, panelSectorTop{sector, d[0].EmpresasSector, filasScreening(d[:min(p.Meta.Parametros.TopPorSector, len(d))])})
	}
	return s
}

func (p *panelData) riesgo() panelRiesgo {
	var conSharpe []panel.EmpresaJSON
	r := panelRiesgo{Parametros: parametros(p.Meta), Sectores: p.Meta.Sectores, FechaDatos: p.Meta.FechaDatos, Empresas: len(p.Empresas),
		Fechas: p.Meta.Fechas, Indice: p.Mercado.Indice, Caida: p.Mercado.Caida, Correlacion: panelCorrelacion{p.Mercado.Correlacion.Sectores, p.Mercado.Correlacion.Matriz}}
	r.Referencia = panelReferencia{p.Mercado.Referencia.Nombre, p.Mercado.Referencia.TasaLibre, p.Mercado.Referencia.FuenteTasa}
	r.Puntos = []panelPuntoRiesgo{}
	for _, e := range p.Empresas {
		if e.Sharpe != nil {
			conSharpe = append(conSharpe, e)
		}
		if e.CAGR != nil && e.Vol != nil {
			r.Puntos = append(r.Puntos, panelPuntoRiesgo{e.Simbolo, e.Nombre, e.Sector, e.Vol, e.CAGR, e.Sharpe, e.MaxDD})
		}
	}
	n := p.Meta.Parametros.CantidadExtremos
	mejores := append([]panel.EmpresaJSON(nil), conSharpe...)
	sort.SliceStable(mejores, func(i, j int) bool { return *mejores[i].Sharpe > *mejores[j].Sharpe })
	peores := append([]panel.EmpresaJSON(nil), conSharpe...)
	sort.SliceStable(peores, func(i, j int) bool { return *peores[i].Sharpe < *peores[j].Sharpe })
	r.Mejores, r.Peores = filasRiesgo(mejores[:min(n, len(mejores))]), filasRiesgo(peores[:min(n, len(peores))])
	r.PorSector = append([]panel.SectorResumenJSON{}, p.Mercado.Sectores...)
	sort.SliceStable(r.PorSector, func(i, j int) bool { return cmpPtr(r.PorSector[i].Sharpe, r.PorSector[j].Sharpe) > 0 })
	var mov []panel.EmpresaJSON
	for _, e := range p.Empresas {
		if e.MovExtremos != nil && *e.MovExtremos > 0 {
			mov = append(mov, e)
		}
	}
	sort.SliceStable(mov, func(i, j int) bool { return *mov[i].MovExtremos > *mov[j].MovExtremos })
	r.NMovimientos = len(mov)
	r.Movimientos = []panelMovimientoExtremo{}
	for _, e := range mov[:min(20, len(mov))] {
		r.Movimientos = append(r.Movimientos, panelMovimientoExtremo{e.Simbolo, e.Nombre, *e.MovExtremos})
	}
	return r
}

// porSimbolo son las empresas ordenadas alfabéticamente por símbolo.
func (p *panelData) porSimbolo() []panel.EmpresaJSON {
	es := append([]panel.EmpresaJSON(nil), p.Empresas...)
	sort.SliceStable(es, func(i, j int) bool { return es[i].Simbolo < es[j].Simbolo })
	return es
}

func (p *panelData) empresas() panelEmpresas {
	out := panelEmpresas{Sectores: p.Meta.Sectores, Filas: make([]panelFilaEmpresa, 0, len(p.Empresas))}
	for _, e := range p.porSimbolo() {
		out.Filas = append(out.Filas, panelFilaEmpresa{e.Simbolo, e.Nombre, e.Sector, e.Capitalizacion, e.Precio, e.PE, e.ROE, e.Retorno1A, e.Vol, e.Sharpe, e.Calidad, e.Valor, e.Puntaje})
	}
	return out
}

func (p *panelData) carteras() panelCarteras {
	c := p.Carteras
	vigentes := 0
	for _, g := range c.Gestores {
		if g.Vigente {
			vigentes++
		}
	}
	return panelCarteras{c.UltimoPeriodo, vigentes, c.Gestores, c.Repetidas, c.Compras, c.Ventas}
}

// ---- Ficha de empresa

// camposMediana son los datos de la ficha que se comparan con la mediana de su sector.
var camposMediana = map[string]func(panel.EmpresaJSON) *float64{
	"pe": func(e panel.EmpresaJSON) *float64 { return e.PE }, "ev_ebitda": func(e panel.EmpresaJSON) *float64 { return e.EVEBITDA },
	"ps": func(e panel.EmpresaJSON) *float64 { return e.PS }, "pb": func(e panel.EmpresaJSON) *float64 { return e.PB },
	"fcf_yield": func(e panel.EmpresaJSON) *float64 { return e.FCFYield }, "rend_accionista": func(e panel.EmpresaJSON) *float64 { return e.RendAccionista },
	"roe": func(e panel.EmpresaJSON) *float64 { return e.ROE }, "roa": func(e panel.EmpresaJSON) *float64 { return e.ROA },
	"margen_operativo": func(e panel.EmpresaJSON) *float64 { return e.MargenOperativo }, "margen_fcf": func(e panel.EmpresaJSON) *float64 { return e.MargenFCF },
	"deuda_neta_ebitda":   func(e panel.EmpresaJSON) *float64 { return e.DeudaNetaEBITDA },
	"cobertura_intereses": func(e panel.EmpresaJSON) *float64 { return e.CoberturaInt },
	"crec_ingresos":       func(e panel.EmpresaJSON) *float64 { return e.CrecIngresos }, "crec_utilidad_op": func(e panel.EmpresaJSON) *float64 { return e.CrecUtilidadOp },
	"retorno_1a": func(e panel.EmpresaJSON) *float64 { return e.Retorno1A }, "retorno_3a": func(e panel.EmpresaJSON) *float64 { return e.Retorno3A },
	"cagr": func(e panel.EmpresaJSON) *float64 { return e.CAGR }, "vol": func(e panel.EmpresaJSON) *float64 { return e.Vol },
	"sharpe": func(e panel.EmpresaJSON) *float64 { return e.Sharpe }, "max_dd": func(e panel.EmpresaJSON) *float64 { return e.MaxDD },
	"beta": func(e panel.EmpresaJSON) *float64 { return e.Beta },
}

// medianaPtr es la mediana de los valores presentes; nil si no hay ninguno.
func medianaPtr(xs []*float64) *float64 {
	var v []float64
	for _, x := range xs {
		if x != nil {
			v = append(v, *x)
		}
	}
	if len(v) == 0 {
		return nil
	}
	sort.Float64s(v)
	m := v[len(v)/2]
	if len(v)%2 == 0 {
		m = (v[len(v)/2-1] + v[len(v)/2]) / 2
	}
	return &m
}

// comparables son hasta 10 empresas de la misma subindustria (o del sector, si son menos de 6), por capitalización; la empresa
// siempre aparece.
func comparables(e panel.EmpresaJSON, delSector []panel.EmpresaJSON) []panelFilaComparable {
	var mismos []panel.EmpresaJSON
	for _, x := range delSector {
		if x.Subindustria == e.Subindustria {
			mismos = append(mismos, x)
		}
	}
	universo := mismos
	if len(mismos) < 6 {
		universo = delSector
	}
	porCap := append([]panel.EmpresaJSON(nil), universo...)
	sort.SliceStable(porCap, func(i, j int) bool { return cmpPtr(porCap[i].Capitalizacion, porCap[j].Capitalizacion) > 0 })
	if len(porCap) > 10 {
		porCap = porCap[:10]
	}
	esta := false
	for _, x := range porCap {
		esta = esta || x.Simbolo == e.Simbolo
	}
	if !esta {
		if len(porCap) == 10 {
			porCap[9] = e
		} else {
			porCap = append(porCap, e)
		}
	}
	out := make([]panelFilaComparable, len(porCap))
	for i, x := range porCap {
		out[i] = panelFilaComparable{x.Simbolo, x.Nombre, x.Capitalizacion, x.PE, x.EVEBITDA, x.FCFYield, x.ROE, x.MargenOperativo, x.CrecIngresos, x.Calidad, x.Valor, x.Puntaje}
	}
	return out
}

type panelFicha struct {
	panel.FichaJSON
	Empresa       panel.EmpresaJSON          `json:"empresa"`
	MedianaSector map[string]*float64        `json:"mediana_sector"`
	Comparables   []panelFilaComparable      `json:"comparables"`
	Gestores      []panel.GestorEnTickerJSON `json:"gestores"`
	FechaDatos    string                     `json:"fecha_datos"`
	Referencia    panelReferencia            `json:"referencia"`
	TasaLibre     *float64                   `json:"tasa_libre_riesgo"`
}

func (p *panelData) ficha(e panel.EmpresaJSON, delSector []panel.EmpresaJSON, medianas map[string]map[string]*float64) (panelFicha, error) {
	var f panel.FichaJSON
	if err := leerJSONArchivo(filepath.Join(p.dir, "fichas", e.Simbolo+".json"), &f); err != nil {
		return panelFicha{}, err
	}
	if len(f.Precio.Cierre) != len(p.Meta.Fechas) || len(f.Precio.Ajustado) != len(p.Meta.Fechas) {
		return panelFicha{}, fmt.Errorf("la ficha de %s tiene %d precios y el panel %d fechas", e.Simbolo, len(f.Precio.Cierre), len(p.Meta.Fechas))
	}
	var gestores []panel.GestorEnTickerJSON
	if p.Carteras != nil {
		gestores = append(gestores, p.Carteras.PorTicker[e.Simbolo]...)
	}
	sort.SliceStable(gestores, func(i, j int) bool { return cmpPtr(gestores[i].Peso, gestores[j].Peso) > 0 })
	if gestores == nil {
		gestores = []panel.GestorEnTickerJSON{}
	}
	ref := panelReferencia{p.Mercado.Referencia.Nombre, p.Mercado.Referencia.TasaLibre, p.Mercado.Referencia.FuenteTasa}
	return panelFicha{FichaJSON: f, Empresa: e, MedianaSector: medianas[e.Sector], Comparables: comparables(e, delSector), Gestores: gestores,
		FechaDatos: p.Meta.FechaDatos, Referencia: ref, TasaLibre: p.Meta.Parametros.TasaLibreRiesgo}, nil
}

// ---- Cartera de un gestor

type panelCartera struct {
	panel.GestorArchivoJSON
	Resumen      panel.GestorResumenJSON `json:"resumen"`
	UltimoGlobal string                  `json:"ultimo_periodo_global"`
}

func (p *panelData) cartera(g panel.GestorResumenJSON) (panelCartera, error) {
	var a panel.GestorArchivoJSON
	if err := leerJSONArchivo(filepath.Join(p.dir, "carteras", g.ID+".json"), &a); err != nil {
		return panelCartera{}, err
	}
	return panelCartera{a, g, p.Carteras.UltimoPeriodo}, nil
}

// ---- Escritura

// panel arma todas las páginas del Panel SP500 y sus archivos de datos (public/panel/).
func (b *builder) panel(p *panelData) error {
	paginas := []struct{ file, tab string }{
		{"panel.html", "panel"}, {"panel-screening.html", "panel-screening"}, {"panel-riesgo.html", "panel-riesgo"},
		{"panel-empresas.html", "panel-empresas"}, {"panel-carteras.html", "panel-carteras"},
		{"panel-ficha.html", "panel-empresas"}, {"panel-cartera.html", "panel-carteras"},
	}
	if err := os.RemoveAll(filepath.Join(b.public, panelDir)); err != nil {
		return err
	}
	if p == nil {
		for _, pg := range paginas {
			if err := b.missing(pg.file, pg.tab, panelSinDatos); err != nil {
				return err
			}
		}
		return nil
	}
	escribir := func(file, tab string, body any) error { return b.write(file, trimHTML(file), tab, body) }
	if err := escribir("panel.html", "panel", p.resumen()); err != nil {
		return err
	}
	if err := escribir("panel-screening.html", "panel-screening", p.screening()); err != nil {
		return err
	}
	if err := escribir("panel-riesgo.html", "panel-riesgo", p.riesgo()); err != nil {
		return err
	}
	if err := escribir("panel-empresas.html", "panel-empresas", p.empresas()); err != nil {
		return err
	}
	if err := escribir("panel-ficha.html", "panel-empresas", nil); err != nil {
		return err
	}
	if p.Carteras == nil {
		for _, f := range []string{"panel-carteras.html", "panel-cartera.html"} {
			if err := b.missing(f, "panel-carteras", panelSinCart); err != nil {
				return err
			}
		}
	} else {
		if err := escribir("panel-carteras.html", "panel-carteras", p.carteras()); err != nil {
			return err
		}
		if err := escribir("panel-cartera.html", "panel-carteras", nil); err != nil {
			return err
		}
	}

	// Archivos que las vistas piden por fetch: las fechas del eje de tiempo, todas las empresas (descarga), una ficha por empresa y una
	// cartera por gestor.
	if err := b.writePublic(panelDir+"/fechas.json", p.Meta.Fechas); err != nil {
		return err
	}
	if err := b.writePublic(panelDir+"/empresas.json", p.porSimbolo()); err != nil {
		return err
	}
	porSector := map[string][]panel.EmpresaJSON{}
	for _, e := range p.Empresas {
		porSector[e.Sector] = append(porSector[e.Sector], e)
	}
	medianas := map[string]map[string]*float64{}
	for sector, es := range porSector {
		m := map[string]*float64{}
		for campo, get := range camposMediana {
			xs := make([]*float64, len(es))
			for i, e := range es {
				xs[i] = get(e)
			}
			m[campo] = medianaPtr(xs)
		}
		medianas[sector] = m
	}
	for _, e := range p.Empresas {
		f, err := p.ficha(e, porSector[e.Sector], medianas)
		if err != nil {
			return err
		}
		if err := b.writePublic(fmt.Sprintf("%s/fichas/%s.json", panelDir, companyKey(e.Simbolo)), f); err != nil {
			return err
		}
	}
	if p.Carteras != nil {
		for _, g := range p.Carteras.Gestores {
			c, err := p.cartera(g)
			if err != nil {
				return err
			}
			if err := b.writePublic(fmt.Sprintf("%s/carteras/%s.json", panelDir, g.Slug), c); err != nil {
				return err
			}
		}
	}
	return nil
}

func trimHTML(file string) string { return file[:len(file)-len(".html")] }

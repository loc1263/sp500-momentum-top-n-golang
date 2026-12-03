// Exportación del Panel SP500 a JSON para el sitio: resumen y empresas, mercado, una ficha por empresa y las carteras de los gestores.
// Los datos ausentes o no finitos salen como null (nunca NaN) y los números se redondean como en el proyecto original.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"topwx/internal/config"
)

// VersionContrato identifica el formato de los JSON; un cambio incompatible exige subirla junto con la vista que los lee.
const VersionContrato = 1

// DirWeb es la subcarpeta de [panel] output_dir con los JSON del sitio.
const DirWeb = "web"

type EmpresaJSON struct {
	Simbolo         string   `json:"simbolo"`
	Nombre          string   `json:"nombre"`
	Sector          string   `json:"sector"`
	Subindustria    string   `json:"subindustria"`
	Precio          *float64 `json:"precio"`
	FechaPrecio     *string  `json:"fecha_precio"`
	Capitalizacion  *float64 `json:"capitalizacion"`
	Acciones        string   `json:"acciones"`
	UltimoPeriodo   *string  `json:"ultimo_periodo"`
	Puntaje         *float64 `json:"puntaje"`
	Calidad         *float64 `json:"calidad"`
	Valor           *float64 `json:"valor"`
	RankGlobal      *float64 `json:"rank_global"`
	RankSector      *float64 `json:"rank_sector"`
	EmpresasSector  int      `json:"empresas_sector"`
	PE              *float64 `json:"pe"`
	PS              *float64 `json:"ps"`
	PB              *float64 `json:"pb"`
	EVEBITDA        *float64 `json:"ev_ebitda"`
	FCFYield        *float64 `json:"fcf_yield"`
	RendDividendo   *float64 `json:"rend_dividendo"`
	RendRecompras   *float64 `json:"rend_recompras"`
	RendAccionista  *float64 `json:"rend_accionista"`
	ROE             *float64 `json:"roe"`
	ROA             *float64 `json:"roa"`
	MargenBruto     *float64 `json:"margen_bruto"`
	MargenOperativo *float64 `json:"margen_operativo"`
	MargenNeto      *float64 `json:"margen_neto"`
	MargenFCF       *float64 `json:"margen_fcf"`
	DeudaNetaEBITDA *float64 `json:"deuda_neta_ebitda"`
	CoberturaInt    *float64 `json:"cobertura_intereses"`
	PasivosActivos  *float64 `json:"pasivos_activos"`
	RazonCorriente  *float64 `json:"razon_corriente"`
	CrecIngresos    *float64 `json:"crec_ingresos"`
	CrecUtilidadOp  *float64 `json:"crec_utilidad_op"`
	EstabMargenOp   *float64 `json:"estab_margen_op"`
	Alertas         []string `json:"alertas"`
	Sesiones        *int     `json:"sesiones"`
	Retorno1A       *float64 `json:"retorno_1a"`
	Retorno3A       *float64 `json:"retorno_3a"`
	CAGR            *float64 `json:"cagr"`
	Vol             *float64 `json:"vol"`
	Vol1A           *float64 `json:"vol_1a"`
	Sharpe          *float64 `json:"sharpe"`
	MaxDD           *float64 `json:"max_dd"`
	Calmar          *float64 `json:"calmar"`
	Beta            *float64 `json:"beta"`
	CorrMercado     *float64 `json:"corr_mercado"`
	MovExtremos     *int     `json:"mov_extremos"`
}

func fechaTexto(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.Format(fecha)
	return &s
}

func jsonDeEmpresa(f *filaScreening, r *estRiesgo) EmpresaJSON {
	n := func(c string) *float64 { return fp(f.n[c], 6) }
	e := EmpresaJSON{
		Simbolo: f.Simbolo, Nombre: f.Nombre, Sector: f.Sector, Subindustria: f.Subindustria,
		Precio: n("Price"), FechaPrecio: fechaTexto(f.fechaPrecio), Capitalizacion: n("MarketCap"), Acciones: f.acciones,
		UltimoPeriodo: fechaTexto(f.ultimoPeriodo), Puntaje: fp(f.puntaje, 6), Calidad: fp(f.calidad, 6), Valor: fp(f.valor, 6),
		RankGlobal: fp(f.rankGlobal, 6), RankSector: fp(f.rankSector, 6), EmpresasSector: int(f.empresasSector),
		PE: n("PE"), PS: n("PS"), PB: n("PB"), EVEBITDA: n("EV_EBITDA"), FCFYield: n("FCFYield"), RendDividendo: n("DividendYield"),
		RendRecompras: n("BuybackYield"), RendAccionista: n("RendimientoAccionista"), ROE: n("ROE"), ROA: n("ROA"),
		MargenBruto: n("GrossMargin"), MargenOperativo: n("OperatingMargin"), MargenNeto: n("NetMargin"), MargenFCF: n("FCFMargin"),
		DeudaNetaEBITDA: n("NetDebtToEBITDA"), CoberturaInt: n("InterestCoverage"), PasivosActivos: n("LiabilitiesToAssets"),
		RazonCorriente: n("CurrentRatio"), CrecIngresos: n("Crec_Ingresos_TTM"), CrecUtilidadOp: n("Crec_UtilidadOp_TTM"),
		EstabMargenOp: n("Estab_MargenOp"), Alertas: append([]string{}, f.alertas...),
	}
	if r != nil {
		s, m := r.sesiones, r.movExtremos
		e.Sesiones, e.MovExtremos = &s, &m
		e.Retorno1A, e.Retorno3A, e.CAGR, e.Vol, e.Vol1A = fp(r.retorno1A, 6), fp(r.retorno3A, 6), fp(r.cagr, 6), fp(r.vol, 6), fp(r.vol1A, 6)
		e.Sharpe, e.MaxDD, e.Calmar, e.Beta, e.CorrMercado = fp(r.sharpe, 6), fp(r.maxDD, 6), fp(r.calmar, 6), fp(r.beta, 6), fp(r.corrMercado, 6)
	}
	return e
}

type TrimestreJSON struct {
	Fin             string   `json:"fin"`
	Periodo         string   `json:"periodo"`
	IngresosQ       *float64 `json:"ingresos_q"`
	UtilidadNetaQ   *float64 `json:"utilidad_neta_q"`
	MargenBruto     *float64 `json:"margen_bruto"`
	MargenOperativo *float64 `json:"margen_operativo"`
	MargenNeto      *float64 `json:"margen_neto"`
	MargenFCF       *float64 `json:"margen_fcf"`
	UtilidadNetaTTM *float64 `json:"utilidad_neta_ttm"`
	FCFTTM          *float64 `json:"fcf_ttm"`
	EBITDATTM       *float64 `json:"ebitda_ttm"`
	DeudaNetaEBITDA *float64 `json:"deuda_neta_ebitda"`
	RazonCorriente  *float64 `json:"razon_corriente"`
	CoberturaInt    *float64 `json:"cobertura_intereses"`
}

type PerfilJSON struct {
	Eje       string   `json:"eje"`
	Grupo     string   `json:"grupo"`
	Metrica   string   `json:"metrica"`
	Percentil *float64 `json:"percentil"`
}

type FichaJSON struct {
	Simbolo string `json:"simbolo"`
	Precio  struct {
		Cierre   []*float64 `json:"cierre"`
		Ajustado []*float64 `json:"ajustado"`
	} `json:"precio"`
	Trimestres []TrimestreJSON `json:"trimestres"`
	Perfil     []PerfilJSON    `json:"perfil"`
}

// alinear da los valores de una columna en cada fecha, con null donde no hay dato.
func alinear(xs []float64, dec int) []*float64 {
	out := make([]*float64, len(xs))
	for i, x := range xs {
		out[i] = fp(x, dec)
	}
	return out
}

func jsonDeFicha(f *filaScreening, d *datos, cfg config.Panel) FichaJSON {
	var j FichaJSON
	j.Simbolo = f.Simbolo
	j.Precio.Cierre, j.Precio.Ajustado = alinear(d.cierre[f.Simbolo], 4), alinear(d.ajustado[f.Simbolo], 4)
	j.Trimestres = []TrimestreJSON{}
	for _, r := range d.ind[f.Simbolo] {
		n := func(c string) *float64 { return fp(r.n[c], 6) }
		j.Trimestres = append(j.Trimestres, TrimestreJSON{
			Fin: r.periodEnd.Format(fecha), Periodo: r.fiscal, IngresosQ: n("Revenue_Q"), UtilidadNetaQ: n("NetIncome_Q"), MargenBruto: n("GrossMargin"),
			MargenOperativo: n("OperatingMargin"), MargenNeto: n("NetMargin"), MargenFCF: n("FCFMargin"), UtilidadNetaTTM: n("NetIncome_TTM"),
			FCFTTM: n("FCF_TTM"), EBITDATTM: n("EBITDA_TTM"), DeudaNetaEBITDA: n("NetDebtToEBITDA"), RazonCorriente: n("CurrentRatio"),
			CoberturaInt: n("InterestCoverage"),
		})
	}
	j.Perfil = []PerfilJSON{}
	for _, eje := range []struct {
		nombre string
		grupos []config.MetricGroup
	}{{"Calidad", cfg.Quality}, {"Valor", cfg.Value}} {
		for _, g := range eje.grupos {
			for _, m := range g.Metrics {
				if p := f.pct[m.Column]; !esNaN(p) {
					j.Perfil = append(j.Perfil, PerfilJSON{eje.nombre, g.Name, m.Column, fp(p, 1)})
				}
			}
		}
	}
	return j
}

type SectorResumenJSON struct {
	Sector   string   `json:"sector"`
	Empresas int      `json:"empresas"`
	CAGR     *float64 `json:"cagr"`
	Vol      *float64 `json:"vol"`
	Sharpe   *float64 `json:"sharpe"`
	MaxDD    *float64 `json:"max_dd"`
	Beta     *float64 `json:"beta"`
}

type MercadoJSON struct {
	Referencia struct {
		Nombre     string   `json:"nombre"`
		TasaLibre  *float64 `json:"tasa_libre"`
		FuenteTasa string   `json:"fuente_tasa"`
	} `json:"referencia"`
	Indice      []*float64          `json:"indice"`
	Caida       []*float64          `json:"caida"`
	Sectores    []SectorResumenJSON `json:"sectores"`
	Correlacion struct {
		Sectores []string     `json:"sectores"`
		Matriz   [][]*float64 `json:"matriz"`
	} `json:"correlacion"`
}

func jsonDeMercado(d *datos, est []*estRiesgo, ref referencia, ret map[string][]float64, n int) MercadoJSON {
	var m MercadoJSON
	m.Referencia.Nombre, m.Referencia.TasaLibre, m.Referencia.FuenteTasa = ref.nombre, fp(ref.tasaLibre, 6), ref.fuenteTasa
	m.Indice = alinear(ref.indice, 3)
	// Caída desde el máximo previo del índice, solo en las sesiones con dato.
	caida := make([]float64, n)
	for i := range caida {
		caida[i] = nan
	}
	ps := sinNaN(ref.indice)
	for k, c := range curvaCaida(ps) {
		caida[ps[k].i] = c
	}
	m.Caida = alinear(caida, 4)
	m.Sectores = []SectorResumenJSON{}
	for _, r := range calcularResumenSector(est) {
		m.Sectores = append(m.Sectores, SectorResumenJSON{r.sector, r.empresas, fp(r.cagr, 6), fp(r.vol, 6), fp(r.sharpe, 6), fp(r.maxDD, 6), fp(r.beta, 6)})
	}
	sectores, matriz := correlacionSectores(d, est, ret, n)
	m.Correlacion.Sectores = sectores
	m.Correlacion.Matriz = make([][]*float64, len(matriz))
	for i := range matriz {
		m.Correlacion.Matriz[i] = alinear(matriz[i], 3)
	}
	return m
}

type MetaJSON struct {
	Version      int      `json:"version"`
	Generado     string   `json:"generado"`
	FechaDatos   string   `json:"fecha_datos"`
	Empresas     int      `json:"empresas"`
	ConPuntaje   int      `json:"con_puntaje"`
	TieneCartera bool     `json:"tiene_carteras"`
	Fechas       []string `json:"fechas"`
	Sectores     []string `json:"sectores"`
	Parametros   struct {
		PesoCalidad      float64  `json:"peso_calidad"`
		PesoValor        float64  `json:"peso_valor"`
		GruposCalidad    []string `json:"grupos_calidad"`
		GruposValor      []string `json:"grupos_valor"`
		TasaLibreRiesgo  *float64 `json:"tasa_libre_riesgo"`
		DiasBolsaAnio    int      `json:"dias_bolsa_anio"`
		MinSesiones      int      `json:"min_sesiones"`
		UmbralAlertaDiar float64  `json:"umbral_alerta_diaria"`
		TopGeneral       int      `json:"top_general"`
		TopPorSector     int      `json:"top_por_sector"`
		CantidadExtremos int      `json:"cantidad_extremos"`
	} `json:"parametros"`
}

func jsonDeMeta(d *datos, filas []*filaScreening, ref referencia, cfg config.Panel, fechas []string, hayCarteras bool) MetaJSON {
	m := MetaJSON{Version: VersionContrato, Generado: time.Now().UTC().Format("2006-01-02T15:04:05Z"), FechaDatos: fechas[len(fechas)-1],
		Empresas: len(filas), TieneCartera: hayCarteras, Fechas: fechas}
	sectores := map[string]bool{}
	puntajes := make([]float64, len(filas))
	for i, f := range filas {
		puntajes[i] = f.puntaje
		if f.Sector != "" {
			sectores[f.Sector] = true
		}
	}
	m.ConPuntaje = cuenta(puntajes)
	m.Sectores = make([]string, 0, len(sectores))
	for s := range sectores {
		m.Sectores = append(m.Sectores, s)
	}
	sort.Strings(m.Sectores)
	p := &m.Parametros
	p.PesoCalidad, p.PesoValor = cfg.Screening.QualityWeight, cfg.Screening.ValueWeight
	for _, g := range cfg.Quality {
		p.GruposCalidad = append(p.GruposCalidad, g.Name)
	}
	for _, g := range cfg.Value {
		p.GruposValor = append(p.GruposValor, g.Name)
	}
	p.TasaLibreRiesgo = fp(ref.tasaLibre, 6)
	p.DiasBolsaAnio, p.MinSesiones, p.UmbralAlertaDiar = cfg.Risk.TradingDaysYear, cfg.Risk.MinSessions, cfg.Risk.DailyAlertThreshold
	p.TopGeneral, p.TopPorSector, p.CantidadExtremos = cfg.Screening.TopGeneral, cfg.Screening.TopPerSector, cfg.Risk.ExtremesCount
	return m
}

// escribirJSON escribe un valor sin escapar <, > ni &.
func escribirJSON(ruta string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	return os.WriteFile(ruta, bytes.TrimRight(buf.Bytes(), "\n"), 0o644)
}

// reemplazarDir deja nuevo en lugar de dir; ante un error a medio camino no queda una mezcla de corridas.
func reemplazarDir(dir, nuevo string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return os.Rename(nuevo, dir)
}

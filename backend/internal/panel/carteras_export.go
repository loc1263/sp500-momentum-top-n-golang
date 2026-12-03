// JSON de las carteras de los gestores: una página por gestor con el historial de trimestres, y un resumen con el consenso (posiciones
// repetidas, compras y ventas) y los gestores que tiene cada empresa.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"sort"
	"strconv"
	"time"

	"topwx/internal/config"
)

type PosicionJSON struct {
	Ticker    *string  `json:"ticker"`
	Emisor    string   `json:"emisor"`
	Clases    string   `json:"clases"`
	Valor     *float64 `json:"valor"`
	Acciones  *float64 `json:"acciones"`
	Peso      *float64 `json:"peso"`
	Estado    *string  `json:"estado"`
	Variacion *float64 `json:"variacion"`
}

type PeriodoCarteraJSON struct {
	Periodo     string         `json:"periodo"`
	Presentado  string         `json:"presentado"`
	ValorTotal  *float64       `json:"valor_total"`
	NPosiciones int            `json:"n_posiciones"`
	NOpciones   int            `json:"n_opciones"`
	ValorSP500  *float64       `json:"valor_sp500"`
	Posiciones  []PosicionJSON `json:"posiciones"`
	Vendidas    []Vendida      `json:"vendidas"`
}

type GestorArchivoJSON struct {
	ID       string               `json:"id"`
	Slug     string               `json:"slug"`
	Nombre   string               `json:"nombre"`
	Persona  string               `json:"persona"`
	Vigente  bool                 `json:"vigente"`
	Periodos []PeriodoCarteraJSON `json:"periodos"`
}

type TopJSON struct {
	Ticker *string  `json:"ticker"`
	Emisor string   `json:"emisor"`
	Peso   *float64 `json:"peso"`
}

type GestorResumenJSON struct {
	ID               string    `json:"id"`
	Slug             string    `json:"slug"`
	Nombre           string    `json:"nombre"`
	Persona          string    `json:"persona"`
	CIK              int64     `json:"cik"`
	UltimoPeriodo    string    `json:"ultimo_periodo"`
	Presentado       string    `json:"presentado"`
	Vigente          bool      `json:"vigente"`
	ValorTotal       *float64  `json:"valor_total"`
	NPosiciones      int       `json:"n_posiciones"`
	ConcentracionTop *float64  `json:"concentracion_top10"`
	PctSP500         *float64  `json:"pct_sp500"`
	Top              []TopJSON `json:"top"`
	NNuevas          int       `json:"n_nuevas"`
	NVendidas        int       `json:"n_vendidas"`
}

type GestorEnEmisorJSON struct {
	Slug   string   `json:"slug"`
	Nombre string   `json:"nombre"`
	Peso   *float64 `json:"peso"`
	Estado *string  `json:"estado"`
}

type RepetidaJSON struct {
	Ticker    *string              `json:"ticker"`
	Emisor    string               `json:"emisor"`
	Valor     *float64             `json:"valor"`
	Gestores  []GestorEnEmisorJSON `json:"gestores"`
	NGestores int                  `json:"n_gestores"`
}

type MovimientoJSON struct {
	Ticker     *string `json:"ticker"`
	Emisor     string  `json:"emisor"`
	Nuevas     int     `json:"nuevas"`
	Aumentadas int     `json:"aumentadas"`
	Reducidas  int     `json:"reducidas"`
	Vendidas   int     `json:"vendidas"`
}

type GestorEnTickerJSON struct {
	Slug    string   `json:"slug"`
	Nombre  string   `json:"nombre"`
	Persona string   `json:"persona"`
	Peso    *float64 `json:"peso"`
	Estado  *string  `json:"estado"`
	// Variacion es el cambio de acciones frente al trimestre anterior; el original no la traía y la ficha mostraba «▼ –».
	Variacion *float64 `json:"variacion"`
}

type CarterasJSON struct {
	Gestores      []GestorResumenJSON             `json:"gestores"`
	UltimoPeriodo string                          `json:"ultimo_periodo"`
	Repetidas     []RepetidaJSON                  `json:"repetidas"`
	Compras       []MovimientoJSON                `json:"compras"`
	Ventas        []MovimientoJSON                `json:"ventas"`
	PorTicker     map[string][]GestorEnTickerJSON `json:"por_ticker"`
}

// resultadoCarteras son los archivos del contrato de carteras: el resumen y un archivo por gestor (clave: CIK).
type resultadoCarteras struct {
	resumen CarterasJSON
	gestor  map[string]GestorArchivoJSON
}

func estadoPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// construirCarteras arma el contrato de carteras con los 13F, las empresas del S&P 500 y los splits.
func construirCarteras(tc *tabla, empresas []Empresa, splits map[string][]split, cfg config.Panel) resultadoCarteras {
	h := cfg.Holdings
	em := nuevoEmparejador(empresas, h)
	nombres := make(map[string]string, len(empresas))
	for _, e := range empresas {
		nombres[e.Simbolo] = e.Nombre
	}
	info := map[string]config.Manager{}
	for _, g := range cfg.Portfolios.Managers {
		info[strconv.FormatInt(g.CIK, 10)] = g
	}

	// Filas agrupadas por gestor (CIK) en orden de aparición.
	var ciks []string
	porCIK := map[string][]filaCartera{}
	ultimoGlobal := ""
	for _, f := range tc.filas {
		cik := tc.texto(f, "CIK")
		if _, ok := porCIK[cik]; !ok {
			ciks = append(ciks, cik)
		}
		fc := filaCartera{manager: tc.texto(f, "Manager"), period: tc.texto(f, "Period"), filed: tc.texto(f, "Filed"), issuer: tc.texto(f, "Issuer"),
			class: tc.texto(f, "Class"), putCall: tc.texto(f, "PutCall"), shareType: tc.texto(f, "ShareType"),
			value: parseNum(tc.texto(f, "Value")), shares: parseNum(tc.texto(f, "Shares"))}
		porCIK[cik] = append(porCIK[cik], fc)
		if fc.period > ultimoGlobal {
			ultimoGlobal = fc.period
		}
	}
	tUlt, _ := parseFecha(ultimoGlobal)
	limite := tUlt.AddDate(0, 0, -h.MaxAgeDays).Format(fecha)

	res := resultadoCarteras{gestor: map[string]GestorArchivoJSON{}}
	res.resumen.Gestores = []GestorResumenJSON{}
	res.resumen.PorTicker = map[string][]GestorEnTickerJSON{}
	type regConsenso struct {
		ticker, emisor string
		valor          float64
		gestores       []GestorEnEmisorJSON
	}
	var ordenConsenso, ordenMov []string
	consenso := map[string]*regConsenso{}
	movs := map[string]*MovimientoJSON{}
	movimiento := func(clave string, ticker, emisor string) *MovimientoJSON {
		m := movs[clave]
		if m == nil {
			m = &MovimientoJSON{Ticker: ptrTexto(ticker), Emisor: emisor}
			movs[clave] = m
			ordenMov = append(ordenMov, clave)
		}
		return m
	}

	for _, cik := range ciks {
		filas := porCIK[cik]
		cfgG := info[cik]
		periodos := map[string]bool{}
		for _, f := range filas {
			periodos[f.period] = true
		}
		ps := make([]string, 0, len(periodos))
		for p := range periodos {
			ps = append(ps, p)
		}
		sort.Strings(ps)

		var historial []PeriodoCarteraJSON
		var previo []posicionEmisor
		var fPrev time.Time
		var ultimaPos []PosicionJSON
		for i, p := range ps {
			var delPeriodo []filaCartera
			for _, f := range filas {
				if f.period == p {
					delPeriodo = append(delPeriodo, f)
				}
			}
			act := agregarEmisores(delPeriodo, em, nombres)
			fAct, _ := parseFecha(p)
			total := 0.0
			for _, a := range act {
				total += a.valor
			}
			var estados map[string]cambioPos
			vendidas := []Vendida{}
			if i > 0 {
				estados, vendidas = cambiosCartera(previo, act, splits, fPrev, fAct, h.ChangeTolerance)
				if vendidas == nil {
					vendidas = []Vendida{}
				}
			}
			posiciones := make([]PosicionJSON, 0, len(act))
			valorSP500 := 0.0
			for _, a := range act {
				e, ok := estados[a.id]
				if !ok {
					e.variacion = nan
				}
				var peso *float64
				if total != 0 {
					peso = fp(a.valor/total, 6)
				}
				posiciones = append(posiciones, PosicionJSON{Ticker: ptrTexto(a.ticker), Emisor: a.emisor, Clases: a.clases, Valor: fp(a.valor, 0),
					Acciones: fp(a.acciones, 0), Peso: peso, Estado: estadoPtr(e.estado), Variacion: fp(e.variacion, 4)})
				if a.ticker != "" {
					valorSP500 += a.valor
				}
			}
			opciones := 0
			for _, f := range delPeriodo {
				if f.putCall != "" {
					opciones++
				}
			}
			historial = append(historial, PeriodoCarteraJSON{Periodo: p, Presentado: delPeriodo[0].filed, ValorTotal: fp(total, 0), NPosiciones: len(act),
				NOpciones: opciones, ValorSP500: fp(valorSP500, 0), Posiciones: posiciones, Vendidas: vendidas})
			ultimaPos = posiciones
			previo, fPrev = act, fAct
		}

		ultimo := historial[len(historial)-1]
		vigente := ultimo.Periodo >= limite
		persona, nombre := cfgG.Person, filas[0].manager
		if cfgG.Name != "" {
			nombre = cfgG.Name
		}
		slug := slugDe(persona)
		if persona == "" {
			slug = slugDe(filas[0].manager)
		}
		cikN, _ := strconv.ParseInt(cik, 10, 64)
		conc := 0.0
		for _, p := range ultimaPos[:min(10, len(ultimaPos))] {
			if p.Peso != nil {
				conc += *p.Peso
			}
		}
		var pct *float64
		if ultimo.ValorTotal != nil && *ultimo.ValorTotal != 0 {
			vs := 0.0
			if ultimo.ValorSP500 != nil {
				vs = *ultimo.ValorSP500
			}
			pct = fp(vs/(*ultimo.ValorTotal), 4)
		}
		nNuevas := 0
		for _, p := range ultimaPos {
			if p.Estado != nil && *p.Estado == estadoNueva {
				nNuevas++
			}
		}
		top := []TopJSON{}
		for _, p := range ultimaPos[:min(5, len(ultimaPos))] {
			top = append(top, TopJSON{p.Ticker, p.Emisor, p.Peso})
		}
		res.resumen.Gestores = append(res.resumen.Gestores, GestorResumenJSON{ID: cik, Slug: slug, Nombre: nombre, Persona: persona, CIK: cikN,
			UltimoPeriodo: ultimo.Periodo, Presentado: ultimo.Presentado, Vigente: vigente, ValorTotal: ultimo.ValorTotal, NPosiciones: ultimo.NPosiciones,
			ConcentracionTop: fp(conc, 4), PctSP500: pct, Top: top, NNuevas: nNuevas, NVendidas: len(ultimo.Vendidas)})
		res.gestor[cik] = GestorArchivoJSON{ID: cik, Slug: slug, Nombre: nombre, Persona: persona, Vigente: vigente, Periodos: historial}

		// Índices para las páginas de consenso y para la ficha de cada empresa (solo gestores vigentes).
		if !vigente {
			continue
		}
		for _, p := range ultimaPos {
			ticker := ""
			if p.Ticker != nil {
				ticker = *p.Ticker
			}
			clave := ticker
			if clave == "" {
				clave = p.Emisor
			}
			reg := consenso[clave]
			if reg == nil {
				reg = &regConsenso{ticker: ticker, emisor: p.Emisor}
				consenso[clave] = reg
				ordenConsenso = append(ordenConsenso, clave)
			}
			if p.Valor != nil {
				reg.valor += *p.Valor
			}
			reg.gestores = append(reg.gestores, GestorEnEmisorJSON{slug, nombre, p.Peso, p.Estado})
			if ticker != "" {
				res.resumen.PorTicker[ticker] = append(res.resumen.PorTicker[ticker], GestorEnTickerJSON{slug, nombre, persona, p.Peso, p.Estado, p.Variacion})
			}
			m := movimiento(clave, ticker, p.Emisor)
			if p.Estado != nil {
				switch *p.Estado {
				case estadoNueva:
					m.Nuevas++
				case estadoAumentada:
					m.Aumentadas++
				case estadoReducida:
					m.Reducidas++
				}
			}
		}
		for _, v := range ultimo.Vendidas {
			ticker := ""
			if v.Ticker != nil {
				ticker = *v.Ticker
			}
			clave := ticker
			if clave == "" {
				clave = v.Emisor
			}
			movimiento(clave, ticker, v.Emisor).Vendidas++
		}
	}

	var repetidas []*regConsenso
	for _, c := range ordenConsenso {
		if r := consenso[c]; len(r.gestores) >= 2 {
			repetidas = append(repetidas, r)
		}
	}
	sort.SliceStable(repetidas, func(i, j int) bool {
		if len(repetidas[i].gestores) != len(repetidas[j].gestores) {
			return len(repetidas[i].gestores) > len(repetidas[j].gestores)
		}
		return repetidas[i].valor > repetidas[j].valor
	})
	puntaje := func(m *MovimientoJSON) int { return m.Nuevas + m.Aumentadas - m.Reducidas - m.Vendidas }
	var compras, ventas []*MovimientoJSON
	for _, c := range ordenMov {
		m := movs[c]
		if m.Nuevas+m.Aumentadas > 0 {
			compras = append(compras, m)
		}
		if m.Reducidas+m.Vendidas > 0 {
			ventas = append(ventas, m)
		}
	}
	sort.SliceStable(compras, func(i, j int) bool { return puntaje(compras[i]) > puntaje(compras[j]) })
	sort.SliceStable(ventas, func(i, j int) bool { return puntaje(ventas[i]) < puntaje(ventas[j]) })

	n := h.ConsensusTop
	res.resumen.UltimoPeriodo = ultimoGlobal
	res.resumen.Repetidas, res.resumen.Compras, res.resumen.Ventas = []RepetidaJSON{}, []MovimientoJSON{}, []MovimientoJSON{}
	for _, r := range repetidas[:min(n, len(repetidas))] {
		res.resumen.Repetidas = append(res.resumen.Repetidas, RepetidaJSON{ptrTexto(r.ticker), r.emisor, fp(r.valor, 0), r.gestores, len(r.gestores)})
	}
	for _, m := range compras[:min(n, len(compras))] {
		res.resumen.Compras = append(res.resumen.Compras, *m)
	}
	for _, m := range ventas[:min(n, len(ventas))] {
		res.resumen.Ventas = append(res.resumen.Ventas, *m)
	}
	return res
}

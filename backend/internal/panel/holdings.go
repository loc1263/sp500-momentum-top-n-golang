// Carteras de gestores (13F): emparejamiento de los emisores con el S&P 500 por nombre, cambios entre trimestres y consenso. Es una
// foto trimestral con hasta 45 días de retraso: solo acciones de EE. UU., sin posiciones cortas ni efectivo.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"topwx/internal/config"
)

var (
	reParentesis = regexp.MustCompile(`\(.*?\)`)
	reSeparador  = regexp.MustCompile(`[-/]`)
	reSimbolos   = regexp.MustCompile(`[^A-Z0-9 ]`)
	reNoSlug     = regexp.MustCompile(`[^a-z0-9]+`)
)

var siglas = map[string]bool{"LLC": true, "LP": true, "NV": true, "SA": true, "AG": true, "PLC": true, "ETF": true, "USA": true, "US": true, "ADR": true, "REIT": true, "SE": true, "KK": true, "UK": true}

// emparejador une los nombres normalizados de las empresas del S&P 500 con su símbolo.
type emparejador struct {
	cfg  config.PanelHoldings
	suf  map[string]bool
	mapa map[string]string
}

// normalizar da la clave comparable de un nombre de emisor: sin puntuación, abreviaturas expandidas y sin sufijos societarios.
func (e *emparejador) normalizar(nombre string) string {
	t := reParentesis.ReplaceAllString(strings.ToUpper(nombre), " ") // «(Class A)» y similares
	t = reSeparador.ReplaceAllString(t, " ")
	t = reSimbolos.ReplaceAllString(t, "")
	fichas := strings.Fields(t)
	for i, f := range fichas {
		if a, ok := e.cfg.Abbreviations[f]; ok {
			fichas[i] = a
		}
	}
	for i, f := range fichas { // «ELEVANCE HEALTH INC FORMERLY ANTHEM»: se queda con el nombre actual
		if f == "FORMERLY" {
			fichas = fichas[:i]
			break
		}
	}
	for len(fichas) > 0 && e.suf[fichas[len(fichas)-1]] {
		fichas = fichas[:len(fichas)-1]
	}
	for len(fichas) > 0 && fichas[0] == "THE" {
		fichas = fichas[1:]
	}
	return strings.Join(fichas, " ")
}

// nuevoEmparejador arma el mapa nombre normalizado -> símbolo. Con varias clases (Alphabet A y C) queda la primera de la lista y las
// equivalencias manuales tienen prioridad.
func nuevoEmparejador(empresas []Empresa, cfg config.PanelHoldings) *emparejador {
	e := &emparejador{cfg: cfg, suf: map[string]bool{}, mapa: map[string]string{}}
	for _, s := range cfg.Suffixes {
		e.suf[s] = true
	}
	for _, em := range empresas {
		k := e.normalizar(em.Nombre)
		if _, ok := e.mapa[k]; !ok {
			e.mapa[k] = em.Simbolo
		}
	}
	for clave, simbolo := range cfg.Alias {
		e.mapa[e.normalizar(clave)] = simbolo
	}
	return e
}

// emparejar devuelve el símbolo del S&P 500 para el nombre de un 13F, o "". Si no hay coincidencia exacta y el nombre llega al límite
// de ancho del formulario (cortado a ~30 caracteres), se acepta el único nombre del S&P que lo continúa.
func (e *emparejador) emparejar(bruto string) string {
	clave := e.normalizar(bruto)
	if t, ok := e.mapa[clave]; ok {
		return t
	}
	if utf8.RuneCountInString(bruto) >= e.cfg.NameWidth13F-2 {
		cands := map[string]bool{}
		for k, t := range e.mapa {
			if strings.HasPrefix(k, clave) {
				cands[t] = true
			}
		}
		if len(cands) == 1 {
			for t := range cands {
				return t
			}
		}
		// El nombre cortado puede arrastrar un fragmento del sufijo («... ENTERTAINMENT IN»).
		recortes := map[string]bool{}
		for k, t := range e.mapa {
			if strings.HasPrefix(clave, k+" ") && len(clave)-len(k) <= 4 {
				recortes[t] = true
			}
		}
		if len(recortes) == 1 {
			for t := range recortes {
				return t
			}
		}
	}
	return ""
}

// slugDe es el identificador para la dirección de la página: «Warren Buffett» -> «warren-buffett».
func slugDe(texto string) string {
	return strings.Trim(reNoSlug.ReplaceAllString(strings.ToLower(texto), "-"), "-")
}

func capitalizar(p string) string {
	r := []rune(strings.ToLower(p))
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// nombreVisible: los 13F traen los nombres en mayúsculas; se pasan a formato de título salvo siglas conocidas.
func nombreVisible(bruto string) string {
	if bruto != strings.ToUpper(bruto) {
		return bruto
	}
	partes := strings.Fields(bruto)
	for i, p := range partes {
		if !siglas[p] {
			partes[i] = capitalizar(p)
		}
	}
	return strings.Join(partes, " ")
}

// posicionEmisor es un emisor de un gestor en un trimestre, con las clases de acciones unidas.
type posicionEmisor struct {
	id, ticker, emisor, clases string
	valor, acciones            float64
	tipo                       string
}

type filaCartera struct {
	manager, period, filed, issuer, class, putCall, shareType string
	value, shares                                             float64
}

// agregarEmisores deja una fila por emisor (se unen las clases de acciones y se omiten las opciones), de mayor a menor valor.
func agregarEmisores(filas []filaCartera, em *emparejador, nombres map[string]string) []posicionEmisor {
	cache := map[string]string{}
	type grupo struct {
		filas []filaCartera
		tick  string
	}
	var orden []string
	grupos := map[string]*grupo{}
	for _, f := range filas {
		if f.putCall != "" {
			continue
		}
		t, ok := cache[f.issuer]
		if !ok {
			t = em.emparejar(f.issuer)
			cache[f.issuer] = t
		}
		id := t
		if id == "" {
			id = em.normalizar(f.issuer) // sin ticker, el emisor se identifica por su nombre normalizado
		}
		g := grupos[id]
		if g == nil {
			g = &grupo{tick: t}
			grupos[id] = g
			orden = append(orden, id)
		}
		g.filas = append(g.filas, f)
	}
	out := make([]posicionEmisor, 0, len(orden))
	for _, id := range orden {
		g := grupos[id]
		mayor := g.filas[0]
		clases := map[string]bool{}
		var valor, acciones float64
		for _, f := range g.filas {
			if f.value > mayor.value {
				mayor = f
			}
			if f.class != "" {
				clases[f.class] = true
			}
			valor += f.value
			acciones += f.shares
		}
		cl := make([]string, 0, len(clases))
		for c := range clases {
			cl = append(cl, c)
		}
		sort.Strings(cl)
		texto := strings.Join(cl, ", ")
		if r := []rune(texto); len(r) > 60 {
			texto = string(r[:60])
		}
		emisor := nombreVisible(mayor.issuer)
		if g.tick != "" {
			emisor = nombres[g.tick]
		}
		out = append(out, posicionEmisor{id: id, ticker: g.tick, emisor: emisor, clases: texto, valor: valor, acciones: acciones, tipo: mayor.shareType})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].valor > out[j].valor })
	return out
}

// factorSplitsEntre es el factor acumulado de los splits de un símbolo posteriores a desde y hasta hasta (incluido).
func factorSplitsEntre(splits map[string][]split, ticker string, desde, hasta time.Time) float64 {
	f := 1.0
	if ticker == "" {
		return f
	}
	for _, s := range splits[ticker] {
		if s.fecha.After(desde) && !s.fecha.After(hasta) {
			f *= s.ratio
		}
	}
	return f
}

// Estados de una posición frente al trimestre anterior.
const (
	estadoNueva     = "nueva"
	estadoAumentada = "aumentada"
	estadoReducida  = "reducida"
	estadoIgual     = "igual"
)

type cambioPos struct {
	estado    string // vacío en el primer trimestre
	variacion float64
}

type Vendida struct {
	Ticker        *string  `json:"ticker"`
	Emisor        string   `json:"emisor"`
	ValorAnterior *float64 `json:"valor_anterior"`
}

// cambiosCartera compara las posiciones actuales con las del trimestre anterior (en acciones, ajustadas por los splits ocurridos
// desde entonces) y lista las vendidas por completo.
func cambiosCartera(anterior, actual []posicionEmisor, splits map[string][]split, fAnt, fAct time.Time, tol float64) (map[string]cambioPos, []Vendida) {
	previas := make(map[string]float64, len(anterior))
	for _, p := range anterior {
		previas[p.id] = p.acciones
	}
	estados := make(map[string]cambioPos, len(actual))
	actuales := make(map[string]bool, len(actual))
	for _, f := range actual {
		actuales[f.id] = true
		prev, ok := previas[f.id]
		if !ok {
			estados[f.id] = cambioPos{estado: estadoNueva, variacion: nan}
			continue
		}
		antes := prev * factorSplitsEntre(splits, f.ticker, fAnt, fAct)
		v := nan
		if antes > 0 {
			v = f.acciones/antes - 1
		}
		switch {
		case esNaN(v) || absF(v) <= tol:
			estados[f.id] = cambioPos{estadoIgual, v}
		case v > 0:
			estados[f.id] = cambioPos{estadoAumentada, v}
		default:
			estados[f.id] = cambioPos{estadoReducida, v}
		}
	}
	var vendidas []Vendida
	for _, f := range anterior {
		if !actuales[f.id] {
			vendidas = append(vendidas, Vendida{ptrTexto(f.ticker), f.emisor, fp(f.valor, 0)})
		}
	}
	return estados, vendidas
}

func absF(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// ptrTexto devuelve nil (null) para un texto vacío.
func ptrTexto(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func parseNum(s string) float64 {
	if x, err := strconv.ParseFloat(s, 64); err == nil {
		return x
	}
	return nan
}

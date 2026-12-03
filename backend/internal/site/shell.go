// Cáscara común del sitio: pestañas agrupadas, botones Home / About / tema, título, subtítulo y pie de página.
// Los datos de cada página se arman en Go y Vue los pinta.
//
// Fecha: 2026-11-19

package site

import (
	"fmt"
	"strings"

	"topwx/internal/report"
)

const (
	siteName = "Momentum y Scores"
)

// tab es una pestaña del sitio.
type tab struct {
	ID, Group, Label, Title, Sub, File string
}

var tabs = []tab{
	{
		ID: "actual", Group: "Momentum", Label: "Top actual", File: "index.html",
		Sub: "Momentum: cada N meses se compran, con ponderación igual, las acciones que más subieron en los últimos N meses.",
	},
	{
		ID: "etfq", Group: "ETFs", Label: "ETFs por gestora", Title: "ETFs por gestora", File: "etfq.html",
		Sub: "Los ETFs de iShares, Vanguard, SPDR, Invesco y Schwab: momentum ajustado por riesgo y calidad (costo y tamaño) dentro de cada categoría.",
	},
	{
		ID: "quant", Group: "Acciones por score", Label: "EEUU", Title: "Modelo por score", File: "quant.html",
		Sub: "Scores de momentum, salud financiera y técnico de las acciones del S&P 500, su promedio y Markowitz sobre las mejores.",
	},
	{
		ID: "evaluador", Group: "Análisis fundamental", Label: "Evaluador de empresas", Title: "Evaluador de empresas", File: "evaluador.html",
		Sub: "Análisis fundamental de cada acción del S&P 500: rentabilidad, crecimiento, caja, deuda, valoración, tendencia y comparación con competidores. Es independiente de los scores.",
	},
	{
		ID: "visor", Group: "Visor", Label: "Acciones y ETFs", Title: "Visor de acciones y ETFs", File: "visor.html",
		Sub: "Rendimientos de 1 a 12 meses y de 1 a 5 años, Sharpe, beta, caída máxima y comparación contra SPY de las acciones de EE. UU. con capitalización mayor a 100 B y de los ETFs de mayor AUM.",
	},
	{
		ID: "panel", Group: "Panel SP500", Label: "Resumen", Title: "Panel SP500", File: "panel.html",
		Sub: "Calidad, valor, riesgo y carteras de gestores de las empresas del S&P 500, con precios de Yahoo Finance y estados financieros de la SEC.",
	},
	{
		ID: "panel-screening", Group: "Panel SP500", Label: "Screening", Title: "Screening · Calidad y valor", File: "panel-screening.html",
		Sub: "Ranking de las empresas por calidad del negocio y valoración, con cada métrica medida en percentiles dentro de su sector.",
	},
	{
		ID: "panel-riesgo", Group: "Panel SP500", Label: "Riesgo y retorno", Title: "Riesgo y retorno", File: "panel-riesgo.html",
		Sub: "Retorno, volatilidad, Sharpe, caídas, beta y correlaciones entre sectores de las acciones del S&P 500.",
	},
	{
		ID: "panel-empresas", Group: "Panel SP500", Label: "Empresas", Title: "Empresas del S&P 500", File: "panel-empresas.html",
		Sub: "Todas las empresas con su ficha: valoración, calidad, precio, riesgo, fundamentales y comparables.",
	},
	{
		ID: "panel-carteras", Group: "Panel SP500", Label: "Carteras 13F", Title: "Carteras de gestores", File: "panel-carteras.html",
		Sub: "Posiciones de gestores conocidos según sus formularios 13F: consenso, compras y ventas del último trimestre.",
	},
	{
		ID: "sector", Group: "Sectores", Label: "Rotación y tendencia", Title: "Sectores", File: "sector.html",
		Sub: "Los 11 ETF sectoriales SPDR: señal de rotación mensual (los mejores por retorno a 12 meses) y seguimiento de tendencia a 5 y 20 días frente al SPY.",
	},
	{
		ID: "desviacion", Group: "Desviación estándar", Label: "Canal de precios", Title: "Canal de desviación estándar", File: "desviacion.html",
		Sub: "Regresión lineal del precio con bandas a ±1, ±2, ±3 y ±4 desviaciones estándar, en ventanas de 10 y 5 años, para el S&P 500, los ETF y el IPSA de Chile.",
	},
	{
		ID: "grafo", Group: "Grafo", Label: "Empresas tecnológicas", Title: "Grafo de empresas tecnológicas", File: "grafo.html",
		Sub: "Relaciones entre empresas tecnológicas de EE. UU.: quién suministra a quién, quién invierte en quién y quién compite con quién, con la evidencia de cada enlace.",
	},
}

// aboutTab no está en los grupos: va en la esquina junto a Home.
var aboutTab = tab{ID: "about", Label: "About", Title: "About", File: "about.html", Sub: "Qué se muestra en esta aplicación y cómo leerlo."}

// Meta son los datos de la corrida que muestran el subtítulo y el pie (salen de report.json; todos son opcionales).
type Meta struct {
	Generated    string
	RunDate      string
	TopN, Months int
}

func metaOf(r *report.Report) Meta {
	if r == nil {
		return Meta{}
	}
	m := Meta{
		Generated: strings.Replace(r.GeneratedAt, "T", " ", 1), TopN: r.Settings.TopN, Months: r.Settings.Months,
	}
	if r.RunDate != nil {
		m.RunDate = *r.RunDate
	}
	return m
}

type navLink struct {
	Label, Href string
	Active      bool
}

type navGroup struct {
	Label string
	On    bool
	Links []navLink
}

type shell struct {
	SiteName, DocTitle, Title, Sub, Footer string
	Groups                                 []navGroup
	Home, About                            navLink
	Body                                   any
}

func (t tab) href() string { return t.File }

func (t tab) title(m Meta) string {
	switch {
	case t.Title != "":
		return t.Title
	case m.TopN > 0:
		return fmt.Sprintf("Top %d del S&P 500", m.TopN)
	}
	return "Top N del S&P 500"
}

// newShell arma la cáscara de la pestaña current.
func newShell(current string, m Meta, generatedFallback string, body any) shell {
	cur := aboutTab
	var groups []navGroup
	for _, t := range tabs {
		if t.ID == current {
			cur = t
		}
		if len(groups) == 0 || groups[len(groups)-1].Label != t.Group {
			groups = append(groups, navGroup{Label: t.Group})
		}
		g := &groups[len(groups)-1]
		g.Links = append(g.Links, navLink{Label: t.Label, Href: t.href(), Active: t.ID == current})
		g.On = g.On || t.ID == current
	}
	sub := cur.Sub
	if m.RunDate != "" && cur.ID != aboutTab.ID {
		sub += " Corrida del " + m.RunDate + "."
	}
	generated := m.Generated
	if generated == "" {
		generated = generatedFallback
	}
	title := cur.title(m)
	return shell{
		SiteName: siteName, DocTitle: siteName + " · " + title, Title: title, Sub: sub, Footer: footer(generated),
		Groups: groups, Home: navLink{Label: "Home", Href: tabs[0].href(), Active: current == tabs[0].ID},
		About: navLink{Label: aboutTab.Label, Href: aboutTab.href(), Active: current == aboutTab.ID}, Body: body,
	}
}

func footer(generated string) string {
	return "Generado el " + generated + ". Herramienta de análisis, no una recomendación de inversión."
}

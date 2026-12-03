// Página «Sectores»: pasa al sitio el JSON que dejó topwx sector (señal de rotación mensual y seguimiento de tendencia); los gráficos
// los pinta sector.js al abrir la página.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package site

import "topwx/internal/sector"

func (b *builder) sector(p *sector.Payload) error {
	if p == nil {
		return b.missing("sector.html", "sector", "Sin datos de sectores. Ejecute topwx sector (o el pipeline) en backend/ y vuelva a generar el sitio.")
	}
	return b.write("sector.html", "sector", "sector", p)
}

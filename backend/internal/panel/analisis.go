// Etapa de análisis: calcula el screening de calidad y valor, el riesgo y retorno, las fichas por empresa y las carteras de los gestores,
// y escribe los JSON que lee topwx site en [panel] output_dir/web. No descarga nada.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/loc1263/gologx"
	"topwx/internal/config"
	"topwx/internal/errs"
)

// Alertas informativas: no dejan la empresa sin capitalización, así que no se registran como aviso.
var alertasInformativas = map[string]bool{"acciones s/verificar": true, "acciones: promedio diluido": true}

// Analisis corre la etapa.
func Analisis(_ context.Context, cfg config.Config, o Opciones) (Informe, error) {
	inicio := time.Now()
	pc := cfg.Panel
	d, err := cargarDatos(cfg, o)
	if err != nil {
		return Informe{}, errs.PanFaltaEntrada.Errorf("%v", err)
	}
	if len(d.fechas) == 0 {
		return Informe{}, errs.PanFaltaEntrada.Errorf("sin precios en %s", o.Ruta(cfg, FilePrecios))
	}
	fechas := make([]string, len(d.fechas))
	for i, t := range d.fechas {
		fechas[i] = t.Format(fecha)
	}
	gologx.Infof("Panel: análisis: %d empresas con valoración, %d símbolos con precios hasta %s", len(d.val), len(d.simbolos), fechas[len(fechas)-1])

	filas := calcularScreening(d, pc)
	est, ref, ret := estadisticasRiesgo(d, fechas, pc.Risk)
	estPor := make(map[string]*estRiesgo, len(est))
	for _, e := range est {
		estPor[e.Simbolo] = e
	}

	var alertas [][]string
	conPuntaje := 0
	var sinPuntaje []string
	extremas := map[string]int{}
	for _, f := range filas {
		if esNaN(f.puntaje) {
			sinPuntaje = append(sinPuntaje, f.Simbolo)
		} else {
			conPuntaje++
		}
		var graves []string
		for _, a := range f.alertas {
			if !alertasInformativas[a] {
				graves = append(graves, a)
				extremas[a]++
			}
		}
		if len(graves) > 0 {
			alertas = append(alertas, []string{f.Simbolo, textoAlertas(graves)})
		}
	}
	gologx.WarnTable([]string{"Símbolo", "Alertas"}, alertas,
		errs.PanDato.Msg("screening: %d empresas con alertas a revisar"), len(alertas))
	if len(extremas) > 0 {
		claves := make([]string, 0, len(extremas))
		for k := range extremas {
			claves = append(claves, k)
		}
		sort.Strings(claves)
		partes := make([]string, len(claves))
		for i, k := range claves {
			partes[i] = fmt.Sprintf("%s %d", k, extremas[k])
		}
		gologx.Warnf(errs.PanDato.Msg("screening: valores a revisar: %s"), strings.Join(partes, " · "))
	}
	if len(sinPuntaje) > 0 {
		m := fmt.Sprintf("%d empresas sin puntaje (faltan datos de valor o de calidad): %s", len(sinPuntaje), strings.Join(sinPuntaje, ", "))
		gologx.Warnf(errs.PanDato.Msg("screening: %s"), m)
	}
	var movs [][]string
	var cortas []string
	for _, e := range est {
		if esNaN(e.sharpe) {
			cortas = append(cortas, e.Simbolo)
		}
		if e.movExtremos > 0 {
			movs = append(movs, []string{e.Simbolo, strconv.Itoa(e.movExtremos)})
		}
	}
	gologx.WarnTable([]string{"Símbolo", "Días extremos"}, movs,
		errs.PanDato.Msg("riesgo: %d acciones con movimientos diarios extremos"), len(movs))
	if len(cortas) > 0 {
		gologx.Warnf(errs.PanDato.Msg("riesgo: %d acciones con menos de %d sesiones o sin Sharpe: %s"), len(cortas), pc.Risk.MinSessions, strings.Join(cortas, ", "))
	}

	// Todo se escribe en una carpeta nueva que reemplaza a la anterior al terminar: una corrida interrumpida no deja una mezcla.
	web := filepath.Join(pc.OutputDir, o.nombre(DirWeb))
	tmp := web + ".nuevo"
	if err := removerDir(tmp); err != nil {
		return Informe{}, err
	}
	empresas := make([]EmpresaJSON, 0, len(filas))
	for _, f := range filas {
		empresas = append(empresas, jsonDeEmpresa(f, estPor[f.Simbolo]))
		if err := escribirJSON(filepath.Join(tmp, "fichas", f.Simbolo+".json"), jsonDeFicha(f, d, pc)); err != nil {
			return Informe{}, err
		}
	}
	if err := escribirJSON(filepath.Join(tmp, "empresas.json"), empresas); err != nil {
		return Informe{}, err
	}
	if err := escribirJSON(filepath.Join(tmp, "mercado.json"), jsonDeMercado(d, est, ref, ret, len(fechas))); err != nil {
		return Informe{}, err
	}
	detalle := []string{fmt.Sprintf("%d de %d empresas con puntaje", conPuntaje, len(filas))}
	hayCarteras := d.carteras != nil && len(d.carteras.filas) > 0
	if hayCarteras {
		rc := construirCarteras(d.carteras, d.empresas, d.splits, pc)
		if err := escribirJSON(filepath.Join(tmp, "carteras.json"), rc.resumen); err != nil {
			return Informe{}, err
		}
		vigentes := 0
		var sinVigencia [][]string
		for _, g := range rc.resumen.Gestores {
			if err := escribirJSON(filepath.Join(tmp, "carteras", g.ID+".json"), rc.gestor[g.ID]); err != nil {
				return Informe{}, err
			}
			if g.Vigente {
				vigentes++
			} else {
				sinVigencia = append(sinVigencia, []string{g.Nombre, g.UltimoPeriodo})
			}
		}
		gologx.WarnTable([]string{"Gestor", "Último 13F"}, sinVigencia,
			errs.PanDato.Msg("%d gestores con 13F no vigente (no cuentan en el consenso)"), len(sinVigencia))
		detalle = append(detalle, fmt.Sprintf("%d gestores · %d con 13F vigente · último trimestre %s", len(rc.resumen.Gestores), vigentes, rc.resumen.UltimoPeriodo))
	} else {
		gologx.Warnf(errs.PanDato.Msg("no hay %s: se omite la sección de carteras"), o.Ruta(cfg, FileCarteras))
	}
	if err := escribirJSON(filepath.Join(tmp, "meta.json"), jsonDeMeta(d, filas, ref, pc, fechas, hayCarteras)); err != nil {
		return Informe{}, err
	}
	if err := reemplazarDir(web, tmp); err != nil {
		return Informe{}, err
	}
	detalle = append(detalle, fmt.Sprintf("%d empresas y fichas → %s", len(filas), web))
	gologx.Infof("Panel: análisis: JSON en %s", web)
	return Informe{Etapa: "analisis", Procesados: len(filas), Detalle: detalle, Duracion: time.Since(inicio)}, nil
}

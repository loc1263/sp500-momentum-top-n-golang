// Orquestación de las etapas de datos del Panel SP500. Cada etapa lee y escribe archivos intermedios en [panel] output_dir, así que se
// puede correr una sola mientras sus entradas existan. Precios y SEC no dependen entre sí y corren en paralelo (son servidores
// distintos); indicadores necesita a ambas, carteras corre después de la SEC para no sumar solicitudes a la misma IP y el análisis cierra.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/loc1263/gologx"
	"topwx/internal/config"
	"topwx/internal/errs"
	"topwx/internal/yahoo"
)

// Etapas de datos, en el orden de ejecución.
var Etapas = []string{"precios", "sec", "indicadores", "carteras", "analisis"}

// ElegirEtapas valida los nombres pedidos; sin ninguno se corren todas.
func ElegirEtapas(pedidas []string) ([]string, error) {
	if len(pedidas) == 0 {
		return Etapas, nil
	}
	for _, e := range pedidas {
		if !slices.Contains(Etapas, e) {
			return nil, fmt.Errorf("etapa desconocida %q (las etapas son: %s)", e, strings.Join(Etapas, ", "))
		}
	}
	elegidas := make([]string, 0, len(pedidas))
	for _, e := range Etapas {
		if slices.Contains(pedidas, e) {
			elegidas = append(elegidas, e)
		}
	}
	return elegidas, nil
}

// Datos corre las etapas elegidas y devuelve el informe de cada una. Si una falla, no corren las que dependen de ella; el error
// incluye todas las fallas. Las etapas independientes de la fallida sí terminan.
func Datos(ctx context.Context, cfg config.Config, y *yahoo.Client, o Opciones, etapas []string) ([]Informe, error) {
	// Sin el contacto que exige la SEC fallarían sec y carteras: se avisa de entrada, sin gastar la descarga de precios.
	if (slices.Contains(etapas, "sec") || slices.Contains(etapas, "carteras")) && cfg.Panel.Sec.Contact() == "" {
		return nil, errs.PanSinContacto.Errorf("define %s o [panel.sec] user_agent en config.local.toml", config.SecUserAgentEnv)
	}
	var informes []Informe
	var errores []string
	corre := func(nombre string, f func() (Informe, error)) (Informe, error) {
		gologx.Infof("Panel: etapa %s", nombre)
		inf, err := f()
		if err != nil {
			gologx.Errorf("Panel: etapa %s: %v", nombre, err)
			errores = append(errores, fmt.Sprintf("%s: %v", nombre, err))
		}
		return inf, err
	}
	tiene := func(e string) bool { return slices.Contains(etapas, e) }

	var infPrecios, infSEC Informe
	var errPrecios, errSEC error
	var wg sync.WaitGroup
	var mu sync.Mutex
	paralelo := func(nombre string, f func() (Informe, error), inf *Informe, errp *error) {
		defer wg.Done()
		r, err := f()
		mu.Lock()
		defer mu.Unlock()
		*inf, *errp = r, err
		if err != nil {
			gologx.Errorf("Panel: etapa %s: %v", nombre, err)
			errores = append(errores, fmt.Sprintf("%s: %v", nombre, err))
		}
	}
	if tiene("precios") {
		wg.Add(1)
		go paralelo("precios", func() (Informe, error) { return Precios(ctx, cfg, y, o) }, &infPrecios, &errPrecios)
	}
	if tiene("sec") {
		wg.Add(1)
		go paralelo("sec", func() (Informe, error) { return SEC(ctx, cfg, o) }, &infSEC, &errSEC)
	}
	wg.Wait()
	if tiene("precios") && errPrecios == nil {
		informes = append(informes, infPrecios)
	}
	if tiene("sec") && errSEC == nil {
		informes = append(informes, infSEC)
	}

	errInd := error(nil)
	if tiene("indicadores") {
		switch {
		case errPrecios != nil || errSEC != nil:
			errInd = fmt.Errorf("omitida")
			errores = append(errores, "indicadores: omitida porque una etapa de la que depende falló")
		default:
			inf, err := corre("indicadores", func() (Informe, error) { return Indicadores(ctx, cfg, o) })
			if errInd = err; err == nil {
				informes = append(informes, inf)
			}
		}
	}
	if tiene("carteras") {
		if errSEC != nil {
			errores = append(errores, "carteras: omitida porque la etapa sec falló")
		} else if inf, err := corre("carteras", func() (Informe, error) { return Carteras(ctx, cfg, o) }); err == nil {
			informes = append(informes, inf)
		}
	}
	// El análisis usa los archivos de precios e indicadores; las carteras son opcionales (sin ellas la sección se omite).
	if tiene("analisis") {
		if errPrecios != nil || errInd != nil {
			errores = append(errores, "analisis: omitida porque una etapa de la que depende falló")
		} else if inf, err := corre("analisis", func() (Informe, error) { return Analisis(ctx, cfg, o) }); err == nil {
			informes = append(informes, inf)
		}
	}
	if len(errores) > 0 {
		return informes, fmt.Errorf("%s", strings.Join(errores, "; "))
	}
	return informes, nil
}

// Etapa SEC: baja los companyfacts de EDGAR de cada empresa y genera la tabla de fundamentales y los hechos de acciones.
// El contacto del solicitante va en cada pedido (la SEC lo exige) y solo se envía a sec.gov.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"context"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/loc1263/gologx"
	"topwx/internal/config"
	"topwx/internal/errs"
)

type entradaTicker struct {
	CIK    int64  `json:"cik_str"`
	Ticker string `json:"ticker"`
}

type resultadoSEC struct {
	i       int
	simbolo string
	fund    [][]string
	acc     []filaAccion
	err     error
}

// SEC corre la etapa y escribe sec_fundamentales.csv y sec_acciones.csv.
func SEC(ctx context.Context, cfg config.Config, o Opciones) (Informe, error) {
	inicio := time.Now()
	sc := cfg.Panel.Sec
	contacto := sc.Contact()
	if contacto == "" {
		return Informe{}, errs.PanSinContacto.Errorf("define %s o [panel.sec] user_agent", config.SecUserAgentEnv)
	}
	anios := sc.Years
	if o.Anios > 0 {
		anios = o.Anios
	}
	cli := nuevoClienteSEC(contacto, time.Duration(sc.TimeoutS)*time.Second, time.Duration(sc.IntervalMs)*time.Millisecond, sc.Retries, time.Duration(sc.RetryWaitMs)*time.Millisecond)

	es, err := empresas(ctx, cfg, o)
	if err != nil {
		return Informe{}, fmt.Errorf("lista de empresas: %w", err)
	}
	var tickers map[string]entradaTicker
	if err := cli.json(ctx, sc.TickersURL, &tickers); err != nil {
		return Informe{}, fmt.Errorf("tickers de la SEC: %w", err)
	}
	ciks := make(map[string]int64, len(tickers))
	for _, t := range tickers {
		ciks[strings.ToUpper(t.Ticker)] = t.CIK
	}
	corte := time.Now().UTC().AddDate(-anios, 0, 0).Format(fecha)
	formularios := map[string]bool{}
	for _, f := range sc.Forms {
		formularios[f] = true
	}

	type trabajo struct {
		simbolo string
		cik     int64
	}
	var tareas []trabajo
	var fallidos []string
	for _, e := range es {
		if cik, ok := ciks[simboloSEC(e.Simbolo)]; ok {
			tareas = append(tareas, trabajo{e.Simbolo, cik})
		} else {
			gologx.Debugf("Panel: sec: %s: sin CIK en la SEC", e.Simbolo)
			fallidos = append(fallidos, e.Simbolo+": sin CIK")
		}
	}
	gologx.Infof("Panel: sec: %d símbolos, formularios %s desde %s, %d goroutines", len(tareas), strings.Join(sc.Forms, " y "), corte, sc.Workers)

	// Los resultados se escriben a medida que llegan, pero en el orden de la lista de símbolos: la salida es idéntica entre corridas sin
	// acumular todo en memoria.
	jobs := make(chan int)
	resultados := make(chan resultadoSEC)
	var wg sync.WaitGroup
	for w := 0; w < sc.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				t := tareas[i]
				r := resultadoSEC{i: i, simbolo: t.simbolo}
				var d companyFacts
				url := strings.ReplaceAll(sc.FactsURL, "{cik}", fmt.Sprintf("%010d", t.cik))
				if r.err = cli.json(ctx, url, &d); r.err == nil {
					r.fund = tablaFundamentales(t.simbolo, strconv.FormatInt(t.cik, 10), &d, cfg.Panel, formularios, corte)
					r.acc = d.acciones(formularios, corte)
				}
				resultados <- r
			}
		}()
	}
	go func() {
		defer close(jobs)
		for i := range tareas {
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); close(resultados) }()

	rutaFund, rutaAcc := o.Ruta(cfg, FileFundamentales), o.Ruta(cfg, FileAcciones)
	cabecera := []string{"Symbol", "CIK", "PeriodEnd", "PeriodType"}
	for _, m := range cfg.Panel.Fundamentals.Metrics {
		cabecera = append(cabecera, m.Name)
	}
	nFund, nAcc, procesados := 0, 0, 0
	err = escribirCSV(rutaFund, func(wf *csv.Writer) error {
		_ = wf.Write(cabecera)
		return escribirCSV(rutaAcc, func(wa *csv.Writer) error {
			_ = wa.Write([]string{"Symbol", "Concept", "Start", "End", "Value", "Filed", "Accession"})
			pendientes := map[int]resultadoSEC{}
			proximo := 0
			for r := range resultados {
				pendientes[r.i] = r
				for {
					p, ok := pendientes[proximo]
					if !ok {
						break
					}
					delete(pendientes, proximo)
					proximo++
					if p.err != nil {
						m := fmt.Sprintf("%s: %v", p.simbolo, p.err)
						gologx.Debugf("Panel: sec: %s", m)
						fallidos = append(fallidos, m)
						continue
					}
					procesados++
					for _, fila := range p.fund {
						if err := wf.Write(fila); err != nil {
							return err
						}
					}
					for _, a := range p.acc {
						if err := wa.Write([]string{p.simbolo, a.Concepto, a.Inicio, a.Fin, a.Valor, a.Presentado, a.Accession}); err != nil {
							return err
						}
					}
					nFund += len(p.fund)
					nAcc += len(p.acc)
					gologx.Debugf("Panel: sec: %s: %d períodos, %d hechos de acciones", p.simbolo, len(p.fund), len(p.acc))
				}
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			// Con demasiados símbolos fallidos no se reemplaza el resultado anterior por uno incompleto.
			if len(fallidos) > cfg.Panel.MaxFailed {
				return errs.PanPocos.Errorf("sec: %d símbolos fallidos (máximo %d), p. ej. %s", len(fallidos), cfg.Panel.MaxFailed, fallidos[0])
			}
			return nil
		})
	})
	// Si la escritura terminó antes de tiempo hay que vaciar el canal para que las goroutines no queden bloqueadas.
	for range resultados {
	}
	if err != nil {
		return Informe{}, err
	}
	if len(fallidos) > 0 {
		gologx.Warnf(errs.PanSinDatos.Msg("sec: %d símbolos sin datos: %v"), len(fallidos), fallidos)
	}
	gologx.Infof("Panel: sec: %s períodos en %s, %s hechos de acciones en %s, %d fallidos", miles(nFund), rutaFund, miles(nAcc), rutaAcc, len(fallidos))
	return Informe{
		Etapa: "sec", Procesados: procesados, Fallidos: fallidos, Duracion: time.Since(inicio),
		Detalle: []string{
			fmt.Sprintf("%s períodos → %s", miles(nFund), rutaFund),
			fmt.Sprintf("%s hechos de acciones → %s", miles(nAcc), rutaAcc),
		},
	}, nil
}

// Etapa carteras: baja los 13F-HR de gestores conocidos (SEC EDGAR) y guarda sus posiciones por trimestre. Es una foto trimestral con
// hasta 45 días de retraso: sin posiciones cortas, efectivo ni bonos. Usa el mismo contacto y ritmo que la etapa SEC (el límite es por IP).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"context"
	"encoding/csv"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/loc1263/gologx"
	"topwx/internal/config"
	"topwx/internal/errs"
)

// envio es la respuesta de submissions de la SEC: columnas paralelas con las presentaciones recientes.
type envio struct {
	Filings struct {
		Recent struct {
			Accession  []string `json:"accessionNumber"`
			Presentado []string `json:"filingDate"`
			Periodo    []string `json:"reportDate"`
			Form       []string `json:"form"`
		} `json:"recent"`
	} `json:"filings"`
}

type presentacion struct{ periodo, presentado, accession string }

// ultimasPresentaciones son los últimos n trimestres con un 13F-HR original; si hay varios del mismo trimestre, el más reciente.
func ultimasPresentaciones(e *envio, n int) []presentacion {
	r := e.Filings.Recent
	por := map[string]presentacion{}
	for i := range r.Form {
		if r.Form[i] != "13F-HR" || i >= len(r.Periodo) || i >= len(r.Presentado) || i >= len(r.Accession) {
			continue
		}
		nueva := presentacion{r.Periodo[i], r.Presentado[i], r.Accession[i]}
		if a, ok := por[nueva.periodo]; !ok || a.presentado < nueva.presentado {
			por[nueva.periodo] = nueva
		}
	}
	out := make([]presentacion, 0, len(por))
	for _, p := range por {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].periodo > out[j].periodo })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// unidadesValor da el multiplicador del valor y si hubo corrección. Hasta el 3 de enero de 2023 el valor se informaba en miles de
// dólares; desde entonces, en dólares. Aun así hay gestores que siguen usando miles: se detecta por el precio mediano implícito
// (valor / acciones), que en dólares ronda las decenas o cientos y en miles queda por debajo de 1.
func unidadesValor(periodo string, posiciones []posicion13F, precioMinimo float64) (uint64, bool) {
	base := uint64(1)
	if periodo < "2023-01-01" {
		base = 1000
	}
	var precios []float64
	for _, p := range posiciones {
		if p.Tipo == "SH" && p.Acciones > 0 && p.PutCall == "" {
			precios = append(precios, float64(p.Valor*base)/float64(p.Acciones))
		}
	}
	sort.Float64s(precios)
	if len(precios) > 0 && precios[len(precios)/2] < precioMinimo {
		return base * 1000, true
	}
	return base, false
}

// agregar suma las posiciones repetidas de un mismo título (CUSIP y opción): un gestor reparte sus posiciones entre sub-gestores y
// cuentas.
func agregar(posiciones []posicion13F) []posicion13F {
	type clave struct{ cusip, putCall string }
	idx := map[clave]int{}
	var out []posicion13F
	for _, p := range posiciones {
		k := clave{p.CUSIP, p.PutCall}
		if i, ok := idx[k]; ok {
			out[i].Valor += p.Valor
			out[i].Acciones += p.Acciones
			continue
		}
		idx[k] = len(out)
		out = append(out, p)
	}
	return out
}

// fila13F es una posición agregada de un gestor en un trimestre.
type fila13F struct {
	gestor                         string
	cik                            int64
	periodo, presentado, accession string
	emisor, clase, cusip           string
	valor, acciones                uint64
	tipo, putCall                  string
}

type indiceDir struct {
	Directory struct {
		Item []struct {
			Name string `json:"name"`
		} `json:"item"`
	} `json:"directory"`
}

func leerPresentacion(ctx context.Context, cli *clienteSEC, pc config.PanelPortfolio, g config.Manager, accession string) ([]posicion13F, error) {
	cik := strconv.FormatInt(g.CIK, 10)
	var idx indiceDir
	if err := cli.json(ctx, strings.NewReplacer("{cik}", cik, "{accession}", accession).Replace(pc.IndexURL), &idx); err != nil {
		return nil, err
	}
	// La tabla de posiciones es el XML que no es el documento principal.
	for _, a := range idx.Directory.Item {
		if !strings.HasSuffix(a.Name, ".xml") || a.Name == "primary_doc.xml" {
			continue
		}
		url := strings.NewReplacer("{cik}", cik, "{accession}", accession, "{archivo}", a.Name).Replace(pc.FileURL)
		texto, err := cli.texto(ctx, url)
		if err != nil {
			return nil, err
		}
		if ps := leerTabla13F(texto); len(ps) > 0 {
			return ps, nil
		}
	}
	return nil, fmt.Errorf("no se encontró la tabla de posiciones")
}

func descargarGestor(ctx context.Context, cli *clienteSEC, pc config.PanelPortfolio, g config.Manager) ([]fila13F, int, error) {
	var e envio
	if err := cli.json(ctx, strings.ReplaceAll(pc.SubmissionsURL, "{cik}", fmt.Sprintf("%010d", g.CIK)), &e); err != nil {
		return nil, 0, err
	}
	pres := ultimasPresentaciones(&e, pc.Quarters)
	if len(pres) == 0 {
		return nil, 0, fmt.Errorf("sin 13F-HR en las presentaciones recientes")
	}
	var filas []fila13F
	enMiles := 0
	for _, pr := range pres {
		posiciones, err := leerPresentacion(ctx, cli, pc, g, strings.ReplaceAll(pr.accession, "-", ""))
		if err != nil {
			m := fmt.Sprintf("%s %s: %v", g.Name, pr.periodo, err)
			gologx.Warnf(errs.PanCartera.Msg("%s"), m)
			continue
		}
		k, corregido := unidadesValor(pr.periodo, posiciones, pc.MinMedianPrice)
		if corregido && pr.periodo >= "2023-01-01" {
			enMiles++
		}
		for _, p := range agregar(posiciones) {
			filas = append(filas, fila13F{g.Name, g.CIK, pr.periodo, pr.presentado, pr.accession, p.Emisor, p.Clase, p.CUSIP, p.Valor * k, p.Acciones, p.Tipo, p.PutCall})
		}
	}
	if len(filas) == 0 {
		return nil, enMiles, fmt.Errorf("ningún 13F-HR se pudo leer")
	}
	return filas, enMiles, nil
}

// Carteras corre la etapa y escribe carteras.csv: una fila por gestor, trimestre y título.
func Carteras(ctx context.Context, cfg config.Config, o Opciones) (Informe, error) {
	inicio := time.Now()
	sc, pc := cfg.Panel.Sec, cfg.Panel.Portfolios
	contacto := sc.Contact()
	if contacto == "" {
		return Informe{}, errs.PanSinContacto.Errorf("define %s o [panel.sec] user_agent", config.SecUserAgentEnv)
	}
	cli := nuevoClienteSEC(contacto, time.Duration(sc.TimeoutS)*time.Second, time.Duration(sc.IntervalMs)*time.Millisecond, sc.Retries, time.Duration(sc.RetryWaitMs)*time.Millisecond)
	gestores := pc.Managers
	if o.Limite > 0 && len(gestores) > o.Limite {
		gestores = gestores[:o.Limite]
	}
	gologx.Infof("Panel: carteras: %d gestores, %d trimestres cada uno, %d goroutines", len(gestores), pc.Quarters, pc.Workers)

	type resultado struct {
		filas   []fila13F
		enMiles int
		err     error
	}
	res := make([]resultado, len(gestores))
	var wg sync.WaitGroup
	jobs := make(chan int)
	for w := 0; w < pc.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				res[i].filas, res[i].enMiles, res[i].err = descargarGestor(ctx, cli, pc, gestores[i])
			}
		}()
	}
	for i := range gestores {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return Informe{}, err
	}

	var fallidos []string
	var enMiles [][]string
	type ultimo struct{ nombre, periodo string }
	var ultimos []ultimo
	nFilas := 0
	ruta := o.Ruta(cfg, FileCarteras)
	err := escribirCSV(ruta, func(w *csv.Writer) error {
		_ = w.Write([]string{"Manager", "CIK", "Period", "Filed", "Accession", "Issuer", "Class", "CUSIP", "Value", "Shares", "ShareType", "PutCall"})
		for i, g := range gestores {
			r := res[i]
			if r.err != nil {
				m := fmt.Sprintf("%s: %v", g.Name, r.err)
				gologx.Warnf(errs.PanCartera.Msg("%s"), m)
				fallidos = append(fallidos, m)
				continue
			}
			if r.enMiles > 0 {
				enMiles = append(enMiles, []string{g.Name, strconv.Itoa(r.enMiles)})
			}
			filas := r.filas
			sort.SliceStable(filas, func(a, b int) bool {
				if filas[a].periodo != filas[b].periodo {
					return filas[a].periodo < filas[b].periodo
				}
				return filas[a].valor > filas[b].valor
			})
			ultimos = append(ultimos, ultimo{g.Name, filas[len(filas)-1].periodo})
			for _, f := range filas {
				if err := w.Write([]string{f.gestor, strconv.FormatInt(f.cik, 10), f.periodo, f.presentado, f.accession, f.emisor, f.clase, f.cusip,
					strconv.FormatUint(f.valor, 10), strconv.FormatUint(f.acciones, 10), f.tipo, f.putCall}); err != nil {
					return err
				}
			}
			nFilas += len(filas)
		}
		return nil
	})
	if err != nil {
		return Informe{}, err
	}
	// Un gestor cuyo último 13F es anterior al del resto (dejó de presentar o se atrasó) se avisa.
	reciente := ""
	for _, u := range ultimos {
		if u.periodo > reciente {
			reciente = u.periodo
		}
	}
	gologx.WarnTable([]string{"Gestor", "Trimestres corregidos"}, enMiles,
		errs.PanDato.Msg("%d gestores informaron valores en miles de dólares (corregidos)"), len(enMiles))
	var atrasados [][]string
	for _, u := range ultimos {
		if u.periodo < reciente {
			atrasados = append(atrasados, []string{u.nombre, u.periodo, reciente})
		}
	}
	gologx.WarnTable([]string{"Gestor", "Último 13F", "El resto llega al"}, atrasados,
		errs.PanDato.Msg("%d gestores con el último 13F anterior al del resto"), len(atrasados))
	gologx.Infof("Panel: carteras: %s posiciones de %d gestores en %s, %d fallidos", miles(nFilas), len(ultimos), ruta, len(fallidos))
	return Informe{
		Etapa: "carteras", Procesados: len(gestores) - len(fallidos), Fallidos: fallidos, Duracion: time.Since(inicio),
		Detalle: []string{fmt.Sprintf("%s posiciones de %d gestores → %s", miles(nFilas), len(ultimos), ruta)},
	}, nil
}

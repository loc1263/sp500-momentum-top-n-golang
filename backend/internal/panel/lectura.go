// Lectura de los archivos intermedios que usan los indicadores: fundamentales, precios, splits y hechos de acciones.
// Un dato ausente se representa con NaN (no se rellena ni se interpola).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"time"

	"topwx/internal/config"
)

// requeridas son las columnas de sec_fundamentales.csv que necesitan los indicadores.
var requeridas = []string{
	"Revenue", "GrossProfit", "OperatingIncome", "NetIncome", "DepreciationAmortization", "OperatingCashFlow", "CapEx",
	"DividendsPaid", "ShareRepurchases", "InterestExpense", "IncomeTax", "PretaxIncome", "TotalAssets", "CurrentAssets",
	"CurrentLiabilities", "TotalLiabilities", "LongTermDebt", "Cash", "StockholdersEquity",
}

var nan = math.NaN()

func esNaN(x float64) bool { return math.IsNaN(x) }

func parseFecha(s string) (time.Time, error) { return time.Parse(fecha, s) }

// filaF es una fila de fundamentales: la fecha de cierre, el tipo de período y el valor de cada columna (NaN si falta).
type filaF struct {
	fin  time.Time
	tipo string
	v    []float64
}

type grupoF struct {
	simbolo string
	filas   []filaF
}

func leerFundamentales(ruta string) (map[string]int, []grupoF, error) {
	r, c, err := leerCSV(ruta, "sec")
	if err != nil {
		return nil, nil, err
	}
	defer c.Close()
	cab, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", ruta, err)
	}
	col := make(map[string]int, len(cab))
	for i, h := range cab {
		col[h] = i
	}
	for _, n := range requeridas {
		if _, ok := col[n]; !ok {
			return nil, nil, fmt.Errorf("falta la columna %s en %s", n, ruta)
		}
	}
	var grupos []grupoF
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", ruta, err)
		}
		fin, err := parseFecha(rec[2])
		if err != nil {
			return nil, nil, fmt.Errorf("fecha inválida %q en %s: %w", rec[2], ruta, err)
		}
		f := filaF{fin: fin, tipo: rec[3], v: make([]float64, len(rec))}
		for i := range rec {
			f.v[i] = nan
			if i >= 4 {
				if x, err := strconv.ParseFloat(rec[i], 64); err == nil {
					f.v[i] = x
				}
			}
		}
		if n := len(grupos); n > 0 && grupos[n-1].simbolo == rec[0] {
			grupos[n-1].filas = append(grupos[n-1].filas, f)
		} else {
			grupos = append(grupos, grupoF{rec[0], []filaF{f}})
		}
	}
	return col, grupos, nil
}

// preciosSimbolo es la serie de un símbolo: fechas ascendentes, Close sin ajustar por dividendos y AdjClose.
type preciosSimbolo struct {
	fechas []time.Time
	close  []float64
	adj    []float64
}

func leerPrecios(ruta string) (map[string]*preciosSimbolo, error) {
	r, c, err := leerCSV(ruta, "precios")
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if _, err := r.Read(); err != nil {
		return nil, fmt.Errorf("%s: %w", ruta, err)
	}
	mapa := map[string]*preciosSimbolo{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ruta, err)
		}
		cl, err1 := strconv.ParseFloat(rec[2], 64)
		aj, err2 := strconv.ParseFloat(rec[3], 64)
		if err1 != nil || err2 != nil {
			continue
		}
		d, err := parseFecha(rec[1])
		if err != nil {
			return nil, fmt.Errorf("fecha inválida %q en %s: %w", rec[1], ruta, err)
		}
		s := mapa[rec[0]]
		if s == nil {
			s = &preciosSimbolo{}
			mapa[rec[0]] = s
		}
		s.fechas = append(s.fechas, d)
		s.close = append(s.close, cl)
		s.adj = append(s.adj, aj)
	}
	return mapa, nil
}

type split struct {
	fecha time.Time
	ratio float64
}

func leerSplits(ruta string) (map[string][]split, error) {
	r, c, err := leerCSV(ruta, "precios")
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if _, err := r.Read(); err != nil {
		return nil, fmt.Errorf("%s: %w", ruta, err)
	}
	mapa := map[string][]split{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ruta, err)
		}
		ratio, err := strconv.ParseFloat(rec[2], 64)
		if err != nil {
			continue
		}
		d, err := parseFecha(rec[1])
		if err != nil {
			return nil, fmt.Errorf("fecha inválida %q en %s: %w", rec[1], ruta, err)
		}
		mapa[rec[0]] = append(mapa[rec[0]], split{d, ratio})
	}
	return mapa, nil
}

// portada es una cifra de acciones en circulación de la portada de un informe (dei).
type portada struct {
	fin, presentado time.Time
	accession       string
	valor           float64
}

type valorFecha struct {
	fin   time.Time
	valor float64
}

type clavePresentacion struct{ simbolo, accession string }

// acciones reúne las tres fuentes del total de acciones: la portada del informe, el balance (por presentación) y el promedio diluido
// del último trimestre (estado de resultados).
type acciones struct {
	portadas map[string][]portada
	balances map[clavePresentacion][]valorFecha
	diluidas map[string]portada
}

// leerAcciones lee sec_acciones.csv; trimestre es el rango de días de un trimestre fiscal (el primero de [panel.indicators] positions).
func leerAcciones(ruta string, trimestre config.FundPeriod) (acciones, error) {
	a := acciones{map[string][]portada{}, map[clavePresentacion][]valorFecha{}, map[string]portada{}}
	r, c, err := leerCSV(ruta, "sec")
	if err != nil {
		return a, err
	}
	defer c.Close()
	if _, err := r.Read(); err != nil {
		return a, fmt.Errorf("%s: %w", ruta, err)
	}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return a, fmt.Errorf("%s: %w", ruta, err)
		}
		simbolo, concepto, inicio, fin, valor, presentado, accession := rec[0], rec[1], rec[2], rec[3], rec[4], rec[5], rec[6]
		v, err := strconv.ParseFloat(valor, 64)
		if err != nil {
			continue
		}
		finT, err := parseFecha(fin)
		if err != nil {
			continue
		}
		switch concepto {
		case conceptoDiluida:
			inicioT, err := parseFecha(inicio)
			if err != nil {
				continue
			}
			dias := int(finT.Sub(inicioT).Hours() / 24)
			if dias < trimestre.MinDays || dias > trimestre.MaxDays {
				continue
			}
			pres, err := parseFecha(presentado)
			if err != nil {
				return a, fmt.Errorf("fecha inválida %q en %s: %w", presentado, ruta, err)
			}
			nueva := portada{finT, pres, accession, v}
			if ant, ok := a.diluidas[simbolo]; !ok || menorPortada(ant, nueva) {
				a.diluidas[simbolo] = nueva
			}
		case conceptoPortada:
			pres, err := parseFecha(presentado)
			if err != nil {
				return a, fmt.Errorf("fecha inválida %q en %s: %w", presentado, ruta, err)
			}
			a.portadas[simbolo] = append(a.portadas[simbolo], portada{finT, pres, accession, v})
		case conceptoBalance:
			if inicio != "" {
				continue
			}
			k := clavePresentacion{simbolo, accession}
			a.balances[k] = append(a.balances[k], valorFecha{finT, v})
		}
	}
	return a, nil
}

// menorPortada compara (fin, presentado, accession) de forma lexicográfica.
func menorPortada(a, b portada) bool {
	if !a.fin.Equal(b.fin) {
		return a.fin.Before(b.fin)
	}
	if !a.presentado.Equal(b.presentado) {
		return a.presentado.Before(b.presentado)
	}
	return a.accession < b.accession
}

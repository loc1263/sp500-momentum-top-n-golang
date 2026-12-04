// Empresas del S&P 500: símbolo, nombre y clasificación sectorial (GICS), y su normalización de símbolos.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"topwx/internal/config"
)

// reSimbolo acota los símbolos que se aceptan: el símbolo da nombre a archivos de salida, así que no puede traer separadores de ruta.
var reSimbolo = regexp.MustCompile(`^[A-Z0-9][A-Z0-9.\-]{0,11}$`)

// SimboloValido indica si s es un símbolo bursátil aceptable (BRK.B, BF-B).
func SimboloValido(s string) bool { return reSimbolo.MatchString(s) }

type Empresa struct {
	Simbolo, Nombre, Sector, Subindustria string
}

// simboloYahoo y simboloSEC aplican la regla de cada fuente al símbolo del índice (BRK.B): Yahoo y la SEC escriben BRK-B.
func simboloYahoo(s string) string { return strings.ReplaceAll(s, ".", "-") }
func simboloSEC(s string) string   { return strings.ReplaceAll(s, ".", "-") }

// leerEmpresas lee el CSV de constituyentes por nombre de columna, aunque haya otras columnas con comas.
func leerEmpresas(texto string) ([]Empresa, error) {
	r := csv.NewReader(strings.NewReader(texto))
	r.FieldsPerRecord = -1
	filas, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(filas) == 0 {
		return nil, fmt.Errorf("CSV de empresas vacío")
	}
	col := map[string]int{}
	for i, h := range filas[0] {
		col[h] = i
	}
	for _, n := range []string{"Symbol", "Security", "GICS Sector", "GICS Sub-Industry"} {
		if _, ok := col[n]; !ok {
			return nil, fmt.Errorf("falta la columna %q en el CSV de empresas", n)
		}
	}
	campo := func(f []string, n string) string {
		if i := col[n]; i < len(f) {
			return f[i]
		}
		return ""
	}
	var out []Empresa
	for _, f := range filas[1:] {
		e := Empresa{campo(f, "Symbol"), campo(f, "Security"), campo(f, "GICS Sector"), campo(f, "GICS Sub-Industry")}
		if !SimboloValido(e.Simbolo) {
			return nil, fmt.Errorf("símbolo no válido en el CSV de empresas: %q", e.Simbolo)
		}
		out = append(out, e)
	}
	return out, nil
}

// empresas son las empresas a procesar: las pedidas por línea de comandos (en ese orden) o, si no, todo el S&P 500; con Limite se
// recorta. Un símbolo pedido que no está en el índice se conserva sin clasificación.
func empresas(ctx context.Context, cfg config.Config, o Opciones) ([]Empresa, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.Panel.ConstituentsURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d en %s", resp.StatusCode, cfg.Panel.ConstituentsURL)
	}
	cuerpo, err := leerAcotado(resp.Body, maxCuerpo)
	if err != nil {
		return nil, err
	}
	todas, err := leerEmpresas(string(cuerpo))
	if err != nil {
		return nil, err
	}
	if err := config.CheckIndexSize(len(todas), "El CSV de empresas"); err != nil {
		return nil, err
	}
	if previas, err := empresasGuardadas(o.Ruta(cfg, FileEmpresas)); err == nil {
		if err := config.CheckIndexChange(simbolos(previas), simbolos(todas), "El CSV de empresas"); err != nil {
			return nil, err
		}
	}
	return elegir(todas, o), nil
}

// empresasGuardadas lee la lista que dejó la corrida anterior; error si no existe o no se puede leer.
func empresasGuardadas(ruta string) ([]Empresa, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil || len(filas) == 0 {
		return nil, err
	}
	var out []Empresa
	for _, fila := range filas[1:] {
		if len(fila) > 0 {
			out = append(out, Empresa{Simbolo: fila[0]})
		}
	}
	return out, nil
}

func elegir(todas []Empresa, o Opciones) []Empresa {
	elegidas := todas
	if len(o.Simbolos) > 0 {
		elegidas = nil
		for _, s := range o.Simbolos {
			e := Empresa{Simbolo: s}
			for _, t := range todas {
				if t.Simbolo == s {
					e = t
					break
				}
			}
			elegidas = append(elegidas, e)
		}
	}
	if o.Limite > 0 && len(elegidas) > o.Limite {
		elegidas = elegidas[:o.Limite]
	}
	return elegidas
}

func simbolos(es []Empresa) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Simbolo
	}
	return out
}

func guardarEmpresas(ruta string, es []Empresa) error {
	return escribirCSV(ruta, func(w *csv.Writer) error {
		if err := w.Write([]string{"Symbol", "Name", "Sector", "SubIndustry"}); err != nil {
			return err
		}
		for _, e := range es {
			if err := w.Write([]string{e.Simbolo, e.Nombre, e.Sector, e.Subindustria}); err != nil {
				return err
			}
		}
		return nil
	})
}

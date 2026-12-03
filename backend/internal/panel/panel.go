// Panel SP500: piezas comunes de las etapas de datos (precios, SEC, indicadores y carteras 13F): opciones de la corrida, rutas de los
// archivos intermedios, informe de cada etapa y escritura atómica de CSV.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"topwx/internal/config"
)

// Archivos intermedios de cada etapa, dentro de [panel] output_dir.
const (
	FileEmpresas      = "sp500_empresas.csv"
	FilePrecios       = "sp500_precios.csv"
	FileSplits        = "sp500_splits.csv"
	FileReferencias   = "referencias.csv"
	FileFundamentales = "sec_fundamentales.csv"
	FileAcciones      = "sec_acciones.csv"
	FileIndicadores   = "sp500_indicadores.csv"
	FileValoracion    = "sp500_valoracion.csv"
	FileCarteras      = "carteras.csv"
)

// Opciones sobrescriben la configuración en todas las etapas. Con Simbolos o Limite la corrida es parcial: sus archivos llevan el
// sufijo _parcial y los completos no se tocan (solo para pruebas).
type Opciones struct {
	Simbolos []string
	Limite   int
	Anios    int
}

func (o Opciones) Parcial() bool { return len(o.Simbolos) > 0 || o.Limite > 0 }

// Ruta es la ruta de un archivo intermedio; en modo parcial lleva _parcial antes de la extensión.
func (o Opciones) Ruta(cfg config.Config, nombre string) string {
	if o.Parcial() {
		ext := filepath.Ext(nombre)
		nombre = strings.TrimSuffix(nombre, ext) + "_parcial" + ext
	}
	return filepath.Join(cfg.Panel.OutputDir, nombre)
}

// Informe resume una etapa para el resumen final de la corrida.
type Informe struct {
	Etapa      string
	Procesados int
	Fallidos   []string
	Detalle    []string
	Avisos     []string
	Duracion   time.Duration
}

// fecha es el formato de todas las fechas de los archivos.
const fecha = time.DateOnly

// escribirCSV escribe en un archivo parcial y lo renombra al terminar: una corrida interrumpida no deja datos truncados ni mezclados
// con los de la anterior.
func escribirCSV(ruta string, f func(w *csv.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	tmp := ruta + ".part"
	archivo, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("no se pudo crear %s: %w", tmp, err)
	}
	w := csv.NewWriter(archivo)
	err = f(w)
	if err == nil {
		w.Flush()
		err = w.Error()
	}
	if cerr := archivo.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("no se pudo escribir %s: %w", ruta, err)
	}
	return os.Rename(tmp, ruta)
}

// nombre es el nombre de un archivo o carpeta de salida; en modo parcial lleva _parcial al final.
func (o Opciones) nombre(base string) string {
	if o.Parcial() {
		return base + "_parcial"
	}
	return base
}

func newCSVReader(r io.Reader) *csv.Reader {
	c := csv.NewReader(r)
	c.FieldsPerRecord = -1
	return c
}

func removerDir(dir string) error { return os.RemoveAll(dir) }

// leerCSV abre un archivo intermedio; si no existe avisa qué etapa lo genera.
func leerCSV(ruta, etapa string) (*csv.Reader, io.Closer, error) {
	archivo, err := os.Open(ruta)
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo leer %s (corre antes la etapa %s): %w", ruta, etapa, err)
	}
	r := csv.NewReader(archivo)
	r.FieldsPerRecord = -1
	r.ReuseRecord = true
	return r, archivo, nil
}

// miles formatea un entero con separador de miles.
func miles(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

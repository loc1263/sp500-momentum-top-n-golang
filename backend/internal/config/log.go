// Opciones de gologx a partir de [output]: archivos de log, días que se conservan, patrón de códigos y catálogo de errores.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04
package config

import (
	"github.com/loc1263/gologx"

	"topwx/internal/errs"
)

const codePattern = `TOP-[A-Z]{3}-\d{3}`

// LogOptions arma las opciones de gologx. Con debug en false solo se abre el log de consola (lo usa el pipeline, que no escribe debug).
func (o Output) LogOptions(debug bool) gologx.Options {
	catalog := make(map[string]gologx.Entry, len(errs.Catalog))
	for id, c := range errs.Catalog {
		catalog[id] = gologx.Entry{Title: c.Title, Action: c.Action}
	}
	opts := gologx.Options{
		Dir:         o.LogDir,
		ConsoleFile: o.ConsoleLog,
		KeepDays:    o.LogDays,
		Code:        codePattern,
		Catalog:     catalog,
		EnvPrefix:   "TOPWX",
	}
	if debug {
		opts.DebugFile = o.LogFile
	}
	return opts
}

// Copia en disco de lo que sale por consola, sin colores y con el mismo formato, y manejo de las líneas en blanco entre bloques.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04
package logx

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/pterm/pterm"
)

var (
	cmu         sync.Mutex
	consoleFile *os.File
	// tail son los dos últimos caracteres escritos; parte en blanco para no dejar una línea vacía al inicio.
	tail    = "\n\n"
	pending bool
)

// SetupConsole abre el log de consola en modo append, descarta las corridas con más de keepDays días (0 = no poda) y escribe
// el encabezado de la corrida. Cada corrida lleva fecha en su primera línea; de ahí sale la poda.
func SetupConsole(name, dir string, keepDays int) error {
	cmu.Lock()
	defer cmu.Unlock()
	if consoleFile != nil {
		consoleFile.Close()
		consoleFile = nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, name)
	if keepDays > 0 {
		if err := pruneOld(path, time.Now().AddDate(0, 0, -keepDays)); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	consoleFile = f
	fmt.Fprintf(f, "%s [INFO] Comando: topwx %s\n", stamp(time.Now()), strings.Join(os.Args[1:], " "))
	return nil
}

// StartBlock pide una línea en blanco antes de lo próximo que se escriba, salvo que ya haya una.
func StartBlock() {
	cmu.Lock()
	defer cmu.Unlock()
	if !strings.HasSuffix(tail, "\n\n") {
		pending = true
	}
}

// EndBlock pide una línea en blanco después del bloque. Se escribe recién con la salida siguiente, así la corrida no termina en blanco.
func EndBlock() {
	cmu.Lock()
	defer cmu.Unlock()
	pending = true
}

type tee struct{ w io.Writer }

func (t tee) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	cmu.Lock()
	out := string(p)
	if pending {
		pending = false
		if !strings.HasPrefix(out, "\n") && !strings.HasSuffix(tail, "\n\n") {
			out = "\n" + out
		}
	}
	if all := tail + out; len(all) >= 2 {
		tail = all[len(all)-2:]
	}
	if consoleFile != nil {
		consoleFile.WriteString(pterm.RemoveColorFromString(out))
	}
	cmu.Unlock()
	if _, err := io.WriteString(t.w, out); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Tee devuelve un escritor que envía lo mismo a w y al log de consola.
func Tee(w io.Writer) io.Writer { return tee{w} }

// Eprintln escribe una línea en stderr y en el log de consola.
func Eprintln(a ...any) { fmt.Fprintln(Tee(os.Stderr), a...) }

func closeConsole() {
	cmu.Lock()
	defer cmu.Unlock()
	if consoleFile != nil {
		consoleFile.Close()
		consoleFile = nil
	}
}

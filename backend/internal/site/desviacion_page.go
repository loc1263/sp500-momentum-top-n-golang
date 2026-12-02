// Página «Desviación estándar»: copia a public/desviacion los JSON que dejó topwx desviacion (uno por universo, más una serie por
// instrumento) y arma la lista de universos disponibles; la tabla y los gráficos los pinta desviacion.js al abrir la página.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

package site

import (
	"io/fs"
	"os"
	"path/filepath"

	"topwx/internal/desviacion"
)

const desviacionDir = "desviacion"

// desviacionUniverso es una opción del selector de universo de la página.
type desviacionUniverso struct {
	ID, Label string
	Selected  bool
}

type desviacionPage struct {
	Universos []desviacionUniverso
}

func (b *builder) desviacion(dir string) error {
	if err := os.RemoveAll(filepath.Join(b.public, desviacionDir)); err != nil {
		return err
	}
	var page desviacionPage
	for _, u := range desviacion.Universos {
		src := filepath.Join(dir, u.ID)
		if _, err := os.Stat(filepath.Join(src, "index.json")); err != nil {
			continue
		}
		if err := copyTree(src, filepath.Join(b.public, desviacionDir, u.ID)); err != nil {
			return err
		}
		page.Universos = append(page.Universos, desviacionUniverso{ID: u.ID, Label: u.Label, Selected: len(page.Universos) == 0})
	}
	if len(page.Universos) == 0 {
		return b.missing("desviacion.html", "desviacion", "Sin canal de desviación estándar. Ejecute topwx desviacion (o el pipeline) en backend/ y vuelva a generar el sitio.")
	}
	return b.write("desviacion.html", "desviacion", "desviacion", page)
}

// copyTree copia los archivos de src a dst conservando la estructura de carpetas.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
}

// Pruebas del catálogo de códigos: formato de los IDs, textos completos y mensajes con su código.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package errs

import (
	"regexp"
	"strings"
	"testing"
)

func TestCatalogEntriesAreWellFormed(t *testing.T) {
	idPattern := regexp.MustCompile(`^TOP-[A-Z]{3}-\d{3}$`)
	if len(Catalog) == 0 {
		t.Fatal("el catálogo está vacío")
	}
	for id, c := range Catalog {
		if id != c.ID || !idPattern.MatchString(id) {
			t.Errorf("ID mal formado: %q (código %q)", id, c.ID)
		}
		if c.Title == "" || c.Action == "" {
			t.Errorf("%s necesita título y acción", id)
		}
		if c.Level != "warning" && c.Level != "error" {
			t.Errorf("%s: nivel %q no válido", id, c.Level)
		}
	}
}

func TestMsgAndErrorfPrefixTheCode(t *testing.T) {
	if got := CfgMissing.Msg("falta %s"); got != "TOP-CFG-001: falta %s" {
		t.Errorf("Msg: %q", got)
	}
	err := CfgMissing.Errorf("no existe %s", "config.toml")
	if err == nil || err.Error() != "TOP-CFG-001: no existe config.toml" {
		t.Errorf("Errorf: %v", err)
	}
}

func TestCodeRejectsDuplicatedIDs(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(r.(string), "repetido") {
			t.Errorf("debía entrar en pánico por ID repetido: %v", r)
		}
	}()
	code(CfgMissing.ID, "warning", "otro título", "otra acción")
}

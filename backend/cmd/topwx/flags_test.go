// Pruebas de las opciones de línea de comandos y de la lista de comandos de topwx.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestFlagsParseConfigAndPassed(t *testing.T) {
	f := newFlags("prueba", "descripción")
	f.SetOutput(io.Discard)
	stop, err := f.parse([]string{"--config", "otro.toml"})
	if stop || err != nil {
		t.Fatalf("parse: stop=%v err=%v", stop, err)
	}
	if f.config != "otro.toml" || !f.passed("config") || f.passed("limite") {
		t.Errorf("config=%q passed(config)=%v", f.config, f.passed("config"))
	}
}

func TestFlagsParseStopsOnHelpAndErrorsOnUnknownOptions(t *testing.T) {
	devnull, _ := os.Open(os.DevNull)
	defer devnull.Close()
	orig := os.Stderr
	os.Stderr = devnull
	defer func() { os.Stderr = orig }()

	f := newFlags("prueba", "descripción")
	f.SetOutput(io.Discard)
	if stop, err := f.parse([]string{"-h"}); !stop || err != nil {
		t.Errorf("--help: stop=%v err=%v", stop, err)
	}
	f = newFlags("prueba", "descripción")
	f.SetOutput(io.Discard)
	if stop, err := f.parse([]string{"--no-existe"}); !stop || err == nil {
		t.Errorf("opción desconocida: stop=%v err=%v", stop, err)
	}
}

func TestUsageListsEveryCommandAndThePipeline(t *testing.T) {
	got := strings.Split(usage(), "|")
	if len(got) != len(commands)+1 || got[len(got)-1] != pipelineName {
		t.Fatalf("usage: %v", got)
	}
	seen := map[string]bool{}
	for _, c := range commands {
		if seen[c.name] || c.run == nil {
			t.Errorf("comando repetido o sin función: %q", c.name)
		}
		seen[c.name] = true
	}
}

func TestWithoutContextForwardsArgsAndError(t *testing.T) {
	boom := errors.New("boom")
	var got []string
	run := withoutContext(func(args []string) error { got = args; return boom })
	if err := run(context.Background(), []string{"a", "b"}); err != boom || len(got) != 2 {
		t.Errorf("err=%v args=%v", err, got)
	}
}

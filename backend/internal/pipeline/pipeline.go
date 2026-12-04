// Package pipeline corre el proceso completo: tests (opcional) -> Top actual de
// cada universo -> ranking de ETFs -> modelo por score -> evaluador de empresas -> visor -> canal de desviación -> JSON del sitio -> sitio estático -> limpieza de lo viejo.
//
//	topwx pipeline                  # todo, con caché y descarga incremental de precios
//	topwx pipeline --no-cache       # descarga todo de nuevo
//	topwx pipeline --tests          # corre primero los tests
//	topwx pipeline --skip-actual    # omite el Top actual
//	topwx pipeline --skip-visor     # omite el visor de acciones grandes y ETFs
//	topwx pipeline --skip-desviacion # omite el canal de desviación estándar
//	topwx pipeline --skip-sector     # omite la página Sectores
//	topwx pipeline --skip-panel      # omite el Panel SP500 (precios, SEC, indicadores, carteras 13F y análisis)
//
// Cada paso es un comando (`topwx <comando>`) que se ejecuta en su propio proceso; si uno falla, el pipeline se corta.
// Plazo y universos del Top actual salen de config.toml ([actual] months, [universe] sweep_min_cap_billions).
//
// Fecha: 2026-11-19
package pipeline

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/loc1263/gologx"
	"github.com/loc1263/gologx/ui"
	"topwx/internal/config"
)

const sectionWidth = 78

// stateTone colorea el estado de cada paso en el resumen.
func stateTone(cell string) ui.Tone {
	switch {
	case cell == "OK":
		return ui.Green
	case strings.HasPrefix(cell, "FALLÓ (opcional"):
		return ui.Yellow
	case strings.HasPrefix(cell, "FALLÓ"):
		return ui.Red
	case cell == "omitido":
		return ui.Dim
	}
	return ui.Plain
}

// minutesSeconds da la duración como «5 min 47 s» (o «47 s» si no llega al minuto).
func minutesSeconds(d time.Duration) string {
	secs := int(d.Round(time.Second).Seconds())
	if secs < 60 {
		return fmt.Sprintf("%d s", secs)
	}
	return fmt.Sprintf("%d min %d s", secs/60, secs%60)
}

type Step struct {
	Name     string
	Cmd      []string
	Optional bool
}

type Options struct {
	Config         string
	NoCache        bool
	Tests          bool
	SkipActual     bool
	SkipQuant      bool
	SkipEvaluator  bool
	SkipVisor      bool
	SkipDesviacion bool
	SkipSector     bool
	SkipPanel      bool
	SkipEtfq       bool
	SkipSite       bool
	SkipPrune      bool
}

func universeArgs(level float64) []string {
	if level == 0 {
		return nil
	}
	return []string{"--min-cap-billions", strconv.FormatFloat(level, 'g', -1, 64)}
}

func BuildSteps(cfg config.Config, o Options, self string) []Step {
	base := []string{"--config", o.Config}
	pending := o.NoCache
	cache := func() []string {
		if pending {
			pending = false
			return []string{"--no-cache"}
		}
		return nil
	}
	cmd := func(name string, extra ...[]string) []string {
		c := []string{self, name}
		c = append(c, base...)
		for _, e := range extra {
			c = append(c, e...)
		}
		return c
	}
	var steps []Step
	if o.Tests {
		steps = append(steps, Step{Name: "Tests", Cmd: []string{"go", "test", "./..."}})
	}
	if !o.SkipActual {
		for _, level := range cfg.Universe.SweepMinCapBillions {
			label := "índice completo"
			if level != 0 {
				label = fmt.Sprintf("cap. >= US$ %g B", level)
			}
			steps = append(steps, Step{Name: "Top actual - " + label, Cmd: cmd("actual", cache(), universeArgs(level))})
		}
	}
	if !o.SkipEtfq {
		steps = append(steps, Step{Name: "ETFs por gestora: momentum y calidad (TER y AUM)", Cmd: cmd("etfq")})
	}
	if !o.SkipQuant {
		steps = append(steps, Step{Name: "Modelo por score: scores de momentum, salud y técnico, y Markowitz", Cmd: cmd("quant", cache())})
	}
	if !o.SkipEvaluator {
		steps = append(steps, Step{Name: "Evaluador de empresas: análisis fundamental del S&P 500", Cmd: cmd("evaluator"), Optional: true})
	}
	if !o.SkipVisor {
		steps = append(steps, Step{Name: "Visor: rendimientos y riesgo de acciones grandes y ETFs", Cmd: cmd("visor"), Optional: true})
	}
	if !o.SkipDesviacion {
		steps = append(steps, Step{Name: "Desviación estándar: canales del S&P 500, ETF e IPSA", Cmd: cmd("desviacion"), Optional: true})
	}
	if !o.SkipSector {
		steps = append(steps, Step{Name: "Sectores: señal de rotación y tendencia de los ETF sectoriales", Cmd: cmd("sector"), Optional: true})
	}
	if !o.SkipPanel {
		steps = append(steps, Step{Name: "Panel SP500: precios, SEC, indicadores, carteras 13F y análisis", Cmd: cmd("panel"), Optional: true})
	}
	steps = append(steps, Step{Name: "Exportar JSON para el sitio", Cmd: cmd("export")})
	if !o.SkipSite {
		steps = append(steps, Step{Name: "Generar los datos del sitio (JSON para la app Vue)", Cmd: cmd("site")})
	}
	if !o.SkipPrune {
		steps = append(steps, Step{Name: "Limpieza de datos y reportes viejos", Cmd: cmd("prune")})
	}
	return steps
}

type result struct {
	name     string
	rc       int
	took     time.Duration
	optional bool
}

func Main(args []string) int {
	fs := flag.NewFlagSet("pipeline", flag.ContinueOnError)
	var o Options
	fs.StringVar(&o.Config, "config", "config.toml", "Archivo de configuración")
	fs.BoolVar(&o.NoCache, "no-cache", false, "Vuelve a descargar todo en lugar de actualizar")
	fs.BoolVar(&o.Tests, "tests", false, "Corre los tests antes del pipeline")
	fs.BoolVar(&o.SkipActual, "skip-actual", false, "Omite el Top actual")
	fs.BoolVar(&o.SkipQuant, "skip-quant", false, "Omite el modelo por score (scores y Markowitz)")
	fs.BoolVar(&o.SkipEvaluator, "skip-evaluator", false, "Omite el evaluador de empresas")
	fs.BoolVar(&o.SkipVisor, "skip-visor", false, "Omite el visor de acciones grandes y ETFs")
	fs.BoolVar(&o.SkipDesviacion, "skip-desviacion", false, "Omite el canal de desviación estándar")
	fs.BoolVar(&o.SkipSector, "skip-sector", false, "Omite la página Sectores")
	fs.BoolVar(&o.SkipPanel, "skip-panel", false, "Omite el Panel SP500")
	fs.BoolVar(&o.SkipSite, "skip-site", false, "Omite la generación de los datos del sitio")
	fs.BoolVar(&o.SkipPrune, "skip-prune", false, "Omite la limpieza final de datos y reportes viejos")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	cfg, _, err := config.Load(o.Config)
	if err != nil {
		gologx.Eprintln(gologx.Paint(err.Error(), gologx.Error))
		return 1
	}
	self, err := os.Executable()
	if err != nil {
		gologx.Eprintln(err)
		return 1
	}
	steps := BuildSteps(cfg, o, self)
	if err := gologx.Open(cfg.Output.LogOptions(false)); err != nil {
		gologx.Eprintln(err)
		return 1
	}
	defer gologx.Close()
	fmt.Fprintf(gologx.Tee(os.Stdout), "Pipeline: %d pasos\n\n", len(steps))

	dir, err := os.MkdirTemp("", "topwx-pipeline-")
	if err != nil {
		gologx.Eprintln(err)
		return 1
	}
	defer os.RemoveAll(dir)
	summaryFile := filepath.Join(dir, "summary.jsonl")

	on := ui.Enabled(os.Stdout)
	var results []result
	start := time.Now()
	for i, s := range steps {
		if i > 0 {
			fmt.Fprintln(gologx.Tee(os.Stdout))
		}
		ui.Section(gologx.Tee(os.Stdout), on, fmt.Sprintf("[%d/%d] %s", i+1, len(steps), s.Name), sectionWidth)
		fmt.Fprintln(gologx.Tee(os.Stdout))
		t0 := time.Now()
		c := exec.Command(s.Cmd[0], s.Cmd[1:]...)
		c.Stdout, c.Stderr, c.Stdin = os.Stdout, os.Stderr, os.Stdin
		c.Env = append(os.Environ(), gologx.SummaryFileEnv()+"="+summaryFile, gologx.StepEnv()+"="+s.Name)
		rc := 0
		if err := c.Run(); err != nil {
			rc = 1
			if ee, ok := err.(*exec.ExitError); ok {
				rc = ee.ExitCode()
			} else {
				gologx.Eprintln(err)
			}
		}
		results = append(results, result{s.Name, rc, time.Since(t0), s.Optional})
		if rc != 0 && s.Optional {
			gologx.Eprintln(gologx.Paint(fmt.Sprintf("\nFALLÓ el paso opcional «%s» (código %d). El pipeline sigue sin él.", s.Name, rc), gologx.Warning))
			continue
		}
		if rc != 0 {
			gologx.Eprintln(gologx.Paint(fmt.Sprintf("\nFALLÓ el paso «%s» (código %d). Se corta el pipeline.", s.Name, rc), gologx.Error))
			break
		}
	}

	fmt.Fprintln(gologx.Tee(os.Stdout))
	ui.Section(gologx.Tee(os.Stdout), on, "RESUMEN", sectionWidth)
	fmt.Fprintln(gologx.Tee(os.Stdout))
	failed := false
	var rows [][]string
	for _, r := range results {
		state := "OK"
		switch {
		case r.rc != 0 && r.optional:
			state = "FALLÓ (opcional, se siguió)"
		case r.rc != 0:
			state, failed = "FALLÓ", true
		}
		rows = append(rows, []string{r.name, state, fmt.Sprintf("%.0f", r.took.Seconds())})
	}
	for _, s := range steps[len(results):] {
		rows = append(rows, []string{s.Name, "omitido", "-"})
	}
	ui.Table(gologx.Tee(os.Stdout), on, []string{"Paso", "Estado", "Segundos"}, rows, 2, stateTone)
	gologx.EndBlock()
	fmt.Fprintf(gologx.Tee(os.Stdout), "Total: %s\n", minutesSeconds(time.Since(start)))
	if items := gologx.MergeSummaries(summaryFile); len(items) > 0 {
		gologx.StartBlock()
		for _, l := range gologx.FormatSummary(items, filepath.Join(cfg.Output.LogDir, cfg.Output.LogFile)) {
			gologx.Eprintln(l)
		}
	}
	if failed {
		return 1
	}
	return 0
}

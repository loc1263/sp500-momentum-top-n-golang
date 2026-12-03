// Los comandos del programa: cada runX define sus opciones, carga la configuración y llama al paquete que hace el trabajo.
//
// Fecha: 2026-11-19

package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"topwx/internal/actual"
	"topwx/internal/cleanup"
	"topwx/internal/config"
	"topwx/internal/console"
	"topwx/internal/desviacion"
	"topwx/internal/etfq"
	"topwx/internal/evaluator"
	"topwx/internal/market"
	"topwx/internal/panel"
	"topwx/internal/quant"
	"topwx/internal/report"
	"topwx/internal/sector"
	"topwx/internal/site"
	"topwx/internal/visor"
)

func runActual(ctx context.Context, args []string) error {
	f := newFlags("actual", "Top N actual del S&P 500")
	noCache := f.Bool("no-cache", false, "Ignora lo descargado hoy y vuelve a descargar")
	months := f.Int("months", 0, "Plazo en meses (default: [actual] months del config)")
	topN := f.Int("top-n", 0, "Cantidad de acciones (default: [actual] top_n del config)")
	largeCap := f.Bool("large-cap", false, "Solo large-cap + mega-cap (config [universe] min_cap_billions)")
	minCap := f.Float64("min-cap-billions", 0, "Como --large-cap con otro umbral de capitalización (miles de millones de US$)")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.ActualLog })
	if err != nil {
		return err
	}
	y, err := newYahoo(cfg)
	if err != nil {
		return err
	}
	if *months == 0 {
		*months = cfg.Actual.Months
	}
	if *topN == 0 {
		*topN = cfg.Actual.TopN
	}
	var explicit *float64
	if f.passed("min-cap-billions") {
		explicit = minCap
	}
	cap, _ := market.ExplicitMinCap(cfg, *largeCap, explicit)
	if err := actual.Run(ctx, cfg, y, *months, *topN, cap, !*noCache); err != nil {
		return err
	}
	_, err = report.Export(cfg)
	return err
}

func runEtfq(ctx context.Context, args []string) error {
	f := newFlags("etfq", "ETFs de iShares, Vanguard, SPDR, Invesco y Schwab: momentum y calidad (TER y AUM)")
	topN := f.Int("top-n", 0, "Cuántos ETFs mostrar en la consola (default: [etfq] top_n del config)")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.EtfqLog })
	if err != nil {
		return err
	}
	y, err := newYahoo(cfg)
	if err != nil {
		return err
	}
	if err := etfq.Run(ctx, cfg, y, etfq.Options{TopN: *topN}); err != nil {
		return err
	}
	_, err = report.Export(cfg)
	return err
}

func runQuant(ctx context.Context, args []string) error {
	f := newFlags("quant", "Scores de momentum, salud financiera y técnico del S&P 500 y Markowitz del top")
	noCache := f.Bool("no-cache", false, "Vuelve a descargar precios, OHLCV y datos financieros en lugar de reutilizarlos")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.QuantLog })
	if err != nil {
		return err
	}
	y, err := newYahoo(cfg)
	if err != nil {
		return err
	}
	payload, err := quant.Run(ctx, cfg, y, !*noCache)
	if err != nil {
		return err
	}
	for _, l := range payload.Summary() {
		console.Println(l)
	}
	_, err = report.Export(cfg)
	return err
}

func runEvaluator(ctx context.Context, args []string) error {
	f := newFlags("evaluator", "Evaluador de empresas: análisis fundamental de las acciones del S&P 500")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.EvaluatorLog })
	if err != nil {
		return err
	}
	y, err := newYahoo(cfg)
	if err != nil {
		return err
	}
	payload, err := evaluator.Run(ctx, cfg, y)
	if err != nil {
		return err
	}
	for _, l := range payload.Summary() {
		console.Println(l)
	}
	return nil
}

func runVisor(ctx context.Context, args []string) error {
	f := newFlags("visor", "Visor: rendimientos, riesgo y comparación contra SPY de las acciones grandes y los ETFs de mayor AUM de EE. UU.")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.VisorLog })
	if err != nil {
		return err
	}
	y, err := newYahoo(cfg)
	if err != nil {
		return err
	}
	payload, err := visor.Run(ctx, cfg, y)
	if err != nil {
		return err
	}
	console.Println("Visor: " + payload.Summary())
	return nil
}

func runDesviacion(ctx context.Context, args []string) error {
	f := newFlags("desviacion", "Canal de desviación estándar: regresión y bandas de ±1 a ±4σ del S&P 500, los ETF y el IPSA")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.DesviacionLog })
	if err != nil {
		return err
	}
	y, err := newYahoo(cfg)
	if err != nil {
		return err
	}
	if err := desviacion.Run(ctx, cfg, y); err != nil {
		return err
	}
	console.Println("Desviación: datos guardados en " + cfg.Desviacion.OutputDir)
	return nil
}

func runSector(ctx context.Context, args []string) error {
	f := newFlags("sector", "Sectores: señal de rotación mensual y seguimiento de tendencia de los 11 ETF sectoriales SPDR")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.SectorLog })
	if err != nil {
		return err
	}
	y, err := newYahoo(cfg)
	if err != nil {
		return err
	}
	payload, err := sector.Run(ctx, cfg, y)
	if err != nil {
		return err
	}
	console.Println("Sectores: " + payload.Summary())
	return nil
}

// runPanel corre las etapas de datos del Panel SP500. Las etapas y las opciones se pueden mezclar en cualquier orden:
// topwx panel precios sec --simbolos AAPL,MSFT.
func runPanel(ctx context.Context, args []string) error {
	var etapas []string
	var simbolos string
	var o panel.Opciones
	var cfgPath string
	for {
		f := newFlags("panel", "Panel SP500: precios, SEC (fundamentales), indicadores, carteras 13F y análisis (JSON del sitio). Sin etapas corre todas: "+strings.Join(panel.Etapas, ", "))
		f.StringVar(&simbolos, "simbolos", simbolos, "Solo estos símbolos, separados por coma (modo parcial: los archivos llevan el sufijo _parcial)")
		f.IntVar(&o.Limite, "limite", o.Limite, "Solo las primeras N empresas (o gestores) (modo parcial)")
		f.IntVar(&o.Anios, "anios", o.Anios, "Años de historia, en lugar de [panel.prices] y [panel.sec] years")
		if cfgPath != "" {
			f.config = cfgPath
		}
		if stop, err := f.parse(args); stop {
			return err
		}
		cfgPath = f.config
		if f.NArg() == 0 {
			break
		}
		etapas = append(etapas, f.Arg(0))
		args = f.Args()[1:]
	}
	etapas, err := panel.ElegirEtapas(etapas)
	if err != nil {
		return err
	}
	if simbolos != "" {
		for _, s := range strings.Split(simbolos, ",") {
			if s = strings.ToUpper(strings.TrimSpace(s)); s != "" {
				o.Simbolos = append(o.Simbolos, s)
			}
		}
	}
	cfg, err := start(cfgPath, func(o config.Output) string { return o.PanelLog })
	if err != nil {
		return err
	}
	y, err := newYahoo(cfg)
	if err != nil {
		return err
	}
	informes, err := panel.Datos(ctx, cfg, y, o, etapas)
	for _, inf := range informes {
		console.Println(fmt.Sprintf("Panel · %s: %d procesados, %d fallidos, %.1f s", inf.Etapa, inf.Procesados, len(inf.Fallidos), inf.Duracion.Seconds()))
		for _, d := range inf.Detalle {
			console.Println("  " + d)
		}
		for _, a := range inf.Avisos {
			console.Println("  aviso: " + a)
		}
	}
	return err
}

func runExport(args []string) error {
	f := newFlags("export", "Exporta los resultados de SQLite a JSON para el sitio")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.ExportLog })
	if err != nil {
		return err
	}
	path, err := report.Export(cfg)
	if err != nil {
		return err
	}
	console.Println(path)
	return nil
}

func runSite(ctx context.Context, args []string) error {
	f := newFlags("site", "Genera los datos del sitio (un JSON por página para la app Vue de frontend/) a partir de los JSON del backend")
	paths := site.Paths{}
	f.StringVar(&paths.Visor, "visor", "", "JSON del Visor (default: [visor] output del config)")
	f.StringVar(&paths.Report, "report", "", "JSON del reporte: Top actual, ETFs y About (default: [output] report_json del config)")
	f.StringVar(&paths.Evaluator, "evaluator", "", "JSON del evaluador (default: [evaluator] output del config)")
	f.StringVar(&paths.Desviacion, "desviacion", "", "Carpeta del canal de desviación estándar (default: [desviacion] output_dir del config)")
	f.StringVar(&paths.Sector, "sector", "", "JSON de Sectores (default: [sector] output del config)")
	f.StringVar(&paths.Panel, "panel", "", "Carpeta con los JSON del Panel SP500 (default: [panel] output_dir del config, subcarpeta web)")
	out := f.String("out", "../frontend", "App Vue (Vite) donde se escriben los datos (public/data y public)")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, _, err := config.Load(f.config)
	if err != nil {
		return err
	}
	for path, def := range map[*string]string{&paths.Visor: cfg.Visor.Output, &paths.Report: cfg.Output.ReportJSON, &paths.Evaluator: cfg.Evaluator.Output, &paths.Desviacion: cfg.Desviacion.OutputDir, &paths.Sector: cfg.Sector.Output, &paths.Panel: filepath.Join(cfg.Panel.OutputDir, panel.DirWeb)} {
		if *path == "" {
			*path = def
		}
	}
	in, err := site.LoadInputs(paths)
	if err != nil {
		return err
	}
	dir, err := site.Build(in, *out)
	if err != nil {
		return err
	}
	console.Println("Datos del sitio generados: " + dir + " (para armar el HTML: npm run build en " + *out + ")")
	return nil
}

func runPrune(args []string) error {
	f := newFlags("prune", "Borra datos viejos de la base para no llenar el disco")
	if stop, err := f.parse(args); stop {
		return err
	}
	cfg, err := start(f.config, func(o config.Output) string { return o.PruneLog })
	if err != nil {
		return err
	}
	rep, err := cleanup.Run(cfg)
	if err != nil {
		return err
	}
	for _, r := range rep.Rows {
		name := r.Name
		console.Println(fmt.Sprintf("%s: %d filas borradas", strings.ToUpper(name[:1])+name[1:], r.N))
	}
	return nil
}

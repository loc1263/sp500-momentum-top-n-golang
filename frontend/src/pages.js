// Páginas del sitio: las rutas del router y los .html que el build copia para que abrir o recargar una dirección responda 200.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

export const PAGES = ['index', 'about', 'etfq', 'quant', 'evaluador', 'visor', 'empresa', 'desviacion', 'grafo', 'lab-backtest', 'lab-sweep', 'lab-compare'];

// lab.html no es una vista: redirige al backtest (el Lab no figura en las pestañas).
export const EXTRA_HTML = ['lab'];

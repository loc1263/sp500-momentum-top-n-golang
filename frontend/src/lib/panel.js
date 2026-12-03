// Lógica pura del Panel SP500 (sin Vue ni DOM): formatos de números, etiquetas, definición de las columnas de las tablas, exportación a CSV
// y claves de las direcciones de detalle. Portado del proyecto Panel de datos del S&P 500 (Astro).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

const AUSENTE = '–';

const formatos = new Map();
const nf = (dec) => {
  if (!formatos.has(dec)) formatos.set(dec, new Intl.NumberFormat('es-AR', { minimumFractionDigits: dec, maximumFractionDigits: dec }));
  return formatos.get(dec);
};

export const num = (x, dec = 2) => (x == null ? AUSENTE : nf(dec).format(x));
export const pct = (x, dec = 1) => (x == null ? AUSENTE : `${nf(dec).format(x * 100)}%`);
export const mult = (x, dec = 1) => (x == null ? AUSENTE : `${nf(dec).format(x)}x`);
export const puntos = (x) => num(x, 0);
export const texto = (x) => (x == null || x === '' ? AUSENTE : String(x));

export function usd(x) {
  if (x == null) return AUSENTE;
  for (const [limite, sufijo] of [[1e12, 'T'], [1e9, 'B'], [1e6, 'M']]) {
    if (Math.abs(x) >= limite) return `$${nf(1).format(x / limite)}${sufijo}`;
  }
  return `$${nf(0).format(x)}`;
}

// Nombre de cada métrica del perfil frente al sector (la clave es la columna que usa el backend).
export const METRICAS = {
  ROE: 'ROE', ROA: 'ROA', OperatingMargin: 'Margen operativo', FCFMargin: 'Margen FCF', NetMargin: 'Margen neto',
  PretaxMargin: 'Margen antes de impuestos', NetDebtToEBITDA: 'Deuda neta / EBITDA', InterestCoverage: 'Cobertura de intereses',
  LiabilitiesToAssets: 'Pasivos / activos', EquityToAssets: 'Patrimonio / activos', Crec_Ingresos_TTM: 'Crec. ingresos',
  Crec_UtilidadOp_TTM: 'Crec. utilidad operativa', Crec_Utilidad_TTM: 'Crec. utilidad neta', Estab_MargenOp: 'Estabilidad del margen operativo',
  Estab_MargenNeto: 'Estabilidad del margen neto', PE: 'P/E', EV_EBITDA: 'EV/EBITDA', PS: 'P/S', PB: 'P/B', FCFYield: 'FCF yield',
  RendimientoAccionista: 'Rend. al accionista',
};

export const AVISOS_ACCIONES = {
  sin_acciones: 'No hay dato de acciones en circulación (típico de empresas con varias clases de acciones): no se calcula capitalización ni múltiplos.',
  inconsistente: 'Las acciones de la portada del informe no coinciden con las del balance: no se calcula capitalización ni múltiplos.',
  sin_verificar: 'Las acciones en circulación no se pudieron cotejar con ningún otro dato; los múltiplos son orientativos.',
  promedio_diluido:
    'No hay dato de acciones en circulación (típico de empresas con varias clases de acciones): la capitalización se estima con el promedio ponderado de acciones diluidas del último trimestre, normalmente dentro de ±2 % del dato real.',
};

// Direcciones de las páginas de detalle: el símbolo o el identificador del gestor van en el hash.
export const hrefFicha = (simbolo) => `panel-ficha.html#${encodeURIComponent(simbolo)}`;
export const hrefCartera = (slug) => `panel-cartera.html#${encodeURIComponent(slug)}`;

// Clave de un archivo de detalle a partir del hash. La ficha usa la misma regla que companyKey en Go; la cartera, el slug en minúsculas.
export function claveHash(hash, mayusculas = true) {
  let t = String(hash ?? '').replace(/^#/, '');
  try {
    t = decodeURIComponent(t);
  } catch {}
  t = t.replace(/[^A-Za-z0-9._-]/g, '_');
  return mayusculas ? t.toUpperCase() : t.toLowerCase();
}

// ---- Columnas de las tablas: { titulo, valor(fila), formato?, alinea?: 'l', recortar?, enlace?(fila), clase?(fila) }
const col = (titulo, valor, formato, extra = {}) => ({ titulo, valor, formato, ...extra });
const simbolo = col('Símbolo', (e) => e.simbolo, texto, { alinea: 'l', enlace: (e) => hrefFicha(e.simbolo) });
const nombre = col('Empresa', (e) => e.nombre, texto, { alinea: 'l', recortar: true });
const sector = col('Sector', (e) => e.sector, texto, { alinea: 'l' });

export const columnasScreening = [
  col('#', (e) => e.rank, puntos), simbolo, nombre, sector, col('Cap.', (e) => e.capitalizacion, usd), col('Calidad', (e) => e.calidad, puntos),
  col('Valor', (e) => e.valor, puntos), col('Puntaje', (e) => e.puntaje, puntos), col('ROE', (e) => e.roe, pct),
  col('Marg. op.', (e) => e.margen_operativo, pct), col('DN/EBITDA', (e) => e.deuda_neta_ebitda, mult), col('Crec. ing.', (e) => e.crec_ingresos, pct),
  col('P/E', (e) => e.pe, mult), col('EV/EBITDA', (e) => e.ev_ebitda, mult), col('FCF yield', (e) => e.fcf_yield, pct),
  col('Revisar', (e) => e.alertas.join(' · '), texto, { alinea: 'l', recortar: true }),
];

export const columnasRiesgo = [
  simbolo, nombre, sector, col('Retorno 1A', (e) => e.retorno_1a, pct), col('CAGR', (e) => e.cagr, pct), col('Volatilidad', (e) => e.vol, pct),
  col('Sharpe', (e) => e.sharpe, num), col('Caída máx.', (e) => e.max_dd, pct), col('Beta', (e) => e.beta, num),
  col('Corr. mercado', (e) => e.corr_mercado, num),
];

export const columnasComparables = [
  simbolo, nombre, col('Cap.', (e) => e.capitalizacion, usd), col('P/E', (e) => e.pe, mult), col('EV/EBITDA', (e) => e.ev_ebitda, mult),
  col('FCF yield', (e) => e.fcf_yield, pct), col('ROE', (e) => e.roe, pct), col('Marg. op.', (e) => e.margen_operativo, pct),
  col('Crec. ing.', (e) => e.crec_ingresos, pct), col('Calidad', (e) => e.calidad, puntos), col('Valor', (e) => e.valor, puntos),
  col('Puntaje', (e) => e.puntaje, puntos),
];

export const columnasEmpresas = [
  simbolo, nombre, sector, col('Cap.', (e) => e.capitalizacion, usd), col('Precio', (e) => e.precio, (v) => num(v)), col('P/E', (e) => e.pe, mult),
  col('ROE', (e) => e.roe, pct), col('Retorno 1A', (e) => e.retorno_1a, pct), col('Volatilidad', (e) => e.vol, pct), col('Sharpe', (e) => e.sharpe, num),
  col('Calidad', (e) => e.calidad, puntos), col('Valor', (e) => e.valor, puntos), col('Puntaje', (e) => e.puntaje, puntos),
];

export const columnasMovimientos = [simbolo, nombre, col('Días con movimiento extremo', (e) => e.mov_extremos, puntos)];

export const columnasSector = [
  col('Sector', (r) => r.sector, texto, { alinea: 'l' }), col('Empresas', (r) => r.empresas, puntos), col('CAGR mediano', (r) => r.cagr, pct),
  col('Volatilidad mediana', (r) => r.vol, pct), col('Sharpe mediano', (r) => r.sharpe, num), col('Caída máx. mediana', (r) => r.max_dd, pct),
  col('Beta mediano', (r) => r.beta, num),
];

// ---- Carteras de gestores (13F)
const enlaceEmisor = (e) => (e.ticker ? hrefFicha(e.ticker) : '');
export const cambioTexto = (e) =>
  e.estado === 'nueva' ? 'Nueva'
    : e.estado === 'aumentada' ? `▲ ${pct(e.variacion ?? null)}`
      : e.estado === 'reducida' ? `▼ ${pct(e.variacion ?? null)}`
        : e.estado === 'igual' ? '=' : '–';
const cambioClase = (e) => (e.estado === 'nueva' ? 'cambio-nueva' : e.estado === 'aumentada' ? 'pos' : e.estado === 'reducida' ? 'neg' : '');

export const columnasPosiciones = [
  col('Empresa', (p) => p.emisor, texto, { alinea: 'l', recortar: true, enlace: enlaceEmisor }),
  col('Ticker', (p) => p.ticker, texto, { alinea: 'l' }),
  col('Peso', (p) => p.peso, (v) => pct(v, 2)),
  col('Valor', (p) => p.valor, usd),
  col('Acciones', (p) => p.acciones, (v) => num(v, 0)),
  col('Cambio', (p) => cambioTexto(p), texto, { clase: cambioClase }),
];

export const columnasGestores = [
  col('Gestor', (g) => g.persona, texto, { alinea: 'l', enlace: (g) => hrefCartera(g.slug) }),
  col('Fondo', (g) => g.nombre, texto, { alinea: 'l', recortar: true }),
  col('Último 13F', (g) => g.ultimo_periodo, texto),
  col('Valor', (g) => g.valor_total, usd),
  col('Posiciones', (g) => g.n_posiciones, puntos),
  col('Top 10', (g) => g.concentracion_top10, (v) => pct(v, 0)),
  col('En S&P 500', (g) => g.pct_sp500, (v) => pct(v, 0)),
  col('Mayores posiciones', (g) => g.top.slice(0, 4).map((t) => `${t.ticker ?? t.emisor.split(' ').slice(0, 2).join(' ')} ${pct(t.peso, 0)}`).join(' · '), texto, { alinea: 'l' }),
];

export const columnasRepetidas = [
  col('Empresa', (r) => r.emisor, texto, { alinea: 'l', recortar: true, enlace: enlaceEmisor }),
  col('Ticker', (r) => r.ticker, texto, { alinea: 'l' }),
  col('Gestores', (r) => r.n_gestores, puntos),
  col('Valor en total', (r) => r.valor, usd),
  col('Quiénes la tienen', (r) => r.gestores.map((g) => g.nombre).join(' · '), texto, { alinea: 'l', recortar: true }),
];

export const columnasMovimientos13f = [
  col('Empresa', (m) => m.emisor, texto, { alinea: 'l', recortar: true, enlace: enlaceEmisor }),
  col('Ticker', (m) => m.ticker, texto, { alinea: 'l' }),
  col('Nuevas', (m) => m.nuevas, puntos), col('Aumentadas', (m) => m.aumentadas, puntos),
  col('Reducidas', (m) => m.reducidas, puntos), col('Vendidas', (m) => m.vendidas, puntos),
];

export const columnasGestoresEnEmpresa = [
  col('Gestor', (g) => g.persona, texto, { alinea: 'l', enlace: (g) => hrefCartera(g.slug) }),
  col('Fondo', (g) => g.nombre, texto, { alinea: 'l', recortar: true }),
  col('Peso en su cartera', (g) => g.peso, (v) => pct(v, 2)),
  col('Cambio último trimestre', (g) => cambioTexto(g), texto, { clase: cambioClase }),
];

// ---- Tablas: texto de las celdas, orden y CSV

export const textoCelda = (c, fila) => {
  const v = c.valor(fila);
  return c.formato ? c.formato(v) : v == null ? AUSENTE : String(v);
};

// Compara dos valores crudos de una columna: números como números y texto sin distinguir mayúsculas; el dato ausente va siempre al final.
export function ordenarFilas(filas, columna, dir = 1) {
  const clave = (f) => columna.valor(f);
  const vacio = (v) => v == null || v === '' || (typeof v === 'number' && Number.isNaN(v));
  return filas
    .map((f, i) => [f, i])
    .sort(([a, i], [b, j]) => {
      const x = clave(a), y = clave(b);
      if (vacio(x) || vacio(y)) return vacio(x) && vacio(y) ? i - j : vacio(x) ? 1 : -1;
      const c = typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y), 'es', { sensitivity: 'base' });
      return c * dir || i - j;
    })
    .map(([f]) => f);
}

const celdaCSV = (s) => (/[",\n\r]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s);

// CSV con el texto que ve la persona en cada celda; el BOM hace que Excel lea bien los acentos.
export function aCSV(columnas, filas) {
  const lineas = [columnas.map((c) => celdaCSV(c.titulo)).join(',')];
  for (const f of filas) lineas.push(columnas.map((c) => celdaCSV(textoCelda(c, f))).join(','));
  return `﻿${lineas.join('\r\n')}\r\n`;
}

export function descargarCSV(nombre, contenido) {
  const url = URL.createObjectURL(new Blob([contenido], { type: 'text/csv;charset=utf-8' }));
  const a = document.createElement('a');
  a.href = url;
  a.download = nombre;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

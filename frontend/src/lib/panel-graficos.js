// Especificaciones de los gráficos del Panel SP500 (datos y diseño para Plotly), armadas con los datos de cada página. Portado del
// proyecto Panel de datos del S&P 500 (Astro).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { METRICAS } from './panel.js';

const PALETA = ['#88CCEE', '#CC6677', '#DDCC77', '#117733', '#332288', '#AA4499', '#44AA99', '#999933', '#882255', '#661100', '#888888'];
const AZUL = '#1f6feb';
const ROJO = '#d1495b';
const NARANJA = '#f29d38';
const VERDE = '#2a9d8f';

export function colorSector(sector, sectores) {
  const i = [...sectores].sort().indexOf(sector);
  return i < 0 ? '#888888' : PALETA[i % PALETA.length];
}

// Cuantil con interpolación lineal (igual que numpy y pandas).
export function cuantil(valores, q) {
  const v = [...valores].sort((a, b) => a - b);
  const pos = (v.length - 1) * q;
  const i = Math.floor(pos);
  return i + 1 < v.length ? v[i] + (v[i + 1] - v[i]) * (pos - i) : v[i];
}

const linea = (x0, x1, y0, y1) => ({ type: 'line', xref: 'x', yref: 'y', x0, x1, y0, y1, line: { dash: 'dot', color: '#aaaaaa' } });

export function dispersionCalidadValor(puntos, sectores) {
  return {
    data: sectores.map((sec) => {
      const d = puntos.filter((e) => e.sector === sec);
      return {
        type: 'scatter', mode: 'markers', name: sec,
        x: d.map((e) => e.valor), y: d.map((e) => e.calidad),
        text: d.map((e) => `${e.simbolo} · ${e.nombre}`),
        hovertemplate: '%{text}<br>Valor %{x:.0f} · Calidad %{y:.0f}<extra></extra>',
        marker: { color: colorSector(sec, sectores), size: 7, opacity: 0.8 },
      };
    }),
    layout: {
      xaxis: { title: { text: 'Valor (más alto = más barata dentro de su sector)' }, range: [0, 100] },
      yaxis: { title: { text: 'Calidad (más alto = mejor negocio dentro de su sector)' }, range: [0, 100] },
      shapes: [linea(50, 50, 0, 100), linea(0, 100, 50, 50)],
    },
  };
}

export function dispersionRiesgo(puntos, sectores) {
  // Los ejes se acotan a los percentiles 1-99 para que unos pocos casos extremos no aplasten el resto.
  const cagr = puntos.map((e) => e.cagr);
  const vol = puntos.map((e) => e.vol);
  const yMin = cuantil(cagr, 0.01) * 1.15, yMax = cuantil(cagr, 0.99) * 1.15;
  const xMin = cuantil(vol, 0.01) * 0.9, xMax = cuantil(vol, 0.99) * 1.1;
  const fuera = puntos.filter((e) => e.cagr > yMax || e.cagr < yMin || e.vol > xMax || e.vol < xMin);
  const pc = (x) => `${(x * 100).toFixed(0)}%`;
  return {
    data: sectores.map((sec) => {
      const d = puntos.filter((e) => e.sector === sec);
      return {
        type: 'scatter', mode: 'markers', name: sec,
        x: d.map((e) => e.vol), y: d.map((e) => e.cagr),
        text: d.map((e) => `${e.simbolo} · ${e.nombre}`),
        customdata: d.map((e) => [e.sharpe, e.max_dd]),
        hovertemplate: '%{text}<br>Retorno anual %{y:.1%} · Volatilidad %{x:.1%}<br>Sharpe %{customdata[0]:.2f} · Caída máx. %{customdata[1]:.0%}<extra></extra>',
        marker: { color: colorSector(sec, sectores), size: 7, opacity: 0.8 },
      };
    }),
    layout: {
      xaxis: { title: { text: 'Volatilidad anual' }, tickformat: '.0%', range: [xMin, xMax] },
      yaxis: { title: { text: 'Retorno anualizado (CAGR)' }, tickformat: '.0%', range: [yMin, yMax] },
      annotations: fuera.length
        ? [{
            text: `Fuera de escala: ${fuera.map((e) => `${e.simbolo} (${pc(e.cagr)}; vol. ${pc(e.vol)})`).join(', ')}`,
            xref: 'paper', yref: 'paper', x: 0, y: 1.1, showarrow: false, font: { size: 11, color: '#5f6c7b' },
          }]
        : [],
    },
  };
}

// Dos paneles con el eje de tiempo compartido: arriba el valor, abajo la caída desde el máximo.
function apilado(tituloArriba) {
  return {
    xaxis: { domain: [0, 1], anchor: 'y', showticklabels: false },
    xaxis2: { domain: [0, 1], anchor: 'y2', matches: 'x' },
    yaxis: { domain: [0.34, 1], anchor: 'x', title: { text: tituloArriba } },
    yaxis2: { domain: [0, 0.26], anchor: 'x2', title: { text: 'Caída' }, tickformat: '.0%' },
  };
}

export const caidaDesdeMaximo = (v) => {
  let max = -Infinity;
  return v.map((x) => ((max = Math.max(max, x)), x / max - 1));
};

// m: { referencia: { nombre }, fechas, indice, caida } con los valores ausentes en null.
export function mercadoIndice(m) {
  const x = [], indice = [], caida = [];
  m.fechas.forEach((d, i) => {
    if (m.indice[i] !== null) {
      x.push(d);
      indice.push(m.indice[i]);
      caida.push(m.caida[i]);
    }
  });
  return {
    data: [
      { type: 'scatter', mode: 'lines', name: `${m.referencia.nombre} (base 100)`, x, y: indice, xaxis: 'x', yaxis: 'y', line: { color: AZUL } },
      { type: 'scatter', mode: 'lines', name: 'Caída desde el máximo', x, y: caida, xaxis: 'x2', yaxis: 'y2', fill: 'tozeroy', line: { color: ROJO, width: 1 } },
    ],
    layout: apilado('Índice'),
  };
}

export function correlacionSectores(c) {
  return {
    data: [{
      type: 'heatmap', z: c.matriz, x: c.sectores, y: c.sectores, zmin: 0, zmax: 1, colorscale: 'Blues',
      text: c.matriz.map((f) => f.map((v) => (v === null ? '' : v.toFixed(2)))), texttemplate: '%{text}',
      hovertemplate: '%{y} / %{x}: %{z:.2f}<extra></extra>',
    }],
    layout: { yaxis: { autorange: 'reversed' }, margin: { l: 170, b: 130, t: 20, r: 20 } },
  };
}

// Precio de cierre con su media móvil y, abajo, la caída desde el máximo del precio ajustado por dividendos y splits.
export function precioCaida(f, fechas, sesionesMedia) {
  const x = [], cierre = [], xa = [], ajustado = [];
  fechas.forEach((d, i) => {
    const c = f.precio.cierre[i], a = f.precio.ajustado[i];
    if (c !== null) { x.push(d); cierre.push(c); }
    if (a !== null) { xa.push(d); ajustado.push(a); }
  });
  let suma = 0;
  const media = cierre.map((v, i) => {
    suma += v;
    if (i >= sesionesMedia) suma -= cierre[i - sesionesMedia];
    return i >= sesionesMedia - 1 ? suma / sesionesMedia : null;
  });
  return {
    data: [
      { type: 'scatter', mode: 'lines', name: 'Cierre', x, y: cierre, xaxis: 'x', yaxis: 'y', line: { color: AZUL } },
      { type: 'scatter', mode: 'lines', name: `Media ${sesionesMedia} sesiones`, x, y: media, xaxis: 'x', yaxis: 'y', line: { color: NARANJA, width: 1.5 } },
      { type: 'scatter', mode: 'lines', name: 'Caída desde el máximo', x: xa, y: caidaDesdeMaximo(ajustado), xaxis: 'x2', yaxis: 'y2', fill: 'tozeroy', line: { color: ROJO, width: 1 } },
    ],
    layout: apilado('Precio (USD)'),
  };
}

export function perfilSector(perfil) {
  return {
    data: [{
      type: 'bar', orientation: 'h',
      x: perfil.map((i) => i.percentil),
      y: perfil.map((i) => `${i.eje} · ${METRICAS[i.metrica] ?? i.metrica}`),
      marker: { color: perfil.map((i) => (i.eje === 'Calidad' ? AZUL : VERDE)) },
      text: perfil.map((i) => i.percentil.toFixed(0)), textposition: 'outside', cliponaxis: false,
      hovertemplate: '%{y}: percentil %{x:.0f}<extra></extra>',
    }],
    layout: {
      xaxis: { title: { text: 'Percentil (100 = mejor)' }, range: [0, 110] },
      yaxis: { autorange: 'reversed' },
      margin: { l: 10, r: 30, t: 20, b: 50 }, // el margen izquierdo se ajusta solo a la longitud de las etiquetas
      shapes: [{ type: 'line', xref: 'x', yref: 'paper', x0: 50, x1: 50, y0: 0, y1: 1, line: { dash: 'dot', color: '#888888' } }],
    },
  };
}

const serie = (t, clave) => t.map((r) => r[clave]);
const tieneDatos = (t, clave) => serie(t, clave).some((v) => v !== null);

function lineas(t, series, eje, tope) {
  return {
    data: series
      .filter(([c]) => tieneDatos(t, c))
      .map(([c, nombre]) => ({
        type: 'scatter', mode: 'lines+markers', name: nombre, x: t.map((r) => r.fin),
        y: serie(t, c).map((v) => (v !== null && tope !== undefined && c === 'cobertura_intereses' ? Math.min(v, tope) : v)),
      })),
    layout: { yaxis: eje },
  };
}

export function resultadosTrimestre(t) {
  const x = t.map((r) => r.fin);
  return {
    data: [
      { type: 'bar', name: 'Ingresos del trimestre', x, y: serie(t, 'ingresos_q'), marker: { color: '#9db8e8' } },
      { type: 'bar', name: 'Utilidad neta del trimestre', x, y: serie(t, 'utilidad_neta_q'), marker: { color: AZUL } },
    ],
    layout: { barmode: 'group', yaxis: { title: { text: 'USD' } } },
  };
}

export const margenes = (t) =>
  lineas(t, [['margen_bruto', 'Bruto'], ['margen_operativo', 'Operativo'], ['margen_neto', 'Neto'], ['margen_fcf', 'FCF']], { title: { text: 'Margen (12 meses)' }, tickformat: '.0%' });

export const flujo = (t) =>
  lineas(t, [['utilidad_neta_ttm', 'Utilidad neta (12 m)'], ['fcf_ttm', 'Flujo de caja libre (12 m)'], ['ebitda_ttm', 'EBITDA (12 m)']], { title: { text: 'USD' } });

export const solidez = (t) =>
  lineas(t, [['deuda_neta_ebitda', 'Deuda neta / EBITDA'], ['razon_corriente', 'Razón corriente'], ['cobertura_intereses', 'Cobertura de intereses (tope 50x)']], { title: { text: 'Veces' } }, 50);

// ---- Carteras de gestores (13F)
const COLOR_ESTADO = { nueva: '#1a56c4', aumentada: '#2a9d8f', reducida: '#d1495b', igual: '#9db8e8' };

export function topPosiciones(p, n = 15) {
  const top = p.posiciones.slice(0, n);
  return {
    data: [{
      type: 'bar', orientation: 'h',
      x: top.map((x) => (x.peso ?? 0) * 100),
      y: top.map((x) => x.ticker ?? (x.emisor.length > 28 ? `${x.emisor.slice(0, 27)}…` : x.emisor)),
      marker: { color: top.map((x) => COLOR_ESTADO[x.estado ?? 'igual']) },
      text: top.map((x) => `${((x.peso ?? 0) * 100).toFixed(1)}%`), textposition: 'outside', cliponaxis: false,
      customdata: top.map((x) => [x.emisor, x.estado ?? 'sin dato']),
      hovertemplate: '%{customdata[0]}<br>Peso %{x:.2f}% · %{customdata[1]}<extra></extra>',
    }],
    layout: {
      xaxis: { title: { text: 'Peso en la cartera reportada (%)' }, rangemode: 'tozero' },
      yaxis: { autorange: 'reversed' },
      margin: { l: 10, r: 40, t: 20, b: 50 },
    },
  };
}

export function evolucionPesos(c, n = 8) {
  const ultimo = c.periodos[c.periodos.length - 1];
  const clave = (x) => x.ticker ?? x.emisor;
  return {
    data: ultimo.posiciones.slice(0, n).map((m) => ({
      type: 'scatter', mode: 'lines+markers', name: m.ticker ?? m.emisor,
      x: c.periodos.map((p) => p.periodo),
      y: c.periodos.map((p) => (p.posiciones.find((x) => clave(x) === clave(m))?.peso ?? 0) * 100),
      hovertemplate: `${m.emisor}<br>%{x}: %{y:.1f}%<extra></extra>`,
    })),
    layout: { yaxis: { title: { text: 'Peso (%)' }, rangemode: 'tozero' }, xaxis: { type: 'category' } },
  };
}

export function historialCartera(c) {
  const x = c.periodos.map((p) => p.periodo);
  return {
    data: [
      { type: 'bar', name: 'Valor reportado (US$ mil millones)', x, y: c.periodos.map((p) => (p.valor_total ?? 0) / 1e9), marker: { color: '#9db8e8' }, yaxis: 'y' },
      { type: 'scatter', mode: 'lines+markers', name: 'Posiciones', x, y: c.periodos.map((p) => p.n_posiciones), yaxis: 'y2', line: { color: NARANJA } },
    ],
    layout: {
      xaxis: { type: 'category' },
      yaxis: { title: { text: 'US$ mil millones' } },
      yaxis2: { title: { text: 'Posiciones' }, overlaying: 'y', side: 'right', rangemode: 'tozero' },
    },
  };
}

// ---- Diseño común: los colores salen del tema del sitio

const esObjeto = (x) => typeof x === 'object' && x !== null && !Array.isArray(x);

// Mezcla recursiva: lo que define cada gráfico prevalece sobre la base.
export function mezclar(a, b) {
  const r = { ...a };
  for (const [k, v] of Object.entries(b)) r[k] = esObjeto(v) && esObjeto(r[k]) ? mezclar(r[k], v) : v;
  return r;
}

/**
 * Diseño final de un gráfico: la base (fuente, márgenes, fondo transparente) más el del gráfico, con los ejes con la rejilla del tema.
 * colores: { texto, rejilla }; ancho: el del contenedor, para achicar la letra en pantallas angostas.
 */
export function layoutFinal(layout, ancho, colores) {
  const base = {
    font: { family: 'system-ui, sans-serif', size: ancho < 500 ? 10 : 12, color: colores.texto },
    margin: { l: 60, r: 20, t: 30, b: 50 },
    legend: { orientation: 'h', y: -0.2 },
    paper_bgcolor: 'rgba(0,0,0,0)',
    plot_bgcolor: 'rgba(0,0,0,0)',
    hovermode: 'closest',
  };
  const ejes = { gridcolor: colores.rejilla, zerolinecolor: colores.rejilla, automargin: true };
  const out = mezclar(base, layout);
  for (const k of Object.keys(out).filter((c) => /^[xy]axis\d*$/.test(c))) out[k] = mezclar(ejes, out[k]);
  for (const k of ['xaxis', 'yaxis']) if (!(k in out)) out[k] = { ...ejes };
  return out;
}

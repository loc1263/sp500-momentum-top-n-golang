// Lógica pura de Sectores (sin Vue ni DOM): filas de cada gráfico, fechas y el SVG de barras horizontales. Los colores salen de las
// variables CSS del sitio, así que sigue el tema claro / oscuro. Portado de tendencia.html del proyecto Sector.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

const MESES = ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic'];

export const PRESETS = [['1 mes', 1], ['3 meses', 3], ['6 meses', 6], ['1 año', 12], ['Todo', 1200]];

const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

export const pct = (x, d = 2) => `${x >= 0 ? '+' : ''}${(x * 100).toFixed(d)}%`;

// "2026-12-03" -> "3 dic 2026" (o "3 dic" sin año).
export function fecha(iso, anio = false) {
  const [y, m, d] = iso.split('-');
  return `${+d} ${MESES[+m - 1]}${anio ? ` ${y}` : ''}`;
}

// Color de un sector: el orden de las series fija su variable --sx0..--sx10.
export const colorSector = (series, tk) => `var(--sx${Math.max(0, series.findIndex((s) => s.tk === tk)) % 11})`;

// Fecha de hace `meses` meses respecto del último día con datos, sin pasar del primer día disponible.
export function restar(D, meses) {
  const d = new Date(`${D.ultima}T00:00:00Z`);
  d.setUTCMonth(d.getUTCMonth() - meses);
  const iso = d.toISOString().slice(0, 10);
  return iso < D.fechas[0] ? D.fechas[0] : iso;
}

// Índice del primer día con datos desde iso; el último si iso es posterior a todos.
export function indiceDesde(fechas, iso) {
  const i = fechas.findIndex((f) => f >= iso);
  return i < 0 ? fechas.length - 1 : i;
}

// Retorno por sector en 5 o 20 días: hoy, la marca de hace 5 días y la barra de hace 20 días, del mejor al peor.
export function filasBarras(D, k) {
  const filas = D.sectores.map((s) => ({ tk: s.tk, nombre: s.nombre, v: s[k], ant: s[`${k}_ant`], ant2: s[`${k}_hace20`] }));
  return filas.sort((a, b) => b.v - a.v);
}

export const refBarras = (D, k) => (D.bench ? { tk: D.bench.tk, v: D.bench[k] } : null);

const retorno = (px) => {
  const v = px.filter((x) => x != null);
  return v.length >= 2 ? v[v.length - 1] / v[0] - 1 : null;
};

// Retorno acumulado de cada sector visible entre los días i0 e i1 del calendario, y el del benchmark en el mismo período.
export function filasPeriodo(D, i0, i1, ocultos) {
  const filas = [];
  if (i1 - i0 >= 1) {
    for (const s of D.series) {
      if (ocultos.has(s.tk)) continue;
      const v = retorno(s.px.slice(i0, i1 + 1));
      if (v != null) filas.push({ tk: s.tk, nombre: s.nombre, v });
    }
    filas.sort((a, b) => b.v - a.v);
  }
  const rb = D.bench?.px ? retorno(D.bench.px.slice(i0, i1 + 1)) : null;
  return { filas, ref: filas.length && rb != null ? { tk: D.bench.tk, v: rb } : null };
}

// Ranking del último cierre mensual: los `top` primeros entran a la cartera y el resto queda en gris.
export const filasSenal = (D) => D.senal.ranking.map((r, i) => ({ tk: r.tk, nombre: D.series.find((s) => s.tk === r.tk)?.nombre ?? '', v: r.ret, tenue: i >= D.senal.top }));

// Posición "XLB+XLE" -> "XLB · XLE".
export const lista = (pos) => pos.split('+').join(' · ');

/**
 * SVG de barras horizontales. filas: { tk, nombre, v, ant?, ant2?, tenue? }; ant dibuja una marca y ant2 una segunda barra; ref { tk, v }
 * una línea punteada vertical (el benchmark). ancho es el ancho disponible en px.
 */
export function svgBarras({ filas, ref = null, aria, vacio = '', ancho, color }) {
  const W = Math.max(280, ancho);
  const small = W < 520;
  const doble = filas.some((f) => f.ant2 != null);
  const fh = doble ? 42 : 30;
  const m = { l: small ? 128 : 190, r: small ? 56 : 64, t: ref ? 26 : 8, b: 24 };
  const w = W - m.l - m.r;
  const H = m.t + m.b + fh * Math.max(filas.length, 1);
  const abre = `<svg class="sx-svg" width="${W}" height="${H}" viewBox="0 0 ${W} ${H}" role="img" aria-label="${esc(aria)}">`;
  if (!filas.length) return `${abre}<text x="${W / 2}" y="${H / 2}" text-anchor="middle" fill="var(--muted)">${esc(vacio)}</text></svg>`;

  const vals = filas.flatMap((f) => [f.v, f.ant, f.ant2].filter((v) => v != null)).concat(ref ? [ref.v] : []);
  let lo = Math.min(0, ...vals);
  let hi = Math.max(0, ...vals);
  const pad = (hi - lo) * 0.14 || 0.01;
  lo = lo < 0 ? lo - pad : 0;
  hi = hi > 0 ? hi + pad : 0;
  const X = (v) => m.l + ((v - lo) / (hi - lo)) * w;
  const paso = [0.005, 0.01, 0.02, 0.05, 0.1, 0.2].find((p) => (hi - lo) / p <= 7) || 0.5;
  let g = '';
  for (let v = Math.ceil(lo / paso) * paso; v <= hi + 1e-9; v += paso) {
    const cero = Math.abs(v) < 1e-9;
    g += `<line x1="${X(v)}" x2="${X(v)}" y1="${m.t}" y2="${m.t + fh * filas.length}" stroke="var(--line)" stroke-width="${cero ? 1.5 : 0.7}"/>`;
    g += `<text x="${X(v)}" y="${H - 6}" text-anchor="middle" font-size="11" fill="var(--muted)">${cero ? '0%' : `${(v * 100).toFixed(paso < 0.01 ? 1 : 0)}%`}</text>`;
  }
  const alto = doble ? 12 : fh - 12;
  filas.forEach((f, i) => {
    const y = m.t + i * fh;
    const v = f.v;
    const x0 = X(0);
    const x1 = X(v);
    const cy = y + fh / 2;
    const y1 = doble ? y + 5 : y + 6;
    const cy1 = y1 + alto / 2;
    const relleno = f.tenue ? 'var(--muted)' : v >= 0 ? 'var(--pos)' : 'var(--neg)';
    const op = f.tenue ? ' fill-opacity=".45"' : '';
    g += `<rect x="0" y="${cy - 5}" width="10" height="10" rx="2" fill="${color(f.tk)}"/>`;
    g += `<text x="16" y="${cy + 4}" font-size="13" font-weight="650" fill="var(--fg)">${esc(f.tk)} <tspan font-weight="400" font-size="12" fill="var(--muted)">${esc(f.nombre)}</tspan></text>`;
    const tip = `${f.tk} ${f.nombre}: ${pct(v)}${f.ant == null ? '' : ` (hace 5 días: ${pct(f.ant)})`}${f.ant2 == null ? '' : ` (hace 20 días: ${pct(f.ant2)})`}`;
    g += `<rect x="${Math.min(x0, x1)}" y="${y1}" width="${Math.max(1, Math.abs(x1 - x0))}" height="${alto}" rx="2" fill="${relleno}"${op}><title>${esc(tip)}</title></rect>`;
    let fin = x1;
    if (f.ant != null) {
      const xa = X(f.ant);
      fin = v >= 0 ? Math.max(x1, xa) : Math.min(x1, xa);
      g += `<line x1="${xa}" x2="${xa}" y1="${y1 - 2}" y2="${y1 + alto + 2}" stroke="var(--fg)" stroke-width="2"/>`;
    }
    g += `<text x="${v >= 0 ? fin + 6 : fin - 6}" y="${cy1 + 4}" text-anchor="${v >= 0 ? 'start' : 'end'}" font-size="12" fill="${v >= 0 ? 'var(--pos)' : 'var(--neg)'}">${pct(v, 1)}</text>`;
    if (f.ant2 != null) {
      const y2 = y1 + alto + 3;
      const xb = X(f.ant2);
      g += `<rect x="${Math.min(x0, xb)}" y="${y2}" width="${Math.max(1, Math.abs(xb - x0))}" height="${alto}" rx="2" fill="var(--muted)" fill-opacity=".45"><title>${esc(`${f.tk} hace 20 días: ${pct(f.ant2)}`)}</title></rect>`;
      g += `<text x="${f.ant2 >= 0 ? xb + 6 : xb - 6}" y="${y2 + alto / 2 + 4}" text-anchor="${f.ant2 >= 0 ? 'start' : 'end'}" font-size="11" fill="var(--muted)">${pct(f.ant2, 1)}</text>`;
    }
  });
  if (ref) {
    const x = X(ref.v);
    g += `<line x1="${x}" x2="${x}" y1="${m.t - 6}" y2="${m.t + fh * filas.length}" stroke="var(--fg)" stroke-width="1.5" stroke-dasharray="4 4"/>`;
    g += `<text x="${x}" y="${m.t - 10}" text-anchor="middle" font-size="12" font-weight="650" fill="var(--fg)">${esc(ref.tk)} ${pct(ref.v, 1)}</text>`;
  }
  return `${abre}${g}</svg>`;
}

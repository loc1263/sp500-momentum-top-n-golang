// Lógica pura del canal de desviación estándar (sin Vue ni DOM): filtros y orden del ranking, recorte del canal de 5 años, columnas de la
// tabla y el SVG de cada canal. Los colores salen de las variables CSS del sitio, así que sigue el tema claro / oscuro.
// Portado de desviacion_standard/plantilla.html.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

export const PAG = 50;
export const BANDAS = ['≤ -4σ', '-3σ a -4σ', '-2σ a -3σ', '-1σ a -2σ', '-1σ a +1σ', '+1σ a +2σ', '+2σ a +3σ', '≥ +3σ'];
const COLOR_K = { '-4': '#c8202d', '-3': '#c8202d', '-2': '#d29922', '-1': '#d29922', 0: 'var(--accent)', 1: '#2da44e', 2: '#2da44e', 3: '#3b82f6', 4: '#3b82f6' };

const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
export const fmt = (v, d = 2) => (v == null ? '—' : Number(v).toLocaleString('es-CL', { minimumFractionDigits: d, maximumFractionDigits: d }));

export const claseBanda = (b) => (b.startsWith('≤ -4') || b.startsWith('-3σ a') ? 'bad' : b.startsWith('-2σ a') ? 'warn' : b.startsWith('≥') || b.startsWith('+2σ') ? 'info' : 'good');

// Clave del z de referencia: en ETF (índices exponenciales) el ranking usa el z logarítmico.
export const claveZ = (etf) => (etf ? 'z_log' : 'z');

// Horizontes del canal en años; el de 10 es el completo y los demás usan solo las últimas sesiones con su propia regresión.
export const HORIZONTES = [10, 5, 3, 1];

// Sesiones que pide cada horizonte (las mismas del backend); con menos historia el canal se recorta y su z repite el de otro horizonte.
const SESIONES = { 10: 2500, 5: 1250, 3: 750, 1: 250 };

// Un instrumento sin historia suficiente para el horizonte h no cuenta como señal en ese horizonte.
export const historiaCorta = (r, h) => r.sesiones < SESIONES[h];

// Señal -3σ válida: z en la banda inferior y con la historia que pide el horizonte.
export const senal = (r, h) => !historiaCorta(r, h) && datosCaja(r, h).z <= -3;

// Filas que cumplen los filtros de la tabla; sig es '', 'c10', 'c5', 'c3', 'c1' o 'any'.
export function filtrar(rows, f) {
  const q = (f.q || '').trim().toLowerCase();
  const sig = (r) => (f.sig === 'any' ? HORIZONTES.some((h) => senal(r, h)) : /^c\d+$/.test(f.sig) ? senal(r, Number(f.sig.slice(1))) : true);
  return rows.filter(
    (r) =>
      (!q || r.ticker.toLowerCase().includes(q) || r.name.toLowerCase().includes(q)) &&
      (!f.sector || r.sector === f.sector) &&
      (!f.banda || r.banda === f.banda) &&
      sig(r) &&
      (!f.alcista10 || !r.bajista) &&
      (!f.alcista5 || r.slope5_yr_pct >= 0) &&
      (!f.alcista3 || r.slope3_yr_pct >= 0) &&
      (!f.alcista1 || r.slope1_yr_pct >= 0),
  );
}

// Orden por columna con los valores nulos siempre al final; dir 1 = ascendente.
export function ordenar(rows, key, dir) {
  return [...rows].sort((a, b) => {
    const x = a[key];
    const y = b[key];
    if (x == null) return 1;
    if (y == null) return -1;
    return (x > y ? 1 : x < y ? -1 : 0) * dir;
  });
}

// Tramo de la serie que corresponde al canal de h años (10 = completo, el resto = últimas sesiones con su propia regresión).
export function recortar(s, h) {
  if (h === 10) return s;
  const ini = s[`s${h}`];
  const i0 = s.x.findIndex((x) => x >= ini);
  return { x: s.x.slice(i0).map((x) => x - ini), c: s.c.slice(i0), d: s.d.slice(i0), a: s[`a${h}`], b: s[`b${h}`], sd: s[`sd${h}`] };
}

// SVG del canal: franjas de color entre bandas, líneas a -4σ…+4σ, regresión central y precio.
export function svgCanal(serie, ticker, h) {
  const s = recortar(serie, h);
  const n = s.x[s.x.length - 1];
  const W = 640, H = 400, L = 58, R = 44, T = 14, B = 30;
  const mid = (x) => s.a + s.b * x;
  const banda = (k, x) => mid(x) + k * s.sd;
  const lo0 = Math.min(...s.c, banda(-4, 0), banda(-4, n));
  const hi0 = Math.max(...s.c, banda(4, 0), banda(4, n));
  const pad = (hi0 - lo0) * 0.03;
  const lo = lo0 - pad;
  const hi = hi0 + pad;
  const X = (x) => L + (x / n) * (W - L - R);
  const Y = (v) => T + ((hi - v) / (hi - lo)) * (H - T - B);
  const franja = (k1, k2, cls) => `<polygon class="${cls}" points="${X(0)},${Y(banda(k1, 0))} ${X(n)},${Y(banda(k1, n))} ${X(n)},${Y(banda(k2, n))} ${X(0)},${Y(banda(k2, 0))}"/>`;
  let g = franja(-4, -3, 'dv-f-rojo') + franja(-3, -2, 'dv-f-ambar') + franja(-2, 2, 'dv-f-centro') + franja(2, 3, 'dv-f-verde') + franja(3, 4, 'dv-f-azul');
  for (let i = 0; i <= 4; i++) {
    const v = lo + ((hi - lo) * i) / 4;
    g += `<line class="dv-grid" x1="${L}" x2="${W - R}" y1="${Y(v)}" y2="${Y(v)}"/><text x="${L - 8}" y="${Y(v) + 5}" text-anchor="end">${fmt(v, 0)}</text>`;
  }
  for (let k = -4; k <= 4; k++) {
    const ext = Math.abs(k) >= 3;
    const dash = k === 0 ? '' : ` stroke-dasharray="${ext ? '6 3' : '4 4'}"`;
    g += `<line x1="${X(0)}" y1="${Y(banda(k, 0))}" x2="${X(n)}" y2="${Y(banda(k, n))}" stroke="${COLOR_K[k]}" stroke-width="${k === 0 ? 2.4 : ext ? 1.6 : 1}"${dash}/>`;
    g += `<text class="dv-k" x="${W - R + 5}" y="${Y(banda(k, n)) + 4}" fill="${COLOR_K[k]}">${k > 0 ? '+' : ''}${k}σ</text>`;
  }
  g += `<polyline class="dv-precio" fill="none" points="${s.x.map((x, i) => `${X(x).toFixed(1)},${Y(s.c[i]).toFixed(1)}`).join(' ')}"/>`;
  g += `<circle class="dv-punto" cx="${X(n)}" cy="${Y(s.c[s.c.length - 1])}" r="5"/>`;
  [0, 0.25, 0.5, 0.75, 1].forEach((p, j) => {
    const i = Math.round(p * (s.d.length - 1));
    g += `<text x="${X(s.x[i])}" y="${H - 8}" text-anchor="${j === 0 ? 'start' : j === 4 ? 'end' : 'middle'}">${s.d[i].slice(0, 7)}</text>`;
  });
  return `<svg class="dv-svg" viewBox="0 0 ${W} ${H}" role="img" aria-label="Canal de ${h} años de ${esc(ticker)}">${g}</svg>`;
}

// Barra del z en la tabla: lado desde el centro, ancho en % y color.
export const zbar = (z) => {
  const c = Math.max(-4, Math.min(4, z));
  const color = z <= -3 ? '#c8202d' : z < 0 ? '#d29922' : z >= 3 ? '#3b82f6' : '#2da44e';
  return { lado: c < 0 ? 'right' : 'left', ancho: (Math.abs(c) / 4) * 50, color };
};

// Columnas de la tabla: clave, rótulo, texto (alineado a la izquierda) y ayuda.
export function columnas(etf, moneda) {
  const cols = [
    ['rank', '#', 0], ['ticker', 'Ticker', 1], ['name', etf ? 'Nombre' : 'Empresa', 1], ['sector', etf ? 'Categoría' : 'Sector', 1],
    ['mcap_bn', moneda === 'CLP' ? 'Mkt cap (mil MM $)' : 'Mkt cap (MM)', 0], ['close', 'Precio', 0],
    ['z', 'z 10a', 0], ['z5', 'z 5a', 0], ['z3', 'z 3a', 0], ['z1', 'z 1a', 0], ['z_log', 'z log', 0], ['banda', 'Banda', 1],
    ['m3', '-3σ', 0], ['dist_m3_pct', 'Dist. -3σ %', 0], ['m4', '-4σ', 0], ['dist_m4_pct', 'Dist. -4σ %', 0], ['slope_yr_pct', 'Tend. %/año', 0],
  ];
  return etf ? cols.filter((c) => c[0] !== 'mcap_bn') : cols;
}

// Clase de la celda de una fila para la columna [clave, rótulo, texto].
export function claseCelda(r, [k, , texto]) {
  const v = r[k];
  let cls = texto ? '' : 'r';
  if (['z', 'z5', 'z3', 'z1', 'z_log'].includes(k) && v <= -3) cls += ' neg';
  else if (k === 'z' && v >= 3) cls += ' pos';
  if (k === 'ticker') cls += ' strong';
  if (k === 'name') cls += ' name';
  if ((k === 'dist_m3_pct' || k === 'dist_m4_pct') && v != null && v > 0) cls += ' neg';
  return cls.trim();
}

// Texto de las celdas numéricas (las de texto, banda, z y rank se pintan aparte).
export const textoNumerico = (r, k) => fmt(r[k], k === 'mcap_bn' || k.includes('pct') || k === 'slope_yr_pct' ? 1 : 2);

// Datos de la caja de un canal de h años (10, 5, 3 o 1) para una fila.
export function datosCaja(r, h) {
  if (h === 10) return { z: r.z, banda: r.banda, pendiente: r.slope_yr_pct, m3: r.m3, m4: r.m4, bajista: r.bajista, corta: historiaCorta(r, 10) };
  const sufijo = String(h);
  return {
    z: r[`z${sufijo}`],
    banda: r[`banda${sufijo}`],
    pendiente: r[`slope${sufijo}_yr_pct`],
    m3: r[`m3_${sufijo}`],
    m4: r[`m4_${sufijo}`],
    bajista: r[`slope${sufijo}_yr_pct`] < 0,
    corta: historiaCorta(r, h),
  };
}

// Canal de desviación estándar: baja desviacion/<universo>/index.json, arma el resumen, las señales -3σ, el ranking filtrable y,
// al elegir un instrumento, baja su serie (desviacion/<universo>/series/<TICKER>.json) y dibuja los canales de 10 y 5 años.
// Los colores salen de las variables CSS del sitio, así que sigue el tema claro / oscuro.
// Portado de desviacion_standard/plantilla.html.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import './pager.js';
import { fetchJSON } from './fetch-json.js';

const PAG = 50;
const BANDAS = ['≤ -4σ', '-3σ a -4σ', '-2σ a -3σ', '-1σ a -2σ', '-1σ a +1σ', '+1σ a +2σ', '+2σ a +3σ', '≥ +3σ'];
const COLOR_K = { '-4': '#c8202d', '-3': '#c8202d', '-2': '#d29922', '-1': '#d29922', 0: 'var(--accent)', 1: '#2da44e', 2: '#2da44e', 3: '#3b82f6', 4: '#3b82f6' };

const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
export const fmt = (v, d = 2) => (v == null ? '—' : Number(v).toLocaleString('es-CL', { minimumFractionDigits: d, maximumFractionDigits: d }));

export const claseBanda = (b) => (b.startsWith('≤ -4') || b.startsWith('-3σ a') ? 'bad' : b.startsWith('-2σ a') ? 'warn' : b.startsWith('≥') || b.startsWith('+2σ') ? 'info' : 'good');

// Clave del z de referencia: en ETF (índices exponenciales) el ranking usa el z logarítmico.
export const claveZ = (etf) => (etf ? 'z_log' : 'z');

// Filas que cumplen los filtros de la tabla; sig es '', 'c10', 'c5' o 'any'.
export function filtrar(rows, f) {
  const q = (f.q || '').trim().toLowerCase();
  const sig = (r) => (f.sig === 'c10' ? r.z <= -3 : f.sig === 'c5' ? r.z5 <= -3 : f.sig === 'any' ? r.z <= -3 || r.z5 <= -3 : true);
  return rows.filter(
    (r) =>
      (!q || r.ticker.toLowerCase().includes(q) || r.name.toLowerCase().includes(q)) &&
      (!f.sector || r.sector === f.sector) &&
      (!f.banda || r.banda === f.banda) &&
      sig(r) &&
      (!f.alcista10 || !r.bajista) &&
      (!f.alcista5 || r.slope5_yr_pct >= 0),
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

// Tramo de la serie que corresponde al canal de h años (10 = completo, 5 = últimas sesiones con su propia regresión).
export function recortar(s, h) {
  if (h !== 5) return s;
  const i0 = s.x.findIndex((x) => x >= s.s5);
  return { x: s.x.slice(i0).map((x) => x - s.s5), c: s.c.slice(i0), d: s.d.slice(i0), a: s.a5, b: s.b5, sd: s.sd5 };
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

function caja(r, h, serie) {
  const z = h === 5 ? r.z5 : r.z;
  const b = h === 5 ? r.banda5 : r.banda;
  const sl = h === 5 ? r.slope5_yr_pct : r.slope_yr_pct;
  const m3 = h === 5 ? r.m3_5 : r.m3;
  const m4 = h === 5 ? r.m4_5 : r.m4;
  const bajista = h === 10 ? r.bajista : r.slope5_yr_pct < 0;
  const corta = h === 10 && r.historia_corta ? ` · historia corta (${r.sesiones} sesiones)` : '';
  return `<div class="dv-caja">
    <div class="dv-caja-top"><div><div class="dv-cap">Canal de ${h} años</div><strong class="dv-tk">${esc(r.ticker)}</strong> <span>${esc(r.name)}</span></div><span class="pill ${claseBanda(b)}">${esc(b)}</span></div>
    <p class="muted dv-meta">${esc(r.sector)} · Tendencia ${fmt(sl, 1)}% anual${bajista ? ' · <b class="dv-dn">▼ bajista</b>' : ''}${corta}</p>
    <div class="dv-stats">
      <div><span>Precio</span><b>${fmt(r.close)}</b></div>
      <div><span>z</span><b class="${z <= -3 ? 'neg' : ''}">${fmt(z)}</b></div>
      <div><span>Banda -3σ</span><b>${m3 > 0 ? fmt(m3) : '—'}</b></div>
      <div><span>Banda -4σ</span><b>${m4 > 0 ? fmt(m4) : '—'}</b></div>
    </div>
    ${serie ? svgCanal(serie, r.ticker, h) : '<p class="muted">No se pudo cargar el gráfico.</p>'}
    <p class="dv-leyenda muted"><span><i class="l-precio"></i>Precio</span><span><i class="l-reg"></i>Regresión</span><span><i class="l-ambar"></i>-1σ / -2σ</span><span><i class="l-rojo"></i>-3σ / -4σ</span><span><i class="l-verde"></i>+1σ / +2σ</span><span><i class="l-azul"></i>+3σ / +4σ</span></p>
  </div>`;
}

const zbar = (z) => {
  const c = Math.max(-4, Math.min(4, z));
  const col = z <= -3 ? '#c8202d' : z < 0 ? '#d29922' : z >= 3 ? '#3b82f6' : '#2da44e';
  return `<span class="dv-zb"><i style="${c < 0 ? 'right' : 'left'}:50%;width:${(Math.abs(c) / 4) * 50}%;background:${col}"></i></span>`;
};

// Columnas de la tabla: clave, rótulo, texto (alineado a la izquierda) y ayuda.
function columnas(etf, moneda) {
  const cols = [
    ['rank', '#', 0], ['ticker', 'Ticker', 1], ['name', etf ? 'Nombre' : 'Empresa', 1], ['sector', etf ? 'Categoría' : 'Sector', 1],
    ['mcap_bn', moneda === 'CLP' ? 'Mkt cap (mil MM $)' : 'Mkt cap (MM)', 0], ['close', 'Precio', 0],
    ['z', 'z 10a', 0], ['z5', 'z 5a', 0], ['z_log', 'z log', 0], ['banda', 'Banda', 1],
    ['m3', '-3σ', 0], ['dist_m3_pct', 'Dist. -3σ %', 0], ['m4', '-4σ', 0], ['dist_m4_pct', 'Dist. -4σ %', 0], ['slope_yr_pct', 'Tend. %/año', 0],
  ];
  return etf ? cols.filter((c) => c[0] !== 'mcap_bn') : cols;
}

function celda(r, [k, , texto]) {
  const v = r[k];
  let cls = texto ? '' : 'r';
  if (['z', 'z5', 'z_log'].includes(k) && v <= -3) cls += ' neg';
  else if (k === 'z' && v >= 3) cls += ' pos';
  if (k === 'ticker') cls += ' strong';
  if (k === 'name') cls += ' name';
  if ((k === 'dist_m3_pct' || k === 'dist_m4_pct') && v != null && v > 0) cls += ' neg';
  let txt;
  if (k === 'banda') txt = `<span class="pill ${claseBanda(v)}">${esc(v)}</span>`;
  else if (k === 'z' || k === 'z5') txt = `<span class="dv-zc">${fmt(v)}${zbar(v)}</span>`;
  else if (texto) txt = esc(v);
  else if (k === 'rank') txt = v;
  else txt = fmt(v, k === 'mcap_bn' || k.includes('pct') || k === 'slope_yr_pct' ? 1 : 2);
  if (k === 'ticker' && r.bajista) txt += ' <span class="dv-dn" title="Tendencia bajista">▼</span>';
  return `<td class="${cls.trim()}">${txt}</td>`;
}

const $ = (id) => document.getElementById(id);

export function iniciar() {
  const raiz = $('dv');
  if (!raiz) return;
  const universos = JSON.parse(raiz.dataset.universos || '[]');
  let U = null; // universo cargado: { rows, etf, moneda, N, generado, label }
  let sel = '';
  let orden = { k: 'z', dir: 1 };
  let pg = 0;
  let cargaId = 0;

  const filtros = () => ({
    q: $('dv-q').value, sector: $('dv-fs').value, banda: $('dv-fb').value, sig: $('dv-fm').value,
    alcista10: $('dv-fd').checked, alcista5: $('dv-fd5').checked,
  });

  async function mostrar(ticker, desplazar = true) {
    const r = U.rows.find((x) => x.ticker === ticker);
    if (!r) return;
    sel = ticker;
    const id = ++cargaId;
    const universo = U.id;
    const serie = await fetchJSON(`desviacion/${universo}/series/${encodeURIComponent(ticker)}.json`);
    if (id !== cargaId) return;
    $('dv-detalle').innerHTML = `<div class="dv-par">${caja(r, 10, serie)}${caja(r, 5, serie)}</div>`;
    marcar();
    if (desplazar) $('dv-detalle').scrollIntoView({ behavior: 'smooth', block: 'start' });
  }

  function marcar() {
    document.querySelectorAll('#dv-tabla tr[data-t]').forEach((tr) => tr.classList.toggle('marked', tr.dataset.t === sel));
    document.querySelectorAll('.dv-chip').forEach((c) => c.classList.toggle('on', c.dataset.t === sel));
  }

  function dibujarTabla() {
    const cols = columnas(U.etf, U.moneda);
    const filas = ordenar(filtrar(U.rows, filtros()), orden.k, orden.dir);
    const pags = Math.max(1, Math.ceil(filas.length / PAG));
    pg = Math.min(pg, pags - 1);
    const vis = filas.slice(pg * PAG, (pg + 1) * PAG);
    $('dv-tabla').tHead.innerHTML = `<tr>${cols.map((c) => `<th class="${c[2] ? '' : 'r'}" aria-sort="${orden.k === c[0] ? (orden.dir > 0 ? 'ascending' : 'descending') : 'none'}"><button type="button" class="sort" data-k="${c[0]}">${c[1]}<span class="arrow">${orden.k === c[0] ? (orden.dir > 0 ? ' ▲' : ' ▼') : ''}</span></button></th>`).join('')}</tr>`;
    $('dv-tabla').tBodies[0].innerHTML = vis.length
      ? vis.map((r) => `<tr data-t="${esc(r.ticker)}">${cols.map((c) => celda(r, c)).join('')}</tr>`).join('')
      : `<tr><td colspan="${cols.length}">Sin resultados para estos filtros.</td></tr>`;
    window.renderPager($('dv-pager'), { page: pg, size: PAG, total: filas.length });
    marcar();
  }

  function resumen() {
    const rows = U.rows;
    const noun = U.etf ? 'ETF' : 'acciones';
    const c10 = rows.filter((r) => r.z <= -3);
    const c5 = rows.filter((r) => r.z5 <= -3);
    const cualquiera = rows.filter((r) => r.z <= -3 || r.z5 <= -3);
    const zk = claveZ(U.etf);
    const barata = rows.reduce((a, b) => (b[zk] < a[zk] ? b : a), rows[0]);
    $('dv-sello').innerHTML = `Datos al <b>${esc(U.generado)}</b> · <b>${rows.length}</b> ${noun} · canal de <b>${U.N}</b> sesiones` + (U.moneda === 'CLP' ? ' · precios en pesos chilenos' : '');
    const tarjetas = [
      ['', 'Universo analizado', rows.length, `${noun} con historia suficiente`],
      ['c10', '-3σ a 10 años', c10.length, `${noun} tocando la banda inferior`],
      ['c5', '-3σ a 5 años', c5.length, `${noun} tocando la banda inferior`],
      ['barata', 'Más barata hoy', esc(barata.ticker), `${U.etf ? 'z log' : 'z'} ${fmt(barata[zk])} a 10 años`],
    ];
    $('dv-kpis').innerHTML = tarjetas.map(([k, t, n, d]) => `<button type="button" class="item dv-kpi${k.startsWith('c') ? ' bad' : ''}" data-k="${k}"><strong>${t}</strong><span class="dv-n">${n}</span><span class="muted">${d}</span></button>`).join('');
    $('dv-chips').innerHTML = cualquiera.length
      ? cualquiera.map((r) => `<button type="button" class="dv-chip" data-t="${esc(r.ticker)}"><b>${esc(r.ticker)}</b><small>${[r.z <= -3 ? `10a ${fmt(r.z)}` : '', r.z5 <= -3 ? `5a ${fmt(r.z5)}` : ''].filter(Boolean).join(' · ')}</small></button>`).join('')
      : `<p class="muted">Hoy ${U.etf ? 'ningún ETF' : 'ninguna acción'} toca -3σ en el canal de 10 ni de 5 años.</p>`;
    return cualquiera.length ? cualquiera[0].ticker : barata.ticker;
  }

  async function cargar(id) {
    const datos = await fetchJSON(`desviacion/${id}/index.json`);
    $('dv-estado').textContent = datos ? '' : 'No se pudo cargar este universo.';
    $('dv-contenido').hidden = !datos;
    if (!datos) return;
    U = datos;
    orden = { k: claveZ(U.etf), dir: 1 };
    pg = 0;
    $('dv-q').value = $('dv-fm').value = $('dv-fs').value = $('dv-fb').value = '';
    $('dv-fd').checked = $('dv-fd5').checked = false;
    const sectores = [...new Set(U.rows.map((r) => r.sector))].sort();
    $('dv-fs').innerHTML = `<option value="">Todos ${U.etf ? 'las categorías' : 'los sectores'}</option>` + sectores.map((s) => `<option value="${esc(s)}">${esc(s)}</option>`).join('');
    $('dv-fb').innerHTML = '<option value="">Todas las bandas</option>' + BANDAS.map((b) => `<option>${b}</option>`).join('');
    $('dv-nota-etf').hidden = !U.etf;
    $('dv-nota-clp').hidden = U.moneda !== 'CLP';
    const inicial = resumen();
    dibujarTabla();
    sel = '';
    mostrar(inicial, false);
  }

  $('dv-universos').addEventListener('click', (e) => {
    const b = e.target.closest('button[data-u]');
    if (!b) return;
    document.querySelectorAll('#dv-universos button').forEach((x) => {
      x.classList.toggle('active', x === b);
      x.setAttribute('aria-selected', String(x === b));
    });
    cargar(b.dataset.u);
  });
  $('dv-kpis').addEventListener('click', (e) => {
    const b = e.target.closest('button[data-k]');
    if (!b) return;
    if (b.dataset.k === 'barata') {
      const zk = claveZ(U.etf);
      mostrar(U.rows.reduce((a, r) => (r[zk] < a[zk] ? r : a), U.rows[0]).ticker);
      return;
    }
    $('dv-q').value = $('dv-fs').value = $('dv-fb').value = '';
    $('dv-fd').checked = $('dv-fd5').checked = false;
    $('dv-fm').value = b.dataset.k;
    pg = 0;
    dibujarTabla();
    $('dv-tabla').scrollIntoView({ behavior: 'smooth', block: 'start' });
  });
  $('dv-chips').addEventListener('click', (e) => {
    const b = e.target.closest('button[data-t]');
    if (b) mostrar(b.dataset.t);
  });
  $('dv-tabla').addEventListener('click', (e) => {
    const s = e.target.closest('button.sort');
    if (s) {
      orden = { k: s.dataset.k, dir: orden.k === s.dataset.k ? -orden.dir : 1 };
      pg = 0;
      dibujarTabla();
      return;
    }
    const tr = e.target.closest('tr[data-t]');
    if (tr) mostrar(tr.dataset.t);
  });
  $('dv-pager').addEventListener('click', (e) => {
    const go = e.target.closest('button[data-go]')?.dataset.go;
    if (!go) return;
    const total = filtrar(U.rows, filtros()).length;
    const ultima = Math.max(0, Math.ceil(total / PAG) - 1);
    pg = go === 'first' ? 0 : go === 'prev' ? pg - 1 : go === 'next' ? pg + 1 : ultima;
    dibujarTabla();
    $('dv-tabla').scrollIntoView({ block: 'start' });
  });
  ['dv-q', 'dv-fs', 'dv-fb', 'dv-fm', 'dv-fd', 'dv-fd5'].forEach((id) =>
    $(id).addEventListener('input', () => {
      pg = 0;
      dibujarTabla();
    }),
  );

  const primero = universos.find((u) => u.Selected) || universos[0];
  if (primero) cargar(primero.ID);
}

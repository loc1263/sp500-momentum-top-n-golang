// Pruebas de visor.js: baja el JSON de cada sección y pinta solo la página actual; paginación, orden, filtros, cambio de sección,
// escapado del texto y marca de fila.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const COLS = ['ticker', 'nombre', 'ret_1m'];

function seccion(id, n, nombre = (i) => `Empresa ${i}`) {
  const rows = Array.from({ length: n }, (_, i) => [`T${String(i + 1).padStart(2, '0')}`, nombre(i + 1), i + 1]);
  return {
    id, cols: COLS, text: [true, true, false], search: [0, 1], rows,
    cells: rows.map((r) => [
      { t: r[0], c: '', h: `https://stockanalysis.com/stocks/${r[0].toLowerCase()}/` },
      { t: r[1], c: 'name', n: r[1] },
      { t: `${r[2]}.0%`, c: 'pos r' },
    ]),
  };
}

const wrap = (id, hidden) => `<div class="wrap" data-sec="${id}"${hidden ? ' hidden' : ''}><table><thead>
  <tr>${COLS.map((c, j) => `<th aria-sort="none"><button type="button" class="sort" data-col="${j}">${c}<span class="arrow"></span></button></th>`).join('')}</tr>
  <tr class="filters"><th><input data-col="ticker" data-key="text"></th><th></th><th><input type="number" data-col="ret_1m" data-key="min"><input type="number" data-col="ret_1m" data-key="max"></th></tr>
  </thead><tbody><tr class="empty"><td colspan="3">Cargando…</td></tr></tbody></table></div>`;

function montar(datos) {
  document.body.innerHTML = `<div id="visor" data-date="2026-11-18">
    <div class="seg"><button data-count="30" class="active">Acciones (<span class="n">30</span>)</button><button data-count="2">ETF (<span class="n">2</span>)</button></div>
    <input id="q"><button id="clear" hidden>Limpiar (<span id="clear-n">0</span>)</button><button id="csv">CSV</button>
    ${wrap('acciones', false)}${wrap('etf', true)}<nav class="pager" id="pager" hidden></nav></div>`;
  globalThis.fetch = vi.fn(async (url) => {
    const id = String(url).replace(/^visor\//, '').replace(/\.json$/, '');
    return datos[id] ? { ok: true, json: async () => datos[id] } : { ok: false };
  });
}

const esperar = () => new Promise((r) => setTimeout(r, 20));
const tickers = () => [...document.querySelectorAll('.wrap:not([hidden]) tbody tr[data-i]')].map((tr) => tr.cells[0].textContent);
const click = (el) => el.dispatchEvent(new MouseEvent('click', { bubbles: true }));
const sortBtn = (j) => document.querySelectorAll('.wrap:not([hidden]) .sort')[j];

async function iniciar(datos) {
  vi.resetModules();
  montar(datos);
  await import('./visor.js');
  await esperar();
}

// visor.js escucha en document: se quitan esos escuchadores al terminar cada prueba para que no actúen sobre la siguiente.
const escuchadores = [];
const agregar = document.addEventListener.bind(document);

describe('visor.js', () => {
  beforeEach(() => {
    document.body.innerHTML = '';
    document.addEventListener = (tipo, fn, ...resto) => {
      escuchadores.push([tipo, fn]);
      agregar(tipo, fn, ...resto);
    };
  });

  afterEach(() => {
    document.addEventListener = agregar;
    escuchadores.splice(0).forEach(([tipo, fn]) => document.removeEventListener(tipo, fn));
  });

  it('pinta solo la primera página de la sección y el contador de la pestaña', async () => {
    await iniciar({ acciones: seccion('acciones', 30), etf: seccion('etf', 2) });
    expect(tickers()).toHaveLength(12);
    expect(tickers()[0]).toBe('T01');
    expect(document.querySelector('.seg .n').textContent).toBe('30');
    expect(document.querySelectorAll('tr.empty')[0].hidden).toBe(true);
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(document.querySelector('#pager').hidden).toBe(false);
  });

  it('pagina con los botones del paginador', async () => {
    await iniciar({ acciones: seccion('acciones', 30) });
    click(document.querySelector('[data-go="next"]'));
    expect(tickers()[0]).toBe('T13');
    click(document.querySelector('[data-go="last"]'));
    expect(tickers()).toEqual(['T25', 'T26', 'T27', 'T28', 'T29', 'T30']);
  });

  it('ordena por columna numérica y de texto', async () => {
    await iniciar({ acciones: seccion('acciones', 30) });
    click(sortBtn(2));
    expect(tickers()[0]).toBe('T30');
    click(sortBtn(2));
    expect(tickers()[0]).toBe('T01');
    click(sortBtn(0));
    expect(tickers()[0]).toBe('T01');
    click(sortBtn(0));
    expect(tickers()[0]).toBe('T30');
  });

  it('busca varios tickers y filtra por rango', async () => {
    await iniciar({ acciones: seccion('acciones', 30) });
    const q = document.querySelector('#q');
    q.value = 't03, t07';
    q.dispatchEvent(new Event('input', { bubbles: true }));
    expect(tickers()).toEqual(['T03', 'T07']);
    q.value = '';
    q.dispatchEvent(new Event('input', { bubbles: true }));
    const min = document.querySelector('.wrap:not([hidden]) input[data-key="min"]');
    min.value = '28';
    min.dispatchEvent(new Event('input', { bubbles: true }));
    expect(tickers()).toEqual(['T28', 'T29', 'T30']);
    expect(document.querySelector('#clear').hidden).toBe(false);
    expect(document.querySelector('.seg .n').textContent).toBe('3');
  });

  it('cambia de sección bajando su JSON una sola vez', async () => {
    await iniciar({ acciones: seccion('acciones', 30), etf: seccion('etf', 2) });
    const botones = document.querySelectorAll('.seg button');
    click(botones[1]);
    await esperar();
    expect(tickers()).toEqual(['T01', 'T02']);
    expect(botones[1].querySelector('.n').textContent).toBe('2');
    expect(botones[0].querySelector('.n').textContent).toBe('30');
    click(botones[0]);
    await esperar();
    click(botones[1]);
    await esperar();
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('escapa el texto de las celdas', async () => {
    await iniciar({ acciones: seccion('acciones', 2, () => '<img src=x onerror="window.hackeado=1"> & Co') });
    expect(document.querySelector('tbody img')).toBeNull();
    expect(document.querySelector('tbody tr[data-i]').cells[1].textContent).toBe('<img src=x onerror="window.hackeado=1"> & Co');
    expect(window.hackeado).toBeUndefined();
  });

  it('marca una fila y la conserva al paginar', async () => {
    await iniciar({ acciones: seccion('acciones', 30) });
    click(document.querySelector('tbody tr[data-i="2"]'));
    expect(document.querySelector('tr.marked').cells[0].textContent).toBe('T03');
    click(document.querySelector('[data-go="next"]'));
    expect(document.querySelector('tr.marked')).toBeNull();
    click(document.querySelector('[data-go="prev"]'));
    expect(document.querySelector('tr.marked').cells[0].textContent).toBe('T03');
    click(document.querySelector('tr.marked'));
    expect(document.querySelector('tr.marked')).toBeNull();
  });

  it('avisa si no se pudo bajar la sección', async () => {
    await iniciar({});
    expect(tickers()).toHaveLength(0);
    const vacia = document.querySelector('tr.empty');
    expect(vacia.hidden).toBe(false);
    expect(vacia.textContent).toContain('No se pudieron cargar');
  });
});

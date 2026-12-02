// Pruebas de table.js: tablas con las filas en un JSON (data-src) y tablas con las filas en el HTML; paginación, orden, filtros,
// vistas de columnas, escapado y avisos de carga.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { beforeEach, describe, expect, it, vi } from 'vitest';

const THEAD = `<thead><tr>
  <th data-type="text"><button type="button" class="sort">Nombre<span class="arrow"></span></button></th>
  <th data-type="num" data-dir="desc"><button type="button" class="sort">Valor<span class="arrow"></span></button></th>
  <th data-type="num" data-views="v2"><button type="button" class="sort">Extra<span class="arrow"></span></button></th>
</tr></thead>`;

const CONTROLS = `<div class="tfilters">
  <select data-filter="cat"><option value="">Todos</option><option>A</option><option>B</option></select>
  <input type="search" data-search>
  <input type="checkbox" data-filter-bool="scored">
  <select data-view><option value="v1" selected>1</option><option value="v2">2</option></select>
  <span data-count></span></div>`;

const EMPTY = '<tr class="empty" hidden><td colspan="3">Ninguno coincide.</td></tr>';

const cell = (t, extra = {}) => ({ t, ...extra });
const fila = (nombre, valor, cat, { scored = '1', extra = '9', q } = {}) => ({
  q: q ?? `${nombre} ${cat}`.toLowerCase(),
  a: { cat, scored },
  k: [cell(nombre, { c: 'name' }), cell(`${valor} u`, { c: 'r', v: valor === null ? '' : String(valor) }), cell(extra, { w: 'v2', c: 'r', v: extra })],
});

const FILAS = [
  fila('Alfa', 5, 'A'), fila('Beta', 20, 'B'), fila('Gamma', 1, 'A', { scored: '0' }), fila('Delta', null, 'B'), fila('Epsilon', 12, 'A'),
];

function montarJson(datos, { src = 'tablas/x.json', size = 2 } = {}) {
  document.body.innerHTML = `<div data-table data-page-size="${size}" data-src="${src}">${CONTROLS}<div class="wrap"><table>${THEAD}<tbody>${EMPTY}</tbody></table></div><nav class="pager" hidden></nav></div>`;
  globalThis.fetch = vi.fn(async (url) => (datos ? { ok: true, json: async () => datos } : { ok: false, url }));
}

const esperar = () => new Promise((r) => setTimeout(r, 20));
const nombres = () => [...document.querySelectorAll('tbody tr[data-row]:not([hidden])')].map((tr) => tr.cells[0].textContent);
const click = (el) => el.dispatchEvent(new MouseEvent('click', { bubbles: true }));
const cambiar = (el, valor) => {
  if (valor !== undefined) el.value = valor;
  el.dispatchEvent(new Event(el.tagName === 'INPUT' && el.type === 'search' ? 'input' : 'change', { bubbles: true }));
};
const sortBtn = (j) => document.querySelectorAll('thead .sort')[j];

async function iniciar() {
  vi.resetModules();
  await import('./table.js');
  await esperar();
}

describe('table.js con las filas en un JSON', () => {
  beforeEach(() => {
    document.body.innerHTML = '';
  });

  it('muestra «Cargando…» y luego solo la primera página', async () => {
    montarJson({ rows: FILAS });
    let entregar;
    globalThis.fetch = vi.fn(() => new Promise((r) => (entregar = () => r({ ok: true, json: async () => ({ rows: FILAS }) }))));
    vi.resetModules();
    await import('./table.js');
    const vacia = document.querySelector('tr.empty');
    expect(vacia.hidden).toBe(false);
    expect(vacia.textContent).toBe('Cargando…');
    expect(document.querySelectorAll('tbody tr[data-row]')).toHaveLength(0);
    entregar();
    await esperar();
    expect(nombres()).toEqual(['Alfa', 'Beta']);
    expect(document.querySelector('[data-count]').textContent).toBe('5 de 5');
    expect(document.querySelector('tr.empty').hidden).toBe(true);
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(fetch.mock.calls[0][0]).toBe('tablas/x.json');
  });

  it('pagina', async () => {
    montarJson({ rows: FILAS });
    await iniciar();
    click(document.querySelector('[data-go="next"]'));
    expect(nombres()).toEqual(['Gamma', 'Delta']);
    click(document.querySelector('[data-go="last"]'));
    expect(nombres()).toEqual(['Epsilon']);
    expect(document.querySelectorAll('tbody tr[data-row]')).toHaveLength(1);
  });

  it('ordena por columna numérica (nulos al final) y de texto', async () => {
    montarJson({ rows: FILAS }, { size: 10 });
    await iniciar();
    click(sortBtn(1));
    expect(nombres()).toEqual(['Beta', 'Epsilon', 'Alfa', 'Gamma', 'Delta']);
    click(sortBtn(1));
    expect(nombres()).toEqual(['Gamma', 'Alfa', 'Epsilon', 'Beta', 'Delta']);
    click(sortBtn(0));
    expect(nombres()).toEqual(['Alfa', 'Beta', 'Delta', 'Epsilon', 'Gamma']);
  });

  it('filtra por selector, casilla y búsqueda', async () => {
    montarJson({ rows: FILAS }, { size: 10 });
    await iniciar();
    cambiar(document.querySelector('[data-filter="cat"]'), 'A');
    expect(nombres()).toEqual(['Alfa', 'Gamma', 'Epsilon']);
    expect(document.querySelector('[data-count]').textContent).toBe('3 de 5');
    const casilla = document.querySelector('[data-filter-bool]');
    casilla.checked = true;
    cambiar(casilla);
    expect(nombres()).toEqual(['Alfa', 'Epsilon']);
    cambiar(document.querySelector('[data-search]'), 'eps');
    expect(nombres()).toEqual(['Epsilon']);
    cambiar(document.querySelector('[data-search]'), 'zzz');
    expect(nombres()).toEqual([]);
    expect(document.querySelector('tr.empty').hidden).toBe(false);
    expect(document.querySelector('tr.empty').textContent).toBe('Ninguno coincide.');
  });

  it('muestra solo las columnas de la vista elegida', async () => {
    montarJson({ rows: FILAS });
    await iniciar();
    const extra = () => document.querySelector('tbody tr[data-row]').cells[2];
    expect(extra().hidden).toBe(true);
    const vista = document.querySelector('select[data-view]');
    cambiar(vista, 'v2');
    expect(extra().hidden).toBe(false);
    expect(document.querySelector('thead th[data-views]').hidden).toBe(false);
    cambiar(vista, 'v1');
    expect(extra().hidden).toBe(true);
  });

  it('escapa el texto y no deja enlaces peligrosos', async () => {
    const sucia = {
      h: 'javascript:alert(1)',
      k: [
        cell('<img src=x onerror="window.hackeado=1">', { h: 'https://stockanalysis.com/stocks/a/', x: true }),
        cell('1', { h: 'javascript:alert(2)', s: true }),
        cell('2', { m: '<svg class="spark"></svg>' }),
      ],
    };
    montarJson({ rows: [sucia, { k: [cell('Punto', { d: 'good', i: 'Bien' }), cell('N', { p: 'warn' }), cell('x', { s: true })] }] });
    await iniciar();
    expect(document.querySelector('tbody img')).toBeNull();
    expect(window.hackeado).toBeUndefined();
    const [a1, a2] = document.querySelectorAll('tbody a');
    expect(a1.textContent).toBe('<img src=x onerror="window.hackeado=1">');
    expect(a1.target).toBe('_blank');
    expect(a1.rel).toBe('noopener noreferrer');
    expect(a1.querySelector('strong')).not.toBeNull();
    expect(a2.getAttribute('href')).toBe('#');
    expect(document.querySelector('tbody tr').dataset.href).toBe('#');
    expect(document.querySelector('tbody .spark')).not.toBeNull();
    const fila2 = document.querySelectorAll('tbody tr[data-row]')[1];
    expect(fila2.querySelector('.dotv.good').title).toBe('Bien');
    expect(fila2.querySelector('.sr').textContent).toBe('Punto');
    expect(fila2.querySelector('.pill.warn').textContent).toBe('N');
    expect(fila2.cells[2].querySelector('strong').textContent).toBe('x');
  });

  it('avisa si no se pudo bajar el JSON', async () => {
    montarJson(null);
    await iniciar();
    const vacia = document.querySelector('tr.empty');
    expect(vacia.hidden).toBe(false);
    expect(vacia.textContent).toBe('No se pudieron cargar los datos de la tabla.');
    expect(nombres()).toEqual([]);
  });
});

describe('table.js con las filas en el HTML', () => {
  it('mantiene el comportamiento de las tablas chicas', async () => {
    const trs = ['Uno', 'Dos', 'Tres'].map((n, i) => `<tr data-row data-q="${n.toLowerCase()}" data-f-cat="${i % 2 ? 'B' : 'A'}"><td>${n}</td><td data-v="${3 - i}">${3 - i}</td><td>-</td></tr>`).join('');
    document.body.innerHTML = `<div data-table data-page-size="2">${CONTROLS}<table>${THEAD}<tbody>${trs}${EMPTY}</tbody></table><nav class="pager" hidden></nav></div>`;
    await iniciar();
    expect(nombres()).toEqual(['Uno', 'Dos']);
    expect(document.querySelectorAll('tbody tr[data-row][hidden]')).toHaveLength(1);
    click(document.querySelector('[data-go="next"]'));
    expect(nombres()).toEqual(['Tres']);
    click(sortBtn(1));
    expect(nombres()).toEqual(['Uno', 'Dos']);
    click(sortBtn(1));
    expect(nombres()).toEqual(['Tres', 'Dos']);
    cambiar(document.querySelector('[data-filter="cat"]'), 'B');
    expect(nombres()).toEqual(['Dos']);
    expect(document.querySelector('[data-count]').textContent).toBe('1 de 3');
  });
});

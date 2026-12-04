// Pruebas de DataTable: filas desde un JSON (src) y filas inline, paginación, orden, filtros, vistas de columnas, escapado y avisos.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';
import DataTable from './DataTable.vue';

const COLS = [
  { Label: 'Nombre', Num: false, Dir: 'asc' },
  { Label: 'Valor', Num: true, Dir: 'desc' },
  { Label: 'Extra', Num: true, Dir: 'desc', Views: 'v2' },
];

const cell = (t, extra = {}) => ({ t, ...extra });
const fila = (nombre, valor, cat, { scored = '1', extra = '9' } = {}) => ({
  q: `${nombre} ${cat}`.toLowerCase(),
  a: { cat, scored },
  k: [cell(nombre, { c: 'name' }), cell(`${valor} u`, { c: 'r', v: valor === null ? '' : String(valor) }), cell(extra, { w: 'v2', c: 'r', v: extra })],
});
const FILAS = [fila('Alfa', 5, 'A'), fila('Beta', 20, 'B'), fila('Gamma', 1, 'A', { scored: '0' }), fila('Delta', null, 'B'), fila('Epsilon', 12, 'A')];

const CONTROLES = `<div class="tfilters">
  <select v-model="params.state.filters.cat" data-filter="cat"><option value="">Todos</option><option>A</option><option>B</option></select>
  <input v-model="params.state.search" type="search" data-search>
  <input v-model="params.state.bools.scored" type="checkbox" data-filter-bool="scored">
  <select v-model="params.state.view" data-view><option value="v1">1</option><option value="v2">2</option></select>
  <span data-count>{{ params.count }}</span></div>`;

const crearRouter = () => createRouter({ history: createMemoryHistory(), routes: [{ path: '/:x(.*)*', component: { template: '<i/>' } }] });

// fetchJSON recuerda cada URL: cada prueba usa la suya.
let n = 0;

async function montar(datos, props = {}) {
  globalThis.fetch = vi.fn(async () => (datos ? { ok: true, json: async () => datos } : { ok: false }));
  const router = crearRouter();
  const w = mount(DataTable, {
    global: { plugins: [router] },
    props: { src: `tablas/x${++n}.json`, cols: COLS, pageSize: 2, initial: { filters: { cat: '' }, bools: { scored: false }, view: 'v1' }, emptyText: 'Ninguno coincide.', colspan: 3, ...props },
    slots: { controls: `<template #controls="params">${CONTROLES}</template>` },
  });
  await flushPromises();
  return { w, router };
}

const nombres = (w) => w.findAll('tbody tr[data-row]').map((tr) => tr.find('td').text());
const sortBtn = (w, j) => w.findAll('thead .sort')[j];

describe('DataTable con las filas en un JSON', () => {
  beforeEach(() => {
    document.body.innerHTML = '';
  });

  it('muestra «Cargando…» y luego solo la primera página', async () => {
    let entregar;
    globalThis.fetch = vi.fn(() => new Promise((r) => (entregar = () => r({ ok: true, json: async () => ({ rows: FILAS }) }))));
    const w = mount(DataTable, { global: { plugins: [crearRouter()] }, props: { src: 'tablas/lenta.json', cols: COLS, pageSize: 2, emptyText: 'Ninguno coincide.', colspan: 3 } });
    expect(w.find('tr.empty').attributes('hidden')).toBeUndefined();
    expect(w.find('tr.empty').text()).toBe('Cargando…');
    expect(w.findAll('tbody tr[data-row]')).toHaveLength(0);
    entregar();
    await flushPromises();
    expect(nombres(w)).toEqual(['Alfa', 'Beta']);
    expect(w.find('tr.empty').attributes('hidden')).toBeDefined();
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(fetch.mock.calls[0][0]).toBe('/tablas/lenta.json');
  });

  it('pagina con el paginador', async () => {
    const { w } = await montar({ rows: FILAS });
    expect(w.find('[data-count]').text()).toBe('5 de 5');
    expect(w.find('.pager .muted').text()).toBe('1–2 de 5');
    await w.find('[data-go="next"]').trigger('click');
    expect(nombres(w)).toEqual(['Gamma', 'Delta']);
    await w.find('[data-go="last"]').trigger('click');
    expect(nombres(w)).toEqual(['Epsilon']);
    expect(w.find('.pager .cur').text()).toBe('Página 3 de 3');
  });

  it('ordena por columna numérica (nulos al final) y de texto, con aria-sort y flecha', async () => {
    const { w } = await montar({ rows: FILAS }, { pageSize: 10 });
    await sortBtn(w, 1).trigger('click');
    expect(nombres(w)).toEqual(['Beta', 'Epsilon', 'Alfa', 'Gamma', 'Delta']);
    expect(w.findAll('thead th')[1].attributes('aria-sort')).toBe('descending');
    expect(sortBtn(w, 1).find('.arrow').text()).toBe('▼');
    await sortBtn(w, 1).trigger('click');
    expect(nombres(w)).toEqual(['Gamma', 'Alfa', 'Epsilon', 'Beta', 'Delta']);
    await sortBtn(w, 0).trigger('click');
    expect(nombres(w)).toEqual(['Alfa', 'Beta', 'Delta', 'Epsilon', 'Gamma']);
  });

  it('filtra por selector, casilla y búsqueda', async () => {
    const { w } = await montar({ rows: FILAS }, { pageSize: 10 });
    await w.find('[data-filter="cat"]').setValue('A');
    expect(nombres(w)).toEqual(['Alfa', 'Gamma', 'Epsilon']);
    expect(w.find('[data-count]').text()).toBe('3 de 5');
    await w.find('[data-filter-bool]').setValue(true);
    expect(nombres(w)).toEqual(['Alfa', 'Epsilon']);
    await w.find('[data-search]').setValue('eps');
    expect(nombres(w)).toEqual(['Epsilon']);
    await w.find('[data-search]').setValue('zzz');
    expect(nombres(w)).toEqual([]);
    expect(w.find('tr.empty').attributes('hidden')).toBeUndefined();
    expect(w.find('tr.empty').text()).toBe('Ninguno coincide.');
  });

  it('muestra solo las columnas de la vista elegida', async () => {
    const { w } = await montar({ rows: FILAS });
    const extra = () => w.find('tbody tr[data-row]').findAll('td')[2];
    expect(extra().attributes('hidden')).toBeDefined();
    expect(w.findAll('thead th')[2].attributes('hidden')).toBeDefined();
    await w.find('select[data-view]').setValue('v2');
    expect(extra().attributes('hidden')).toBeUndefined();
    expect(w.findAll('thead th')[2].attributes('hidden')).toBeUndefined();
    await w.find('select[data-view]').setValue('v1');
    expect(extra().attributes('hidden')).toBeDefined();
  });

  it('si se oculta la columna ordenada vuelve al orden de origen', async () => {
    const { w } = await montar({ rows: FILAS }, { pageSize: 10 });
    await w.find('select[data-view]').setValue('v2');
    await sortBtn(w, 2).trigger('click');
    await w.find('select[data-view]').setValue('v1');
    expect(nombres(w)).toEqual(['Alfa', 'Beta', 'Gamma', 'Delta', 'Epsilon']);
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
    const { w } = await montar({ rows: [sucia, { k: [cell('Punto', { d: 'good', i: 'Bien' }), cell('N', { p: 'warn' }), cell('x', { s: true })] }] });
    expect(w.find('tbody img').exists()).toBe(false);
    expect(window.hackeado).toBeUndefined();
    const [a1, a2] = w.findAll('tbody a');
    expect(a1.text()).toBe('<img src=x onerror="window.hackeado=1">');
    expect(a1.attributes('target')).toBe('_blank');
    expect(a1.attributes('rel')).toBe('noopener noreferrer');
    expect(a1.find('strong').exists()).toBe(true);
    expect(a2.attributes('href')).toBe('#');
    expect(w.find('tbody tr').attributes('data-href')).toBe('#');
    expect(w.find('tbody .spark').exists()).toBe(true);
    const fila2 = w.findAll('tbody tr[data-row]')[1];
    expect(fila2.find('.dotv.good').attributes('title')).toBe('Bien');
    expect(fila2.find('.sr').text()).toBe('Punto');
    expect(fila2.find('.pill.warn').text()).toBe('N');
    expect(fila2.findAll('td')[2].find('strong').text()).toBe('x');
  });

  it('avisa si no se pudo bajar el JSON', async () => {
    const { w } = await montar(null);
    expect(w.find('tr.empty').attributes('hidden')).toBeUndefined();
    expect(w.find('tr.empty').text()).toContain('No se pudieron cargar los datos de la tabla.');
    expect(w.find('tr.empty button').text()).toBe('Reintentar');
    expect(nombres(w)).toEqual([]);
  });

  it('el clic en una fila con destino navega con el router', async () => {
    const { w, router } = await montar({ rows: [{ h: 'empresa.html#AAPL', k: [cell('Apple')] }] }, { cols: [{ Label: 'N' }] });
    await router.push('/');
    await w.find('tbody tr[data-row]').trigger('click');
    await flushPromises();
    expect(router.currentRoute.value.fullPath).toBe('/empresa.html#AAPL');
  });
});

describe('DataTable con filas inline (Go)', () => {
  it('pagina el orden de origen y no usa fetch', async () => {
    globalThis.fetch = vi.fn();
    const rows = ['Uno', 'Dos', 'Tres'].map((n) => ({ Cells: [{ Text: n, Class: '' }, { Text: '-', Class: 'r', V: '' }], Class: '', Href: '', Search: n.toLowerCase(), Attrs: null }));
    const w = mount(DataTable, { global: { plugins: [crearRouter()] }, props: { rows, pageSize: 2 } });
    expect(nombres(w)).toEqual(['Uno', 'Dos']);
    await w.find('[data-go="next"]').trigger('click');
    expect(nombres(w)).toEqual(['Tres']);
    expect(fetch).not.toHaveBeenCalled();
  });
});

describe('DataTable con estado en la dirección', () => {
  it('escribe filtro, orden y página, y los lee al cargar', async () => {
    const { w, router } = await montar({ rows: FILAS }, { urlKey: 't' });
    await w.find('[data-filter="cat"]').setValue('A');
    await w.findAll('thead .sort')[1].trigger('click');
    await flushPromises();
    expect(router.currentRoute.value.query).toMatchObject({ t_f_cat: 'A', t_o: '1' });
    await w.find('[data-go="next"]').trigger('click');
    await flushPromises();
    expect(router.currentRoute.value.query.t_p).toBe('2');

    globalThis.fetch = vi.fn(async () => ({ ok: true, json: async () => ({ rows: FILAS }) }));
    const otro = crearRouter();
    await otro.push('/?t_f_cat=B&t_o=1&t_d=1');
    const w2 = mount(DataTable, {
      global: { plugins: [otro] },
      props: { src: `tablas/url${++n}.json`, cols: COLS, pageSize: 2, urlKey: 't', initial: { filters: { cat: '' }, bools: { scored: false }, view: 'v1' }, emptyText: 'x', colspan: 3 },
      slots: { controls: `<template #controls="params">${CONTROLES}</template>` },
    });
    await flushPromises();
    expect(nombres(w2)).toEqual(['Beta', 'Delta']);
  });
});

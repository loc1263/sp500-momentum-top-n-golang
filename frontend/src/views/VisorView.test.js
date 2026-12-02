// Pruebas de VisorView: baja el JSON de cada sección y pinta solo la página actual; paginación, orden, filtros, cambio de sección,
// escapado del texto y marca de fila.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';

const fetchJSON = vi.hoisted(() => vi.fn());
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));

import VisorView from './VisorView.vue';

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

const pagina = (secs) => ({
  Date: '2026-11-18',
  Sections: secs.map(([ID, Count]) => ({
    ID, Label: ID, Count,
    Cols: [
      { Name: 'ticker', Label: 'Ticker', Text: true, Kind: 'text' },
      { Name: 'nombre', Label: 'Nombre', Text: true, Kind: 'text' },
      { Name: 'ret_1m', Label: 'Ret 1m', Text: false, Kind: 'range' },
    ],
  })),
});

async function montar(datos, secs = [['acciones', 30], ['etf', 2]]) {
  fetchJSON.mockImplementation(async (url) => {
    if (url === 'data/visor.json') return { Page: 'visor', Body: pagina(secs), DocTitle: 'Visor' };
    return datos[url.replace(/^visor\//, '').replace(/\.json$/, '')] ?? null;
  });
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { template: '<i/>' } }] });
  const w = mount(VisorView, { global: { plugins: [router] } });
  await flushPromises();
  return w;
}

const visibles = (w) => w.findAll('.wrap:not([style*="display: none"]) tbody tr[data-i]').map((tr) => tr.find('td').text());
const sortBtn = (w, j) => w.findAll('.wrap:not([style*="display: none"]) .sort')[j];

describe('VisorView', () => {
  beforeEach(() => {
    fetchJSON.mockReset();
  });

  it('pinta solo la primera página de la sección y el contador de la pestaña', async () => {
    const w = await montar({ acciones: seccion('acciones', 30), etf: seccion('etf', 2) });
    expect(visibles(w)).toHaveLength(12);
    expect(visibles(w)[0]).toBe('T01');
    expect(w.find('.seg .n').text()).toBe('30');
    expect(w.find('tr.empty').attributes('hidden')).toBeDefined();
    expect(fetchJSON.mock.calls.filter((c) => c[0].startsWith('visor/'))).toHaveLength(1);
    expect(w.find('#pager').attributes('hidden')).toBeUndefined();
  });

  it('pagina con los botones del paginador', async () => {
    const w = await montar({ acciones: seccion('acciones', 30) }, [['acciones', 30]]);
    await w.find('[data-go="next"]').trigger('click');
    expect(visibles(w)[0]).toBe('T13');
    await w.find('[data-go="last"]').trigger('click');
    expect(visibles(w)).toEqual(['T25', 'T26', 'T27', 'T28', 'T29', 'T30']);
  });

  it('ordena por columna numérica y de texto', async () => {
    const w = await montar({ acciones: seccion('acciones', 30) }, [['acciones', 30]]);
    await sortBtn(w, 2).trigger('click');
    expect(visibles(w)[0]).toBe('T30');
    await sortBtn(w, 2).trigger('click');
    expect(visibles(w)[0]).toBe('T01');
    await sortBtn(w, 0).trigger('click');
    expect(visibles(w)[0]).toBe('T01');
    await sortBtn(w, 0).trigger('click');
    expect(visibles(w)[0]).toBe('T30');
  });

  it('busca varios tickers y filtra por rango', async () => {
    const w = await montar({ acciones: seccion('acciones', 30) }, [['acciones', 30]]);
    await w.find('#q').setValue('t03, t07');
    expect(visibles(w)).toEqual(['T03', 'T07']);
    await w.find('#q').setValue('');
    await w.find('input[data-key="min"]').setValue('28');
    expect(visibles(w)).toEqual(['T28', 'T29', 'T30']);
    expect(w.find('#clear').attributes('hidden')).toBeUndefined();
    expect(w.find('.seg .n').text()).toBe('3');
    await w.find('#clear').trigger('click');
    expect(visibles(w)).toHaveLength(12);
    expect(w.find('#clear').attributes('hidden')).toBeDefined();
  });

  it('cambia de sección bajando su JSON una sola vez', async () => {
    const w = await montar({ acciones: seccion('acciones', 30), etf: seccion('etf', 2) });
    const botones = w.findAll('.seg button');
    await botones[1].trigger('click');
    await flushPromises();
    expect(visibles(w)).toEqual(['T01', 'T02']);
    expect(botones[1].find('.n').text()).toBe('2');
    expect(botones[0].find('.n').text()).toBe('30');
    await botones[0].trigger('click');
    await botones[1].trigger('click');
    await flushPromises();
    expect(fetchJSON.mock.calls.filter((c) => c[0].startsWith('visor/'))).toHaveLength(2);
  });

  it('escapa el texto de las celdas', async () => {
    const w = await montar({ acciones: seccion('acciones', 2, () => '<img src=x onerror="window.hackeado=1"> & Co') }, [['acciones', 2]]);
    expect(w.find('tbody img').exists()).toBe(false);
    expect(w.find('tbody tr[data-i]').findAll('td')[1].text()).toBe('<img src=x onerror="window.hackeado=1"> & Co');
    expect(window.hackeado).toBeUndefined();
  });

  it('marca una fila y la conserva al paginar', async () => {
    const w = await montar({ acciones: seccion('acciones', 30) }, [['acciones', 30]]);
    await w.find('tbody tr[data-i="2"]').trigger('click');
    expect(w.find('tr.marked').find('td').text()).toBe('T03');
    await w.find('[data-go="next"]').trigger('click');
    expect(w.find('tr.marked').exists()).toBe(false);
    await w.find('[data-go="prev"]').trigger('click');
    expect(w.find('tr.marked').find('td').text()).toBe('T03');
    await w.find('tr.marked').trigger('click');
    expect(w.find('tr.marked').exists()).toBe(false);
  });

  it('avisa si no se pudo bajar la sección', async () => {
    const w = await montar({}, [['acciones', 30]]);
    expect(visibles(w)).toHaveLength(0);
    expect(w.find('tr.empty').attributes('hidden')).toBeUndefined();
    expect(w.find('tr.empty').text()).toContain('No se pudieron cargar');
  });
});

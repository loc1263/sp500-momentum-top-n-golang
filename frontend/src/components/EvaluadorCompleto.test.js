// Pruebas de la tabla completa del evaluador: encabezados verdes, color por nivel, búsqueda y paginación.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-17

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const fetchJSON = vi.hoisted(() => vi.fn());
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));

import EvaluadorCompleto from './EvaluadorCompleto.vue';

const fila = (t, nombre, extra = {}) => [{ t }, { t: nombre }, { t: '12,5 %', n: true, ...extra }];
const datos = {
  head: [{ t: 'Ticker' }, { t: 'Empresa' }, { t: 'Margen neto (%)', g: true }],
  rows: [fila('AAA', 'Alfa', { k: 'good' }), fila('BBB', 'Beta', { k: 'bad' }), ...Array.from({ length: 30 }, (_, i) => fila(`Z${i}`, `Zeta ${i}`))],
};

beforeEach(() => fetchJSON.mockReset());

async function montar(resp) {
  fetchJSON.mockResolvedValue(resp);
  const w = mount(EvaluadorCompleto);
  await flushPromises();
  return w;
}

describe('EvaluadorCompleto', () => {
  it('marca en verde los encabezados destacados y colorea las celdas por nivel', async () => {
    const w = await montar(datos);
    expect(w.findAll('thead tr')[0].findAll('th').map((t) => t.classes('verde'))).toEqual([false, false, true]);
    const celdas = w.findAll('tbody tr')[0].findAll('td');
    expect(celdas[2].classes()).toEqual(expect.arrayContaining(['good', 'r']));
    expect(w.findAll('tbody tr')[1].findAll('td')[2].classes('bad')).toBe(true);
  });

  it('pagina de a 25 y la búsqueda filtra por ticker o nombre', async () => {
    const w = await montar(datos);
    expect(w.findAll('[data-completa-row]')).toHaveLength(25);
    await w.find('[data-go=next]').trigger('click');
    expect(w.findAll('[data-completa-row]')).toHaveLength(7);
    await w.find('[data-completa-search]').setValue('beta');
    expect(w.findAll('[data-completa-row]').map((r) => r.text())).toEqual(['BBBBeta12,5 %']);
    await w.find('[data-completa-search]').setValue('nada');
    expect(w.find('tbody').text()).toContain('Ninguna empresa coincide');
  });

  it('filtra por color solo en las columnas que traen colores y los filtros se combinan con la búsqueda', async () => {
    const w = await montar(datos);
    expect(w.findAll('[data-color-filter]').map((x) => x.attributes('data-color-filter'))).toEqual(['2']);
    await w.find('[data-color-filter="2"]').setValue('bad');
    expect(w.findAll('[data-completa-row]').map((r) => r.text())).toEqual(['BBBBeta12,5 %']);
    await w.find('[data-color-filter="2"]').setValue('none');
    expect(w.findAll('[data-completa-row]')).toHaveLength(25);
    await w.find('[data-completa-search]').setValue('aaa');
    expect(w.findAll('[data-completa-row]')).toHaveLength(0);
  });

  it('«Limpiar filtros» borra la búsqueda y los colores, y se desactiva sin filtros', async () => {
    const w = await montar(datos);
    const boton = w.find('[data-completa-clear]');
    expect(boton.attributes('disabled')).toBeDefined();
    await w.find('[data-completa-search]').setValue('beta');
    await w.find('[data-color-filter="2"]').setValue('bad');
    expect(boton.attributes('disabled')).toBeUndefined();
    await boton.trigger('click');
    expect(w.find('[data-completa-search]').element.value).toBe('');
    expect(w.find('[data-color-filter="2"]').element.value).toBe('');
    expect(w.findAll('[data-completa-row]')).toHaveLength(25);
    expect(boton.attributes('disabled')).toBeDefined();
  });

  it('avisa si no baja el JSON', async () => {
    const w = await montar(null);
    expect(w.text()).toContain('No se pudo cargar la tabla completa.');
  });
});

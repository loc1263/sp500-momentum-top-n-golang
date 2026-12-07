// Pruebas de DesviacionView: carga el índice del universo y la serie del instrumento, KPIs, señales, orden, filtros, paginación y errores.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';

const fetchJSON = vi.hoisted(() => vi.fn());
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));

import DesviacionView from './DesviacionView.vue';

const fila = (ticker, z, extra = {}) => ({
  rank: 1, ticker, name: `${ticker} Corp`, sector: 'Tech', banda: '-1σ a +1σ', banda5: '-1σ a +1σ', z, z5: 0, z3: 0, z1: 0, banda3: '-1σ a +1σ', banda1: '-1σ a +1σ', z_log: z, close: 100, mcap_bn: 50, m3: 80, m4: 60, m3_5: 85, m4_5: 70, m3_3: 85, m4_3: 70, m3_1: 85, m4_1: 70,
  dist_m3_pct: -5, dist_m4_pct: -10, slope_yr_pct: 4, slope5_yr_pct: 3, slope3_yr_pct: 3, slope1_yr_pct: 3, bajista: false, historia_corta: false, sesiones: 2500, ...extra,
});
const serie = { x: [0, 5, 10, 15, 20], c: [10, 11, 12, 13, 14], d: ['2020-01-01', '2020-02-01', '2020-03-01', '2020-04-01', '2020-05-01'], a: 10, b: 0.2, sd: 1, s5: 10, a5: 12, b5: 0.1, sd5: 0.5 };
const universos = [{ ID: 'sp', Label: 'S&P 500', Selected: true }, { ID: 'etf', Label: 'ETF' }];

let datos, series;
let pedidos;

const indice = (id, rows, extra = {}) => ({ id, rows, etf: false, moneda: 'USD', N: 2500, generado: '2026-12-03', ...extra });

async function montar(rows = [fila('AAA', -3.4, { banda: '≤ -4σ', bajista: true }), fila('BBB', 0), fila('CCC', 2.5)], extra = {}) {
  pedidos = [];
  datos = { 'desviacion/sp/index.json': indice('sp', rows, extra) };
  series = (url) => (url.startsWith('desviacion/sp/series/') ? serie : null);
  fetchJSON.mockImplementation(async (url) => {
    pedidos.push(url);
    if (url === 'data/desviacion.json') return { Page: 'desviacion', Body: { Universos: universos }, DocTitle: 'Desviación' };
    return datos[url] ?? series(url);
  });
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { template: '<i/>' } }] });
  const w = mount(DesviacionView, { global: { plugins: [router] } });
  await flushPromises();
  return w;
}

beforeEach(() => {
  fetchJSON.mockReset();
});

describe('DesviacionView', () => {
  it('carga el universo marcado, el sello, los KPI y selecciona la primera señal', async () => {
    const w = await montar();
    expect(w.find('#dv-sello').text()).toContain('3 acciones');
    expect(w.findAll('.dv-kpi').map((k) => k.find('.dv-n').text())).toEqual(['3', '1', '0', '0', '0', 'AAA']);
    expect(w.findAll('.dv-chip').map((c) => c.attributes('data-t'))).toEqual(['AAA']);
    expect(pedidos).toContain('desviacion/sp/series/AAA.json');
    expect(w.findAll('.dv-caja')).toHaveLength(4);
    expect(w.find('.dv-caja svg').exists()).toBe(true);
    expect(w.find('.dv-meta').text()).toContain('▼ bajista');
  });

  it('sin señales selecciona el instrumento más barato y lo explica', async () => {
    const w = await montar([fila('AAA', -1), fila('BBB', 0)]);
    expect(w.find('#dv-chips').text()).toContain('ninguna acción toca -3σ');
    expect(w.find('.dv-tk').text()).toBe('AAA');
  });

  it('elegir una fila baja su serie y la marca', async () => {
    const w = await montar();
    await w.find('tr[data-t=CCC]').trigger('click');
    await flushPromises();
    expect(pedidos).toContain('desviacion/sp/series/CCC.json');
    expect(w.find('.dv-tk').text()).toBe('CCC');
    expect(w.find('tr[data-t=CCC]').classes()).toContain('marked');
  });

  it('avisa si la serie no baja', async () => {
    const w = await montar();
    series = () => null;
    await w.find('tr[data-t=BBB]').trigger('click');
    await flushPromises();
    expect(w.find('.dv-caja').text()).toContain('No se pudo cargar el gráfico.');
  });

  it('ordena por columna alternando el sentido', async () => {
    const w = await montar();
    const tickers = () => w.findAll('tbody tr').map((r) => r.attributes('data-t'));
    expect(tickers()).toEqual(['AAA', 'BBB', 'CCC']);
    await w.find('.sort[data-k=z]').trigger('click');
    expect(tickers()).toEqual(['CCC', 'BBB', 'AAA']);
    await w.find('.sort[data-k=ticker]').trigger('click');
    expect(tickers()).toEqual(['AAA', 'BBB', 'CCC']);
    expect(w.find('th[aria-sort=ascending]').text()).toContain('Ticker');
  });

  it('filtra por texto, sector y señal y avisa cuando no hay resultados', async () => {
    const w = await montar([fila('AAA', -3.4), fila('BBB', 0, { sector: 'Salud' }), fila('CCC', 2.5)]);
    await w.find('#dv-q').setValue('bbb');
    expect(w.findAll('tbody tr')).toHaveLength(1);
    await w.find('#dv-q').setValue('');
    await w.find('#dv-fs').setValue('Salud');
    expect(w.findAll('tbody tr')).toHaveLength(1);
    await w.find('#dv-fs').setValue('');
    await w.find('#dv-fm').setValue('c10');
    expect(w.findAll('tbody tr').map((r) => r.attributes('data-t'))).toEqual(['AAA']);
    await w.find('#dv-q').setValue('zzz');
    expect(w.find('tbody').text()).toContain('Sin resultados');
    await w.find('#dv-fd').setValue(true);
    await w.find('#dv-fd5').setValue(true);
    await w.find('#dv-fb').setValue('≥ +3σ');
  });

  it('los KPI filtran por señal o seleccionan la más barata', async () => {
    const w = await montar();
    await w.find('.dv-kpi[data-k=c10]').trigger('click');
    expect(w.find('#dv-fm').element.value).toBe('c10');
    expect(w.findAll('tbody tr')).toHaveLength(1);
    await w.find('.dv-kpi[data-k=""]').trigger('click');
    expect(w.findAll('tbody tr')).toHaveLength(3);
    await w.find('.dv-kpi[data-k=barata]').trigger('click');
    await flushPromises();
    expect(w.find('.dv-tk').text()).toBe('AAA');
  });

  it('pagina el ranking de a 50 filas', async () => {
    const rows = Array.from({ length: 120 }, (_, i) => fila(`T${String(i).padStart(3, '0')}`, i / 10 - 3));
    const w = await montar(rows);
    expect(w.findAll('tbody tr')).toHaveLength(50);
    await w.find('[data-go=next]').trigger('click');
    expect(w.find('.pager .cur').text()).toBe('Página 2 de 3');
    await w.find('[data-go=last]').trigger('click');
    expect(w.findAll('tbody tr')).toHaveLength(20);
    await w.find('[data-go=prev]').trigger('click');
    await w.find('[data-go=first]').trigger('click');
    expect(w.find('.pager .cur').text()).toBe('Página 1 de 3');
  });

  it('cambiar a un universo de ETF o IPSA ajusta rótulos y notas', async () => {
    const w = await montar();
    datos['desviacion/etf/index.json'] = indice('etf', [fila('SPY', -1, { z_log: -1.5 })], { etf: true, moneda: 'CLP' });
    await w.find('[data-u=etf]').trigger('click');
    await flushPromises();
    expect(w.find('#dv-sello').text()).toContain('1 ETF');
    expect(w.find('#dv-sello').text()).toContain('pesos chilenos');
    expect(w.find('#dv-nota-etf').exists()).toBe(true);
    expect(w.find('#dv-nota-clp').exists()).toBe(true);
    expect(w.find('[data-u=etf]').attributes('aria-selected')).toBe('true');
  });

  it('si el universo no baja muestra el aviso y oculta el contenido', async () => {
    const w = await montar();
    await w.find('[data-u=etf]').trigger('click');
    await flushPromises();
    expect(w.find('#dv-estado').text()).toBe('No se pudo cargar este universo.');
    expect(w.find('#dv-contenido').exists()).toBe(false);
  });

  it('una serie con historia corta lo indica en el canal de 10 años', async () => {
    const w = await montar([fila('AAA', -3.4, { historia_corta: true, sesiones: 600 })]);
    expect(w.find('.dv-meta').text()).toContain('historia corta (600 sesiones)');
  });
});

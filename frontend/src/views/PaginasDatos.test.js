// Pruebas de las vistas de datos de Go (Acerca de, Top actual, ETFs, Evaluador, Modelo por score) y de «no encontrada»: cada una pinta lo que
// trae su JSON, aplica los filtros iniciales de su tabla y muestra los estados de error y «missing».
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';

const fetchJSON = vi.hoisted(() => vi.fn());
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));

import { shell } from '../composables/usePage.js';
import AboutView from './AboutView.vue';
import EtfqView from './EtfqView.vue';
import EvaluadorView from './EvaluadorView.vue';
import IndexView from './IndexView.vue';
import NotFoundView from './NotFoundView.vue';
import QuantView from './QuantView.vue';

const celdas = (...ts) => ts.map((t) => ({ t }));
const par = (nombre, a) => ({ q: nombre.toLowerCase(), a, k: celdas(nombre) });

let respuestas;

async function montar(vista, nombre, Body, { Page = nombre, tabla } = {}) {
  respuestas = { [`data/${nombre}.json`]: { Page, Body, DocTitle: `Titulo ${nombre}` }, ...(tabla ? { [tabla.src]: { rows: tabla.rows } } : {}) };
  fetchJSON.mockImplementation(async (url) => respuestas[url] ?? null);
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:x(.*)*', component: { template: '<i/>' } }] });
  const w = mount(vista, { global: { plugins: [router] } });
  await flushPromises();
  return w;
}

beforeEach(() => {
  fetchJSON.mockReset();
  shell.value = null;
});

describe('estados de página', () => {
  it('muestra el error con «Reintentar» cuando no baja el JSON', async () => {
    fetchJSON.mockResolvedValue(null);
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:x(.*)*', component: { template: '<i/>' } }] });
    const w = mount(AboutView, { global: { plugins: [router] } });
    await flushPromises();
    expect(w.find('.estado-error').text()).toContain('No se pudieron cargar');
    fetchJSON.mockResolvedValue({ Page: 'about', Body: { TopN: 5, Months: 12, Sections: [], Concepts: [], Sources: [], Limits: [] } });
    await w.find('button').trigger('click');
    await flushPromises();
    expect(w.find('.about').exists()).toBe(true);
  });

  it('una página «missing» muestra el comando a correr', async () => {
    const w = await montar(AboutView, 'about', 'Ejecute topwx about', { Page: 'missing' });
    expect(w.find('.best.error').text()).toBe('Ejecute topwx about');
  });
});

describe('AboutView', () => {
  it('lista secciones, conceptos, fuentes y límites', async () => {
    const w = await montar(AboutView, 'about', {
      TopN: 20, Months: 12,
      Sections: [{ Name: 'Top', Text: 'Las mejores' }], Concepts: [{ Name: 'Momentum', Text: 'Cuánto subió' }],
      Sources: [{ Name: 'Yahoo', Text: 'Precios' }], Limits: ['Sin dividendos', 'Sin costos'],
    });
    expect(w.text()).toContain('las 20 acciones');
    expect(w.text()).toContain('Plazo de referencia: 12 meses');
    expect(w.findAll('.cards .item')).toHaveLength(2);
    expect(w.find('dt').text()).toBe('Yahoo');
    expect(w.findAll('details li').map((l) => l.text())).toEqual(['Sin dividendos', 'Sin costos']);
  });
});

describe('NotFoundView', () => {
  it('limpia la cáscara, fija el título y enlaza al inicio', async () => {
    shell.value = { Page: 'x' };
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:x(.*)*', component: { template: '<i/>' } }] });
    const w = mount(NotFoundView, { global: { plugins: [router] } });
    await flushPromises();
    expect(shell.value).toBeNull();
    expect(document.title).toContain('Página no encontrada');
    expect(w.find('a').attributes('href')).toBe('/index.html');
  });
});

describe('EtfqView', () => {
  const body = {
    Overview: { AsOf: '2026-12-03', Listed: 300, IssuerCount: 5, Scored: 120, Excluded: 30, Eligibility: 'TER y AUM', RiskFree: 'BIL' },
    Intro: 'Introducción', Issuers: [{ name: 'iShares', funds: 100, ranked: 80, scored: 60 }],
    Cols: [{ Label: 'ETF', Num: false, Dir: 'asc' }], ColSpan: 1, IssuerNames: ['iShares', 'Vanguard'], Categories: ['Bonos', 'Acciones'], NotRanked: 15,
  };
  const filas = [par('Alfa', { issuer: 'iShares', category: 'Bonos', scored: '1' }), par('Beta', { issuer: 'Vanguard', category: 'Acciones', scored: '1' }), par('Gamma', { issuer: 'iShares', category: 'Bonos', scored: '0' })];

  it('resume la oferta y filtra por defecto solo los ETF con score', async () => {
    const w = await montar(EtfqView, 'etfq', body, { tabla: { src: 'tablas/etfq.json', rows: filas } });
    expect(w.find('.overview').text()).toContain('Referencia sin riesgo BIL');
    expect(w.find('.summary tbody td').text()).toBe('iShares');
    expect(w.find('[data-count]').text()).toBe('2 de 3');
    await w.find('[data-filter-bool=scored]').setValue(false);
    expect(w.find('[data-count]').text()).toBe('3 de 3');
    await w.find('[data-filter=issuer]').setValue('Vanguard');
    expect(w.find('[data-count]').text()).toBe('1 de 3');
    expect(w.find('.note').text()).toContain('15 ETFs más');
  });

  it('sin referencia sin riesgo omite ese dato', async () => {
    const w = await montar(EtfqView, 'etfq', { ...body, Overview: { ...body.Overview, RiskFree: '' } }, { tabla: { src: 'tablas/etfq.json', rows: filas } });
    expect(w.find('.overview').text()).not.toContain('Referencia sin riesgo');
  });
});

describe('EvaluadorView', () => {
  const body = {
    Total: 2, Universes: 'S&P 500 y IPSA', Date: '2026-12-03', Categories: 7,
    Cols: [{ Label: 'Empresa', Num: false, Dir: 'asc' }], ColSpan: 1,
    UniverseOp: [{ Value: 'sp', Label: 'S&P 500', Selected: false }, { Value: 'ipsa', Label: 'IPSA', Selected: true }],
    Sectors: ['Tech'], Verdicts: [{ Value: 'bien', Label: 'Bien' }], CatCols: [{ Title: 'Rentabilidad', Why: 'ROE y márgenes' }],
  };
  const filas = [par('Alfa', { universe: 'sp', sector: 'Tech', verdict: 'bien', solid: '1', cheap: '0' }), par('Beta', { universe: 'ipsa', sector: 'Tech', verdict: 'bien', solid: '0', cheap: '0' })];

  it('parte del mercado marcado, agrega las categorías y enlaza al Excel', async () => {
    const w = await montar(EvaluadorView, 'evaluador', body, { tabla: { src: 'tablas/evaluador.json', rows: filas } });
    expect(w.find('[data-filter=universe]').element.value).toBe('ipsa');
    expect(w.find('[data-count]').exists()).toBe(false);
    expect(w.findAll('tbody tr[data-row]').map((t) => t.text())).toEqual(['Beta']);
    expect(w.find('th.cat').attributes('title')).toBe('Rentabilidad');
    expect(w.find('th.cat .hint').attributes('title')).toBe('ROE y márgenes');
    expect(w.find('a.btn').attributes('download')).toBe('Evaluador-Analisis-Fundamental-20261203.xlsx');
  });

  it('cambiar de mercado y marcar «Sólida» filtra las filas', async () => {
    const w = await montar(EvaluadorView, 'evaluador', body, { tabla: { src: 'tablas/evaluador.json', rows: filas } });
    await w.find('[data-filter=universe]').setValue('sp');
    expect(w.findAll('tbody tr[data-row]')).toHaveLength(1);
    await w.find('[data-filter-bool=solid]').setValue(true);
    expect(w.findAll('tbody tr[data-row]')).toHaveLength(1);
    await w.find('[data-search]').setValue('zzz');
    expect(w.findAll('tbody tr[data-row]')).toHaveLength(0);
  });

  it('sin opciones de mercado el filtro queda vacío', async () => {
    const w = await montar(EvaluadorView, 'evaluador', { ...body, UniverseOp: [] }, { tabla: { src: 'tablas/evaluador.json', rows: [] } });
    expect(w.find('.overview').exists()).toBe(true);
  });
});

describe('IndexView', () => {
  const oculta = (w) => w.element.style.display === 'none';
  const inline = (...ts) => ({ Cells: ts.map((Text) => ({ Text })) });
  const universo = (Key, extra = {}) => ({
    Key, AsOf: '2026-12-03', Months: 12, PickCount: 2, Weight: '50 %', From: '2025-12-03', NextRebalance: '2027-01-01', Anchor: '2026-01-01',
    Picks: [inline('1', 'AAA', '10 %', '100', '5', '50 %'), inline('2', 'BBB', '9 %', '90', '4', '50 %')], Alternates: [], Tracking: [], ...extra,
  });
  const opciones = [{ Value: 'sp', Label: 'S&P 500', Selected: false }, { Value: 'ipsa', Label: 'IPSA', Selected: true }];

  it('muestra el universo marcado y cambia de universo con el selector', async () => {
    const w = await montar(IndexView, 'index', { Options: opciones, Universe: [universo('sp'), universo('ipsa', { PickCount: 3 })] });
    const secciones = w.findAll('section');
    expect(oculta(secciones[0])).toBe(true);
    expect(oculta(secciones[1])).toBe(false);
    expect(w.find('h2').text()).toContain('Top 2');
    await w.find('[data-switch=u]').setValue('sp');
    expect(oculta(secciones[0])).toBe(false);
    expect(oculta(secciones[1])).toBe(true);
  });

  it('informa los cambios, los suplentes y el seguimiento', async () => {
    const u = universo('ipsa', {
      Changes: { Previous: '2026-06-01', None: false, Entered: 'AAA', Exited: 'ZZZ', Kept: 'BBB' },
      Alternates: [inline('3', 'CCC', '8 %', '80', '3')], Tracking: [inline('2026-06-01', '2026-12-03', '185', 'Vigente', 'AAA, BBB', '4 %')],
    });
    const w = await montar(IndexView, 'index', { Options: opciones, Universe: [u] });
    expect(w.find('.changes').text()).toContain('entran AAA');
    expect(w.text()).toContain('Suplentes');
    expect(w.text()).toContain('Seguimiento de selecciones anteriores');
  });

  it('sin cambios o en la primera corrida lo dice', async () => {
    let w = await montar(IndexView, 'index', { Options: opciones, Universe: [universo('ipsa', { Changes: { Previous: 'x', None: true } })] });
    expect(w.find('.changes').text()).toContain('ninguno');
    w = await montar(IndexView, 'index', { Options: opciones, Universe: [universo('ipsa', { FirstRun: true, NextRebalance: '' })] });
    expect(w.text()).toContain('Primera corrida guardada');
    expect(w.text()).not.toContain('Próximo rebalanceo');
  });
});

describe('QuantView', () => {
  const body = {
    AsOf: '2026-12-03', Ranked: 480, Universe: 503, WeightsNote: ' (pesos iguales)', TopN: 10, Constraints: 'Máximo 30 % por sector', Estimation: 'Mezcla retorno y riesgo',
    RelaxedNote: 'Se relajaron los topes', NoMaxReturnNote: 'Sin retorno máximo', RankingNote: 'Ranking del día', SectorCap: '30 %',
    MkHead: [{ Label: 'Peso', Help: 'Peso óptimo' }, { Label: 'Otro' }],
    MkRows: [{ Ticker: 'AAA', Href: 'https://stockanalysis.com/stocks/aaa/', Name: 'Alfa', Sector: 'Tech', SectorTitle: 'Tecnología', Score: '90', ExpClass: 'pos', ExpRet: '12 %', Vol: '20 %', Weights: [{ Class: 'strong', Text: '10 %' }, { Class: '', Text: '5 %' }] }],
    MkFoot: [{ Label: 'Total', Help: 'Suma', Cells: [{ Class: '', Text: '100 %' }, { Class: '', Text: '' }] }],
    SectorHead: [{ Label: 'Peso', Help: 'Peso del sector' }], SectorRows: [{ Name: 'Tech', Cells: [{ Class: 'strong', Text: '30 %' }] }],
    Cols: [{ Label: 'Ticker', Num: false, Dir: 'asc' }], ColSpan: 1, Sectors: ['Tech', 'Salud'], Views: [{ Value: 'v1', Label: 'Resumen', Selected: false }, { Value: 'v2', Label: 'Detalle', Selected: true }],
  };
  const filas = [par('AAA', { sector: 'Tech' }), par('BBB', { sector: 'Salud' })];

  it('pinta el modelo, las carteras de Markowitz y los pesos por sector', async () => {
    const w = await montar(QuantView, 'quant', body, { tabla: { src: 'tablas/quant.json', rows: filas } });
    expect(w.find('.overview').text()).toContain('480 de 503');
    expect(w.text()).toContain('Las 10 mejores');
    expect(w.findAll('.best').map((p) => p.text())).toEqual(['Se relajaron los topes', 'Sin retorno máximo']);
    const fila = w.find('tbody tr');
    expect(fila.find('a').attributes('href')).toBe('https://stockanalysis.com/stocks/aaa/');
    expect(fila.findAll('td').at(-1).text()).toBe('5 %');
    expect(w.find('tfoot').text()).toContain('100 %');
    expect(w.find('.narrow tbody').text()).toContain('30 %');
  });

  it('la tabla del ranking parte de la vista marcada y filtra por sector', async () => {
    const w = await montar(QuantView, 'quant', body, { tabla: { src: 'tablas/quant.json', rows: filas } });
    expect(w.find('[data-view]').element.value).toBe('v2');
    expect(w.find('[data-count]').text()).toBe('2 de 2');
    await w.find('[data-filter=sector]').setValue('Salud');
    expect(w.find('[data-count]').text()).toBe('1 de 2');
  });

  it('sin avisos opcionales no pinta esos párrafos', async () => {
    const w = await montar(QuantView, 'quant', { ...body, RelaxedNote: '', NoMaxReturnNote: '', Views: [] }, { tabla: { src: 'tablas/quant.json', rows: filas } });
    expect(w.find('.best').exists()).toBe(false);
  });
});

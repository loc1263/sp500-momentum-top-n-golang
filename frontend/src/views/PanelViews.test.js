// Pruebas de las vistas del Panel SP500 y de PanelTable: cada vista pinta lo que trae su JSON, las tablas se ordenan y descargan, los
// detalles salen del hash y Plotly (simulado) recibe los datos de cada gráfico.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';

const fetchJSON = vi.hoisted(() => vi.fn());
const plotly = vi.hoisted(() => ({ react: vi.fn(async () => {}), purge: vi.fn() }));
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));
vi.mock('plotly.js-cartesian-dist-min', () => ({ default: plotly }));

import PanelTable from '../components/PanelTable.vue';
import PanelCarteraView from './PanelCarteraView.vue';
import PanelCarterasView from './PanelCarterasView.vue';
import PanelEmpresasView from './PanelEmpresasView.vue';
import PanelFichaView from './PanelFichaView.vue';
import PanelRiesgoView from './PanelRiesgoView.vue';
import PanelScreeningView from './PanelScreeningView.vue';
import PanelView from './PanelView.vue';

const fila = (simbolo, extra = {}) => ({ rank: 1, simbolo, nombre: `${simbolo} Inc`, sector: 'Tech', capitalizacion: 1e11, calidad: 80, valor: 60, puntaje: 70, roe: 0.2, margen_operativo: 0.3, deuda_neta_ebitda: 1.5, crec_ingresos: 0.1, pe: 20, ev_ebitda: 12, fcf_yield: 0.04, alertas: [], ...extra });
const parametros = { peso_calidad: 0.5, peso_valor: 0.5, grupos_calidad: ['Rentabilidad'], grupos_valor: ['Múltiplos'], tasa_libre_riesgo: 0.0425, dias_bolsa_anio: 252, min_sesiones: 252, umbral_alerta_diaria: 0.4, top_general: 2, top_por_sector: 1, cantidad_extremos: 2 };

const cuerpos = {
  'data/panel.json': { fecha_datos: '2026-12-03', desde: '2021-12-06', empresas: 500, con_puntaje: 491, sectores: 11, sesiones: 1250, top: [fila('AAA'), fila('BBB')], revisar: [fila('SND')], sin_puntaje: [{ simbolo: 'V', motivo: 'sin valor: faltan múltiplos válidos' }] },
  'data/panel-screening.json': {
    parametros, sectores: ['Tech'], fecha_datos: '2026-12-03', con_puntaje: 2,
    puntos: [{ simbolo: 'AAA', nombre: 'AAA Inc', sector: 'Tech', valor: 60, calidad: 80 }], top: [fila('AAA'), fila('BBB')],
    por_sector: [{ sector: 'Tech', total: 75, filas: [fila('AAA')] }], sin_puntaje: [{ simbolo: 'CCC', motivo: 'sin capitalización' }, { simbolo: 'DDD', motivo: 'sin valor' }], revisar: [],
  },
  'data/panel-riesgo.json': {
    parametros, sectores: ['Tech'], fecha_datos: '2026-12-03', empresas: 500, referencia: { nombre: 'S&P 500 (^GSPC)', tasa_libre: 0.0425, fuente_tasa: '^IRX, promedio del período' },
    puntos: [{ simbolo: 'AAA', nombre: 'AAA Inc', sector: 'Tech', vol: 0.3, cagr: 0.15, sharpe: 1.2, max_dd: -0.3 }, { simbolo: 'BBB', nombre: 'BBB Inc', sector: 'Tech', vol: 0.25, cagr: 0.1, sharpe: 0.8, max_dd: -0.2 }],
    fechas: ['2026-12-02', '2026-12-03'], indice: [100, 101], caida: [0, 0],
    mejores: [{ simbolo: 'AAA', nombre: 'AAA Inc', sector: 'Tech', sharpe: 1.2, vol: 0.3, cagr: 0.15 }], peores: [{ simbolo: 'BBB', nombre: 'BBB Inc', sector: 'Tech', sharpe: 0.8 }],
    por_sector: [{ sector: 'Tech', empresas: 75, cagr: 0.12, vol: 0.28, sharpe: 1, max_dd: -0.3, beta: 1.1 }], correlacion: { sectores: ['Tech'], matriz: [[1]] },
    n_movimientos: 1, movimientos: [{ simbolo: 'AAA', nombre: 'AAA Inc', mov_extremos: 2 }],
  },
  'data/panel-empresas.json': {
    sectores: ['Salud', 'Tech'],
    filas: [{ simbolo: 'AAA', nombre: 'Alfa Corp', sector: 'Tech', capitalizacion: 5e11 }, { simbolo: 'BBB', nombre: 'Beta Salud', sector: 'Salud', capitalizacion: 1e11 }, { simbolo: 'CCC', nombre: 'Gamma', sector: 'Tech', capitalizacion: 2e10 }],
  },
  'data/panel-carteras.json': {
    ultimo_periodo: '2026-09-30', vigentes: 1,
    gestores: [
      { id: '1', slug: 'ana', nombre: 'Fondo Ana', persona: 'Ana', ultimo_periodo: '2026-09-30', valor_total: 2e9, n_posiciones: 30, concentracion_top10: 0.6, pct_sp500: 0.9, top: [{ ticker: 'AAA', emisor: 'AAA Inc', peso: 0.2 }], vigente: true },
      { id: '2', slug: 'luis', nombre: 'Fondo Luis', persona: 'Luis', ultimo_periodo: '2025-09-30', valor_total: 1e9, n_posiciones: 10, concentracion_top10: 0.9, pct_sp500: 0.5, top: [], vigente: false },
    ],
    repetidas: [{ ticker: 'AAA', emisor: 'AAA Inc', valor: 1e9, n_gestores: 2, gestores: [{ slug: 'ana', nombre: 'Fondo Ana' }, { slug: 'x', nombre: 'Otro' }] }],
    compras: [{ ticker: 'AAA', emisor: 'AAA Inc', nuevas: 1, aumentadas: 1, reducidas: 0, vendidas: 0 }], ventas: [],
  },
};

const trimestre = { fin: '2026-09-30', periodo: 'Q3', ingresos_q: 100, utilidad_neta_q: 20, margen_bruto: 0.5, margen_operativo: 0.3, margen_neto: 0.2, margen_fcf: 0.1, utilidad_neta_ttm: 80, fcf_ttm: 50, ebitda_ttm: 120, deuda_neta_ebitda: 1, razon_corriente: 1.5, cobertura_intereses: 10 };
const ficha = {
  simbolo: 'AAA', fecha_datos: '2026-12-03', referencia: { nombre: 'S&P 500 (^GSPC)' }, tasa_libre_riesgo: 0.0425,
  precio: { cierre: [10, 11], ajustado: [10, 11] }, trimestres: [trimestre], perfil: [{ eje: 'Calidad', grupo: 'Rentabilidad', metrica: 'ROE', percentil: 90 }],
  empresa: { simbolo: 'AAA', nombre: 'AAA Inc', sector: 'Tech', subindustria: 'Software', precio: 11, fecha_precio: '2026-12-03', capitalizacion: 5e11, acciones: 'promedio_diluido', ultimo_periodo: '2026-09-30', puntaje: 70, calidad: 80, valor: 60, rank_sector: 3, empresas_sector: 75, pe: 20, roe: 0.2, corr_mercado: 0.7, alertas: ['ROE > 100%'] },
  mediana_sector: { pe: 25, roe: 0.15 },
  comparables: [{ simbolo: 'BBB', nombre: 'BBB Inc', capitalizacion: 1e11 }],
  gestores: [{ slug: 'ana', persona: 'Ana', nombre: 'Fondo Ana', peso: 0.05, estado: 'nueva' }],
};
const periodo = (p, pos, extra = {}) => ({ periodo: p, presentado: '2026-11-14', valor_total: 1e9, n_posiciones: pos.length, n_opciones: 0, valor_sp500: 8e8, posiciones: pos, vendidas: [], ...extra });
const posicion = (t, estado, peso = 0.1) => ({ ticker: t, emisor: `${t} Inc`, clases: 'COM', valor: peso * 1e9, acciones: 1000, peso, estado, variacion: estado === 'aumentada' ? 0.2 : null });
const cartera = {
  id: '1', slug: 'ana', nombre: 'Fondo Ana', persona: 'Ana', vigente: false, ultimo_periodo_global: '2026-09-30',
  resumen: { cik: 123, nombre: 'Fondo Ana', persona: 'Ana', concentracion_top10: 0.6 },
  periodos: [periodo('2026-06-30', [posicion('AAA', null)]), periodo('2026-09-30', [posicion('AAA', 'aumentada'), posicion('NEW', 'nueva')], { vendidas: [{ ticker: 'OLD', emisor: 'OLD Inc', valor_anterior: 5e8 }] })],
};

async function montar(vista, nombre, hash = '') {
  fetchJSON.mockImplementation(async (url) => {
    if (url === `data/${nombre}.json`) return { Page: nombre, Body: cuerpos[`data/${nombre}.json`] ?? null, DocTitle: 'Panel SP500' };
    if (url === 'panel/fichas/AAA.json') return ficha;
    if (url === 'panel/carteras/ana.json') return cartera;
    if (url === 'panel/fechas.json') return ['2026-12-02', '2026-12-03'];
    return null;
  });
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:resto(.*)*', component: { template: '<i/>' } }] });
  await router.push(`/${nombre}.html${hash}`);
  const w = mount(vista, { global: { plugins: [router] } });
  await flushPromises();
  return w;
}

const filasDe = (w, i = 0) => w.findAll('table')[i].findAll('tbody tr').map((tr) => tr.findAll('td').map((td) => td.text()));

describe('PanelTable', () => {
  const columnas = [{ titulo: 'Nombre', valor: (f) => f.n, alinea: 'l', enlace: (f) => `panel-ficha.html#${f.n}` }, { titulo: 'Valor', valor: (f) => f.v, formato: (v) => (v == null ? '–' : `${v}u`) }];
  const filas = [{ n: 'b', v: 2 }, { n: 'a', v: 10 }, { n: 'c', v: null }];

  it('ordena al pulsar un encabezado, alterna el sentido y deja los vacíos al final', async () => {
    const w = mount(PanelTable, { props: { columnas, filas } });
    expect(w.findAll('tbody tr').map((tr) => tr.find('td').text())).toEqual(['b', 'a', 'c']);
    await w.findAll('th button')[1].trigger('click');
    expect(w.findAll('tbody tr').map((tr) => tr.find('td').text())).toEqual(['b', 'a', 'c']); // 2, 10, vacío
    await w.findAll('th button')[1].trigger('click');
    expect(w.findAll('tbody tr').map((tr) => tr.find('td').text())).toEqual(['a', 'b', 'c']); // 10, 2, vacío
    expect(w.findAll('th')[1].attributes('aria-sort')).toBe('descending');
    await w.findAll('th button')[0].trigger('click');
    expect(w.findAll('tbody tr').map((tr) => tr.find('td').text())).toEqual(['a', 'b', 'c']);
  });

  it('enlaza las celdas con enlace y no ordena si se pide sin orden', async () => {
    const w = mount(PanelTable, { props: { columnas, filas, ordenable: false } });
    expect(w.find('td a').attributes('href')).toBe('panel-ficha.html#b');
    expect(w.findAll('th button')).toHaveLength(0);
  });

  it('descarga el CSV de las filas que se ven', async () => {
    const crear = vi.fn(() => 'blob:x');
    URL.createObjectURL = crear;
    URL.revokeObjectURL = vi.fn();
    const clic = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    const w = mount(PanelTable, { props: { columnas, filas, descargable: 'prueba.csv' } });
    await w.find('.pn-barra button').trigger('click');
    expect(crear).toHaveBeenCalledTimes(1);
    expect(clic).toHaveBeenCalled();
    const texto = await crear.mock.calls[0][0].text();
    expect(texto).toContain('Nombre,Valor');
    expect(texto).toContain('a,10u');
    clic.mockRestore();
  });
});

describe('vistas del Panel SP500', () => {
  beforeEach(() => {
    fetchJSON.mockReset();
    plotly.react.mockClear();
    plotly.purge.mockClear();
  });

  it('el resumen muestra las tarjetas, los accesos y las mejores empresas', async () => {
    const w = await montar(PanelView, 'panel');
    expect(w.text()).toContain('491');
    expect(w.findAll('.pn-acceso')).toHaveLength(4);
    expect(w.find('.pn-acceso').attributes('href')).toBe('panel-screening.html');
    expect(filasDe(w)).toHaveLength(2);
  });

  it('el screening dibuja la dispersión y una tabla por sector, y lista las empresas sin puntaje', async () => {
    const w = await montar(PanelScreeningView, 'panel-screening');
    expect(w.text()).toContain('Top 2 global');
    expect(w.text()).toContain('Tech · top 1 de 75');
    expect(w.text()).toContain('Sin puntaje (2)');
    expect(w.text()).toContain('CCC: sin capitalización');
    expect(w.text()).toContain('DDD: sin valor');
    expect(plotly.react).toHaveBeenCalledTimes(1);
    expect(plotly.react.mock.calls[0][1][0].name).toBe('Tech');
  });

  it('el riesgo explica el método con la tasa y la referencia, y dibuja tres gráficos', async () => {
    const w = await montar(PanelRiesgoView, 'panel-riesgo');
    expect(w.text()).toContain('tasa libre de riesgo 4,25%');
    expect(w.text()).toContain('S&P 500 (^GSPC)');
    expect(w.text()).toContain('Movimientos diarios extremos (1 acciones)');
    expect(plotly.react).toHaveBeenCalledTimes(3);
  });

  it('las empresas se filtran por texto y por sector', async () => {
    const w = await montar(PanelEmpresasView, 'panel-empresas');
    expect(filasDe(w)).toHaveLength(3);
    await w.find('input[type=search]').setValue('beta');
    expect(filasDe(w).map((f) => f[0])).toEqual(['BBB']);
    await w.find('input[type=search]').setValue('');
    await w.find('select').setValue('Tech');
    expect(filasDe(w).map((f) => f[0])).toEqual(['AAA', 'CCC']);
    expect(w.text()).toContain('2 empresas');
  });

  it('la ficha sale del hash y muestra medianas, avisos, gráficos, gestores y comparables', async () => {
    const w = await montar(PanelFichaView, 'panel-ficha', '#aaa');
    expect(w.text()).toContain('AAA Inc');
    expect(w.text()).toContain('Software · datos al 2026-12-03');
    expect(w.text()).toContain('sector: 25,0x'); // mediana del P/E
    expect(w.text()).toContain('#3 de 75 en su sector');
    expect(w.text()).toContain('promedio ponderado de acciones diluidas');
    expect(w.text()).toContain('ROE > 100%');
    expect(w.text()).toContain('Gestores que la tienen (13F · 1)');
    expect(w.text()).toContain('Comparables · Software');
    expect(plotly.react.mock.calls.length).toBeGreaterThanOrEqual(6);
    const precio = plotly.react.mock.calls.find((c) => c[1][0].name === 'Cierre');
    expect(precio[1][0].x).toEqual(['2026-12-02', '2026-12-03']);
    expect(document.title).toBe('AAA · AAA Inc');
  });

  it('la ficha avisa si no existe la empresa del hash', async () => {
    const w = await montar(PanelFichaView, 'panel-ficha', '#zzz');
    expect(w.text()).toContain('No hay datos de esa empresa');
  });

  it('las carteras listan gestores, marcan el 13F atrasado y muestran el consenso', async () => {
    const w = await montar(PanelCarterasView, 'panel-carteras');
    expect(filasDe(w)).toHaveLength(2);
    expect(w.find('td a').attributes('href')).toBe('panel-cartera.html#ana');
    expect(w.text()).toContain('Con 13F atrasado (no cuentan en el consenso): Luis (2025-09-30)');
    expect(w.text()).toContain('al menos dos de los 1 gestores con 13F vigente');
  });

  it('la cartera de un gestor sale del hash, avisa el 13F atrasado y muestra movimientos y evolución', async () => {
    const w = await montar(PanelCarteraView, 'panel-cartera', '#Ana');
    expect(w.text()).toContain('13F al 2026-09-30');
    expect(w.text()).toContain('13F atrasado.');
    expect(w.text()).toContain('Movimientos frente al 2026-06-30');
    const movs = filasDe(w, 1).map((f) => f[0]);
    expect(movs).toEqual(['AAA Inc', 'NEW Inc', 'OLD Inc']); // aumentada, nueva y la vendida
    expect(plotly.react).toHaveBeenCalledTimes(3);
  });
});

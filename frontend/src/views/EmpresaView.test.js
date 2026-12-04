// Pruebas de EmpresaView: carga de la ficha por el hash de la ruta, ejercicio elegido en los diagramas de flujos y título de la pestaña.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';
import { claveEmpresa } from '../lib/empresa.js';

const fetchJSON = vi.hoisted(() => vi.fn());
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));

import EmpresaView from './EmpresaView.vue';

const base = { Ticker: 'OKTA', Name: 'Okta', TickerHref: 'https://stockanalysis.com/stocks/okta/', Verdict: { Level: 'good', Text: 'Bien' }, Facts: 'hechos', Sections: [] };
const ficha = { ...base, Flows: { Currency: 'USD', Years: [{ Label: 'FY2026', Date: '2026-01-31', Income: '<svg class="s1"></svg>' }, { Label: 'FY2025', Date: '2025-01-31', IncomeNote: 'sin datos' }] } };

async function montar(hash, datos) {
  fetchJSON.mockImplementation(async (url) => (url === 'data/empresa.json' ? { Page: 'empresa', SiteName: 'Momentum y Scores', DocTitle: 'Momentum y Scores · Evaluador de empresas' } : datos(url)));
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:x(.*)*', component: EmpresaView }] });
  await router.push(`/empresa.html${hash}`);
  const w = mount(EmpresaView, { global: { plugins: [router] } });
  await flushPromises();
  return { w, router };
}

describe('claveEmpresa', () => {
  it('pone en mayúsculas y reemplaza lo raro por «_», igual que Go', () => {
    expect(claveEmpresa('#okta')).toBe('OKTA');
    expect(claveEmpresa('#brk/b')).toBe('BRK_B');
    expect(claveEmpresa('#brk-b')).toBe('BRK-B');
    expect(claveEmpresa('')).toBe('');
    expect(claveEmpresa('#%E0%A4%A')).toBe('_E0_A4_A');
  });
});

describe('EmpresaView', () => {
  beforeEach(() => {
    fetchJSON.mockReset();
  });

  it('pide empresas/<TICKER>.json con la clave en mayúsculas y pone el título', async () => {
    const { w } = await montar('#okta', async () => ficha);
    expect(fetchJSON).toHaveBeenCalledWith('empresas/OKTA.json');
    expect(w.find('h3 strong').text()).toBe('OKTA');
    expect(document.title).toBe('OKTA · Momentum y Scores');
  });

  it('avisa si no hay datos de la empresa', async () => {
    const { w } = await montar('#zzz', async () => null);
    expect(w.text()).toContain('No hay datos de esa empresa en el evaluador.');
  });

  it('cambia de empresa cuando cambia el hash', async () => {
    const { w, router } = await montar('#okta', async (url) => (url.endsWith('OKTA.json') ? ficha : { ...base, Ticker: 'JPM', Name: 'JPMorgan' }));
    await router.replace({ hash: '#jpm' });
    await flushPromises();
    expect(w.find('h3 strong').text()).toBe('JPM');
  });

  it('el ejercicio elegido cambia el diagrama y vuelve al más reciente con otra empresa', async () => {
    const { w, router } = await montar('#okta', async () => ficha);
    expect(w.find('.sankey').exists()).toBe(true);
    await w.find('.flows select').setValue(1);
    expect(w.find('.sankey').exists()).toBe(false);
    expect(w.text()).toContain('sin datos');
    await router.replace({ hash: '#okta2' });
    await flushPromises();
    expect(w.find('.sankey').exists()).toBe(true);
  });

  const pill = { Level: 'good', Text: 'Bien' };
  const metrica = (extra = {}) => ({ Name: 'ROE', Why: 'porque sí', Value: '20 %', Pill: pill, ...extra });
  const secciones = [
    { ID: 'profit', Title: 'Rentabilidad', Why: 'ayuda', Pill: pill, Kind: 'metrics', Metrics: [metrica(), metrica({ Name: 'ROA', Spark: '<svg class="spark"></svg>', HasRange: true, Lo: '1', Hi: '9', Left: 40, Note: 'una nota' })] },
    { ID: 'trend', Title: 'Tendencia', Why: 'ayuda', Pill: pill, Kind: 'metrics', Wide: true, Metrics: [metrica({ Name: 'EMA', Spark: '<svg class="spark"></svg>', Note: 'sobre la media' }), metrica({ Name: 'RSI' })] },
    { ID: 'peers', Title: 'Competidores', Why: 'ayuda', Pill: pill, Kind: 'peers', Intro: 'Comparación', Peers: {
      Ticker: 'OKTA', Heads: [{ Ticker: 'CRWD', Name: 'CrowdStrike' }],
      Rows: [{ Name: 'P/E', Why: 'precio sobre utilidad', Mine: '20', MineBest: true, Values: [{ Text: '30', Best: false }], Median: '25', Pill: pill }],
    } },
    { ID: 'solo', Title: 'Sin pares', Why: 'ayuda', Pill: pill, Kind: 'peers-none' },
    { ID: 'vacio', Title: 'Vacía', Why: 'ayuda', Pill: pill, Kind: 'empty' },
  ];

  it('pinta cada tipo de sección: métricas, tendencia, competidores, sin pares y vacía', async () => {
    const { w } = await montar('#okta', async () => ({ ...base, Bank: true, Sections: secciones }));
    expect(w.text()).toContain('Banco o aseguradora');
    expect(w.findAll('.sec')).toHaveLength(5);
    expect(w.find('#sec-trend').element.closest('.sec').classList.contains('wide')).toBe(true);
    expect(w.findAll('.rows .row')).toHaveLength(2);
    expect(w.find('.rng').attributes('aria-label')).toBe('De 1 a 9');
    expect(w.find('.dot').attributes('style')).toContain('left: 40%');
    expect(w.findAll('.mcard')).toHaveLength(2);
    expect(w.findAll('.spark')).toHaveLength(2);
    expect(w.findAll('.note').map((n) => n.text())).toEqual(['una nota', 'sobre la media']);
    expect(w.find('th[title=CrowdStrike]').text()).toBe('CRWD');
    expect(w.find('td.me').classes()).toContain('best');
    expect(w.text()).toContain('No hay otras empresas de la misma industria');
    expect(w.text()).toContain('Sin datos suficientes de Yahoo Finance.');
  });

  it('el diagrama de caja usa su propia nota cuando falta', async () => {
    const f = { ...ficha, Flows: { Currency: 'USD', Years: [{ Label: 'FY2026', Date: '2026-01-31', Cash: '<svg class="c1"></svg>', IncomeNote: 'sin resultados' }, { Label: 'FY2025', Date: '2025-01-31', CashNote: 'sin caja' }] } };
    const { w } = await montar('#okta', async () => f);
    expect(w.find('.c1').exists()).toBe(true);
    expect(w.text()).toContain('sin resultados');
    await w.find('.flows select').setValue(1);
    expect(w.text()).toContain('sin caja');
  });

  it('sin diagramas no falla', async () => {
    const { w } = await montar('#jpm', async () => base);
    expect(w.find('.flows').exists()).toBe(false);
  });
});

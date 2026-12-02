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

  it('sin diagramas no falla', async () => {
    const { w } = await montar('#jpm', async () => base);
    expect(w.find('.flows').exists()).toBe(false);
  });
});

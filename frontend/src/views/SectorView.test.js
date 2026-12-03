// Pruebas de SectorView: pinta la señal y los gráficos desde data/sector.json, cambia la ventana, los atajos de fecha y la leyenda.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';

const fetchJSON = vi.hoisted(() => vi.fn());
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));

import SectorView from './SectorView.vue';

const fechas = Array.from({ length: 60 }, (_, i) => new Date(Date.UTC(2026, 9, 1 + i)).toISOString().slice(0, 10));
const px = (k) => fechas.map((_, i) => 100 + i * k);
const sector = (tk, nombre, k) => ({ tk, nombre, ret5: k / 10, ret5_ant: 0, ret5_hace20: 0, ret20: k / 5, ret20_ant: 0, ret20_hace20: 0 });

const body = (rotar = false) => ({
  ultima: fechas[59],
  referencia: fechas[54],
  fechas,
  series: [{ tk: 'XLB', nombre: 'Materiales', px: px(1) }, { tk: 'XLE', nombre: 'Energía', px: px(2) }],
  sectores: [sector('XLB', 'Materiales', 1), sector('XLE', 'Energía', 2)],
  bench: { tk: 'SPY', ret5: 0.01, ret20: 0.02, px: px(0.5) },
  senal: {
    estrategia: 'retorno de 12 meses', top: 1, cierre: '2026-11', ranking: [{ tk: 'XLE', ret: 0.4 }, { tk: 'XLB', ret: 0.1 }],
    actual: 'XLE', nueva: rotar ? 'XLB' : 'XLE', rotar, revision: '2027-01-01', revision_mes: 'diciembre de 2026',
  },
  omitidos: ['XLC'],
});

async function montar(b = body()) {
  fetchJSON.mockImplementation(async () => ({ Page: 'sector', Body: b, DocTitle: 'Sectores' }));
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { template: '<i/>' } }] });
  const w = mount(SectorView, { global: { plugins: [router] } });
  await flushPromises();
  return w;
}

describe('SectorView', () => {
  beforeEach(() => fetchJSON.mockReset());

  it('muestra MANTENER y los cuatro gráficos', async () => {
    const w = await montar();
    expect(w.find('.sx-estado').text()).toBe('MANTENER');
    expect(w.findAll('.sx-chart svg')).toHaveLength(4);
    expect(w.text()).toContain('Sin historia suficiente: XLC.');
  });

  it('avisa la rotación con la posición nueva', async () => {
    const w = await montar(body(true));
    expect(w.find('.sx-estado').text()).toBe('ROTAR a XLB');
    expect(w.find('.sx-estado').classes()).toContain('rotar');
  });

  it('cambia entre 20 y 5 días', async () => {
    const w = await montar();
    const svg = () => w.findAll('.sx-chart svg')[1].html();
    expect(svg()).toContain('+40.0%');
    await w.findAll('.seg')[0].findAll('button')[1].trigger('click');
    expect(svg()).toContain('+20.0%');
    expect(w.findAll('.seg')[0].findAll('button')[1].attributes('aria-pressed')).toBe('true');
  });

  it('el atajo «Todo» marca el primer día y la leyenda oculta un sector', async () => {
    const w = await montar();
    const atajos = w.findAll('.seg')[1].findAll('button');
    await atajos[atajos.length - 1].trigger('click');
    expect(w.find('input[type=date]').element.value).toBe(fechas[0]);
    expect(atajos[atajos.length - 1].attributes('aria-pressed')).toBe('true');
    const semana = () => w.findAll('.sx-chart svg')[2].html();
    expect(semana()).toContain('XLE');
    await w.findAll('.sx-leyenda button')[1].trigger('click');
    expect(semana()).not.toContain('XLE');
    expect(w.findAll('.sx-leyenda button')[1].attributes('aria-pressed')).toBe('false');
  });
});

// Pruebas de PlotlyChart: dibuja al entrar en pantalla (o de inmediato sin IntersectionObserver), repinta con otros datos o tema y limpia al salir.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { flushPromises, mount } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const plotly = vi.hoisted(() => ({ react: vi.fn(async () => {}), purge: vi.fn() }));
vi.mock('plotly.js-cartesian-dist-min', () => ({ default: plotly }));

import { useTheme } from '../composables/useTheme.js';
import PlotlyChart from './PlotlyChart.vue';

const spec = (y = 1) => ({ data: [{ x: [1], y: [y] }], layout: { title: 'T' } });
let observadores;

class FalsoObservador {
  constructor(cb) {
    this.cb = cb;
    this.disconnect = vi.fn();
    this.observe = vi.fn();
    observadores.push(this);
  }
}

beforeEach(() => {
  observadores = [];
  plotly.react.mockClear();
  plotly.purge.mockClear();
});

afterEach(() => vi.unstubAllGlobals());

describe('PlotlyChart sin IntersectionObserver', () => {
  it('dibuja de inmediato con los datos y las opciones del gráfico', async () => {
    vi.stubGlobal('IntersectionObserver', undefined);
    const w = mount(PlotlyChart, { props: { spec: spec(), alto: 300 } });
    await flushPromises();
    expect(w.element.style.height).toBe('300px');
    expect(plotly.react).toHaveBeenCalledTimes(1);
    const [el, data, layout, opciones] = plotly.react.mock.calls[0];
    expect(el).toBe(w.element);
    expect(data).toEqual(spec().data);
    expect(layout).toBeTruthy();
    expect(opciones).toEqual({ displaylogo: false, responsive: true });
    w.unmount();
  });

  it('repinta cuando cambian los datos o el tema y purga al desmontar', async () => {
    vi.stubGlobal('IntersectionObserver', undefined);
    const w = mount(PlotlyChart, { props: { spec: spec() } });
    await flushPromises();
    await w.setProps({ spec: spec(2) });
    await flushPromises();
    expect(plotly.react).toHaveBeenCalledTimes(2);
    useTheme().alternar();
    await flushPromises();
    expect(plotly.react).toHaveBeenCalledTimes(3);
    w.unmount();
    expect(plotly.purge).toHaveBeenCalledTimes(1);
  });

  it('si se desmonta antes de cargar Plotly no dibuja ni purga', async () => {
    vi.stubGlobal('IntersectionObserver', undefined);
    const w = mount(PlotlyChart, { props: { spec: spec() } });
    w.unmount();
    await flushPromises();
    expect(plotly.react).not.toHaveBeenCalled();
    expect(plotly.purge).not.toHaveBeenCalled();
  });
});

describe('PlotlyChart con IntersectionObserver', () => {
  beforeEach(() => vi.stubGlobal('IntersectionObserver', FalsoObservador));

  it('no dibuja hasta que el gráfico está por entrar en pantalla', async () => {
    const w = mount(PlotlyChart, { props: { spec: spec() } });
    const [obs] = observadores;
    expect(obs.observe).toHaveBeenCalledWith(w.element);
    await w.setProps({ spec: spec(2) });
    await flushPromises();
    expect(plotly.react).not.toHaveBeenCalled();

    obs.cb([{ isIntersecting: false }]);
    await flushPromises();
    expect(plotly.react).not.toHaveBeenCalled();

    obs.cb([{ isIntersecting: true }]);
    await flushPromises();
    expect(obs.disconnect).toHaveBeenCalled();
    expect(plotly.react).toHaveBeenCalledTimes(1);
    w.unmount();
  });
});

// Pruebas de GrafoView: carga el JSON, entrega al dibujo (simulado) los filtros del panel, muestra el detalle con su evidencia y limpia al salir.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const fetchJSON = vi.hoisted(() => vi.fn());
const grafo = vi.hoisted(() => ({ actualizar: vi.fn(), destruir: vi.fn() }));
const crearGrafo = vi.hoisted(() => vi.fn(() => grafo));
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));
vi.mock('../lib/grafo.js', async (original) => ({ ...(await original()), crearGrafo }));

import GrafoView from './GrafoView.vue';

const DATOS = {
  nodos: [{ id: 'A', s: 'chips', tk: 'A', n: 'A Corp', us: true }, { id: 'B', s: 'nube', tk: 'B', n: 'B Corp', us: true }],
  enlaces: [], umbral: 5, umbralizadas: [], cuello: { dependientes: 3, sin_alternativa: 2, fraccion: 0.5 },
  fuentes: [{ id: 'k', txt: '10-K', activa: true, color: '#111' }, { id: 'm', txt: 'Memoria', activa: false, color: '#222' }],
};

const detalle = (extra = {}) => ({
  nombre: 'A Corp', tk: 'A', us: true, sector: 'chips', proveedores: [], clientes: ['B'], invierte: [], recibe: [], rivales: [], acuerdos: [], cuello: null, evidencias: [], ...extra,
});

async function montar(datos = DATOS) {
  fetchJSON.mockImplementation(async (url) => (url === 'grafo/grafo.json' ? datos : null));
  const w = mount(GrafoView, { attachTo: document.body });
  await flushPromises();
  return w;
}

beforeEach(() => {
  fetchJSON.mockReset();
  crearGrafo.mockClear();
  grafo.actualizar.mockClear();
  grafo.destruir.mockClear();
  document.body.innerHTML = '';
});

describe('GrafoView', () => {
  it('avisa si no baja el JSON y no crea el grafo', async () => {
    const w = await montar(null);
    expect(w.find('#grafo-estado').text()).toContain('No se pudo cargar grafo/grafo.json');
    expect(crearGrafo).not.toHaveBeenCalled();
  });

  it('crea el grafo y arma el panel con tipos, fuentes activas, sectores y la nota del cuello', async () => {
    const w = await montar();
    expect(crearGrafo).toHaveBeenCalledWith(w.find('#grafo-c').element, DATOS, expect.any(Object));
    expect(w.find('#grafo-estado').text()).toBe('');
    expect(w.findAll('#grafo-tipos input')).toHaveLength(4);
    expect(w.findAll('#grafo-fuentes input').map((i) => i.element.checked)).toEqual([true, false]);
    expect(w.findAll('#grafo-sectores input')).toHaveLength(2);
    expect(w.find('#grafo-cuellonota').text()).toContain('al menos 3 clientes');
    expect(w.find('#grafo-umbralv').text()).toBe('5');
  });

  it('cada cambio del panel llega al dibujo con los valores completos', async () => {
    const w = await montar();
    await w.find('input[value=burbujas]').setValue(true);
    expect(grafo.actualizar).toHaveBeenLastCalledWith({
      vista: 'burbujas', tipos: ['suministra', 'invierte', 'acuerdo', 'compite'], fuentes: ['k'], sectores: ['chips', 'nube'], umbral: 5, marcar: true,
    });
    await w.find('#grafo-marcar').setValue(false);
    await w.find('#grafo-umbral').setValue('9');
    expect(grafo.actualizar).toHaveBeenLastCalledWith(expect.objectContaining({ umbral: 9, marcar: false }));
    await w.findAll('#grafo-fuentes input')[1].setValue(true);
    expect(grafo.actualizar).toHaveBeenLastCalledWith(expect.objectContaining({ fuentes: ['k', 'm'] }));
  });

  it('el detalle muestra relaciones, cuello y evidencia con enlace seguro', async () => {
    const w = await montar();
    expect(w.find('#grafo-detalle').text()).toContain('Pasa el cursor');
    const onDetalle = crearGrafo.mock.calls[0][2].onDetalle;
    const frase = 'x'.repeat(300);
    onDetalle(detalle({
      us: false, cuello: { dep: 3, sinAlt: 2 },
      evidencias: [
        { de: 'A', a: 'B', flecha: true, tipo: 'suministra', fuente: '10-K', confianza: 8, doc: { url: 'https://sec.gov/x', doc: 'Acme', form: '10-K', fecha: '2026', frase } },
        { de: 'A', a: 'C', flecha: false, tipo: 'acuerdo', fuente: 'Memoria', confianza: null, doc: null },
      ],
    }));
    await flushPromises();
    const d = w.find('#grafo-detalle');
    expect(d.text()).toContain('A Corp (A) · no cotiza en EE. UU.');
    expect(d.text()).toContain('Clientes: B');
    expect(d.text()).toContain('Proveedores: —');
    expect(d.text()).toContain('Cuello de botella: 3 clientes visibles, 2 sin proveedor');
    expect(d.text()).toContain('A → B (suministra, 10-K, confianza 8)');
    expect(d.text()).toContain('A – C (acuerdo, Memoria)');
    expect(d.text()).toContain('sin documento de respaldo');
    expect(d.text()).toContain(`“${'x'.repeat(260)}…”`);
    expect(d.find('a').attributes('href')).toBe('https://sec.gov/x');

    onDetalle(null);
    await flushPromises();
    expect(w.find('#grafo-detalle').text()).toContain('Pasa el cursor');
  });

  it('al desmontar cancela el dibujo', async () => {
    const w = await montar();
    w.unmount();
    expect(grafo.destruir).toHaveBeenCalledTimes(1);
  });

  it('si se desmonta antes de que baje el JSON no crea el grafo', async () => {
    let entregar;
    fetchJSON.mockImplementation((url) => (url === 'grafo/grafo.json' ? new Promise((r) => (entregar = () => r(DATOS))) : Promise.resolve(null)));
    const w = mount(GrafoView, { attachTo: document.body });
    await flushPromises();
    w.unmount();
    entregar();
    await flushPromises();
    expect(crearGrafo).not.toHaveBeenCalled();
  });
});

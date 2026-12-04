// Pruebas de crearGrafo con un canvas simulado: dibujo por cuadros, detalle al pasar el cursor, arrastre, filtros, ajuste de tamaño y limpieza.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { crearGrafo } from './grafo.js';

const nodo = (id, s, extra = {}) => ({ id, s, tk: id, n: `${id} Corp`, us: true, ...extra });
const doc = { doc: '10-K', form: '10-K', fecha: '2026-01-01', url: 'https://sec.gov/x', frase: 'Texto' };
const enlace = (o, d, t, src) => ({ o, d, t, src });

const DATOS = {
  nodos: [nodo('A', 'chips'), nodo('B', 'chips', { us: false }), nodo('C1', 'nube'), nodo('C2', 'nube'), nodo('C3', 'nube'), nodo('LONGTK', 'nube', { n: 'Long Name Inc' })],
  enlaces: [
    enlace('A', 'C1', 'suministra', { k: { p: 8, ev: [doc] } }),
    enlace('A', 'C2', 'suministra', { k: { p: 8, ev: [doc] } }),
    enlace('A', 'C3', 'suministra', { k: { p: 8, ev: [doc] } }),
    enlace('B', 'A', 'invierte', { k: { p: 9, ev: [] } }),
    enlace('C2', 'LONGTK', 'acuerdo', { k: { p: 9, ev: [] } }),
    enlace('C3', 'B', 'compite', { k: { p: 3, ev: [] } }),
  ],
  fuentes: [{ id: 'k', txt: '10-K', activa: true, color: '#111' }, { id: 'm', txt: 'Memoria', activa: false, color: '#222' }],
  umbralizadas: ['k'],
  umbral: 5,
  cuello: { dependientes: 3, sin_alternativa: 2, fraccion: 0.5 },
};

const opciones = (extra = {}) => ({
  vista: 'grafo', tipos: ['suministra', 'invierte', 'acuerdo', 'compite'], fuentes: ['k'], sectores: ['chips', 'nube'], umbral: 5, marcar: true, ...extra,
});

let ctx, cv, tamano, cuadro, onResize, onDetalle, grafo, cancelado;

function lienzoFalso() {
  const base = { createRadialGradient: vi.fn(() => ({ addColorStop: vi.fn() })) };
  ctx = new Proxy(base, {
    get: (t, k) => (k in t ? t[k] : (t[k] = vi.fn())),
  });
  const padre = document.body.appendChild(document.createElement('div'));
  cv = padre.appendChild(document.createElement('canvas'));
  cv.getContext = () => ctx;
  cv.getBoundingClientRect = () => ({ left: 0, top: 0 });
  cv.setPointerCapture = vi.fn();
  Object.defineProperty(cv, 'clientWidth', { get: () => tamano.w });
  Object.defineProperty(cv, 'clientHeight', { get: () => tamano.h });
}

const evento = (tipo, x, y, extra = {}) => {
  const ev = new MouseEvent(tipo, { clientX: x, clientY: y, bubbles: true, cancelable: true });
  return Object.assign(ev, { pointerId: 1, pointerType: 'mouse' }, extra);
};
const mover = (x, y, extra) => cv.dispatchEvent(evento('pointermove', x, y, extra));
const cuadros = (n) => {
  for (let i = 0; i < n; i++) cuadro();
};
const ultimo = () => onDetalle.mock.calls.filter(([d]) => d).at(-1)?.[0];

// Barre el lienzo hasta que el cursor cae sobre la empresa pedida.
function sobre(tk) {
  for (let y = 0; y < tamano.h; y += 3) {
    for (let x = 0; x < tamano.w; x += 3) {
      mover(x, y);
      if (ultimo()?.tk === tk && cv.style.cursor === 'grab') return [x, y];
    }
  }
  throw new Error(`sin ${tk} bajo el cursor`);
}

beforeEach(() => {
  tamano = { w: 800, h: 600 };
  onDetalle = vi.fn();
  cancelado = 0;
  vi.stubGlobal('requestAnimationFrame', (cb) => ((cuadro = cb), 7));
  vi.stubGlobal('cancelAnimationFrame', () => cancelado++);
  vi.stubGlobal('matchMedia', () => ({ matches: false }));
  vi.stubGlobal('ResizeObserver', class { constructor(cb) { onResize = cb; } observe() {} disconnect() {} });
  lienzoFalso();
  grafo = crearGrafo(cv, DATOS, { onDetalle });
});

afterEach(() => {
  grafo.destruir();
  vi.unstubAllGlobals();
  document.body.innerHTML = '';
});

describe('crearGrafo', () => {
  it('ajusta el lienzo al tamaño real y dibuja el primer cuadro', () => {
    expect([cv.width, cv.height]).toEqual([800, 600]);
    expect(ctx.clearRect).toHaveBeenCalledWith(0, 0, 800, 600);
    expect(ctx.fillText).toHaveBeenCalled();
    expect(ctx.stroke).toHaveBeenCalled();
  });

  it('el detalle de una empresa trae sus relaciones, el cuello y la evidencia', () => {
    cuadros(30);
    sobre('A');
    const d = ultimo();
    expect(d).toMatchObject({ nombre: 'A Corp', us: true, sector: 'chips', clientes: ['C1', 'C2', 'C3'], recibe: ['B'], proveedores: [], cuello: { dep: 3, sinAlt: 3 } });
    expect(d.evidencias).toHaveLength(4);
    expect(d.evidencias[0]).toMatchObject({ de: 'A', a: 'C1', flecha: true, tipo: 'suministra', fuente: '10-K', confianza: 8, doc });
    expect(d.evidencias[3].doc).toBeNull();
  });

  it('no muestra los enlaces bajo el umbral hasta que se baja', () => {
    cuadros(30);
    sobre('B');
    expect(ultimo().rivales).toEqual([]);
    grafo.actualizar(opciones({ umbral: 0 }));
    expect(ultimo().rivales).toEqual(['C3']);
    expect(ultimo().cuello).toBeNull();
  });

  it('actualizar filtra por tipo y fuente, y avisa el detalle del enfocado', () => {
    cuadros(30);
    sobre('A');
    const antes = onDetalle.mock.calls.length;
    grafo.actualizar(opciones({ tipos: ['suministra'], marcar: false }));
    expect(onDetalle.mock.calls.length).toBe(antes + 1);
    expect(ultimo().recibe).toEqual([]);
    grafo.actualizar(opciones({ fuentes: [] }));
    expect(ultimo().clientes).toEqual([]);
  });

  it('recorre las tres vistas sin errores', () => {
    cuadros(20);
    sobre('A');
    for (const vista of ['burbujas', 'burbujas3d', 'grafo']) {
      grafo.actualizar(opciones({ vista }));
      expect(() => cuadros(40)).not.toThrow();
    }
    expect(ctx.createRadialGradient).toHaveBeenCalled();
  });

  it('en burbujas rotula con el nombre cuando el símbolo es largo', () => {
    grafo.actualizar(opciones({ vista: 'burbujas' }));
    cuadros(60);
    const textos = ctx.fillText.mock.calls.map((c) => c[0]);
    expect(textos).toContain('Long');
    expect(textos.some((t) => /enlaces$/.test(t))).toBe(true);
  });

  it('arrastra una empresa y la suelta', () => {
    cuadros(30);
    const [x, y] = sobre('C1');
    cv.dispatchEvent(evento('pointerdown', x, y));
    expect(cv.setPointerCapture).toHaveBeenCalledWith(1);
    mover(x + 5, y + 5);
    cuadros(3);
    cv.dispatchEvent(evento('pointerup', x + 5, y + 5));
    cv.dispatchEvent(evento('pointercancel', 0, 0));
    cv.dispatchEvent(evento('pointerdown', 1, 1));
    expect(cv.setPointerCapture).toHaveBeenCalledTimes(1);
  });

  it('el toque sobre el vacío deja pasar el scroll y sobre una empresa lo bloquea', () => {
    cuadros(30);
    const [x, y] = sobre('A');
    const toque = (px, py) => Object.assign(new Event('touchstart', { cancelable: true }), { touches: [{ clientX: px, clientY: py }] });
    const fuera = toque(0, 0);
    cv.dispatchEvent(fuera);
    expect(fuera.defaultPrevented).toBe(false);
    const dentro = toque(x, y);
    cv.dispatchEvent(dentro);
    expect(dentro.defaultPrevented).toBe(true);
    const sinDedos = Object.assign(new Event('touchstart', { cancelable: true }), { touches: [] });
    cv.dispatchEvent(sinDedos);
    expect(sinDedos.defaultPrevented).toBe(false);
  });

  it('con puntero táctil mover no enfoca, y al salir con ratón se quita el foco', () => {
    cuadros(30);
    const [x, y] = sobre('A');
    mover(0, 0);
    onDetalle.mockClear();
    mover(x, y, { pointerType: 'touch' });
    expect(onDetalle).not.toHaveBeenCalled();
    mover(x, y);
    expect(onDetalle).toHaveBeenCalledTimes(1);
    cv.dispatchEvent(evento('pointerleave', 0, 0));
    expect(onDetalle).toHaveBeenLastCalledWith(null);
  });

  it('en pantallas táctiles salir del lienzo conserva el foco', () => {
    cuadros(30);
    sobre('A');
    onDetalle.mockClear();
    vi.stubGlobal('matchMedia', () => ({ matches: true }));
    cv.dispatchEvent(evento('pointerleave', 0, 0));
    expect(onDetalle).not.toHaveBeenCalled();
  });

  it('reescala las posiciones al cambiar el tamaño y lo ignora si es cero', () => {
    cuadros(10);
    tamano = { w: 400, h: 300 };
    onResize();
    expect([cv.width, cv.height]).toEqual([400, 300]);
    tamano = { w: 0, h: 0 };
    onResize();
    expect([cv.width, cv.height]).toEqual([400, 300]);
  });

  it('relee los colores cuando cambia el tema', async () => {
    document.documentElement.style.setProperty('--fg', '#abcdef');
    document.documentElement.dataset.theme = 'light';
    await new Promise((r) => setTimeout(r, 0));
    expect(() => cuadros(2)).not.toThrow();
  });

  it('destruir cancela la animación y quita los listeners', () => {
    const [x, y] = [sobre('A')[0], 0];
    cuadros(5);
    onDetalle.mockClear();
    grafo.destruir();
    expect(cancelado).toBe(1);
    mover(0, 0);
    mover(x, y);
    expect(onDetalle).not.toHaveBeenCalled();
  });
});

// Pruebas del router: una ruta .html por página, comodín a «no encontrada», carga diferida de cada vista y comportamiento del scroll.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { afterEach, describe, expect, it, vi } from 'vitest';
import { PAGES } from './pages.js';
import { router, routes, scrollBehavior } from './router.js';

vi.mock('plotly.js-cartesian-dist-min', () => ({ default: { react: vi.fn(), purge: vi.fn() } }));

afterEach(() => (document.body.innerHTML = ''));

describe('rutas', () => {
  it('declara la raíz, una ruta por página y el comodín', () => {
    expect(routes.map((r) => r.path)).toEqual(['/', ...PAGES.map((p) => `/${p}.html`), '/:resto(.*)*']);
  });

  it('cada ruta carga su vista', async () => {
    const vistas = await Promise.all(routes.map((r) => r.component()));
    for (const v of vistas) expect(v.default).toBeTruthy();
  });

  it('resuelve direcciones conocidas y desconocidas', () => {
    expect(router.resolve('/quant.html').matched).toHaveLength(1);
    expect(router.resolve('/nada/que/ver').matched[0].path).toBe('/:resto(.*)*');
  });
});

describe('scrollBehavior', () => {
  const ruta = (path, hash = '') => ({ path, hash });

  it('conserva la posición guardada al volver atrás', () => {
    const guardada = { left: 0, top: 120 };
    expect(scrollBehavior(ruta('/a'), ruta('/b'), guardada)).toBe(guardada);
  });

  it('va al elemento del ancla si existe', () => {
    document.body.innerHTML = '<div id="AAPL"></div>';
    expect(scrollBehavior(ruta('/a', '#AAPL'), ruta('/b'), null)).toEqual({ el: document.getElementById('AAPL') });
  });

  it('con un ancla sin elemento o mal codificada cae a las reglas generales', () => {
    expect(scrollBehavior(ruta('/a', '#nada'), ruta('/a'), null)).toBe(false);
    expect(scrollBehavior(ruta('/a', '#%E0%A4%A'), ruta('/b'), null)).toEqual({ top: 0 });
  });

  it('no desplaza si solo cambia el hash y sube al cambiar de página', () => {
    expect(scrollBehavior(ruta('/a', '#x'), ruta('/a'), null)).toBe(false);
    expect(scrollBehavior(ruta('/b'), ruta('/a'), null)).toEqual({ top: 0 });
  });
});

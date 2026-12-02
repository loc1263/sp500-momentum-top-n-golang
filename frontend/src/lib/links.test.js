// Pruebas de la navegación SPA con los enlaces de Go: qué hrefs son páginas del sitio y qué clics interceptan.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { destino } from './destino.js';
import { instalarEnlaces } from './links.js';

describe('destino', () => {
  it('convierte hrefs relativos de páginas en destinos del router', () => {
    expect(destino('visor.html')).toEqual({ path: '/visor.html', hash: '' });
    expect(destino('empresa.html#AAPL')).toEqual({ path: '/empresa.html', hash: '#AAPL' });
    expect(destino('./lab-backtest.html#200-10')).toEqual({ path: '/lab-backtest.html', hash: '#200-10' });
    expect(destino('lab.html')).toEqual({ path: '/lab.html', hash: '' });
  });

  it('ignora externos, descargas, anclas sueltas y páginas desconocidas', () => {
    for (const h of ['https://stockanalysis.com/', 'javascript:alert(1)', '//otro.com/visor.html', 'evaluador.xlsx', '#', '', 'otra.html', 'a/visor.html']) {
      expect(destino(h)).toBeNull();
    }
  });
});

describe('instalarEnlaces', () => {
  let router;
  let quitar;
  beforeEach(() => {
    router = { push: vi.fn() };
    quitar = instalarEnlaces(router);
    document.body.innerHTML = `<a id="a" href="empresa.html#AAPL"><b>x</b></a><a id="ext" href="https://x.com/">e</a>
      <a id="blank" href="visor.html" target="_blank">b</a><a id="dl" href="visor.html" download>d</a>`;
  });
  afterEach(() => quitar());

  const clic = (sel, init = {}) => {
    const ev = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0, ...init });
    document.querySelector(sel).dispatchEvent(ev);
    return ev;
  };

  it('un clic sobre un enlace del sitio navega sin recargar (también desde un hijo)', () => {
    const ev = clic('#a b');
    expect(router.push).toHaveBeenCalledWith({ path: '/empresa.html', hash: '#AAPL' });
    expect(ev.defaultPrevented).toBe(true);
  });

  it('deja pasar externos, nueva pestaña, descargas y clics con modificadores', () => {
    clic('#ext');
    clic('#blank');
    clic('#dl');
    clic('#a', { ctrlKey: true });
    clic('#a', { button: 1 });
    expect(router.push).not.toHaveBeenCalled();
  });
});

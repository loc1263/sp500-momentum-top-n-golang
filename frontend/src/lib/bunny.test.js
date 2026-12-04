// Pruebas de bunny.js: no se instala con «reducir movimiento», pasea, huye del cursor, se queda quieto arrinconado y saluda al hacer clic.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { instalarConejito } from './bunny.js';

let cuadros;
const siguiente = (ms = 1000) => cuadros.at(-1)(performance.now() + ms);
const x = () => Number(/translateX\(([\d.]+)px\)/.exec(document.querySelector('.bunny').style.transform)[1]);

beforeEach(() => {
  cuadros = [];
  vi.stubGlobal('requestAnimationFrame', (cb) => cuadros.push(cb));
  vi.stubGlobal('matchMedia', () => ({ matches: false }));
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
  document.body.innerHTML = '';
});

describe('instalarConejito', () => {
  it('no hace nada con «reducir movimiento»', () => {
    vi.stubGlobal('matchMedia', () => ({ matches: true }));
    instalarConejito();
    expect(document.querySelector('.bunny')).toBeNull();
  });

  it('pasea hacia la derecha mirando a ese lado', () => {
    instalarConejito();
    siguiente();
    expect(x()).toBeCloseTo(4);
    expect(document.querySelector('.turn').style.transform).toBe('scaleX(-1)');
    expect(document.querySelector('.hop').classList.contains('moving')).toBe(true);
  });

  it('da la vuelta al llegar al borde derecho', () => {
    instalarConejito();
    for (let i = 0; i < 400; i++) siguiente();
    expect(x()).toBeLessThan(window.innerWidth - 40);
    expect(x()).toBeGreaterThan(0);
  });

  it('huye del cursor cercano', () => {
    instalarConejito();
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: 10, clientY: window.innerHeight - 20 }));
    siguiente();
    expect(x()).toBeCloseTo(9.5);
  });

  it('arrinconado contra el borde izquierdo se queda quieto', () => {
    instalarConejito();
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: 30, clientY: window.innerHeight - 20 }));
    siguiente();
    expect(x()).toBe(0);
  });

  it('con el cursor encima no huye', () => {
    instalarConejito();
    const cuerpo = document.querySelector('.body');
    cuerpo.dispatchEvent(new MouseEvent('mouseenter'));
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: 10, clientY: window.innerHeight - 20 }));
    siguiente();
    expect(x()).toBeCloseTo(4);
    cuerpo.dispatchEvent(new MouseEvent('mouseleave'));
    siguiente();
    expect(x()).toBeGreaterThan(4);
  });

  it('saluda al hacer clic, se detiene y retira el cartel', () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
    instalarConejito();
    const cuerpo = document.querySelector('.body');
    cuerpo.click();
    cuerpo.click();
    expect(document.querySelectorAll('.sign')).toHaveLength(1);
    expect(document.querySelector('.sign').textContent).toContain('Hola');
    siguiente();
    expect(x()).toBe(0);
    vi.advanceTimersByTime(2500);
    expect(document.querySelector('.sign')).toBeNull();
    siguiente();
    expect(x()).toBeGreaterThan(0);
  });
});

// Pruebas del globo de ayuda para pantallas táctiles.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';
import { instalarGlobo } from './hint-pop.js';

const touch = (on) => {
  window.matchMedia = vi.fn(() => ({ matches: on }));
};
const click = (sel) => document.querySelector(sel).dispatchEvent(new MouseEvent('click', { bubbles: true }));

let quitar;
beforeAll(() => {
  document.body.innerHTML = `
    <span class="hint" title="Explicación del margen">?</span>
    <span class="dotv good" title="Sharpe alto"></span>
    <p id="otro">texto</p>`;
  quitar = instalarGlobo();
});
afterAll(() => quitar());

describe('globo de ayuda', () => {
  it('en pantalla táctil un toque abre el texto del title', () => {
    touch(true);
    click('#otro');
    click('.hint');
    expect(document.querySelector('.hint-pop')?.textContent).toBe('Explicación del margen');
  });

  it('otro toque sobre la misma ayuda lo cierra', () => {
    touch(true);
    click('#otro');
    click('.hint');
    click('.hint');
    expect(document.querySelector('.hint-pop')).toBeNull();
  });

  it('tocar fuera lo cierra y otra ayuda lo reemplaza', () => {
    touch(true);
    click('#otro');
    click('.hint');
    click('.dotv');
    expect(document.querySelectorAll('.hint-pop')).toHaveLength(1);
    expect(document.querySelector('.hint-pop').textContent).toBe('Sharpe alto');
    click('#otro');
    expect(document.querySelector('.hint-pop')).toBeNull();
  });

  it('con mouse no abre nada (el title nativo ya funciona)', () => {
    touch(false);
    click('#otro');
    click('.hint');
    expect(document.querySelector('.hint-pop')).toBeNull();
  });

  it('al desinstalar deja de reaccionar', () => {
    touch(true);
    quitar();
    click('.hint');
    expect(document.querySelector('.hint-pop')).toBeNull();
    quitar = instalarGlobo();
  });
});

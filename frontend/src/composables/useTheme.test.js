// Pruebas de useTheme: alterna data-theme y lo guarda; sin preferencia guardada sigue al sistema.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

let cambioSistema;

async function cargar(inicial = 'dark') {
  vi.resetModules();
  document.documentElement.dataset.theme = inicial;
  vi.stubGlobal('matchMedia', () => ({ addEventListener: (_, cb) => (cambioSistema = cb) }));
  return (await import('./useTheme.js')).useTheme();
}

beforeEach(() => localStorage.clear());
afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('useTheme', () => {
  it('parte del tema fijado en <html>', async () => {
    const t = await cargar('light');
    expect(t.tema.value).toBe('light');
    expect(t.etiqueta.value).toBe('🌙 Oscuro');
  });

  it('alterna, actualiza <html> y recuerda la elección', async () => {
    const t = await cargar('dark');
    expect(t.etiqueta.value).toBe('☀️ Claro');
    t.alternar();
    expect(t.tema.value).toBe('light');
    expect(document.documentElement.dataset.theme).toBe('light');
    expect(localStorage.getItem('theme')).toBe('light');
    t.alternar();
    expect(document.documentElement.dataset.theme).toBe('dark');
  });

  it('sigue los cambios del sistema solo sin preferencia guardada', async () => {
    const t = await cargar('dark');
    cambioSistema({ matches: false });
    expect(t.tema.value).toBe('light');
    expect(document.documentElement.dataset.theme).toBe('light');

    localStorage.setItem('theme', 'dark');
    cambioSistema({ matches: true });
    expect(t.tema.value).toBe('light');
  });

  it('funciona aunque localStorage falle', async () => {
    const t = await cargar('dark');
    const falla = () => {
      throw new Error('bloqueado');
    };
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(falla);
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(falla);
    expect(() => t.alternar()).not.toThrow();
    cambioSistema({ matches: false });
    expect(t.tema.value).toBe('light');
  });
});

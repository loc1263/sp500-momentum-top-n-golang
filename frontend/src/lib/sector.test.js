// Pruebas de sector.js: fechas, filas de cada gráfico y SVG de barras.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { describe, expect, it } from 'vitest';
import { colorSector, fecha, filasBarras, filasPeriodo, filasSenal, indiceDesde, lista, pct, refBarras, restar, svgBarras } from './sector.js';

const D = {
  ultima: '2026-12-03',
  fechas: ['2026-06-01', '2026-11-03', '2026-11-26', '2026-12-02', '2026-12-03'],
  series: [
    { tk: 'A', nombre: 'Alfa', px: [100, 100, 100, 110, 120] },
    { tk: 'B', nombre: 'Beta', px: [null, 50, 55, 50, 45] },
  ],
  sectores: [
    { tk: 'A', nombre: 'Alfa', ret5: 0.1, ret5_ant: 0.05, ret5_hace20: 0.01, ret20: 0.2, ret20_ant: 0.1, ret20_hace20: 0.02 },
    { tk: 'B', nombre: 'Beta', ret5: -0.1, ret5_ant: 0, ret5_hace20: 0.03, ret20: -0.2, ret20_ant: -0.1, ret20_hace20: 0.04 },
  ],
  bench: { tk: 'SPY', ret5: 0.01, ret20: 0.02, px: [100, 100, 101, 101, 102] },
  senal: { top: 1, estrategia: 'retorno de 12 meses', ranking: [{ tk: 'B', ret: 0.3 }, { tk: 'A', ret: 0.2 }] },
};

describe('sector.js', () => {
  it('formatea porcentajes y fechas', () => {
    expect(pct(0.1234)).toBe('+12.34%');
    expect(pct(-0.05, 1)).toBe('-5.0%');
    expect(fecha('2026-12-03')).toBe('3 dic');
    expect(fecha('2026-01-15', true)).toBe('15 ene 2026');
    expect(lista('XLB+XLE')).toBe('XLB · XLE');
  });

  it('resta meses sin pasar del primer día y busca el índice de una fecha', () => {
    expect(restar(D, 1)).toBe('2026-11-03');
    expect(restar(D, 1200)).toBe('2026-06-01');
    expect(indiceDesde(D.fechas, '2026-11-10')).toBe(2);
    expect(indiceDesde(D.fechas, '2030-01-01')).toBe(4);
  });

  it('ordena las barras del mejor al peor y arma la referencia', () => {
    expect(filasBarras(D, 'ret20').map((f) => f.tk)).toEqual(['A', 'B']);
    expect(filasBarras(D, 'ret5')[0]).toMatchObject({ v: 0.1, ant: 0.05, ant2: 0.01 });
    expect(refBarras(D, 'ret20')).toEqual({ tk: 'SPY', v: 0.02 });
    expect(refBarras({ ...D, bench: undefined }, 'ret20')).toBeNull();
  });

  it('calcula el retorno del período, respeta los ocultos y los nulos', () => {
    const { filas, ref } = filasPeriodo(D, 1, 4, new Set());
    expect(filas.map((f) => [f.tk, +f.v.toFixed(4)])).toEqual([['A', 0.2], ['B', -0.1]]);
    expect(ref.v).toBeCloseTo(0.02);
    expect(filasPeriodo(D, 0, 4, new Set()).filas.map((f) => f.tk)).toEqual(['A', 'B']);
    expect(filasPeriodo(D, 1, 4, new Set(['A'])).filas.map((f) => f.tk)).toEqual(['B']);
    expect(filasPeriodo(D, 1, 4, new Set(['A', 'B']))).toEqual({ filas: [], ref: null });
    expect(filasPeriodo(D, 4, 4, new Set()).filas).toEqual([]);
  });

  it('deja en gris lo que queda fuera del top en la señal', () => {
    expect(filasSenal(D).map((f) => [f.tk, f.nombre, !!f.tenue])).toEqual([['B', 'Beta', false], ['A', 'Alfa', true]]);
  });

  it('asigna a cada sector su color por orden de serie', () => {
    expect(colorSector(D.series, 'B')).toBe('var(--sx1)');
  });

  it('dibuja barras, marca, segunda barra y referencia', () => {
    const color = (tk) => colorSector(D.series, tk);
    const svg = svgBarras({ filas: filasBarras(D, 'ret20'), ref: refBarras(D, 'ret20'), aria: 'prueba', ancho: 600, color });
    expect(svg.startsWith('<svg')).toBe(true);
    expect(svg).toContain('aria-label="prueba"');
    expect(svg).toContain('SPY +2.0%');
    expect(svg).toContain('var(--pos)');
    expect(svg).toContain('var(--neg)');
    expect(svg).toContain('hace 20 días: +2.00%');
    expect(svg).toContain('stroke-dasharray="4 4"');
  });

  it('escapa el texto y avisa cuando no hay filas', () => {
    const vacio = svgBarras({ filas: [], aria: 'a', vacio: 'sin <datos>', ancho: 100, color: () => '' });
    expect(vacio).toContain('sin &lt;datos&gt;');
    expect(vacio).toContain('width="280"');
    const raro = svgBarras({ filas: [{ tk: 'X<', nombre: '&', v: 0.1 }], aria: 'a', ancho: 600, color: () => '#000' });
    expect(raro).toContain('X&lt;');
    expect(raro).not.toContain('X<');
  });
});

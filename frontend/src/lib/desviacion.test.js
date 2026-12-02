// Pruebas de desviacion.js: filtros y orden del ranking, recorte del canal de 5 años y SVG de cada canal.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { describe, expect, it } from 'vitest';
import { claseBanda, claveZ, filtrar, fmt, ordenar, recortar, svgCanal } from './desviacion.js';

const fila = (o) => ({ ticker: 'AAA', name: 'Alfa', sector: 'Tech', banda: '-1σ a +1σ', z: 0, z5: 0, bajista: false, slope5_yr_pct: 1, ...o });
const rows = [
  fila({ ticker: 'AAA', z: -3.2 }),
  fila({ ticker: 'BBB', name: 'Beta Corp', sector: 'Salud', z: -1, z5: -3.5, bajista: true, banda: '-1σ a -2σ' }),
  fila({ ticker: 'CCC', name: 'Gamma', z: 2, z5: 1, slope5_yr_pct: -2 }),
];

describe('desviacion.js', () => {
  it('formatea con coma decimal y guion para nulos', () => {
    expect(fmt(1234.5, 1)).toBe('1.234,5');
    expect(fmt(null)).toBe('—');
  });

  it('clasifica las bandas por color', () => {
    expect([claseBanda('≤ -4σ'), claseBanda('-2σ a -3σ'), claseBanda('-1σ a +1σ'), claseBanda('≥ +3σ')]).toEqual(['bad', 'warn', 'good', 'info']);
  });

  it('filtra por texto, sector, señal y tendencia', () => {
    const t = (f) => filtrar(rows, f).map((r) => r.ticker);
    expect(t({})).toEqual(['AAA', 'BBB', 'CCC']);
    expect(t({ q: 'beta' })).toEqual(['BBB']);
    expect(t({ sector: 'Tech' })).toEqual(['AAA', 'CCC']);
    expect(t({ sig: 'c10' })).toEqual(['AAA']);
    expect(t({ sig: 'c5' })).toEqual(['BBB']);
    expect(t({ sig: 'any' })).toEqual(['AAA', 'BBB']);
    expect(t({ alcista10: true })).toEqual(['AAA', 'CCC']);
    expect(t({ alcista5: true })).toEqual(['AAA', 'BBB']);
  });

  it('ordena dejando los nulos al final en ambos sentidos', () => {
    const r = [{ ticker: 'A', v: 2 }, { ticker: 'B', v: null }, { ticker: 'C', v: 1 }];
    expect(ordenar(r, 'v', 1).map((x) => x.ticker)).toEqual(['C', 'A', 'B']);
    expect(ordenar(r, 'v', -1).map((x) => x.ticker)).toEqual(['A', 'C', 'B']);
  });

  it('usa z logarítmico solo en ETF', () => {
    expect([claveZ(true), claveZ(false)]).toEqual(['z_log', 'z']);
  });

  const serie = { x: [0, 5, 10, 15, 20], c: [10, 11, 12, 13, 14], d: ['2020-01-01', '2020-02-01', '2020-03-01', '2020-04-01', '2020-05-01'], a: 10, b: 0.2, sd: 1, s5: 10, a5: 12, b5: 0.1, sd5: 0.5 };

  it('recorta el canal de 5 años con su propia regresión', () => {
    expect(recortar(serie, 10)).toBe(serie);
    expect(recortar(serie, 5)).toEqual({ x: [0, 5, 10], c: [12, 13, 14], d: serie.d.slice(2), a: 12, b: 0.1, sd: 0.5 });
  });

  it('dibuja las nueve líneas de banda y escapa el ticker', () => {
    const svg = svgCanal(serie, 'A<B', 10);
    expect(svg.match(/σ<\/text>/g)).toHaveLength(9);
    expect(svg).toContain('Canal de 10 años de A&lt;B');
    expect(svg).not.toContain('NaN');
  });
});

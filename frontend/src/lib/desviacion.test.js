// Pruebas de desviacion.js: filtros y orden del ranking, recorte del canal de 5 años y SVG de cada canal.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { describe, expect, it } from 'vitest';
import { claseBanda, claseCelda, claveZ, columnas, datosCaja, filtrar, fmt, historiaCorta, ordenar, senal, recortar, svgCanal, textoNumerico, zbar } from './desviacion.js';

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

  it('no cuenta como señal el horizonte que la historia no alcanza', () => {
    const corta = fila({ ticker: 'GEV', z: -3.7, z5: -3.7, z3: -3.7, z1: -3.7, sesiones: 681 });
    expect(historiaCorta(corta, 10)).toBe(true);
    expect(historiaCorta(corta, 1)).toBe(false);
    expect([senal(corta, 10), senal(corta, 5), senal(corta, 3), senal(corta, 1)]).toEqual([false, false, false, true]);
    expect(filtrar([corta], { sig: 'c10' })).toEqual([]);
    expect(filtrar([corta], { sig: 'any' })).toHaveLength(1);
    expect(datosCaja(corta, 5).corta).toBe(true);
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

  it('dibuja el canal de 5 años con su propia regresión', () => {
    const svg = svgCanal(serie, 'AAA', 5);
    expect(svg).toContain('Canal de 5 años de AAA');
    expect(svg).not.toContain('NaN');
  });

  it('zbar acota el z a ±4 y elige lado y color', () => {
    expect(zbar(-5)).toEqual({ lado: 'right', ancho: 50, color: '#c8202d' });
    expect(zbar(-1)).toEqual({ lado: 'right', ancho: 12.5, color: '#d29922' });
    expect(zbar(1)).toEqual({ lado: 'left', ancho: 12.5, color: '#2da44e' });
    expect(zbar(3.5)).toEqual({ lado: 'left', ancho: 43.75, color: '#3b82f6' });
  });

  it('las columnas cambian de rótulo según ETF y moneda', () => {
    const rot = (...a) => columnas(...a).map((c) => c[1]);
    expect(rot(false, 'USD')).toContain('Mkt cap (MM)');
    expect(rot(false, 'CLP')).toContain('Mkt cap (mil MM $)');
    expect(rot(true, 'USD')).not.toContain('Mkt cap (MM)');
    expect(rot(true, 'USD')).toContain('Categoría');
    expect(rot(false, 'USD')).toContain('Sector');
  });

  it('claseCelda marca z extremo, ticker, nombre y distancias', () => {
    const num = (k) => [k, k, 0];
    expect(claseCelda({ z: -3.5 }, num('z'))).toBe('r neg');
    expect(claseCelda({ z: 3 }, num('z'))).toBe('r pos');
    expect(claseCelda({ z5: 3 }, num('z5'))).toBe('r');
    expect(claseCelda({ ticker: 'A' }, ['ticker', 'Ticker', 1])).toBe('strong');
    expect(claseCelda({ name: 'A' }, ['name', 'Empresa', 1])).toBe('name');
    expect(claseCelda({ dist_m3_pct: 2 }, num('dist_m3_pct'))).toBe('r neg');
    expect(claseCelda({ dist_m4_pct: null }, num('dist_m4_pct'))).toBe('r');
  });

  it('textoNumerico usa un decimal en porcentajes y capitalización', () => {
    expect(textoNumerico({ mcap_bn: 1234.56 }, 'mcap_bn')).toBe('1.234,6');
    expect(textoNumerico({ dist_m3_pct: -2.34 }, 'dist_m3_pct')).toBe('-2,3');
    expect(textoNumerico({ close: 2.5 }, 'close')).toBe('2,50');
    expect(textoNumerico({ close: null }, 'close')).toBe('—');
  });

  it('datosCaja elige los datos del canal de 10 o de 5 años', () => {
    const r = { z: 1, z5: 2, banda: 'a', banda5: 'b', slope_yr_pct: 3, slope5_yr_pct: -4, m3: 10, m3_5: 11, m4: 5, m4_5: 6, bajista: false, sesiones: 2000 };
    expect(datosCaja(r, 10)).toEqual({ z: 1, banda: 'a', pendiente: 3, m3: 10, m4: 5, bajista: false, corta: true });
    expect(datosCaja(r, 5)).toEqual({ z: 2, banda: 'b', pendiente: -4, m3: 11, m4: 6, bajista: true, corta: false });
    const r3 = { z3: -3.2, banda3: 'c', slope3_yr_pct: 7, m3_3: 21, m4_3: 16, z1: 0.5, banda1: 'd', slope1_yr_pct: -1, m3_1: 31, m4_1: 26 };
    expect(datosCaja(r3, 3)).toEqual({ z: -3.2, banda: 'c', pendiente: 7, m3: 21, m4: 16, bajista: false, corta: false });
    expect(datosCaja(r3, 1)).toEqual({ z: 0.5, banda: 'd', pendiente: -1, m3: 31, m4: 26, bajista: true, corta: false });
  });
});

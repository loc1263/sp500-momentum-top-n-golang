// Pruebas de la lógica pura del Visor (visor.js): búsqueda de varios tickers, filtros por columna, orden y CSV.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { describe, expect, it } from 'vitest';
import { filterColumns, filterRows, hasFilter, sortRows, toCsv, toNumber } from './visor.js';

const rows = [
  ['AAA', 'Alfa Corp', 3, 'SUPERA'],
  ['BBB', 'Beta, Inc', null, 'NO SUPERA'],
  ['CCC', 'Gamma "G"', 1, 'SUPERA'],
];
const sec = { cols: ['ticker', 'nombre', 'ret_1m', 'vs_spy'], text: [true, true, false, true], search: [0, 1], rows };
const tickers = (rs) => rs.map((r) => r[0]);

describe('visor.js', () => {
  it('toNumber y hasFilter', () => {
    expect([toNumber(' 5 '), toNumber(''), toNumber('x'), toNumber(null)]).toEqual([5, null, null, null]);
    expect(hasFilter({ min: '1' })).toBe(true);
    expect(hasFilter({ text: '  ' })).toBe(false);
    expect(hasFilter(undefined)).toBe(false);
  });

  it('busca por texto y varios tickers con comas', () => {
    expect(tickers(filterRows(sec, ''))).toEqual(['AAA', 'BBB', 'CCC']);
    expect(tickers(filterRows(sec, 'gamma'))).toEqual(['CCC']);
    expect(tickers(filterRows(sec, 'aaa, ccc'))).toEqual(['AAA', 'CCC']);
  });

  it('filtra por texto, rango y SUPERA / NO SUPERA', () => {
    expect(tickers(filterColumns(sec, rows, { ticker: { text: 'b' } }))).toEqual(['BBB']);
    expect(tickers(filterColumns(sec, rows, { ret_1m: { min: '2' } }))).toEqual(['AAA']);
    expect(tickers(filterColumns(sec, rows, { ret_1m: { max: '2' } }))).toEqual(['CCC']);
    expect(tickers(filterColumns(sec, rows, { vs_spy: { eq: 'SUPERA' } }))).toEqual(['AAA', 'CCC']);
    expect(filterColumns(sec, rows, {})).toBe(rows);
  });

  it('ordena con los nulos al final en ambos sentidos', () => {
    expect(tickers(sortRows(rows, 2, false))).toEqual(['CCC', 'AAA', 'BBB']);
    expect(tickers(sortRows(rows, 2, true))).toEqual(['AAA', 'CCC', 'BBB']);
    expect(tickers(sortRows(rows, 0, true))).toEqual(['CCC', 'BBB', 'AAA']);
    expect(sortRows(rows, null, true)).toBe(rows);
  });

  it('arma el CSV escapando comas y comillas', () => {
    expect(toCsv(sec, rows).split('\n')).toEqual([
      'ticker,nombre,ret_1m,vs_spy',
      'AAA,Alfa Corp,3,SUPERA',
      'BBB,"Beta, Inc",,NO SUPERA',
      'CCC,"Gamma ""G""",1,SUPERA',
    ]);
  });
});

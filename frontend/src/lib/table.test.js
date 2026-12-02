// Pruebas de la lógica pura de las tablas (table.js): normalización de filas de Go, filtros, orden, vistas y paginación.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { describe, expect, it } from 'vitest';
import { coincide, enVista, filaCompacta, filaInline, filtrarOrdenar, irA, paginar, sortValue } from './table.js';

const cell = (t, extra = {}) => ({ t, ...extra });
const fila = (nombre, valor, cat, { scored = '1' } = {}) =>
  filaCompacta({
    q: `${nombre} ${cat}`.toLowerCase(),
    a: { cat, scored },
    k: [cell(nombre, { c: 'name' }), cell(`${valor} u`, { c: 'r', v: valor === null ? '' : String(valor) })],
  });

const FILAS = [fila('Alfa', 5, 'A'), fila('Beta', 20, 'B'), fila('Gamma', 1, 'A', { scored: '0' }), fila('Delta', null, 'B'), fila('Epsilon', 12, 'A')];
const base = { filters: {}, bools: {}, q: '', sort: null, desc: false, original: true };
const nombres = (rows) => rows.map((r) => r.cells[0].text);

describe('normalización', () => {
  it('lleva las filas compactas y las de Go al mismo modelo', () => {
    const c = filaCompacta({ c: 'x', h: 'visor.html', q: 'a', a: { k: '1' }, k: [cell('T', { s: true, w: 'v1', i: 'ayuda', m: '<b>1</b>' })] });
    const i = filaInline({ Class: 'x', Href: 'visor.html', Search: 'a', Attrs: { k: '1' }, Cells: [{ Text: 'T', Strong: true, Views: 'v1', Title: 'ayuda', HTML: '<b>1</b>' }] });
    expect(c).toEqual(i);
    expect(c.cells[0]).toMatchObject({ text: 'T', strong: true, views: 'v1', title: 'ayuda', html: '<b>1</b>' });
  });

  it('descarta enlaces peligrosos y deja los relativos y http(s)', () => {
    expect(filaCompacta({ h: 'javascript:alert(1)', k: [] }).href).toBe('#');
    expect(filaCompacta({ k: [cell('x', { h: 'data:text/html,x' })] }).cells[0].href).toBe('#');
    expect(filaCompacta({ h: 'empresa.html#AAPL', k: [cell('x', { h: 'https://stockanalysis.com/a/' })] }).href).toBe('empresa.html#AAPL');
  });
});

describe('orden', () => {
  it('sortValue: crudo si existe; si no null en numéricas y el texto en las de texto', () => {
    expect(sortValue('5', 'x', 'num')).toBe(5);
    expect(sortValue(undefined, 'x', 'num')).toBeNull();
    expect(sortValue('', 'Texto', 'text')).toBe('Texto');
  });

  it('ordena por columna numérica (nulos al final) y de texto', () => {
    const t = ['text', 'num'];
    expect(nombres(filtrarOrdenar(FILAS, { ...base, original: false, sort: 1, desc: false }, t))).toEqual(['Gamma', 'Alfa', 'Epsilon', 'Beta', 'Delta']);
    expect(nombres(filtrarOrdenar(FILAS, { ...base, original: false, sort: 1, desc: true }, t))).toEqual(['Beta', 'Epsilon', 'Alfa', 'Gamma', 'Delta']);
    expect(nombres(filtrarOrdenar(FILAS, { ...base, original: false, sort: 0 }, t))).toEqual(['Alfa', 'Beta', 'Delta', 'Epsilon', 'Gamma']);
  });

  it('con original se conserva el orden de origen', () => {
    expect(nombres(filtrarOrdenar(FILAS, { ...base, sort: 1 }, ['text', 'num']))).toEqual(['Alfa', 'Beta', 'Gamma', 'Delta', 'Epsilon']);
  });
});

describe('filtros', () => {
  it('filtra por selector, casilla y búsqueda', () => {
    expect(nombres(filtrarOrdenar(FILAS, { ...base, filters: { cat: 'A' } }, []))).toEqual(['Alfa', 'Gamma', 'Epsilon']);
    expect(nombres(filtrarOrdenar(FILAS, { ...base, filters: { cat: 'A' }, bools: { scored: true } }, []))).toEqual(['Alfa', 'Epsilon']);
    expect(nombres(filtrarOrdenar(FILAS, { ...base, q: 'eps' }, []))).toEqual(['Epsilon']);
    expect(filtrarOrdenar(FILAS, { ...base, q: 'zzz' }, [])).toEqual([]);
  });

  it('un filtro vacío no filtra y una clave ausente no coincide', () => {
    expect(coincide(FILAS[0], { filters: { cat: '' }, bools: {}, q: '' })).toBe(true);
    expect(coincide(FILAS[0], { filters: { otra: 'x' }, bools: {}, q: '' })).toBe(false);
  });
});

describe('vistas y paginación', () => {
  it('una celda con vistas solo se ve si incluye la elegida', () => {
    expect(enVista('v1 v2', 'v2')).toBe(true);
    expect(enVista('v2', 'v1')).toBe(false);
    expect(enVista('', 'v1')).toBe(true);
    expect(enVista('v2', null)).toBe(true);
  });

  it('pagina y acota la página pedida', () => {
    expect(paginar(FILAS, 0, 2)).toMatchObject({ page: 0, pages: 3 });
    expect(nombres(paginar(FILAS, 2, 2).rows)).toEqual(['Epsilon']);
    expect(paginar(FILAS, 99, 2).page).toBe(2);
    expect(paginar([], 0, 2)).toMatchObject({ page: 0, pages: 1, rows: [] });
  });

  it('destinos del paginador', () => {
    expect([irA('first', 2, 5, 2), irA('prev', 2, 5, 2), irA('next', 1, 5, 2), irA('last', 0, 5, 2)]).toEqual([0, 1, 2, 2]);
  });
});

// Pruebas de panel.js y panel-graficos.js: formatos, columnas, orden, CSV, claves de detalle y especificaciones de los gráficos.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { describe, expect, it } from 'vitest';
import { caidaDesdeMaximo, colorSector, correlacionSectores, cuantil, dispersionCalidadValor, dispersionRiesgo, layoutFinal, margenes, mercadoIndice, mezclar, perfilSector, precioCaida, solidez, topPosiciones } from './panel-graficos.js';
import { aCSV, claveHash, columnasEmpresas, columnasGestores, columnasPosiciones, columnasScreening, cambioTexto, hrefCartera, hrefFicha, mult, num, ordenarFilas, pct, puntos, textoCelda, usd } from './panel.js';

describe('formatos', () => {
  it('usa coma decimal y guion para los datos ausentes', () => {
    expect(num(1234.5)).toBe('1.234,50');
    expect(pct(0.1234)).toBe('12,3%');
    expect(pct(0.5, 0)).toBe('50%');
    expect(mult(12.34)).toBe('12,3x');
    expect(puntos(79.6)).toBe('80');
    expect([num(null), pct(undefined), mult(null), usd(null), puntos(null)]).toEqual(['–', '–', '–', '–', '–']);
  });

  it('abrevia los montos en millones, miles de millones y billones', () => {
    expect(usd(1.5e12)).toBe('$1,5T');
    expect(usd(2.25e9)).toBe('$2,3B');
    expect(usd(4.2e6)).toBe('$4,2M');
    expect(usd(950)).toBe('$950');
    expect(usd(-3e9)).toBe('$-3,0B');
  });
});

describe('direcciones de detalle', () => {
  it('arma los hrefs y la clave de cada archivo', () => {
    expect(hrefFicha('BRK.B')).toBe('panel-ficha.html#BRK.B');
    expect(hrefCartera('warren-buffett')).toBe('panel-cartera.html#warren-buffett');
    expect(claveHash('#aapl')).toBe('AAPL');
    expect(claveHash('#brk.b')).toBe('BRK.B');
    expect(claveHash('#a%2Fb c')).toBe('A_B_C');
    expect(claveHash('#Warren-Buffett', false)).toBe('warren-buffett');
    expect(claveHash('')).toBe('');
  });
});

describe('columnas y tablas', () => {
  const fila = { rank: 1, simbolo: 'AAPL', nombre: 'Apple', sector: 'Tech', capitalizacion: 3e12, calidad: 80.4, valor: 40, puntaje: 60.2, roe: 1.5, alertas: ['ROE > 100%', 'precio desactualizado'] };

  it('muestra el texto de cada celda y enlaza al símbolo', () => {
    const por = Object.fromEntries(columnasScreening.map((c) => [c.titulo, c]));
    expect(textoCelda(por['Cap.'], fila)).toBe('$3,0T');
    expect(textoCelda(por.ROE, fila)).toBe('150,0%');
    expect(textoCelda(por.Revisar, fila)).toBe('ROE > 100% · precio desactualizado');
    expect(textoCelda(por['P/E'], fila)).toBe('–');
    expect(por.Símbolo.enlace(fila)).toBe('panel-ficha.html#AAPL');
    expect(columnasEmpresas.length).toBeGreaterThan(10);
  });

  it('ordena números como números y texto sin distinguir mayúsculas, con los ausentes al final', () => {
    const filas = [{ v: 10 }, { v: null }, { v: 2 }, { v: 33 }];
    const c = { valor: (f) => f.v };
    expect(ordenarFilas(filas, c, 1).map((f) => f.v)).toEqual([2, 10, 33, null]);
    expect(ordenarFilas(filas, c, -1).map((f) => f.v)).toEqual([33, 10, 2, null]);
    const t = { valor: (f) => f.t };
    expect(ordenarFilas([{ t: 'b' }, { t: 'A' }, { t: 'c' }], t).map((f) => f.t)).toEqual(['A', 'b', 'c']);
  });

  it('exporta el CSV con el texto visible, comillas y BOM', () => {
    const cols = [{ titulo: 'Nombre', valor: (f) => f.n }, { titulo: 'Valor', valor: (f) => f.v, formato: (v) => num(v) }];
    const csv = aCSV(cols, [{ n: 'Alfa, "A"', v: 1.5 }, { n: 'Beta', v: null }]);
    expect(csv).toBe('﻿Nombre,Valor\r\n"Alfa, ""A""","1,50"\r\nBeta,–\r\n');
  });

  it('describe el cambio de una posición', () => {
    expect(cambioTexto({ estado: 'nueva' })).toBe('Nueva');
    expect(cambioTexto({ estado: 'aumentada', variacion: 0.25 })).toBe('▲ 25,0%');
    expect(cambioTexto({ estado: 'reducida', variacion: -0.1 })).toBe('▼ -10,0%');
    expect(cambioTexto({ estado: 'igual' })).toBe('=');
    expect(cambioTexto({ estado: null })).toBe('–');
    const posicion = { emisor: 'Apple', ticker: 'AAPL', peso: 0.1234, valor: 5e9, acciones: 1500, estado: 'aumentada', variacion: 0.5 };
    expect(columnasPosiciones.map((c) => textoCelda(c, posicion))).toEqual(['Apple', 'AAPL', '12,34%', '$5,0B', '1.500', '▲ 50,0%']);
    const gestor = { persona: 'Ana', slug: 'ana', nombre: 'Fondo', ultimo_periodo: '2026-09-30', valor_total: 1e9, n_posiciones: 10, concentracion_top10: 0.5, pct_sp500: 0.9, top: [{ ticker: null, emisor: 'Foo Bar Baz', peso: 0.2 }] };
    expect(columnasGestores[0].enlace(gestor)).toBe('panel-cartera.html#ana');
    expect(textoCelda(columnasGestores[7], gestor)).toBe('Foo Bar 20%');
  });
});

describe('gráficos', () => {
  const sectores = ['Tech', 'Salud'];

  it('asigna un color estable por sector y calcula cuantiles como numpy', () => {
    expect(colorSector('Salud', sectores)).toBe('#88CCEE');
    expect(colorSector('Tech', sectores)).toBe('#CC6677');
    expect(colorSector('X', sectores)).toBe('#888888');
    expect(cuantil([1, 2, 3, 4, 5], 0.5)).toBe(3);
    expect(cuantil([1, 2, 3, 4], 0.25)).toBeCloseTo(1.75);
  });

  it('dibuja una serie por sector en la dispersión de calidad y valor', () => {
    const puntos = [{ simbolo: 'A', nombre: 'Alfa', sector: 'Tech', valor: 10, calidad: 90 }, { simbolo: 'B', nombre: 'Beta', sector: 'Salud', valor: 70, calidad: 20 }];
    const s = dispersionCalidadValor(puntos, sectores);
    expect(s.data.map((d) => d.name)).toEqual(['Tech', 'Salud']);
    expect(s.data[0].x).toEqual([10]);
    expect(s.data[0].y).toEqual([90]);
    expect(s.layout.shapes).toHaveLength(2);
  });

  it('acota los ejes del riesgo y avisa lo que queda fuera de escala', () => {
    const puntos = Array.from({ length: 100 }, (_, i) => ({ simbolo: `S${i}`, nombre: 'x', sector: 'Tech', vol: 0.2 + i / 1000, cagr: 0.1 + i / 1000, sharpe: 1, max_dd: -0.3 }));
    puntos.push({ simbolo: 'RARA', nombre: 'x', sector: 'Tech', vol: 5, cagr: 10, sharpe: 2, max_dd: -0.9 });
    const s = dispersionRiesgo(puntos, sectores);
    expect(s.layout.annotations[0].text).toContain('RARA');
    expect(s.layout.yaxis.range[1]).toBeLessThan(2);
  });

  it('une el índice con su caída y omite las sesiones sin dato', () => {
    const s = mercadoIndice({ referencia: { nombre: 'S&P 500 (^GSPC)' }, fechas: ['a', 'b', 'c'], indice: [100, null, 110], caida: [0, null, -0.05] });
    expect(s.data[0].x).toEqual(['a', 'c']);
    expect(s.data[1].y).toEqual([0, -0.05]);
    expect(s.layout.yaxis2.tickformat).toBe('.0%');
  });

  it('calcula la caída desde el máximo del precio', () => {
    expect(caidaDesdeMaximo([100, 120, 60])).toEqual([0, 0, -0.5]);
    const f = { precio: { cierre: [1, 2, null, 4], ajustado: [1, 2, 3, 4] } };
    const s = precioCaida(f, ['a', 'b', 'c', 'd'], 2);
    expect(s.data[0].x).toEqual(['a', 'b', 'd']);
    expect(s.data[1].y).toEqual([null, 1.5, 3]);
    expect(s.data[2].x).toEqual(['a', 'b', 'c', 'd']);
  });

  it('arma el perfil, los fundamentales y la matriz de correlación', () => {
    const p = perfilSector([{ eje: 'Calidad', metrica: 'ROE', percentil: 80 }, { eje: 'Valor', metrica: 'PE', percentil: 30 }]);
    expect(p.data[0].y).toEqual(['Calidad · ROE', 'Valor · P/E']);
    const t = [{ fin: 'x', margen_bruto: 0.5, margen_operativo: null, margen_neto: null, margen_fcf: null, cobertura_intereses: 80, deuda_neta_ebitda: 1, razon_corriente: null }];
    expect(margenes(t).data.map((d) => d.name)).toEqual(['Bruto']);
    expect(solidez(t).data.find((d) => d.name.startsWith('Cobertura')).y).toEqual([50]);
    const c = correlacionSectores({ sectores: ['A', 'B'], matriz: [[1, 0.5], [0.5, null]] });
    expect(c.data[0].text).toEqual([['1.00', '0.50'], ['0.50', '']]);
  });

  it('colorea las posiciones por estado', () => {
    const s = topPosiciones({ posiciones: [{ ticker: 'AAPL', emisor: 'Apple', peso: 0.5, estado: 'nueva' }, { ticker: null, emisor: 'Una empresa con un nombre larguísimo de verdad', peso: 0.1, estado: null }] });
    expect(s.data[0].marker.color).toEqual(['#1a56c4', '#9db8e8']);
    expect(s.data[0].y[1].endsWith('…')).toBe(true);
  });

  it('mezcla el diseño del gráfico con la base y los colores del tema', () => {
    expect(mezclar({ a: { b: 1, c: 2 } }, { a: { b: 9 } })).toEqual({ a: { b: 9, c: 2 } });
    const l = layoutFinal({ yaxis: { title: 'Y' }, xaxis2: {} }, 400, { texto: '#fff', rejilla: '#333' });
    expect(l.font.color).toBe('#fff');
    expect(l.font.size).toBe(10);
    expect(l.xaxis.gridcolor).toBe('#333');
    expect(l.yaxis.title).toBe('Y');
    expect(l.yaxis.gridcolor).toBe('#333');
    expect(l.xaxis2.gridcolor).toBe('#333');
    expect(layoutFinal({}, 900, { texto: '#000', rejilla: '#eee' }).font.size).toBe(12);
  });
});

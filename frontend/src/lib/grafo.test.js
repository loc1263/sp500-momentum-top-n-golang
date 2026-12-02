// Pruebas de grafo.js: cuellos de botella y colores de sector (el dibujo en canvas se prueba a mano en el navegador).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { describe, expect, it } from 'vitest';
import { PALETA, calcularCuellos, infoSectores } from './grafo.js';

const nodo = (id, s) => ({ id, s, tk: id });
const A = nodo('A', 'chips'), B = nodo('B', 'chips');
const C1 = nodo('C1', 'nube'), C2 = nodo('C2', 'nube'), C3 = nodo('C3', 'nube');
const sum = (a, b) => ({ t: 'suministra', a, b });
const cfg = { dependientes: 3, sin_alternativa: 2, fraccion: 0.5 };

describe('calcularCuellos', () => {
  it('marca al proveedor con muchos clientes sin alternativa del mismo sector', () => {
    const res = calcularCuellos([sum(A, C1), sum(A, C2), sum(A, C3)], cfg);
    expect(res.get(A)).toEqual({ dep: 3, sinAlt: 3 });
  });

  it('un segundo proveedor del mismo sector quita la dependencia', () => {
    const res = calcularCuellos([sum(A, C1), sum(A, C2), sum(A, C3), sum(B, C1), sum(B, C2), sum(B, C3)], cfg);
    expect(res.size).toBe(0);
  });

  it('solo cuentan los enlaces de suministro', () => {
    expect(calcularCuellos([{ t: 'compite', a: A, b: C1 }], cfg).size).toBe(0);
  });
});

describe('infoSectores', () => {
  it('asigna un color de la paleta a cada sector en orden de aparición', () => {
    const { sectores, colorSector } = infoSectores({ nodos: [nodo('A', 'x'), nodo('B', 'y'), nodo('C', 'x')] });
    expect(sectores).toEqual(['x', 'y']);
    expect(colorSector).toEqual({ x: PALETA[0], y: PALETA[1] });
  });
});

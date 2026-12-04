// Pruebas del saneado de HTML: conserva el marcado legítimo de los gráficos y celdas y elimina lo ejecutable.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { describe, expect, it } from 'vitest';
import { htmlLimpio } from './sanitize.js';

describe('htmlLimpio', () => {
  it('conserva un SVG con sus atributos, estilos y textos', () => {
    const svg = '<svg class="dv-svg" viewBox="0 0 10 10" role="img"><rect x="1" style="fill:#abc"><title>A &amp; B</title></rect><text x="2">Hola <tspan class="n">x</tspan></text></svg>';
    expect(htmlLimpio(svg)).toBe(svg);
  });

  it('conserva el marcado de las celdas', () => {
    const celda = 'AAPL <span class="pos">+5,0 %</span>, MSFT <span class="neg">-1,0 %</span>';
    expect(htmlLimpio(celda)).toBe(celda);
  });

  it('elimina scripts, objetos incrustados e imágenes con manejadores', () => {
    const sucio = 'a<script>window.x=1</script><img src=x onerror="window.x=1"><iframe src="//x"></iframe><svg><foreignObject><div>x</div></foreignObject></svg>b';
    expect(htmlLimpio(sucio)).toBe('a<svg></svg>b');
  });

  it('quita manejadores de eventos y esquemas peligrosos', () => {
    const out = htmlLimpio('<a href="javascript:alert(1)" onclick="x()">e</a><a href="https://sec.gov/x" target="_blank">ok</a><svg onload="x()"><a xlink:href="data:text/html,x">z</a></svg>');
    expect(out).not.toMatch(/javascript:|onclick|onload|data:/i);
    expect(out).toContain('href="https://sec.gov/x"');
  });

  it('quita estilos con expresiones y devuelve vacío sin entrada', () => {
    expect(htmlLimpio('<span style="width:expression(alert(1))">x</span>')).toBe('<span>x</span>');
    expect(htmlLimpio('')).toBe('');
    expect(htmlLimpio(null)).toBe('');
  });
});

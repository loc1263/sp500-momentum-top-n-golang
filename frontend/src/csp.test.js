// Pruebas de la CSP del sitio: hash de los scripts en línea y política inyectada en el index.html compilado.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { hashesDeScripts, inyectarCsp, politicaCsp } from '../vite-csp.js';

const indexHtml = readFileSync(join(import.meta.dirname, '..', 'index.html'), 'utf8');

describe('CSP', () => {
  it('hashea solo los scripts en línea, no los que traen src', () => {
    const html = '<script>a()</script><script type="module" src="/x.js"></script><script>b()</script>';
    const h = (t) => `'sha256-${createHash('sha256').update(t).digest('base64')}'`;
    expect(hashesDeScripts(html)).toEqual([h('a()'), h('b()')]);
  });

  it('el index.html real tiene exactamente un script en línea (el del tema) y queda autorizado', () => {
    const hashes = hashesDeScripts(indexHtml);
    expect(hashes).toHaveLength(1);
    expect(politicaCsp(indexHtml)).toContain(`script-src 'self' ${hashes[0]}`);
  });

  it('la política no permite eval ni orígenes externos', () => {
    const p = politicaCsp(indexHtml);
    expect(p).not.toMatch(/unsafe-eval|https?:|\*/);
    expect(p).toContain("object-src 'none'");
    expect(p).toContain("connect-src 'self'");
  });

  it('se inyecta como <meta> justo tras el charset', () => {
    const out = inyectarCsp(indexHtml);
    expect(out).toMatch(/<meta charset="utf-8">\s*<meta http-equiv="Content-Security-Policy" content="default-src 'self'/);
    expect(out.match(/Content-Security-Policy/g)).toHaveLength(1);
  });
});

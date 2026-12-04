// Política de seguridad de contenido (CSP) del sitio: se inyecta como <meta> al compilar, con el hash de cada script en línea.
// GitHub Pages no permite cabeceras propias, y frame-ancestors no funciona en <meta>.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { createHash } from 'node:crypto';

const SCRIPT_EN_LINEA = /<script(?![^>]*\ssrc=)[^>]*>([\s\S]*?)<\/script>/gi;

// Hash CSP (sha256) del contenido exacto de cada <script> sin src.
export const hashesDeScripts = (html) =>
  [...html.matchAll(SCRIPT_EN_LINEA)].map((m) => `'sha256-${createHash('sha256').update(m[1]).digest('base64')}'`);

export function politicaCsp(html) {
  return [
    "default-src 'self'",
    `script-src 'self' ${hashesDeScripts(html).join(' ')}`.trim(),
    "style-src 'self' 'unsafe-inline'", // Vue, los SVG y Plotly escriben estilos en línea
    "img-src 'self' data: blob:", // el icono es un data: y Plotly exporta imágenes con blob:
    "font-src 'self' data:",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
  ].join('; ');
}

export const inyectarCsp = (html) =>
  html.replace('<meta charset="utf-8">', `<meta charset="utf-8">\n  <meta http-equiv="Content-Security-Policy" content="${politicaCsp(html)}">`);

// Solo en el build: en desarrollo Vite inyecta scripts propios que la política bloquearía.
export const csp = () => ({
  name: 'csp',
  apply: 'build',
  transformIndexHtml: { order: 'post', handler: inyectarCsp },
});

// Convierte los hrefs relativos que arma Go (visor.html, empresa.html#AAPL) en destinos del router.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { PAGES } from '../pages.js';

// null si el href no apunta a una página del sitio (externo, descarga, ancla suelta).
export function destino(href) {
  if (!href || /^[a-z][a-z0-9+.-]*:/i.test(href) || href.startsWith('//')) return null;
  const [ruta, ...resto] = href.replace(/^\.\//, '').split('#');
  if (ruta.includes('/') || ruta.includes('?')) return null;
  const nombre = ruta.replace(/\.html$/, '');
  if (![...PAGES, 'lab'].includes(nombre)) return null;
  return { path: `/${nombre}.html`, hash: resto.length ? `#${resto.join('#')}` : '' };
}

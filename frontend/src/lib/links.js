// Navegación SPA con los enlaces que arma Go: un solo listener de clic convierte los <a> relativos a páginas del sitio (también los que
// llegan en v-html y en celdas de tablas) en router.push, sin recargar. El resto (externos, descargas, nueva pestaña) sigue igual.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { destino } from './destino.js';

export function instalarEnlaces(router) {
  const onClick = (e) => {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    const a = e.target.closest?.('a[href]');
    if (!a || (a.target && a.target !== '_self') || a.hasAttribute('download')) return;
    const to = destino(a.getAttribute('href'));
    if (!to) return;
    e.preventDefault();
    router.push(to);
  };
  document.addEventListener('click', onClick);
  return () => document.removeEventListener('click', onClick);
}

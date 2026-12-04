// Saneado del HTML que entra por v-html (SVG de gráficos y celdas con marcado): solo etiquetas y atributos de la lista permitida.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { safeHref } from './safe.js';

const ETIQUETAS = new Set([
  'svg', 'g', 'path', 'rect', 'circle', 'line', 'polyline', 'polygon', 'text', 'tspan', 'title', 'defs', 'lineargradient', 'stop', 'clippath',
  'div', 'span', 'a', 'b', 'strong', 'em', 'i', 'small', 'sub', 'sup', 'br',
]);
const ATRIBUTOS_URL = new Set(['href', 'xlink:href']);
const ESTILO_PROHIBIDO = /expression|javascript:|@import|behavior|-moz-binding/i;

const permitido = (nombre, valor) => {
  const n = nombre.toLowerCase();
  if (n.startsWith('on')) return false;
  if (ATRIBUTOS_URL.has(n)) return safeHref(valor.trim()) === valor.trim();
  if (n === 'style') return !ESTILO_PROHIBIDO.test(valor);
  return true;
};

function limpiar(nodo) {
  for (const hijo of [...nodo.childNodes]) {
    if (hijo.nodeType === 3) continue;
    if (hijo.nodeType !== 1 || !ETIQUETAS.has(hijo.localName.toLowerCase())) {
      hijo.remove();
      continue;
    }
    for (const a of [...hijo.attributes]) if (!permitido(a.name, a.value)) hijo.removeAttribute(a.name);
    limpiar(hijo);
  }
}

export function htmlLimpio(html) {
  if (!html) return '';
  const t = document.createElement('template');
  t.innerHTML = html;
  limpiar(t.content);
  return t.innerHTML;
}

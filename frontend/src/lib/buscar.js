// Búsqueda global: arma el índice (secciones, empresas, gestores) y ordena los resultados (sin Vue ni DOM).
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { hrefCartera, hrefFicha } from './panel.js';

const norm = (s) => String(s ?? '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().trim();

const entrada = (tipo, titulo, detalle, href, claves) => ({ tipo, titulo, detalle, href, claves: claves.map(norm).filter(Boolean) });

export function crearIndice({ grupos = [], empresas = [], gestores = [] }) {
  const secciones = grupos.flatMap((g) => g.Links.map((l) => entrada('seccion', l.Label, g.Label, l.Href, [l.Label, g.Label])));
  return [
    ...secciones,
    ...empresas.map((e) => entrada('empresa', e.simbolo, `${e.nombre} · ${e.sector}`, hrefFicha(e.simbolo), [e.simbolo, e.nombre])),
    ...gestores.map((g) => entrada('gestor', g.persona, g.nombre, hrefCartera(g.slug), [g.persona, g.nombre])),
  ];
}

// 100 exacto, 80 empieza por, 60 empieza una palabra, 40 contiene; 0 si no coincide.
function puntaje(claves, q) {
  let mejor = 0;
  for (const c of claves) {
    const p = c === q ? 100 : c.startsWith(q) ? 80 : c.includes(` ${q}`) ? 60 : c.includes(q) ? 40 : 0;
    if (p > mejor) mejor = p;
  }
  return mejor;
}

const TOPE = { seccion: 6, empresa: 8, gestor: 5 };
const ORDEN = ['seccion', 'empresa', 'gestor'];

// Sin consulta solo se listan las secciones. Con consulta: a lo más TOPE por tipo, por tipo en orden fijo y por puntaje dentro de cada uno.
export function buscar(indice, consulta) {
  const q = norm(consulta);
  if (!q) return indice.filter((e) => e.tipo === 'seccion');
  return ORDEN.flatMap((tipo) =>
    indice
      .filter((e) => e.tipo === tipo)
      .map((e) => ({ e, p: puntaje(e.claves, q) }))
      .filter((x) => x.p > 0)
      .sort((a, b) => b.p - a.p)
      .slice(0, TOPE[tipo])
      .map((x) => x.e),
  );
}

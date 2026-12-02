// Lógica pura de las tablas genéricas (sin Vue ni DOM): normaliza las filas de Go a un modelo común, filtra, ordena y pagina.
//
// Dos orígenes de filas, que acá quedan en la misma forma:
//   - inline (tablas chicas, en data/<página>.json): { Cells, Class, Href, Search, Attrs } con celdas { Text, Class, V, Title, Dot, Href,
//     Ext, Strong, PillLevel, HTML, Views };
//   - compactas (tablas grandes, public/tablas/<nombre>.json, las arma table_data.go): { c clase, h href, q búsqueda, a { clave: valor },
//     k: [celdas] } con celdas { c clase, t texto, i título, h enlace, v valor para ordenar, x enlace externo, s negrita, d punto,
//     p distintivo, w vistas, m HTML }.
//
// Modelo común: fila { cls, href, q, attrs, cells } y celda { text, cls, v, title, href, ext, strong, dot, pill, html, views }.
//
// Fecha: 2026-11-19

import { safeHref } from './safe.js';

const collator = new Intl.Collator('es');

const celdaInline = (c) => ({
  text: c.Text ?? '', cls: c.Class || '', v: c.V || undefined, title: c.Title || '', href: c.Href ? safeHref(c.Href) : '', ext: !!c.Ext, strong: !!c.Strong,
  dot: c.Dot || '', pill: c.PillLevel || '', html: c.HTML || '', views: c.Views || '',
});
const celdaCompacta = (c) => ({
  text: c.t ?? '', cls: c.c || '', v: c.v || undefined, title: c.i || '', href: c.h ? safeHref(c.h) : '', ext: !!c.x, strong: !!c.s, dot: c.d || '',
  pill: c.p || '', html: c.m || '', views: c.w || '',
});

export const filaInline = (r) => ({
  cls: r.Class || '', href: r.Href ? safeHref(r.Href) : '', q: r.Search ?? '', attrs: r.Attrs ?? {}, cells: r.Cells.map(celdaInline),
});
export const filaCompacta = (r) => ({
  cls: r.c || '', href: r.h ? safeHref(r.h) : '', q: r.q ?? '', attrs: r.a ?? {}, cells: r.k.map(celdaCompacta),
});

// Valor para ordenar: el crudo si existe; si no, null en columnas numéricas y el texto en las de texto.
export const sortValue = (raw, text, type) => (raw === undefined || raw === '' ? (type === 'num' ? null : text) : Number(raw));

const textoDe = (c) => (c.html ? c.html.replace(/<[^>]*>/g, '') : c.text);
const valorDe = (r, i, type) => sortValue(r.cells[i]?.v, String(textoDe(r.cells[i] ?? { text: '' })).trim(), type);

// La celda (o encabezado) con vistas solo se ve si incluye la vista elegida; sin vista elegida (null) se ven todas.
export const enVista = (views, view) => view === null || view === undefined || !views || views.split(' ').includes(view);

// filters: { clave: valor } (vacío = sin filtro); bools: { clave: marcada } exige attrs[clave] === '1'; q: texto en minúsculas.
export const coincide = (r, { filters, bools, q }) =>
  Object.entries(filters).every(([k, v]) => !v || (r.attrs[k] ?? null) === v) &&
  Object.entries(bools).every(([k, on]) => !on || (r.attrs[k] ?? null) === '1') &&
  (!q || r.q.includes(q));

// types[i] es 'num' o 'text' por columna ordenable. Con original = true (o sin columna) se conserva el orden de origen.
export function filtrarOrdenar(rows, { filters, bools, q, sort, desc, original }, types) {
  const kept = rows.filter((r) => coincide(r, { filters, bools, q }));
  if (original || sort === null || sort === undefined) return kept;
  const d = desc ? -1 : 1;
  const type = types[sort];
  return kept.sort((a, b) => {
    const x = valorDe(a, sort, type);
    const y = valorDe(b, sort, type);
    if (x === null && y === null) return 0;
    if (x === null) return 1;
    if (y === null) return -1;
    return (typeof x === 'number' ? x - y : collator.compare(x, y)) * d;
  });
}

// Página pedida acotada al rango válido y las filas que le tocan.
export function paginar(list, page, size) {
  const pages = Math.max(1, Math.ceil(list.length / size));
  const actual = Math.min(Math.max(page, 0), pages - 1);
  return { page: actual, pages, rows: list.slice(actual * size, (actual + 1) * size) };
}

// Destino de un botón del paginador (first, prev, next, last).
export const irA = (go, page, total, size) => ({ first: 0, prev: page - 1, next: page + 1, last: Math.max(0, Math.ceil(total / size) - 1) })[go];

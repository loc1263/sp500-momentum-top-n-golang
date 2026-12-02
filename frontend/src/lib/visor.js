// Lógica pura del Visor (sin Vue ni DOM): búsqueda de varios tickers, filtros por columna, orden y CSV sobre el JSON de una sección
// (visor/<sección>.json: valores crudos en rows y celdas ya formateadas por Go en cells).
//
// Fecha: 2026-11-19

export const PAGE_SIZE = 12;

export const toNumber = (v) => {
  const t = String(v ?? '').trim();
  return t === '' || Number.isNaN(Number(t)) ? null : Number(t);
};

export const hasFilter = (f) => !!f && (String(f.text ?? '').trim() !== '' || toNumber(f.min) !== null || toNumber(f.max) !== null || !!f.eq);

// Búsqueda: términos separados por comas; con varios, los que son tickers exactos buscan solo por ticker.
export function filterRows(sec, query) {
  const terms = query.split(',').map((t) => t.trim().toLowerCase()).filter(Boolean);
  if (!terms.length) return sec.rows;
  const tickerAt = sec.cols.indexOf('ticker');
  const isTicker = (t) => terms.length > 1 && tickerAt >= 0 && sec.rows.some((r) => String(r[tickerAt]).toLowerCase() === t);
  return sec.rows.filter((r) =>
    terms.some((t) => (isTicker(t) ? String(r[tickerAt]).toLowerCase() === t : sec.search.some((i) => String(r[i] ?? '').toLowerCase().includes(t)))),
  );
}

// filters: { columna: { text, min, max, eq } }.
export function filterColumns(sec, rows, filters) {
  const active = sec.cols.map((col, i) => [col, i, filters[col]]).filter(([, , f]) => hasFilter(f));
  if (!active.length) return rows;
  return rows.filter((r) =>
    active.every(([col, i, f]) => {
      const v = r[i];
      if (col === 'vs_spy') return !f.eq || v === f.eq;
      if (sec.text[i]) return String(v ?? '').toLowerCase().includes(String(f.text ?? '').trim().toLowerCase());
      const lo = toNumber(f.min), hi = toNumber(f.max);
      if (lo === null && hi === null) return true;
      return v !== null && v !== undefined && (lo === null || v >= lo) && (hi === null || v <= hi);
    }),
  );
}

export function sortRows(rows, index, descending) {
  if (index === null) return rows;
  const d = descending ? -1 : 1;
  return [...rows].sort((a, b) => {
    const x = a[index], y = b[index];
    if (x === null && y === null) return 0;
    if (x === null) return 1;
    if (y === null) return -1;
    return (typeof x === 'number' ? x - y : String(x).localeCompare(String(y), 'es')) * d;
  });
}

export function toCsv(sec, rows) {
  const cell = (v) => {
    if (v === null || v === undefined) return '';
    const s = String(v);
    return /[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
  };
  return [sec.cols, ...rows].map((r) => r.map(cell).join(',')).join('\n');
}

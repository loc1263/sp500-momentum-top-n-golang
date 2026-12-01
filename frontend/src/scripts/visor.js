// Interactividad del Visor: baja visor/<sección>.json (valores crudos y celdas ya formateadas por Go) de la sección que se ve, y con
// pestañas, búsqueda de varios tickers, filtros por columna, orden, paginación, marca de fila y CSV pinta solo la página actual.
// Sin dependencias.
//
// Fecha: 2026-11-19

import './pager.js';
import { fetchJSON } from './fetch-json.js';

(() => {
  const PAGE_SIZE = 12;
  const $ = (sel, root = document) => root.querySelector(sel);
  const root = $('#visor');
  if (!root) return;
  const date = root.dataset.date;

  const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
  const safeUrl = (u) => (/^https?:\/\//i.test(u) ? esc(u) : '#');

  // Cada sección empieza solo con su encabezado; sus filas llegan con ensure().
  const sections = [...document.querySelectorAll('.wrap[data-sec]')].map((wrap) => {
    const empty = $('tr.empty', wrap);
    return {
      id: wrap.dataset.sec, wrap, body: $('tbody', wrap), empty, emptyCell: empty.firstElementChild,
      emptyText: 'Ningún instrumento coincide con la búsqueda.', heads: [...wrap.querySelectorAll('.sort')],
      loaded: false, failed: false, cols: [], text: [], search: [], rows: [], cells: [], index: new Map(),
    };
  });

  const state = { section: 0, query: '', filters: {}, sortIndex: null, descending: true, page: 0, marked: null };

  async function ensure(sec) {
    if (sec.loaded) return true;
    const d = await fetchJSON(`visor/${sec.id}.json`);
    if (!d) {
      sec.failed = true;
      return false;
    }
    Object.assign(sec, { cols: d.cols, text: d.text, search: d.search, rows: d.rows, cells: d.cells, index: new Map(d.rows.map((r, i) => [r, i])), loaded: true, failed: false });
    return true;
  }

  const toNumber = (v) => {
    const t = String(v ?? '').trim();
    return t === '' || Number.isNaN(Number(t)) ? null : Number(t);
  };
  const hasFilter = (f) => !!f && (String(f.text ?? '').trim() !== '' || toNumber(f.min) !== null || toNumber(f.max) !== null || !!f.eq);

  function filterRows(sec, query) {
    const terms = query.split(',').map((t) => t.trim().toLowerCase()).filter(Boolean);
    if (!terms.length) return sec.rows;
    const tickerAt = sec.cols.indexOf('ticker');
    const isTicker = (t) => terms.length > 1 && tickerAt >= 0 && sec.rows.some((r) => String(r[tickerAt]).toLowerCase() === t);
    return sec.rows.filter((r) =>
      terms.some((t) => (isTicker(t) ? String(r[tickerAt]).toLowerCase() === t : sec.search.some((i) => String(r[i] ?? '').toLowerCase().includes(t)))),
    );
  }

  function filterColumns(sec, rows, filters) {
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

  function sortRows(rows, index, descending) {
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

  function toCsv(sec, rows) {
    const cell = (v) => {
      if (v === null || v === undefined) return '';
      const s = String(v);
      return /[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
    };
    return [sec.cols, ...rows].map((r) => r.map(cell).join(',')).join('\n');
  }

  const current = () => {
    const sec = sections[state.section];
    if (!sec.loaded) return { sec, rows: [] };
    return { sec, rows: sortRows(filterColumns(sec, filterRows(sec, state.query), state.filters), state.sortIndex, state.descending) };
  };

  const cellHtml = (c) => {
    const text = esc(c.t);
    const inner = c.h ? `<a href="${safeUrl(c.h)}" target="_blank" rel="noopener noreferrer" title="Ver ${text} en stockanalysis.com"><strong>${text}</strong></a>` : text;
    return `<td${c.c ? ` class="${esc(c.c)}"` : ''}${c.n ? ` title="${esc(c.n)}"` : ''}>${inner}</td>`;
  };

  function rowHtml(sec, i) {
    const marked = state.marked && state.marked.section === sec.id && state.marked.index === i;
    return `<tr data-i="${i}"${marked ? ' class="marked"' : ''}>${sec.cells[i].map(cellHtml).join('')}</tr>`;
  }

  function render() {
    const { sec, rows } = current();
    const pages = Math.max(1, Math.ceil(rows.length / PAGE_SIZE));
    state.page = Math.min(state.page, pages - 1);

    const shown = rows.slice(state.page * PAGE_SIZE, (state.page + 1) * PAGE_SIZE);
    sec.body.innerHTML = '';
    if (sec.loaded) {
      sec.body.insertAdjacentHTML('beforeend', shown.map((r) => rowHtml(sec, sec.index.get(r))).join(''));
      sec.emptyCell.textContent = sec.emptyText;
    } else {
      sec.emptyCell.textContent = sec.failed ? 'No se pudieron cargar los datos del Visor.' : 'Cargando…';
    }
    sec.empty.hidden = sec.loaded && rows.length > 0;
    sec.body.appendChild(sec.empty);

    sec.heads.forEach((b, i) => {
      const on = state.sortIndex === i;
      b.parentElement.setAttribute('aria-sort', on ? (state.descending ? 'descending' : 'ascending') : 'none');
      $('.arrow', b).textContent = on ? (state.descending ? ' ▼' : ' ▲') : '';
    });

    document.querySelectorAll('.seg button').forEach((b, i) => {
      b.classList.toggle('active', i === state.section);
      b.setAttribute('aria-selected', String(i === state.section));
      $('.n', b).textContent = i === state.section && sec.loaded ? rows.length : b.dataset.count;
    });
    sections.forEach((s, i) => (s.wrap.hidden = i !== state.section));

    const nFilters = Object.values(state.filters).filter(hasFilter).length;
    $('#clear').hidden = nFilters === 0;
    $('#clear-n').textContent = nFilters;
    $('#csv').disabled = rows.length === 0;
    window.renderPager($('#pager'), { page: state.page, size: PAGE_SIZE, total: rows.length });
  }

  function resetFilters() {
    state.filters = {};
    document.querySelectorAll('.filters input, .filters select').forEach((el) => (el.value = ''));
  }

  async function selectSection(i) {
    state.section = i;
    state.sortIndex = null;
    state.page = 0;
    resetFilters();
    render();
    if (await ensure(sections[i])) {
      if (state.section === i) render();
    } else if (state.section === i) render();
  }

  function sortBy(i) {
    const sec = sections[state.section];
    if (state.sortIndex === i) state.descending = !state.descending;
    else {
      state.sortIndex = i;
      state.descending = !sec.text[i];
    }
    state.page = 0;
    render();
  }

  function download() {
    const { sec, rows } = current();
    const url = URL.createObjectURL(new Blob([toCsv(sec, rows)], { type: 'text/csv;charset=utf-8' }));
    const a = document.createElement('a');
    a.href = url;
    a.download = `visor_${sec.id}_${date}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  }

  document.querySelectorAll('.seg button').forEach((b, i) => b.addEventListener('click', () => selectSection(i)));
  $('#q').addEventListener('input', (e) => {
    state.query = e.target.value;
    state.page = 0;
    render();
  });
  $('#clear').addEventListener('click', () => {
    resetFilters();
    state.page = 0;
    render();
  });
  $('#csv').addEventListener('click', download);

  const onFilter = (e) => {
    const el = e.target;
    if (!el.dataset.key) return;
    state.filters = { ...state.filters, [el.dataset.col]: { ...state.filters[el.dataset.col], [el.dataset.key]: el.value } };
    state.page = 0;
    render();
  };
  document.addEventListener('input', onFilter);
  document.addEventListener('change', (e) => e.target.tagName === 'SELECT' && onFilter(e));

  document.addEventListener('click', (e) => {
    const sort = e.target.closest('.sort');
    if (sort) return sortBy(Number(sort.dataset.col));
    const go = e.target.closest('[data-go]');
    if (go) {
      const { rows } = current();
      const last = Math.max(0, Math.ceil(rows.length / PAGE_SIZE) - 1);
      state.page = { first: 0, prev: state.page - 1, next: state.page + 1, last }[go.dataset.go];
      return render();
    }
    const tr = e.target.closest('tbody tr[data-i]');
    if (tr && !e.target.closest('a')) {
      const sec = sections[state.section];
      const index = Number(tr.dataset.i);
      const same = state.marked && state.marked.section === sec.id && state.marked.index === index;
      state.marked = same ? null : { section: sec.id, index };
      render();
    }
  });

  selectSection(0);
})();

// Interactividad común de las tablas armadas en las páginas de Astro: filtros (select, casilla, búsqueda de texto), orden por columna, paginación,
// clic en la fila y selector que muestra un bloque a la vez.
//
// Dos orígenes de filas:
//   - en el HTML (tablas chicas): solo mueve y oculta las filas que ya están;
//   - en un JSON (data-src, tablas grandes): baja las filas con fetch y pinta únicamente las de la página actual.
//
// Contrato (todo en atributos data-*):
//   [data-table]            contenedor; data-page-size = filas por página; data-src = JSON de filas (public/tablas/<nombre>.json)
//   tbody tr[data-row]      fila (solo en HTML); data-q = texto buscable, data-f-<clave> = valor a filtrar, data-href = destino del clic
//   td[data-v]              valor crudo para ordenar (si falta, la fila va al final)
//   th[data-type]           columna ordenable (num | text); data-dir = sentido del primer clic; data-initial = orden de origen
//   [data-filter=clave]     select; [data-filter-bool=clave] casilla (exige data-f-<clave>="1"); [data-search] texto libre
//   [data-count]            «N de M»; nav.pager = paginador
//   select[data-view]      muestra solo las columnas (th / td [data-views]) que incluyen la vista elegida
//   select[data-switch=k]   muestra el [data-case-of=k][data-case=valor] elegido y oculta los demás
//
// Formato del JSON de filas (lo arma table_data.go): { rows: [{ c clase, h href, q búsqueda, a { clave: valor }, k: [celdas] }] }, con
// celdas { c clase, t texto, i título, h enlace, v valor para ordenar, x enlace externo, s negrita, d punto, p distintivo, w vistas, m HTML }.
//
// Fecha: 2026-11-19

import './pager.js';
import { fetchJSON } from './fetch-json.js';

(() => {
  const collator = new Intl.Collator('es');
  const esc = (s) => String(s ?? '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
  // Solo enlaces relativos o http(s): nunca javascript: ni data:.
  const safeHref = (u) => (/^[a-z][a-z0-9+.-]*:/i.test(u) && !/^https?:/i.test(u) ? '#' : esc(u));

  // Valor para ordenar: el crudo si existe; si no, null en columnas numéricas y el texto en las de texto.
  const sortValue = (raw, text, type) => (raw === undefined || raw === '' ? (type === 'num' ? null : text) : Number(raw));

  // Mismo marcado que Cell.astro.
  function cellHtml(c, view) {
    const hidden = view !== null && c.w && !c.w.split(' ').includes(view) ? ' hidden' : '';
    const attrs = `${c.w ? ` data-views="${esc(c.w)}"` : ''}${c.c ? ` class="${esc(c.c)}"` : ''}${c.v ? ` data-v="${esc(c.v)}"` : ''}${c.i && !c.d ? ` title="${esc(c.i)}"` : ''}${hidden}`;
    const t = esc(c.t);
    let inner;
    if (c.h) {
      const ext = c.x ? ` target="_blank" rel="noopener noreferrer" title="Ver ${t} en stockanalysis.com"` : '';
      inner = `<a href="${safeHref(c.h)}"${ext}>${c.x || c.s ? `<strong>${t}</strong>` : t}</a>`;
    } else if (c.d) inner = `<span class="dotv ${esc(c.d)}" title="${esc(c.i)}"></span><span class="sr">${t}</span>`;
    else if (c.p) inner = `<span class="pill ${esc(c.p)}">${t}</span>`;
    else if (c.m) inner = c.m; // HTML que ya escapó Go
    else if (c.s) inner = `<strong>${t}</strong>`;
    else inner = t;
    return `<td${attrs}>${inner}</td>`;
  }

  const rowHtml = (r, view) => `<tr data-row${r.c ? ` class="${esc(r.c)}"` : ''}${r.h ? ` data-href="${safeHref(r.h)}"` : ''}>${r.k.map((c) => cellHtml(c, view)).join('')}</tr>`;

  // Una fila de la tabla, venga del HTML o del JSON: q (texto buscable), f(k) (valor a filtrar) y v(i, tipo) (valor para ordenar).
  const domRow = (tr) => ({
    el: tr,
    q: tr.dataset.q ?? '',
    f: (k) => tr.getAttribute(`data-f-${k}`),
    v: (i, type) => sortValue(tr.cells[i].dataset.v, tr.cells[i].textContent.trim(), type),
  });
  const jsonRow = (r) => ({
    data: r,
    q: r.q ?? '',
    f: (k) => r.a?.[k] ?? null,
    v: (i, type) => sortValue(r.k[i]?.v, String(r.k[i]?.t ?? '').trim(), type),
  });

  function initTable(root) {
    const size = Number(root.dataset.pageSize || 12);
    const body = root.querySelector('tbody');
    const src = root.dataset.src;
    let rows = src ? [] : [...body.querySelectorAll('tr[data-row]')].map(domRow);
    const empty = body.querySelector('tr.empty');
    const emptyCell = empty?.firstElementChild;
    const emptyText = emptyCell?.textContent ?? '';
    const pager = root.querySelector('.pager');
    const count = root.querySelector('[data-count]');
    const heads = [...root.querySelectorAll('thead th[data-type]')];
    const initial = heads.find((th) => th.dataset.initial);
    let loading = !!src;
    let failed = false;

    const state = { page: 0, filters: {}, bools: {}, q: '', sort: initial ? initial.cellIndex : null, desc: initial?.dataset.initial === 'desc', original: true };

    root.querySelectorAll('[data-filter]').forEach((el) => {
      state.filters[el.dataset.filter] = el.value;
      el.addEventListener('change', () => { state.filters[el.dataset.filter] = el.value; state.page = 0; render(); });
    });
    root.querySelectorAll('[data-filter-bool]').forEach((el) => {
      state.bools[el.dataset.filterBool] = el.checked;
      el.addEventListener('change', () => { state.bools[el.dataset.filterBool] = el.checked; state.page = 0; render(); });
    });
    // Vistas de columnas: las celdas con data-views solo se ven si incluyen la vista elegida.
    const viewSelect = root.querySelector('select[data-view]');
    const viewCells = [...root.querySelectorAll('[data-views]')];
    const currentView = () => (viewSelect ? viewSelect.value : null);
    function applyView() {
      if (!viewSelect) return;
      viewCells.forEach((el) => (el.hidden = !el.dataset.views.split(' ').includes(viewSelect.value)));
      const sorted = heads.find((th) => th.cellIndex === state.sort);
      if (sorted?.hidden) {
        state.sort = initial ? initial.cellIndex : null;
        state.desc = initial?.dataset.initial === 'desc';
        state.original = true;
      }
    }
    if (viewSelect) viewSelect.addEventListener('change', () => { applyView(); state.page = 0; render(); });

    root.querySelectorAll('[data-search]').forEach((el) => {
      el.addEventListener('input', () => { state.q = el.value.trim().toLowerCase(); state.page = 0; render(); });
    });

    heads.forEach((th) => th.querySelector('.sort').addEventListener('click', () => {
      const i = th.cellIndex;
      if (state.sort === i) state.desc = !state.desc;
      else { state.sort = i; state.desc = th.dataset.dir === 'desc'; }
      state.original = initial && i === initial.cellIndex && (state.desc ? 'desc' : 'asc') === initial.dataset.initial;
      state.page = 0;
      render();
    }));

    if (pager) pager.addEventListener('click', (e) => {
      const go = e.target.closest('[data-go]')?.dataset.go;
      if (!go) return;
      const last = Math.max(0, Math.ceil(matching().length / size) - 1);
      state.page = { first: 0, prev: state.page - 1, next: state.page + 1, last }[go];
      render();
    });

    root.addEventListener('click', (e) => {
      const tr = e.target.closest('tr[data-href]');
      if (tr && !e.target.closest('a')) location.href = tr.dataset.href;
    });

    const matches = (r) =>
      Object.entries(state.filters).every(([k, v]) => !v || r.f(k) === v) &&
      Object.entries(state.bools).every(([k, on]) => !on || r.f(k) === '1') &&
      (!state.q || r.q.includes(state.q));

    const typeOf = (i) => heads.find((h) => h.cellIndex === i).dataset.type;

    function matching() {
      const kept = rows.filter(matches);
      if (state.original || state.sort === null) return kept;
      const d = state.desc ? -1 : 1;
      const type = typeOf(state.sort);
      return kept.sort((a, b) => {
        const x = a.v(state.sort, type), y = b.v(state.sort, type);
        if (x === null && y === null) return 0;
        if (x === null) return 1;
        if (y === null) return -1;
        return (typeof x === 'number' ? x - y : collator.compare(x, y)) * d;
      });
    }

    function paint(page) {
      if (src) {
        body.querySelectorAll('tr[data-row]').forEach((tr) => tr.remove());
        empty.insertAdjacentHTML('beforebegin', page.map((r) => rowHtml(r.data, currentView())).join(''));
        return;
      }
      rows.forEach((r) => (r.el.hidden = true));
      page.forEach((r) => {
        r.el.hidden = false;
        body.insertBefore(r.el, empty);
      });
    }

    function render() {
      const list = matching();
      const pages = Math.max(1, Math.ceil(list.length / size));
      state.page = Math.min(Math.max(state.page, 0), pages - 1);
      paint(list.slice(state.page * size, (state.page + 1) * size));
      if (empty) {
        emptyCell.textContent = loading ? 'Cargando…' : failed ? 'No se pudieron cargar los datos de la tabla.' : emptyText;
        empty.hidden = !loading && !failed && list.length > 0;
      }
      if (count) count.textContent = loading ? '' : `${list.length} de ${rows.length}`;
      heads.forEach((th) => {
        const on = state.sort === th.cellIndex;
        th.setAttribute('aria-sort', on ? (state.desc ? 'descending' : 'ascending') : 'none');
        th.querySelector('.arrow').textContent = on ? (state.desc ? ' ▼' : ' ▲') : '';
      });
      if (pager) window.renderPager(pager, { page: state.page, size, total: list.length });
    }

    applyView();
    render();
    if (src) {
      fetchJSON(src).then((d) => {
        loading = false;
        failed = !d;
        if (d) rows = d.rows.map(jsonRow);
        render();
      });
    }
  }

  document.querySelectorAll('[data-table]').forEach(initTable);

  document.querySelectorAll('select[data-switch]').forEach((sel) => {
    const key = sel.dataset.switch;
    const apply = () => document.querySelectorAll(`[data-case-of="${key}"]`).forEach((el) => (el.hidden = el.dataset.case !== sel.value));
    sel.addEventListener('change', apply);
    apply();
  });
})();

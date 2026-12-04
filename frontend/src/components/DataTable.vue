<!-- Tabla genérica con filtros (select, casilla, búsqueda), orden por columna, vistas de columnas y paginación. -->
<!-- Las filas vienen inline (rows, de data/<página>.json) o de un JSON compacto (src, public/tablas/); solo se pinta la página actual. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed, reactive, ref, shallowRef, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useColumnasEstables } from '../composables/useColumnasEstables.js';
import { fijarQuery } from '../composables/useUrlState.js';
import { destino } from '../lib/destino.js';
import { fetchJSON } from '../lib/fetch-json.js';
import { enVista, filaCompacta, filaInline, filtrarOrdenar, irA, paginar } from '../lib/table.js';
import Pager from './Pager.vue';
import SortHeader from './SortHeader.vue';
import TableCell from './TableCell.vue';

const props = defineProps({
  rows: { type: Array, default: () => [] },
  src: { type: String, default: '' },
  cols: { type: Array, default: () => [] },
  pageSize: { type: Number, default: 12 },
  // Valores iniciales de los controles: { filters: { clave: valor }, bools: { clave: bool }, view }.
  initial: { type: Object, default: () => ({}) },
  emptyText: { type: String, default: '' },
  colspan: { type: Number, default: 1 },
  // Vista de tarjetas en móvil: un código por columna ('t' título, 'p' principal, '' se ve al expandir) y sus etiquetas.
  tarjetas: { type: Array, default: () => [] },
  etiquetas: { type: Array, default: () => [] },
  // Con una clave, filtros, búsqueda, vista, orden y página viajan en la dirección (?<clave>_q=…).
  urlKey: { type: String, default: '' },
});

const router = useRouter();
const route = useRoute();
const tablaEl = ref(null);
useColumnasEstables(tablaEl);
const origen = props.initial;
const initialIdx = props.cols.findIndex((c) => c.Initial);
const initialDesc = initialIdx >= 0 && props.cols[initialIdx].Initial === 'desc';

const state = reactive({
  page: 0,
  filters: { ...origen.filters },
  bools: { ...origen.bools },
  search: '',
  view: origen.view ?? null,
  sort: initialIdx >= 0 ? initialIdx : null,
  desc: initialDesc,
  original: true,
});

function leerUrl() {
  const k = props.urlKey;
  const g = (n) => (typeof route.query[`${k}_${n}`] === 'string' ? route.query[`${k}_${n}`] : null);
  for (const n of Object.keys(state.filters)) state.filters[n] = g(`f_${n}`) ?? state.filters[n];
  for (const n of Object.keys(state.bools)) if (g(`b_${n}`) !== null) state.bools[n] = g(`b_${n}`) === '1';
  state.search = g('q') ?? state.search;
  state.view = g('v') ?? state.view;
  const o = g('o') === null ? NaN : Number(g('o'));
  if (Number.isInteger(o) && props.cols[o]) {
    state.sort = o;
    state.desc = g('d') === '1';
    state.original = initialIdx >= 0 && o === initialIdx && (state.desc ? 'desc' : 'asc') === props.cols[initialIdx].Initial;
  }
  const p = Number(g('p'));
  if (Number.isInteger(p) && p > 1) state.page = p - 1;
}

// Solo viaja lo que difiere del estado inicial.
function escribirUrl() {
  const k = props.urlKey;
  const c = {};
  const poner = (n, v, def) => (c[`${k}_${n}`] = v === def ? null : v);
  for (const [n, v] of Object.entries(state.filters)) poner(`f_${n}`, v, origen.filters?.[n] ?? '');
  for (const [n, v] of Object.entries(state.bools)) poner(`b_${n}`, v ? '1' : '0', origen.bools?.[n] ? '1' : '0');
  poner('q', state.search, '');
  poner('v', state.view, origen.view ?? null);
  const cambiado = state.sort !== null && (state.sort !== initialIdx || state.desc !== initialDesc);
  c[`${k}_o`] = cambiado ? String(state.sort) : null;
  c[`${k}_d`] = cambiado && state.desc ? '1' : null;
  c[`${k}_p`] = state.page > 0 ? String(state.page + 1) : null;
  fijarQuery(router, route, c);
}
if (props.urlKey) leerUrl();

const loading = ref(!!props.src);
const failed = ref(false);
const rows = shallowRef(props.src ? [] : props.rows.map(filaInline));

function cargar() {
  loading.value = true;
  failed.value = false;
  fetchJSON(props.src).then((d) => {
    loading.value = false;
    failed.value = !d;
    if (d) rows.value = d.rows.map(filaCompacta);
  });
}
if (props.src) cargar();

const types = computed(() => props.cols.map((c) => (c.Num ? 'num' : 'text')));
const list = computed(() => filtrarOrdenar(rows.value, { ...state, q: state.search.trim().toLowerCase() }, types.value));
const paged = computed(() => paginar(list.value, state.page, props.pageSize));
const count = computed(() => (loading.value ? '' : `${list.value.length} de ${rows.value.length}`));
const mensaje = computed(() => (loading.value ? 'Cargando…' : failed.value ? 'No se pudieron cargar los datos de la tabla.' : props.emptyText));
const vistaOculta = (views) => !enVista(views, state.view);
const etiqueta = (j) => props.etiquetas[j] ?? props.cols[j]?.Label ?? '';
const abierta = ref(null);

watch([() => state.filters, () => state.bools, () => state.search, () => state.view], () => (state.page = 0), { deep: true });
watch(paged, (p) => (state.page = p.page));
watch(() => state.page, () => (abierta.value = null));
if (props.urlKey) {
  watch([() => state.filters, () => state.bools, () => state.search, () => state.view, () => state.sort, () => state.desc, () => state.page], escribirUrl, { deep: true });
}

// Con otra vista, si la columna ordenada se oculta se vuelve al orden de origen.
watch(
  () => state.view,
  () => {
    const c = props.cols[state.sort];
    if (c && vistaOculta(c.Views)) {
      state.sort = initialIdx >= 0 ? initialIdx : null;
      state.desc = initialDesc;
      state.original = true;
    }
  },
  { immediate: true },
);

function ordenar(i) {
  if (state.sort === i) state.desc = !state.desc;
  else {
    state.sort = i;
    state.desc = props.cols[i].Dir === 'desc';
  }
  state.original = initialIdx >= 0 && i === initialIdx && (state.desc ? 'desc' : 'asc') === props.cols[initialIdx].Initial;
  state.page = 0;
}

const ir = (go) => (state.page = irA(go, state.page, list.value.length, props.pageSize));

function clic(e, fila, i) {
  if (props.tarjetas.length && !e.target.closest('a, button')) abierta.value = abierta.value === i ? null : i;
  if (!fila.href || e.target.closest('a')) return;
  const to = destino(fila.href);
  if (to) router.push(to);
  else location.href = fila.href;
}
</script>

<template>
  <div data-table :data-page-size="pageSize" :data-src="src || null">
    <slot name="controls" :state="state" :count="count" />
    <div :class="['wrap', { tarjetas: tarjetas.length }]">
      <table ref="tablaEl">
        <thead :class="{ 'sin-datos': loading }">
          <tr>
            <slot name="head">
              <SortHeader
                v-for="(c, i) in cols"
                :key="i"
                :col="c"
                :sorted="state.sort === i"
                :desc="state.desc"
                :hidden="vistaOculta(c.Views)"
                @sort="ordenar(i)"
              />
              <slot name="head-extra" />
            </slot>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="(r, i) in paged.rows"
            :key="i"
            data-row
            :class="[r.cls, { abierta: abierta === i }]"
            :data-href="r.href || null"
            @click="clic($event, r, i)"
          >
            <TableCell v-for="(c, j) in r.cells" :key="j" :cell="c" :hidden="vistaOculta(c.views)" :etiqueta="etiqueta(j)" :tarjeta="tarjetas[j]" />
          </tr>
          <tr v-if="emptyText" class="empty" :hidden="!loading && !failed && list.length > 0 ? true : null">
            <td :colspan="colspan" class="muted">
              <template v-if="loading"><span class="sr">Cargando…</span><span v-for="n in 4" :key="n" class="sk sk-fila"></span></template>
              <template v-else>{{ mensaje }} <button v-if="failed" class="btn" type="button" @click.stop="cargar">Reintentar</button></template>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Pager :page="paged.page" :size="pageSize" :total="list.length" @go="ir" />
  </div>
</template>

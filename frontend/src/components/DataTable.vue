<!-- Tabla genérica con filtros (select, casilla, búsqueda), orden por columna, vistas de columnas y paginación. -->
<!-- Las filas vienen inline (rows, de data/<página>.json) o de un JSON compacto (src, public/tablas/); solo se pinta la página actual. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed, reactive, ref, shallowRef, watch } from 'vue';
import { useRouter } from 'vue-router';
import { useColumnasEstables } from '../composables/useColumnasEstables.js';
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
});

const router = useRouter();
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

const loading = ref(!!props.src);
const failed = ref(false);
const rows = shallowRef(props.src ? [] : props.rows.map(filaInline));
if (props.src) {
  fetchJSON(props.src).then((d) => {
    loading.value = false;
    failed.value = !d;
    if (d) rows.value = d.rows.map(filaCompacta);
  });
}

const types = computed(() => props.cols.map((c) => (c.Num ? 'num' : 'text')));
const list = computed(() => filtrarOrdenar(rows.value, { ...state, q: state.search.trim().toLowerCase() }, types.value));
const paged = computed(() => paginar(list.value, state.page, props.pageSize));
const count = computed(() => (loading.value ? '' : `${list.value.length} de ${rows.value.length}`));
const mensaje = computed(() => (loading.value ? 'Cargando…' : failed.value ? 'No se pudieron cargar los datos de la tabla.' : props.emptyText));
const vistaOculta = (views) => !enVista(views, state.view);

watch([() => state.filters, () => state.bools, () => state.search, () => state.view], () => (state.page = 0), { deep: true });
watch(paged, (p) => (state.page = p.page));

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

function clic(e, fila) {
  if (!fila.href || e.target.closest('a')) return;
  const to = destino(fila.href);
  if (to) router.push(to);
  else location.href = fila.href;
}
</script>

<template>
  <div data-table :data-page-size="pageSize" :data-src="src || null">
    <slot name="controls" :state="state" :count="count" />
    <div class="wrap">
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
            :class="r.cls || null"
            :data-href="r.href || null"
            @click="clic($event, r)"
          >
            <TableCell v-for="(c, j) in r.cells" :key="j" :cell="c" :hidden="vistaOculta(c.views)" />
          </tr>
          <tr v-if="emptyText" class="empty" :hidden="!loading && !failed && list.length > 0 ? true : null">
            <td :colspan="colspan" class="muted">{{ mensaje }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <Pager :page="paged.page" :size="pageSize" :total="list.length" @go="ir" />
  </div>
</template>

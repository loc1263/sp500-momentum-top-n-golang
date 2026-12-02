<!-- Visor de acciones y ETFs: pestañas y encabezados vienen en la página; cada sección baja visor/<sección>.json, filtra, ordena y pinta solo la página actual. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed, reactive, ref, shallowReactive, watch } from 'vue';
import PageGate from '../components/PageGate.vue';
import Pager from '../components/Pager.vue';
import { useColumnasEstables } from '../composables/useColumnasEstables.js';
import { usePage } from '../composables/usePage.js';
import { fetchJSON } from '../lib/fetch-json.js';
import { safeUrl } from '../lib/safe.js';
import { PAGE_SIZE, filterColumns, filterRows, hasFilter, sortRows, toCsv } from '../lib/visor.js';

const { page, state: estadoPagina } = usePage('visor');
const tablas = ref([]);
useColumnasEstables(tablas);

const state = reactive({ section: 0, query: '', filters: {}, sortIndex: null, descending: true, page: 0, marked: null });
// Datos de cada sección ya bajada (id → { cols, text, search, rows, cells, index }); cada sección baja su JSON la primera vez que se ve.
const cargadas = shallowReactive({});
const fallidas = shallowReactive({});

const secciones = computed(() => page.value?.Body?.Sections ?? []);
const actual = computed(() => secciones.value[state.section]);
const datos = computed(() => (actual.value ? cargadas[actual.value.ID] : undefined));

async function asegurar(sec) {
  if (cargadas[sec.ID]) return;
  const d = await fetchJSON(`visor/${sec.ID}.json`);
  if (!d) {
    fallidas[sec.ID] = true;
    return;
  }
  delete fallidas[sec.ID];
  cargadas[sec.ID] = { ...d, index: new Map(d.rows.map((r, i) => [r, i])) };
}

const filas = computed(() => {
  const d = datos.value;
  if (!d) return [];
  return sortRows(filterColumns(d, filterRows(d, state.query), state.filters), state.sortIndex, state.descending);
});
const pagina = computed(() => {
  const pages = Math.max(1, Math.ceil(filas.value.length / PAGE_SIZE));
  return Math.min(state.page, pages - 1);
});
const visibles = computed(() => filas.value.slice(pagina.value * PAGE_SIZE, (pagina.value + 1) * PAGE_SIZE));
const nFiltros = computed(() => Object.values(state.filters).filter(hasFilter).length);

const mensaje = computed(() => (datos.value ? 'Ningún instrumento coincide con la búsqueda.' : fallidas[actual.value?.ID] ? 'No se pudieron cargar los datos del Visor.' : 'Cargando…'));
const marcada = (i) => state.marked && state.marked.section === actual.value.ID && state.marked.index === i;

function elegir(i) {
  state.section = i;
  state.sortIndex = null;
  state.page = 0;
  state.filters = {};
  asegurar(secciones.value[i]);
}

// La primera sección se baja apenas la página está lista.
watch(secciones, (s) => s.length && asegurar(s[state.section]), { immediate: true });

function ordenar(i) {
  if (state.sortIndex === i) state.descending = !state.descending;
  else {
    state.sortIndex = i;
    state.descending = !datos.value?.text[i];
  }
  state.page = 0;
}

function filtrar(col, key, valor) {
  state.filters = { ...state.filters, [col]: { ...state.filters[col], [key]: valor } };
  state.page = 0;
}
const valorFiltro = (col, key) => state.filters[col]?.[key] ?? '';

function buscar(e) {
  state.query = e.target.value;
  state.page = 0;
}

function limpiar() {
  state.filters = {};
  state.page = 0;
}

function ir(go) {
  const ultima = Math.max(0, Math.ceil(filas.value.length / PAGE_SIZE) - 1);
  state.page = { first: 0, prev: pagina.value - 1, next: pagina.value + 1, last: ultima }[go];
}

function marcar(e, i) {
  if (e.target.closest('a')) return;
  state.marked = marcada(i) ? null : { section: actual.value.ID, index: i };
}

function descargar() {
  const url = URL.createObjectURL(new Blob([toCsv(datos.value, filas.value)], { type: 'text/csv;charset=utf-8' }));
  const a = document.createElement('a');
  a.href = url;
  a.download = `visor_${actual.value.ID}_${page.value.Body.Date}.csv`;
  a.click();
  URL.revokeObjectURL(url);
}
</script>

<template>
  <PageGate :page="page" :state="estadoPagina">
    <div id="visor" :data-date="page.Body.Date">
      <div class="controls">
        <div class="seg" role="tablist" aria-label="Tipo de instrumento">
          <button
            v-for="(s, i) in secciones"
            :key="s.ID"
            type="button"
            role="tab"
            :data-sec="s.ID"
            :aria-selected="String(i === state.section)"
            :data-count="s.Count"
            :class="i === state.section ? 'active' : null"
            @click="elegir(i)"
          >{{ s.Label }} (<span class="n">{{ i === state.section && datos ? filas.length : s.Count }}</span>)</button>
        </div>
        <label class="grow">Buscar
          <input id="q" type="search" placeholder="Ticker, nombre, sector o categoría; varios con comas" :value="state.query" @input="buscar">
        </label>
        <button id="clear" type="button" class="btn" :hidden="nFiltros === 0" @click="limpiar">Limpiar filtros (<span id="clear-n">{{ nFiltros }}</span>)</button>
        <button id="csv" type="button" class="btn" :disabled="filas.length === 0" @click="descargar">Descargar CSV</button>
      </div>

      <p class="muted">Rendimientos acumulados (mensuales a 21 ruedas por mes); Sharpe, beta y volatilidad a 3 años contra SPY. Verde: Sharpe &gt; 1, caída máxima ≥ −25%, distancia al máximo de 52 semanas ≥ −10%, dividendo ≥ 2% y, en ETFs, TER ≤ 0,20%; los rendimientos van en verde si son positivos y en rojo si son negativos. «Verdes» cuenta las celdas verdes de cada fila. Haga clic en un encabezado para ordenar; bajo cada uno hay un filtro (texto, mínimo y máximo, o SUPERA / NO SUPERA). Un clic en una fila la marca (otro clic la desmarca).</p>
      <p class="muted">«Más de 50 años»: acciones de EE. UU. de empresas fundadas hace más de 50 años (el año sale del resumen del negocio de Yahoo, «founded in…» o «incorporated in…»; si el resumen no lo dice, la empresa no aparece). Los años son calendario completos (cierre de diciembre contra el de diciembre anterior); el acumulado y el anualizado a 5 años componen esos cinco rendimientos anuales.</p>

      <div v-for="(s, i) in secciones" v-show="i === state.section" :key="s.ID" class="wrap" :data-sec="s.ID">
        <table ref="tablas">
          <thead :class="{ 'sin-datos': !cargadas[s.ID] }">
            <tr>
              <th v-for="(c, j) in s.Cols" :key="c.Name" :class="c.Text ? null : 'r'" :aria-sort="i === state.section && state.sortIndex === j ? (state.descending ? 'descending' : 'ascending') : 'none'">
                <button type="button" class="sort" :data-col="j" @click="ordenar(j)">{{ c.Label }}<span class="arrow">{{ i === state.section && state.sortIndex === j ? (state.descending ? ' ▼' : ' ▲') : '' }}</span></button>
              </th>
            </tr>
            <tr class="filters">
              <th v-for="c in s.Cols" :key="c.Name" :class="c.Text ? null : 'r'">
                <select v-if="c.Kind === 'select'" :value="valorFiltro(c.Name, 'eq')" :data-col="c.Name" data-key="eq" :aria-label="`Filtrar ${c.Label}`" @change="filtrar(c.Name, 'eq', $event.target.value)">
                  <option value="">Todos</option><option value="SUPERA">SUPERA</option><option value="NO SUPERA">NO SUPERA</option>
                </select>
                <input v-else-if="c.Kind === 'text'" type="search" :value="valorFiltro(c.Name, 'text')" :data-col="c.Name" data-key="text" :aria-label="`Filtrar ${c.Label}`" placeholder="Filtrar" @input="filtrar(c.Name, 'text', $event.target.value)">
                <span v-else class="range-in">
                  <input type="number" step="any" :value="valorFiltro(c.Name, 'min')" :data-col="c.Name" data-key="min" :aria-label="`${c.Label} mín`" placeholder="mín" @input="filtrar(c.Name, 'min', $event.target.value)">
                  <input type="number" step="any" :value="valorFiltro(c.Name, 'max')" :data-col="c.Name" data-key="max" :aria-label="`${c.Label} máx`" placeholder="máx" @input="filtrar(c.Name, 'max', $event.target.value)">
                </span>
              </th>
            </tr>
          </thead>
          <tbody>
            <template v-if="i === state.section && datos">
              <tr v-for="r in visibles" :key="datos.index.get(r)" :data-i="datos.index.get(r)" :class="marcada(datos.index.get(r)) ? 'marked' : null" @click="marcar($event, datos.index.get(r))">
                <td v-for="(c, j) in datos.cells[datos.index.get(r)]" :key="j" :class="c.c || null" :title="c.n || null"><a v-if="c.h" :href="safeUrl(c.h)" target="_blank" rel="noopener noreferrer" :title="`Ver ${c.t} en stockanalysis.com`"><strong>{{ c.t }}</strong></a><template v-else>{{ c.t }}</template></td>
              </tr>
            </template>
            <tr class="empty" :hidden="i === state.section && !!datos && filas.length > 0 ? true : null"><td :colspan="s.Cols.length" class="muted">{{ i === state.section ? mensaje : 'Cargando…' }}</td></tr>
          </tbody>
        </table>
      </div>
      <Pager id="pager" :page="pagina" :size="PAGE_SIZE" :total="filas.length" @go="ir" />
    </div>
  </PageGate>
</template>

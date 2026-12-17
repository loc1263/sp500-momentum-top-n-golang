<!-- Tabla completa del evaluador: las mismas columnas y filas del Excel, con color por nivel y los encabezados destacados en verde. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-17 -->
<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { fetchJSON } from '../lib/fetch-json.js';
import Pager from './Pager.vue';

const SIZE = 25;
const datos = ref(null);
const cargado = ref(false);
const busqueda = ref('');
const pagina = ref(0);
// Filtro de color por columna (índice → good, warn, bad o none); solo se ofrece en las columnas que traen colores.
const colores = reactive({});
const NIVELES = [['good', 'Bien'], ['warn', 'Atención'], ['bad', 'Alerta'], ['none', 'Sin color']];

onMounted(async () => {
  datos.value = await fetchJSON('tablas/evaluador-completo.json');
  cargado.value = true;
});

const filas = computed(() => {
  const q = busqueda.value.trim().toLowerCase();
  const activos = Object.entries(colores).filter(([, v]) => v);
  return (datos.value?.rows ?? []).filter(
    (r) => (!q || `${r[0].t} ${r[1].t}`.toLowerCase().includes(q)) && activos.every(([i, v]) => (r[i].k || 'none') === v),
  );
});
const conColor = computed(() => (datos.value?.head ?? []).map((_, i) => datos.value.rows.some((r) => r[i].k)));
const visibles = computed(() => filas.value.slice(pagina.value * SIZE, (pagina.value + 1) * SIZE));
watch([busqueda, colores], () => (pagina.value = 0));

const hayFiltros = computed(() => busqueda.value !== '' || Object.values(colores).some(Boolean));
function limpiar() {
  busqueda.value = '';
  for (const i of Object.keys(colores)) delete colores[i];
}

function ir(d) {
  const ultima = Math.max(0, Math.ceil(filas.value.length / SIZE) - 1);
  pagina.value = { first: 0, prev: Math.max(0, pagina.value - 1), next: Math.min(ultima, pagina.value + 1), last: ultima }[d];
}
</script>

<template>
  <section v-if="datos" class="completa" aria-labelledby="completa-titulo">
    <h2 id="completa-titulo">Tabla completa</h2>
    <p class="muted">Las mismas empresas y métricas del Excel, con el color de su nivel. Los encabezados en verde marcan las columnas clave.</p>
    <div class="controls">
      <label class="grow">Buscar
        <input v-model="busqueda" type="search" data-completa-search placeholder="Ticker o nombre">
      </label>
      <button type="button" class="btn" data-completa-clear :disabled="!hayFiltros" @click="limpiar">Limpiar filtros</button>
    </div>
    <div class="scroll">
      <table>
        <thead>
          <tr><th v-for="(h, i) in datos.head" :key="i" :class="{ verde: h.g }">{{ h.t }}</th></tr>
          <tr class="filtros">
            <th v-for="(h, i) in datos.head" :key="i">
              <select v-if="conColor[i]" v-model="colores[i]" :aria-label="`Filtrar ${h.t} por color`" :data-color-filter="i">
                <option value="">Todos</option>
                <option v-for="[v, l] in NIVELES" :key="v" :value="v">{{ l }}</option>
              </select>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in visibles" :key="r[0].t" data-completa-row>
            <td v-for="(c, i) in r" :key="i" :class="[c.k, { r: c.n }]">{{ c.t }}</td>
          </tr>
          <tr v-if="!visibles.length"><td :colspan="datos.head.length" class="muted">Ninguna empresa coincide con la búsqueda.</td></tr>
        </tbody>
      </table>
    </div>
    <Pager :page="pagina" :size="SIZE" :total="filas.length" label="Paginación de la tabla completa" @go="ir" />
  </section>
  <p v-else-if="cargado" class="muted">No se pudo cargar la tabla completa.</p>
</template>

<style scoped>
.completa { margin-top: var(--space-6); }
.scroll { overflow-x: auto; max-width: 100%; border: 1px solid var(--line); border-radius: var(--radius-sm); }
/* Las dos primeras columnas (ticker y empresa) quedan fijas al desplazar en horizontal. */
th:nth-child(1), td:nth-child(1) { position: sticky; left: 0; z-index: 1; min-width: 80px; max-width: 80px; }
th:nth-child(2), td:nth-child(2) { position: sticky; left: 80px; z-index: 1; min-width: 200px; max-width: 200px; overflow: hidden; text-overflow: ellipsis; box-shadow: 1px 0 0 var(--line); }
td:nth-child(-n+2) { background: var(--card); }
.filtros th { position: static; font-weight: 400; text-transform: none; padding: 2px 6px; }
.filtros th:nth-child(-n+2) { position: sticky; }
.filtros select { width: 100%; min-width: 90px; font-size: var(--fs-sm); }
th.verde { background: #c6e0b4; color: #000; }
td.good { background: #c6efce; color: #006100; }
td.warn { background: #ffeb9c; color: #9c5700; }
td.bad { background: #ffc7ce; color: #9c0006; }
:root[data-theme='dark'] th.verde { background: #3f6b3a; color: #f2f2f5; }
:root[data-theme='dark'] td.good { background: #1f4a2c; color: #9be3b0; }
:root[data-theme='dark'] td.warn { background: #55471a; color: #f2d98a; }
:root[data-theme='dark'] td.bad { background: #5a2229; color: #ffb4bc; }
</style>

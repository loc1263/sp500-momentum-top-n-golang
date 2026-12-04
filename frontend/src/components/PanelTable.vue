<!-- Tabla del Panel SP500: orden por columna, enlaces a las fichas y descarga a CSV de las filas que se ven. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { computed, ref } from 'vue';
import { aCSV, descargarCSV, ordenarFilas, textoCelda } from '../lib/panel.js';

const props = defineProps({
  columnas: { type: Array, required: true },
  filas: { type: Array, required: true },
  ordenable: { type: Boolean, default: true },
  // Nombre del archivo CSV; con él se muestra el botón de descarga.
  descargable: { type: String, default: '' },
  // Vista de tarjetas en móvil: un código por columna ('t' título, 'p' principal, '' se ve al expandir).
  tarjetas: { type: Array, default: () => [] },
});

const orden = ref({ i: -1, dir: 1 });
const abierta = ref(null);
const visibles = computed(() => (orden.value.i < 0 ? props.filas : ordenarFilas(props.filas, props.columnas[orden.value.i], orden.value.dir)));

function ordenarPor(i) {
  if (!props.ordenable) return;
  orden.value = { i, dir: orden.value.i === i ? -orden.value.dir : 1 };
}
const flecha = (i) => (orden.value.i === i ? (orden.value.dir > 0 ? '▲' : '▼') : '');
const ariaOrden = (i) => (orden.value.i === i ? (orden.value.dir > 0 ? 'ascending' : 'descending') : 'none');
const clases = (c, f, i) => [c.alinea === 'l' ? '' : 'r', c.recortar ? 'name' : '', c.clase?.(f) ?? '', { tit: props.tarjetas[i] === 't', pri: props.tarjetas[i] === 'p' }];
const alternar = (e, k) => {
  if (props.tarjetas.length && !e.target.closest('a, button')) abierta.value = abierta.value === k ? null : k;
};
const descargar = () => descargarCSV(props.descargable, aCSV(props.columnas, visibles.value));
</script>

<template>
  <div class="pn-tabla">
    <div v-if="descargable" class="pn-barra">
      <button type="button" class="btn" @click="descargar">Descargar CSV</button>
    </div>
    <div :class="['wrap', { tarjetas: tarjetas.length }]">
      <table>
        <thead>
          <tr>
            <th v-for="(c, i) in columnas" :key="i" :class="c.alinea === 'l' ? '' : 'r'" :aria-sort="ordenable ? ariaOrden(i) : undefined">
              <button v-if="ordenable" type="button" class="sort" @click="ordenarPor(i)">{{ c.titulo }} <span class="arrow">{{ flecha(i) }}</span></button>
              <template v-else>{{ c.titulo }}</template>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(f, k) in visibles" :key="k" :class="{ abierta: abierta === k }" @click="alternar($event, k)">
            <td v-for="(c, i) in columnas" :key="i" :class="clases(c, f, i)" :data-label="c.titulo" :title="c.recortar ? textoCelda(c, f) : undefined">
              <a v-if="c.enlace && c.enlace(f)" :href="c.enlace(f)">{{ textoCelda(c, f) }}</a>
              <template v-else>{{ textoCelda(c, f) }}</template>
            </td>
          </tr>
          <tr v-if="!visibles.length" class="empty"><td :colspan="columnas.length" class="muted">Sin filas.</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

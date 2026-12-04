<!-- Búsqueda global (botón y atajos «/» y Ctrl+K): secciones, empresas del S&P 500 y gestores 13F. Los índices se bajan al abrirla por primera vez. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue';
import { useRouter } from 'vue-router';
import { shell } from '../composables/usePage.js';
import { buscar, crearIndice } from '../lib/buscar.js';
import { destino } from '../lib/destino.js';
import { fetchJSON } from '../lib/fetch-json.js';

const ETIQUETA = { seccion: 'Secciones', empresa: 'Empresas', gestor: 'Gestores' };

const router = useRouter();
const abierto = ref(false);
const q = ref('');
const activo = ref(0);
const entrada = ref(null);
const extra = shallowRef({ empresas: [], gestores: [] });
let cargado = false;
let previo = null;

const indice = computed(() => crearIndice({ grupos: shell.value?.Groups ?? [], ...extra.value }));
const resultados = computed(() => buscar(indice.value, q.value));

async function cargar() {
  if (cargado) return;
  cargado = true;
  const [e, g] = await Promise.all([fetchJSON('data/panel-empresas.json'), fetchJSON('data/panel-carteras.json')]);
  extra.value = { empresas: e?.Body?.filas ?? [], gestores: g?.Body?.gestores ?? [] };
  if (!e && !g) cargado = false;
}

async function abrir() {
  previo = document.activeElement;
  abierto.value = true;
  q.value = '';
  activo.value = 0;
  cargar();
  await nextTick();
  entrada.value?.focus();
}

function cerrar() {
  if (!abierto.value) return;
  abierto.value = false;
  previo?.focus?.();
}

function ir(r) {
  const to = destino(r.href);
  cerrar();
  if (to) router.push(to);
}

function teclaEntrada(e) {
  const n = resultados.value.length;
  if (e.key === 'ArrowDown' && n) activo.value = (activo.value + 1) % n;
  else if (e.key === 'ArrowUp' && n) activo.value = (activo.value - 1 + n) % n;
  else if (e.key === 'Enter' && resultados.value[activo.value]) ir(resultados.value[activo.value]);
  else return;
  e.preventDefault();
}

function teclaGlobal(e) {
  const t = e.target;
  const escribiendo = t && (t.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(t.tagName));
  if ((e.key === 'k' || e.key === 'K') && (e.ctrlKey || e.metaKey)) {
    e.preventDefault();
    abrir();
  } else if (e.key === '/' && !escribiendo && !e.ctrlKey && !e.metaKey && !e.altKey) {
    e.preventDefault();
    abrir();
  } else if (e.key === 'Escape') cerrar();
}

onMounted(() => document.addEventListener('keydown', teclaGlobal));
onBeforeUnmount(() => document.removeEventListener('keydown', teclaGlobal));
</script>

<template>
  <button class="btn buscar" type="button" aria-haspopup="dialog" title="Buscar (/ o Ctrl+K)" @click="abrir">Buscar <kbd aria-hidden="true">/</kbd></button>
  <div v-if="abierto" class="bus-fondo" @mousedown.self="cerrar">
    <div class="bus" role="dialog" aria-modal="true" aria-label="Buscar en el sitio">
      <input
        ref="entrada"
        v-model="q"
        type="search"
        role="combobox"
        aria-expanded="true"
        aria-controls="bus-lista"
        :aria-activedescendant="resultados.length ? `bus-${activo}` : undefined"
        placeholder="Empresa, gestor o sección…"
        autocomplete="off"
        @input="activo = 0"
        @keydown="teclaEntrada"
      >
      <ul id="bus-lista" role="listbox">
        <template v-for="(r, i) in resultados" :key="r.href">
          <li v-if="i === 0 || resultados[i - 1].tipo !== r.tipo" class="bus-grupo" role="presentation">{{ ETIQUETA[r.tipo] }}</li>
          <li :id="`bus-${i}`" role="option" :aria-selected="i === activo" :class="{ act: i === activo }" @mousemove="activo = i" @click="ir(r)">
            <strong>{{ r.titulo }}</strong> <span class="muted">{{ r.detalle }}</span>
          </li>
        </template>
      </ul>
      <p v-if="q && !resultados.length" class="muted bus-vacio">Sin resultados para «{{ q }}».</p>
    </div>
  </div>
</template>

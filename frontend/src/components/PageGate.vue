<!-- Estados de una página de datos: cargando (esqueleto), error al bajar el JSON (con «Reintentar»), «missing» (falta correr un comando) y contenido. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed, inject } from 'vue';
import Esqueleto from './Esqueleto.vue';
import Missing from './Missing.vue';

const props = defineProps({ page: { type: Object, default: null }, state: { type: String, required: true } });

// usePage entrega la recarga; sin ella (p. ej. en pruebas) se recarga la página.
const reintentar = inject('reintentar', null);
const reintentarYa = () => (reintentar ? reintentar() : location.reload());
const aviso = computed(() => ({ loading: 'Cargando…', error: 'No se pudieron cargar los datos de la página.' })[props.state] ?? '');
</script>

<template>
  <p class="sr" role="status" aria-live="polite">{{ aviso }}</p>
  <Esqueleto v-if="state === 'loading'" />
  <div v-else-if="state === 'error'" class="estado-error">
    <p class="best error">No se pudieron cargar los datos de la página. Ejecute topwx site (en backend/) y vuelva a armar el sitio.</p>
    <button class="btn" type="button" @click="reintentarYa">Reintentar</button>
  </div>
  <Missing v-else-if="state === 'missing'" :msg="page.Body" />
  <slot v-else />
</template>

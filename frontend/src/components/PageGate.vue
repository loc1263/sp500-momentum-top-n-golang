<!-- Estados de una página de datos: cargando, error al bajar el JSON, «missing» (falta correr un comando) y contenido. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import Missing from './Missing.vue';

defineProps({ page: { type: Object, default: null }, state: { type: String, required: true } });
</script>

<template>
  <p v-if="state === 'loading'" class="muted">Cargando…</p>
  <p v-else-if="state === 'error'" class="best error">No se pudieron cargar los datos de la página. Ejecute topwx site (en backend/) y vuelva a armar el sitio.</p>
  <Missing v-else-if="state === 'missing'" :msg="page.Body" />
  <slot v-else />
</template>

<!-- Dirección que no corresponde a ninguna página del sitio. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { onMounted } from 'vue';
import { shell } from '../composables/usePage.js';

onMounted(() => {
  shell.value = null;
  document.title = 'Momentum y Scores · Página no encontrada';
});
</script>

<template>
  <div class="about">
    <h2>Página no encontrada</h2>
    <p>La dirección no corresponde a ninguna página del sitio. <RouterLink to="/index.html">Volver al inicio</RouterLink>.</p>
  </div>
</template>

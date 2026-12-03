<!-- Sección del Panel SP500: título, nota opcional y contenido. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
defineProps({ titulo: { type: String, required: true }, nota: { type: String, default: '' } });
</script>

<template>
  <section class="pn-sec">
    <h3>{{ titulo }}</h3>
    <p v-if="nota" class="muted pn-nota-sec">{{ nota }}</p>
    <slot />
  </section>
</template>

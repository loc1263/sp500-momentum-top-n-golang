<!-- Migas de pan: la ruta hasta la página actual (el último elemento, sin enlace, es la página). -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
defineProps({ items: { type: Array, required: true } });
</script>

<template>
  <nav class="migas" aria-label="Ruta de navegación">
    <ol>
      <li v-for="(m, i) in items" :key="i">
        <RouterLink v-if="m.to" :to="m.to">{{ m.texto }}</RouterLink>
        <span v-else aria-current="page">{{ m.texto }}</span>
      </li>
    </ol>
  </nav>
</template>

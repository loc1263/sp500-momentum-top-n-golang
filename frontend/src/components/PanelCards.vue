<!-- Fila de indicadores del Panel SP500: etiqueta, valor y una nota (p. ej. la mediana del sector). -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
defineProps({ items: { type: Array, required: true } });
</script>

<template>
  <div class="pn-cards">
    <div v-for="(i, k) in items" :key="k" class="pn-card">
      <div class="pn-et">{{ i.etiqueta }}</div>
      <div class="pn-val">{{ i.valor }}</div>
      <div class="pn-nota">{{ i.nota ?? '' }}</div>
    </div>
  </div>
</template>

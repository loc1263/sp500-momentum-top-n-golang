<!-- Paginador compartido (« ‹ Página N de M › ): se oculta si todas las filas caben en una página. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed } from 'vue';

const props = defineProps({
  page: { type: Number, required: true },
  size: { type: Number, required: true },
  total: { type: Number, required: true },
  label: { type: String, default: 'Paginación de la tabla' },
});
defineEmits(['go']);

const pages = computed(() => Math.max(1, Math.ceil(props.total / props.size)));
</script>

<template>
  <nav class="pager" :aria-label="label" :hidden="total <= size">
    <template v-if="total > size">
      <span class="muted">{{ page * size + 1 }}–{{ Math.min(total, (page + 1) * size) }} de {{ total }}</span>
      <span class="btns">
        <button type="button" data-go="first" aria-label="Primera página" :disabled="page === 0" @click="$emit('go', 'first')">«</button>
        <button type="button" data-go="prev" aria-label="Página anterior" :disabled="page === 0" @click="$emit('go', 'prev')">‹</button>
        <span class="cur">Página {{ page + 1 }} de {{ pages }}</span>
        <button type="button" data-go="next" aria-label="Página siguiente" :disabled="page >= pages - 1" @click="$emit('go', 'next')">›</button>
        <button type="button" data-go="last" aria-label="Última página" :disabled="page >= pages - 1" @click="$emit('go', 'last')">»</button>
      </span>
    </template>
  </nav>
</template>

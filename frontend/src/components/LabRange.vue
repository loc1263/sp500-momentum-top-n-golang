<!-- Línea «Período» del Lab; r trae Start, End, YearsText, Late y First. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
defineProps({ r: { type: Object, required: true } });
</script>

<template>
  <p class="range"><strong>Período:</strong> <span>{{ r.Start }}</span> a <span>{{ r.End }}</span> <span v-if="r.YearsText" class="muted">{{ r.YearsText }}</span>
    <span v-if="r.Late" class="neg">{{ '· primer rebalanceo efectivo: ' + r.First + ' (antes no había suficientes empresas que cumplan el universo)' }}</span></p>
</template>

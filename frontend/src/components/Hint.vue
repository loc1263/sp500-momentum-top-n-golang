<!-- Signo «?» con la ayuda como título. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
defineProps({ text: { type: String, default: '' } });
</script>

<template>
  <span class="hint" tabindex="0" role="img" :aria-label="text" :title="text">?</span>
</template>

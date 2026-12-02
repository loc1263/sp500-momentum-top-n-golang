<!-- Página cuyo JSON todavía no existe: dice qué comando correr. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
defineProps({ msg: { type: String, default: '' } });
</script>

<template>
  <p class="best error">{{ msg }}</p>
</template>

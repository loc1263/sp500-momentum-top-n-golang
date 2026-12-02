<!-- Raíz de la app: la cáscara común y la vista de la ruta actual. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { RouterView } from 'vue-router';
import AppShell from './components/AppShell.vue';
</script>

<template>
  <AppShell><RouterView /></AppShell>
</template>

<!-- Gráfico de capital del Lab: el SVG lo arma Go (v-html) y initChart le agrega el cursor y el cuadro de valores. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { initChart } from '../lib/chart.js';

const props = defineProps({ chart: { type: String, default: '' } });
const raiz = ref(null);
let quitar = [];

const activar = async () => {
  await nextTick();
  quitar.forEach((f) => f());
  quitar = raiz.value ? [...raiz.value.querySelectorAll('.chart[data-chart]')].map(initChart) : [];
};

onMounted(activar);
watch(() => props.chart, activar);
onUnmounted(() => {
  quitar.forEach((f) => f());
  quitar = [];
});
</script>

<template>
  <div ref="raiz" v-html="chart"></div>
</template>

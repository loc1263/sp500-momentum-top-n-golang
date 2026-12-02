<!-- Acerca de: qué es la aplicación, qué muestra cada sección, conceptos, datos y límites. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import PageGate from '../components/PageGate.vue';
import { usePage } from '../composables/usePage.js';

const { page, state } = usePage('about');
</script>

<template>
  <PageGate :page="page" :state="state">
    <div class="about">
      <h2>Qué es esta aplicación</h2>
      <p>Evalúa una estrategia de <strong>momentum</strong> sobre el S&amp;P 500: cada <em>N</em> meses se compran, con ponderación igual, las {{ page.Body.TopN }} acciones que más subieron en los últimos <em>N</em> meses. Muestra qué habría pasado (backtest) y qué elegiría hoy. Plazo de referencia: {{ page.Body.Months }} meses; capital inicial: US$ {{ page.Body.Capital }}.</p>
      <p class="muted">Herramienta de análisis personal y educativa. <strong>No es una recomendación de inversión.</strong></p>

      <h2>Qué muestra cada sección</h2>
      <div class="cards"><div v-for="(i, k) in page.Body.Sections" :key="k" class="item"><strong>{{ i.Name }}</strong><p>{{ i.Text }}</p></div></div>

      <h2>Conceptos clave</h2>
      <div class="cards"><div v-for="(i, k) in page.Body.Concepts" :key="k" class="item"><strong>{{ i.Name }}</strong><p>{{ i.Text }}</p></div></div>

      <h2>Filtros</h2>
      <p><strong>Universo:</strong> índice completo, large-cap + mega-cap (desde US$ 10.000 M) o mega-cap (desde US$ 200.000 M). <strong>Período:</strong> años simulados hacia atrás, hasta la fecha de la corrida.</p>

      <h2>Datos</h2>
      <dl><template v-for="(i, k) in page.Body.Sources" :key="k"><dt>{{ i.Name }}</dt><dd>{{ i.Text }}</dd></template></dl>

      <h2>Qué incluyen los resultados</h2>
      <p>Comisión de {{ page.Body.Commission }} por lado al armar la cartera y por las posiciones que cambian en cada rebalanceo. Cada plazo se mide con todas las fechas de arranque posibles y se informa la mediana.</p>
      <details open>
        <summary>Límites a tener presentes</summary>
        <ul><li v-for="(l, k) in page.Body.Limits" :key="k">{{ l }}</li></ul>
      </details>
    </div>
  </PageGate>
</template>

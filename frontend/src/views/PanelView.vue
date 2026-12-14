<!-- Panel SP500: resumen de los datos, accesos a los análisis y las 10 empresas con mejor puntaje. -->
<!-- Los datos salen de data/panel.json (topwx panel + topwx site). -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import PageGate from '../components/PageGate.vue';
import PanelCards from '../components/PanelCards.vue';
import PanelSeccion from '../components/PanelSeccion.vue';
import PanelTable from '../components/PanelTable.vue';
import { usePage } from '../composables/usePage.js';
import { columnasScreening } from '../lib/panel.js';

const { page, state } = usePage('panel');

const accesos = [
  ['panel-screening.html', 'Screening · Calidad y valor', 'Ranking de las empresas por calidad del negocio y valoración, dentro de su sector.'],
  ['panel-riesgo.html', 'Riesgo y retorno', 'Retorno, volatilidad, Sharpe, caídas y correlaciones entre sectores.'],
  ['panel-empresas.html', 'Empresas', 'Todas las empresas con su ficha: valoración, calidad, precio y fundamentales.'],
  ['panel-carteras.html', 'Carteras de gestores', 'Posiciones de gestores conocidos según sus formularios 13F.'],
];
</script>

<template>
  <PageGate :page="page" :state="state">
    <div v-if="page?.Body" id="pn-resumen">
      <p class="muted">Datos al {{ page.Body.fecha_datos }}. Herramienta de apoyo al análisis, no una recomendación de inversión.</p>
      <PanelSeccion titulo="Resumen">
        <PanelCards
          :items="[
            { etiqueta: 'Empresas', valor: String(page.Body.empresas), nota: 'del índice S&P 500' },
            { etiqueta: 'Con puntaje', valor: String(page.Body.con_puntaje), nota: `calidad y valor calculables; ${page.Body.empresas - page.Body.con_puntaje} sin puntaje` },
            { etiqueta: 'Sectores', valor: String(page.Body.sectores), nota: 'clasificación GICS' },
            { etiqueta: 'Sesiones', valor: String(page.Body.sesiones), nota: `${page.Body.desde} a ${page.Body.fecha_datos}` },
          ]"
        />
      </PanelSeccion>

      <PanelSeccion titulo="Análisis">
        <div class="pn-accesos">
          <a v-for="[href, titulo, texto] in accesos" :key="href" class="pn-acceso" :href="href">
            <strong>{{ titulo }}</strong>
            <span>{{ texto }}</span>
          </a>
        </div>
      </PanelSeccion>

      <PanelSeccion titulo="Mejor puntaje" nota="Las 10 empresas con mejor combinación de calidad y valor frente a su sector, sin contar las de datos extremos.">
        <PanelTable :columnas="columnasScreening" :filas="page.Body.top" :ordenable="false" />
      </PanelSeccion>

      <PanelSeccion v-if="page.Body.revisar.length" titulo="Por revisar" nota="Tendrían lugar en el ranking, pero algún dato es extremo (ROE, crecimiento, FCF o P/E fuera de lo habitual). Se comprueban antes de incluirlas.">
        <PanelTable :columnas="columnasScreening" :filas="page.Body.revisar" :ordenable="false" />
      </PanelSeccion>

      <PanelSeccion v-if="page.Body.sin_puntaje.length" :titulo="`Sin puntaje (${page.Body.sin_puntaje.length})`">
        <ul>
          <li v-for="e in page.Body.sin_puntaje" :key="e.simbolo"><b>{{ e.simbolo }}</b>: {{ e.motivo }}</li>
        </ul>
      </PanelSeccion>

      <p class="muted">Precios: Yahoo Finance. Fundamentales: SEC (formularios 10-K y 10-Q). Sectores: clasificación GICS.</p>
    </div>
  </PageGate>
</template>

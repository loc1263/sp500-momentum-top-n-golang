<!-- Screening por calidad y valor: método, dispersión calidad contra valor, ranking global y mejores de cada sector. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { computed } from 'vue';
import PageGate from '../components/PageGate.vue';
import PanelSeccion from '../components/PanelSeccion.vue';
import PanelTable from '../components/PanelTable.vue';
import PlotlyChart from '../components/PlotlyChart.vue';
import { usePage } from '../composables/usePage.js';
import { dispersionCalidadValor } from '../lib/panel-graficos.js';
import { columnasScreening } from '../lib/panel.js';

const { page, state } = usePage('panel-screening');
const B = computed(() => page.value?.Body ?? null);
// Tarjetas en móvil: título con símbolo y empresa; #, Calidad, Valor y Puntaje a la vista; el resto al expandir.
const tarjetas = ['p', 't', 't', '', '', 'p', 'p', 'p', '', '', '', '', '', '', '', ''];
const porcentaje = (x) => `${Math.round(x * 100)}%`;
const grafico = computed(() => dispersionCalidadValor(B.value.puntos, B.value.sectores));
</script>

<template>
  <PageGate :page="page" :state="state">
    <div v-if="B" id="pn-screening">
      <p class="muted">S&amp;P 500 · datos al {{ B.fecha_datos }}</p>
      <PanelSeccion titulo="Método">
        <p>
          Cada métrica se convierte en un percentil (0–100) <b>dentro del sector</b> de la empresa. <b>Calidad</b> promedia los grupos: {{ B.parametros.grupos_calidad.join(', ') }}.
          <b>Valor</b> promedia: {{ B.parametros.grupos_valor.join(', ') }}. El puntaje es {{ porcentaje(B.parametros.peso_calidad) }} calidad + {{ porcentaje(B.parametros.peso_valor) }} valor.
          Las métricas que no tienen sentido para un sector (p. ej. deuda neta/EBITDA en financieras) se omiten, y un múltiplo con pérdidas se trata como dato ausente.
        </p>
        <div class="best">
          <b>Cómo leerlo.</b> Es una herramienta para priorizar qué estudiar, no una recomendación de compra. Las empresas sin capitalización (varias clases de acciones o datos de acciones
          inconsistentes) no tienen valor ni puntaje. Los fundamentales son los últimos reportados y reexpresados; el universo son las empresas actuales del índice. La columna «Revisar» marca
          valores extremos que conviene comprobar antes de confiar en el puntaje.
        </div>
      </PanelSeccion>

      <PanelSeccion :titulo="`Calidad vs. valor (${B.con_puntaje} empresas con puntaje)`" nota="Arriba a la derecha: buen negocio y barato frente a su sector.">
        <PlotlyChart :spec="grafico" :alto="520" />
      </PanelSeccion>

      <PanelSeccion :titulo="`Top ${B.parametros.top_general} global`">
        <PanelTable :columnas="columnasScreening" :filas="B.top" :tarjetas="tarjetas" descargable="screening-top.csv" />
      </PanelSeccion>

      <PanelSeccion v-if="B.revisar.length" titulo="Por revisar" nota="Tendrían lugar en el Top, pero algún dato es extremo. Se comprueban antes de incluirlas.">
        <PanelTable :columnas="columnasScreening" :filas="B.revisar" :tarjetas="tarjetas" />
      </PanelSeccion>

      <PanelSeccion v-for="s in B.por_sector" :key="s.sector" :titulo="`${s.sector} · top ${s.filas.length} de ${s.total}`">
        <PanelTable :columnas="columnasScreening" :filas="s.filas" :tarjetas="tarjetas" />
      </PanelSeccion>

      <PanelSeccion v-if="B.sin_puntaje.length" :titulo="`Sin puntaje (${B.sin_puntaje.length})`" nota="Sin capitalización, valor o calidad calculables.">
        <ul>
          <li v-for="e in B.sin_puntaje" :key="e.simbolo"><b>{{ e.simbolo }}</b>: {{ e.motivo }}</li>
        </ul>
      </PanelSeccion>
    </div>
  </PageGate>
</template>

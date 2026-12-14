<!-- Riesgo y retorno de las acciones del S&P 500: dispersión, mercado de referencia, extremos de Sharpe, resumen por sector y correlaciones. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { computed } from 'vue';
import PageGate from '../components/PageGate.vue';
import PanelSeccion from '../components/PanelSeccion.vue';
import PanelTable from '../components/PanelTable.vue';
import PlotlyChart from '../components/PlotlyChart.vue';
import { usePage } from '../composables/usePage.js';
import { correlacionSectores, dispersionRiesgo, mercadoIndice } from '../lib/panel-graficos.js';
import { columnasMovimientos, columnasRiesgo, columnasSector } from '../lib/panel.js';

const { page, state } = usePage('panel-riesgo');
const B = computed(() => page.value?.Body ?? null);
const libre = computed(() => `${(B.value.parametros.tasa_libre_riesgo * 100).toFixed(2).replace('.', ',')}%`);
const umbral = computed(() => `${Math.round(B.value.parametros.umbral_alerta_diaria * 100)}%`);
const gDispersion = computed(() => dispersionRiesgo(B.value.puntos, B.value.sectores));
const gMercado = computed(() => mercadoIndice({ referencia: B.value.referencia, fechas: B.value.fechas, indice: B.value.indice, caida: B.value.caida }));
const gCorrelacion = computed(() => correlacionSectores(B.value.correlacion));
</script>

<template>
  <PageGate :page="page" :state="state">
    <div v-if="B" id="pn-riesgo">
      <p class="muted">S&amp;P 500 · {{ B.empresas }} acciones · datos al {{ B.fecha_datos }}</p>
      <PanelSeccion titulo="Método">
        <p>
          Retorno y volatilidad se calculan con el precio ajustado por dividendos y splits (retornos diarios, {{ B.parametros.dias_bolsa_anio }} sesiones por año). <b>CAGR</b>: retorno anualizado
          en la ventana disponible. <b>Sharpe</b> = (CAGR − tasa libre de riesgo) / volatilidad, con tasa libre de riesgo {{ libre }} ({{ B.referencia.fuente_tasa }}). <b>Beta</b> y <b>correlación</b>:
          frente a {{ B.referencia.nombre }}. Las acciones con menos de {{ B.parametros.min_sesiones }} sesiones no tienen métricas anuales. Las que no cubren casi toda la ventana (p. ej. una salida a bolsa reciente) tampoco muestran CAGR, Sharpe ni Calmar: su ventana sería distinta a la del resto.
        </p>
        <div class="best">
          <b>Sesgo de supervivencia.</b> El universo son las empresas que hoy están en el S&amp;P 500; las que salieron del índice en estos años no están, por lo que los retornos históricos
          resultan más altos de lo que habría obtenido un inversor en cada momento.
        </div>
      </PanelSeccion>

      <PanelSeccion titulo="Riesgo vs. retorno" nota="Cada punto es una acción; el color indica el sector.">
        <PlotlyChart :spec="gDispersion" :alto="520" />
      </PanelSeccion>

      <PanelSeccion titulo="Mercado de referencia y caídas">
        <PlotlyChart :spec="gMercado" :alto="460" />
      </PanelSeccion>

      <PanelSeccion :titulo="`Mayor Sharpe (top ${B.parametros.cantidad_extremos})`">
        <PanelTable :columnas="columnasRiesgo" :filas="B.mejores" descargable="riesgo-mayor-sharpe.csv" />
      </PanelSeccion>

      <PanelSeccion :titulo="`Menor Sharpe (últimas ${B.parametros.cantidad_extremos})`">
        <PanelTable :columnas="columnasRiesgo" :filas="B.peores" descargable="riesgo-menor-sharpe.csv" />
      </PanelSeccion>

      <PanelSeccion titulo="Resumen por sector">
        <PanelTable :columnas="columnasSector" :filas="B.por_sector" descargable="riesgo-por-sector.csv" />
      </PanelSeccion>

      <PanelSeccion titulo="Correlación entre sectores" nota="Correlación de los retornos diarios de la cartera equiponderada de cada sector.">
        <PlotlyChart :spec="gCorrelacion" :alto="520" />
      </PanelSeccion>

      <PanelSeccion
        v-if="B.n_movimientos > 0"
        :titulo="`Movimientos diarios extremos (${B.n_movimientos} acciones)`"
        :nota="`Días con un movimiento mayor a ${umbral}. Pueden ser reales (resultados, adquisiciones) o errores de datos; conviene revisarlos.`"
      >
        <PanelTable :columnas="columnasMovimientos" :filas="B.movimientos" :ordenable="false" />
      </PanelSeccion>
    </div>
  </PageGate>
</template>

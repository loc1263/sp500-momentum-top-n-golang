<!-- Carteras de gestores conocidos según sus formularios 13F: resumen, consenso y movimientos del trimestre. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { computed } from 'vue';
import PageGate from '../components/PageGate.vue';
import PanelSeccion from '../components/PanelSeccion.vue';
import PanelTable from '../components/PanelTable.vue';
import { usePage } from '../composables/usePage.js';
import { columnasGestores, columnasMovimientos13f, columnasRepetidas } from '../lib/panel.js';

const { page, state } = usePage('panel-carteras');
const B = computed(() => page.value?.Body ?? null);
const atrasados = computed(() => B.value.gestores.filter((g) => !g.vigente));
</script>

<template>
  <PageGate :page="page" :state="state">
    <div v-if="B" id="pn-carteras">
      <p class="muted">Formularios 13F · último trimestre reportado {{ B.ultimo_periodo }}</p>
      <PanelSeccion titulo="Qué es y cómo leerlo">
        <p>
          Los gestores institucionales con más de US$100 millones en acciones de EE. UU. informan a la SEC sus posiciones cada trimestre (formulario 13F), hasta 45 días después del cierre.
          Aquí se muestran los de {{ B.gestores.length }} gestores conocidos, con los últimos 8 trimestres.
        </p>
        <div class="best">
          <b>Limitaciones.</b> Es una foto trimestral con hasta 45 días de retraso: no se ve qué se compró o vendió dentro del trimestre ni a qué precio. Incluye solo acciones de EE. UU. (y algunas
          ETF y opciones): no hay posiciones cortas, efectivo, bonos ni empresas no cotizadas, por lo que no es la cartera completa (Berkshire, por ejemplo, tiene mucho más en efectivo y en
          negocios propios). El enlace con las empresas del S&amp;P 500 se hace por nombre y puede fallar en algunos casos. No es una recomendación de inversión.
        </div>
      </PanelSeccion>

      <PanelSeccion titulo="Gestores" nota="Pulsa un nombre para ver su cartera. «En S&P 500» es el porcentaje del valor reportado que corresponde a empresas del índice.">
        <PanelTable :columnas="columnasGestores" :filas="B.gestores" descargable="carteras-gestores.csv" />
        <p v-if="atrasados.length" class="muted pn-nota-sec">
          Con 13F atrasado (no cuentan en el consenso): {{ atrasados.map((g) => `${g.persona} (${g.ultimo_periodo})`).join(', ') }}. Puede que hayan dejado de presentarlo o que lo presenten con
          otra entidad.
        </p>
      </PanelSeccion>

      <PanelSeccion titulo="Las más repetidas" :nota="`Empresas que tienen al menos dos de los ${B.vigentes} gestores con 13F vigente, ordenadas por cantidad de gestores y valor.`">
        <PanelTable :columnas="columnasRepetidas" :filas="B.repetidas" descargable="carteras-repetidas.csv" />
      </PanelSeccion>

      <PanelSeccion titulo="Compras del último trimestre" nota="Posiciones nuevas o aumentadas por la mayor cantidad de gestores (ajustadas por splits cuando la empresa es del S&P 500).">
        <PanelTable :columnas="columnasMovimientos13f" :filas="B.compras" />
      </PanelSeccion>

      <PanelSeccion titulo="Ventas del último trimestre" nota="Posiciones reducidas o vendidas por completo por la mayor cantidad de gestores.">
        <PanelTable :columnas="columnasMovimientos13f" :filas="B.ventas" />
      </PanelSeccion>
    </div>
  </PageGate>
</template>

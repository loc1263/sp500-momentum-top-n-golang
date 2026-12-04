<!-- Cartera de un gestor según sus 13F: posiciones, cambios del trimestre y evolución. -->
<!-- El gestor sale del hash (panel-cartera.html#warren-buffett) y sus datos de panel/carteras/<gestor>.json. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { computed, watch } from 'vue';
import Migas from '../components/Migas.vue';
import PageGate from '../components/PageGate.vue';
import PanelCards from '../components/PanelCards.vue';
import PanelSeccion from '../components/PanelSeccion.vue';
import PanelTable from '../components/PanelTable.vue';
import PlotlyChart from '../components/PlotlyChart.vue';
import { usePage } from '../composables/usePage.js';
import { usePanelDetalle } from '../composables/usePanelDetalle.js';
import { fijarMeta } from '../lib/meta.js';
import { evolucionPesos, historialCartera, topPosiciones } from '../lib/panel-graficos.js';
import { columnasPosiciones, pct, usd } from '../lib/panel.js';

const MAX_FILAS = 60;

const { page, state } = usePage('panel-cartera');
const { datos: c, cargado } = usePanelDetalle({ rutaDe: (k) => `panel/carteras/${k}.json`, mayusculas: false });

const actual = computed(() => c.value.periodos[c.value.periodos.length - 1]);
const previo = computed(() => (c.value.periodos.length > 1 ? c.value.periodos[c.value.periodos.length - 2] : null));
const movimientos = computed(() => [
  ...actual.value.posiciones.filter((p) => ['nueva', 'aumentada', 'reducida'].includes(p.estado)),
  ...actual.value.vendidas.map((v) => ({ ticker: v.ticker, emisor: v.emisor, clases: '', valor: v.valor_anterior, acciones: null, peso: null, estado: null, variacion: null })),
]);
const pctSP500 = computed(() => (actual.value.valor_total ? (actual.value.valor_sp500 ?? 0) / actual.value.valor_total : null));
const nuevas = computed(() => (previo.value ? actual.value.posiciones.filter((p) => p.estado === 'nueva').length : null));

watch(c, (x) => x && fijarMeta({ titulo: `${x.resumen.persona} · ${x.resumen.nombre}`, descripcion: `Cartera de ${x.resumen.persona} (${x.resumen.nombre}) según sus formularios 13F: posiciones, cambios y evolución.` }), { flush: 'post' });
</script>

<template>
  <PageGate :page="page" :state="state">
    <div id="pn-cartera">
      <div class="head">
        <Migas :items="[{ texto: 'Panel SP500', to: '/panel.html' }, { texto: 'Carteras 13F', to: '/panel-carteras.html' }, { texto: c?.resumen.persona ?? 'Gestor' }]" />
        <p v-if="!c" class="muted">{{ cargado ? 'No hay datos de ese gestor en el panel.' : 'Cargando…' }}</p>
      </div>

      <div v-if="c">
        <div class="head">
          <h3><strong>{{ c.resumen.persona }}</strong> <span class="name">{{ c.resumen.nombre }}</span></h3>
          <p class="muted facts">13F al {{ actual.periodo }} (presentado el {{ actual.presentado }}) · CIK {{ c.resumen.cik }}</p>
        </div>
        <div v-if="!c.vigente" class="best">
          <b>13F atrasado.</b> Su último formulario es del {{ actual.periodo }}; el resto de los gestores llega a {{ c.ultimo_periodo_global }}. Puede que haya dejado de presentarlo o que lo presente
          con otra entidad, así que esta cartera puede estar desactualizada.
        </div>

        <PanelSeccion titulo="Resumen">
          <PanelCards
            :items="[
              { etiqueta: 'Valor reportado', valor: usd(actual.valor_total), nota: 'solo lo que informa el 13F' },
              { etiqueta: 'Posiciones', valor: String(actual.n_posiciones), nota: actual.n_opciones ? `y ${actual.n_opciones} opciones (no incluidas)` : 'acciones y similares' },
              { etiqueta: 'Mayores 10', valor: pct(c.resumen.concentracion_top10, 0), nota: 'del valor reportado' },
              { etiqueta: 'En el S&P 500', valor: pct(pctSP500, 0), nota: 'empresas del índice' },
              { etiqueta: 'Nuevas', valor: nuevas === null ? '–' : String(nuevas), nota: 'frente al trimestre anterior' },
              { etiqueta: 'Vendidas', valor: previo ? String(actual.vendidas.length) : '–', nota: 'salieron de la cartera' },
            ]"
          />
        </PanelSeccion>

        <PanelSeccion titulo="Mayores posiciones" nota="Peso sobre el valor reportado. Color: azul nueva, verde aumentada, rojo reducida, celeste sin cambio.">
          <PlotlyChart :spec="topPosiciones(actual)" :alto="Math.max(260, 60 + 26 * Math.min(15, actual.posiciones.length))" />
        </PanelSeccion>

        <PanelSeccion
          :titulo="`Posiciones al ${actual.periodo}`"
          :nota="`${actual.posiciones.length > MAX_FILAS ? `Se muestran las ${MAX_FILAS} mayores de ${actual.posiciones.length}. ` : ''}Los clics en una empresa del S&P 500 abren su ficha. «Cambio» compara las acciones con el trimestre anterior (con splits ajustados cuando se conocen).`"
        >
          <PanelTable :columnas="columnasPosiciones" :filas="actual.posiciones.slice(0, MAX_FILAS)" :descargable="`cartera-${c.slug}.csv`" />
        </PanelSeccion>

        <PanelSeccion v-if="previo && movimientos.length" :titulo="`Movimientos frente al ${previo.periodo}`" nota="Posiciones nuevas, aumentadas o reducidas, y las que salieron de la cartera (con su valor anterior).">
          <PanelTable :columnas="columnasPosiciones" :filas="movimientos.slice(0, 80)" />
        </PanelSeccion>

        <template v-if="c.periodos.length > 1">
          <PanelSeccion titulo="Evolución de las mayores posiciones" nota="Peso de las 8 mayores posiciones actuales en cada trimestre.">
            <PlotlyChart :spec="evolucionPesos(c)" :alto="380" />
          </PanelSeccion>
          <PanelSeccion titulo="Valor reportado y número de posiciones"><PlotlyChart :spec="historialCartera(c)" :alto="340" /></PanelSeccion>
        </template>
      </div>
    </div>
  </PageGate>
</template>

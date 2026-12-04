<!-- Ficha de una empresa del S&P 500: valoración, calidad, precio, riesgo, fundamentales, gestores que la tienen y comparables. -->
<!-- El símbolo sale del hash (panel-ficha.html#AAPL) y la ficha, con las medianas del sector y los comparables ya calculados, de panel/fichas/<SIMBOLO>.json. -->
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
import { flujo, margenes, perfilSector, precioCaida, resultadosTrimestre, solidez } from '../lib/panel-graficos.js';
import { AVISOS_ACCIONES, columnasComparables, columnasGestoresEnEmpresa, mult, num, pct, puntos, usd } from '../lib/panel.js';

const { page, state } = usePage('panel-ficha');
const base = import.meta.env.BASE_URL;
const { datos: f, adicionales, cargado } = usePanelDetalle({ rutaDe: (k) => `panel/fichas/${k}.json`, mayusculas: true, extra: ['panel/fechas.json'] });
const fechas = computed(() => adicionales.value[0] ?? []);
const e = computed(() => f.value?.empresa);

// «sector: <mediana>» debajo de cada valor.
const tarjeta = (etiqueta, campo, formato) => ({ etiqueta, valor: formato(e.value[campo]), nota: `sector: ${formato(f.value.mediana_sector[campo] ?? null)}` });
const aviso = computed(() => (e.value?.acciones ? AVISOS_ACCIONES[e.value.acciones] : ''));
const rango = computed(() => (e.value.rank_sector !== null ? `#${e.value.rank_sector} de ${e.value.empresas_sector} en su sector` : 'sin puntaje'));
const libre = computed(() => `${((f.value.tasa_libre_riesgo ?? 0) * 100).toFixed(2).replace('.', ',')}%`);

watch([f, e], () => e.value && fijarMeta({ titulo: `${e.value.simbolo} · ${e.value.nombre}`, descripcion: `Ficha de ${e.value.nombre} (${e.value.simbolo}), ${e.value.sector}: valoración, calidad, precio, riesgo y fundamentales.` }), { flush: 'post' });
</script>

<template>
  <PageGate :page="page" :state="state">
    <div id="pn-ficha">
      <div class="head">
        <Migas :items="[{ texto: 'Panel SP500', to: '/panel.html' }, { texto: 'Empresas', to: '/panel-empresas.html' }, { texto: e?.simbolo ?? 'Ficha' }]" />
        <p v-if="!f" class="muted">{{ cargado ? 'No hay datos de esa empresa en el panel.' : 'Cargando…' }}</p>
      </div>

      <div v-if="f && e">
        <div class="head">
          <h3><strong>{{ e.simbolo }}</strong> <span class="name">{{ e.nombre }}</span></h3>
          <p class="muted facts">{{ e.sector }} · {{ e.subindustria }} · datos al {{ f.fecha_datos }}</p>
        </div>
        <div v-if="aviso" class="best"><b>Datos a tener en cuenta.</b> {{ aviso }}</div>
        <div v-if="e.alertas.length" class="best"><b>Revisar.</b> {{ e.alertas.join(' · ') }}.</div>

        <PanelSeccion titulo="Resumen">
          <PanelCards
            :items="[
              { etiqueta: 'Precio', valor: num(e.precio), nota: e.fecha_precio ? `al ${e.fecha_precio}` : '' },
              { etiqueta: 'Capitalización', valor: usd(e.capitalizacion), nota: `acciones: ${(e.acciones ?? '–').replace('_', ' ')}` },
              { etiqueta: 'Puntaje', valor: puntos(e.puntaje), nota: rango },
              { etiqueta: 'Calidad', valor: puntos(e.calidad), nota: '0–100 frente al sector' },
              { etiqueta: 'Valor', valor: puntos(e.valor), nota: '0–100 frente al sector' },
              { etiqueta: 'Último período', valor: e.ultimo_periodo ?? '–', nota: 'fundamentales' },
            ]"
          />
        </PanelSeccion>

        <PanelSeccion titulo="Valoración" nota="Debajo de cada valor, la mediana del sector. El rendimiento al accionista suma dividendos y recompras.">
          <PanelCards
            :items="[
              tarjeta('P/E', 'pe', mult), tarjeta('EV/EBITDA', 'ev_ebitda', mult), tarjeta('P/S', 'ps', mult), tarjeta('P/B', 'pb', mult),
              tarjeta('FCF yield', 'fcf_yield', pct), tarjeta('Rend. al accionista', 'rend_accionista', pct),
            ]"
          />
        </PanelSeccion>

        <PanelSeccion titulo="Calidad del negocio">
          <PanelCards
            :items="[
              tarjeta('ROE', 'roe', pct), tarjeta('ROA', 'roa', pct), tarjeta('Margen operativo', 'margen_operativo', pct), tarjeta('Margen FCF', 'margen_fcf', pct),
              tarjeta('Deuda neta / EBITDA', 'deuda_neta_ebitda', mult), tarjeta('Cobertura de intereses', 'cobertura_intereses', mult),
              tarjeta('Crec. ingresos (12 m)', 'crec_ingresos', pct), tarjeta('Crec. utilidad op. (12 m)', 'crec_utilidad_op', pct),
            ]"
          />
        </PanelSeccion>

        <PanelSeccion v-if="f.perfil.length" titulo="Perfil frente al sector">
          <PlotlyChart :spec="perfilSector(f.perfil)" :alto="120 + 26 * f.perfil.length" />
        </PanelSeccion>

        <PanelSeccion titulo="Precio y caídas (5 años)">
          <PlotlyChart :spec="precioCaida(f, fechas, 200)" :alto="520" />
        </PanelSeccion>

        <PanelSeccion
          titulo="Riesgo y retorno"
          :nota="`Precio ajustado por dividendos y splits; tasa libre de riesgo ${libre}. Sin sesiones suficientes (menos de un año) las métricas anuales no se calculan.`"
        >
          <PanelCards
            :items="[
              tarjeta('Retorno 1 año', 'retorno_1a', pct), tarjeta('Retorno 3 años', 'retorno_3a', pct), tarjeta('CAGR', 'cagr', pct),
              tarjeta('Volatilidad anual', 'vol', pct), tarjeta('Sharpe', 'sharpe', num), tarjeta('Caída máxima', 'max_dd', pct), tarjeta('Beta', 'beta', num),
              { etiqueta: 'Corr. con el mercado', valor: num(e.corr_mercado), nota: f.referencia.nombre },
            ]"
          />
        </PanelSeccion>

        <template v-if="f.trimestres.length">
          <PanelSeccion titulo="Ingresos y utilidad por trimestre"><PlotlyChart :spec="resultadosTrimestre(f.trimestres)" :alto="380" /></PanelSeccion>
          <PanelSeccion titulo="Márgenes (últimos 12 meses)"><PlotlyChart :spec="margenes(f.trimestres)" :alto="380" /></PanelSeccion>
          <PanelSeccion titulo="Utilidad, EBITDA y flujo de caja libre (últimos 12 meses)"><PlotlyChart :spec="flujo(f.trimestres)" :alto="380" /></PanelSeccion>
          <PanelSeccion titulo="Solidez financiera" nota="Deuda neta considera solo la deuda de largo plazo no corriente.">
            <PlotlyChart :spec="solidez(f.trimestres)" :alto="380" />
          </PanelSeccion>
        </template>

        <PanelSeccion
          v-if="f.gestores.length"
          :titulo="`Gestores que la tienen (13F · ${f.gestores.length})`"
          nota="Gestores conocidos que la tenían en su último 13F vigente, con su peso en la cartera reportada y el cambio frente al trimestre anterior."
        >
          <PanelTable :columnas="columnasGestoresEnEmpresa" :filas="f.gestores" />
        </PanelSeccion>

        <PanelSeccion :titulo="`Comparables · ${e.subindustria}`" nota="Misma subindustria (o sector si hay pocas empresas), ordenadas por capitalización.">
          <PanelTable :columnas="columnasComparables" :filas="f.comparables" />
        </PanelSeccion>
      </div>
    </div>
  </PageGate>
</template>

<!-- Lab · backtest: se pinta con la página del universo y período elegidos en lab/backtest/<clave>.json (hash de la ruta). -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import LabBar from '../components/LabBar.vue';
import LabChart from '../components/LabChart.vue';
import LabRange from '../components/LabRange.vue';
import LabRows from '../components/LabRows.vue';
import PageGate from '../components/PageGate.vue';
import { useLab } from '../composables/useLab.js';
import { usePage } from '../composables/usePage.js';

const { page, state } = usePage('lab-backtest');
const { p, term, loaded, go } = useLab('backtest');
</script>

<template>
  <PageGate :page="page" :state="state">
    <div>
      <p v-if="!p" class="muted">{{ loaded ? 'No hay datos del Lab. Ejecute topwx backtest (en backend/).' : 'Cargando…' }}</p>
      <div v-else>
        <LabBar :bar="p.Bar" @go="go" />
        <div class="toolbar">
          <label>Plazo
            <select :value="term" @change="term = Number($event.target.value)"><option v-for="t in p.Terms" :key="t.Months" :value="t.Months">{{ t.Months + ' meses' }}</option></select>
          </label>
        </div>
        <section v-for="t in p.Terms" v-show="t.Months === term" :key="t.Months">
          <p class="sub">{{ t.Sub }}</p>
          <p class="range overview">
            <strong>Capital inicial</strong> US$ <span>{{ t.Cap0 }}</span> ·
            <strong>Capital final</strong> US$ <span>{{ t.Cap1 }}</span> <span class="muted">(empezando en <span>{{ t.First }}</span>)</span> ·
            <strong>Ganancia total</strong> <span :class="t.TotalClass">{{ t.Total }}</span> ·
            <strong>Rendimiento anual</strong> <span :class="t.CAGRClass">{{ t.CAGR }}</span> <span class="muted">(CAGR, mismo arranque)</span> ·
            <strong>Resultado típico</strong> <span :class="t.MedianClass">{{ t.Median + ' anual' }}</span> <span class="muted">(el del medio entre <span>{{ t.Calendars }}</span> fechas de arranque posibles)</span> ·
            <strong>Según el mes de arranque</strong> <span>{{ t.Min + ' a ' + t.Max }}</span> <span class="muted">anual, del peor al mejor</span>
          </p>

          <h2>Curva de capital</h2>
          <LabRange :r="t.Range1" />
          <p class="sub">En gris, los demás calendarios de arranque posibles del mismo plazo.</p>
          <LabChart :chart="t.Chart" />

          <h2>Historial de selecciones (calendario base)</h2>
          <LabRange :r="t.Range2" />
          <p class="sub">Capital = valor al entrar a los tickers de la fila. Gan/Pérd = acumulado vs. capital inicial.</p>
          <div class="wrap">
            <table>
              <thead>
                <tr><th>Fecha</th><th v-for="h in t.HistHeads" :key="h">{{ '#' + h }}</th><th class="r">Capital (US$)</th><th class="r">Ganancia acumulada</th></tr>
              </thead>
              <tbody><LabRows :rows="t.History" /></tbody>
            </table>
          </div>

          <h2>Calendarios de arranque posibles (<span>{{ t.CalCount }}</span>)</h2>
          <LabRange :r="t.Range3" />
          <p class="sub">{{ 'El mismo plazo de ' + t.Months + ' meses empezando en cada uno de los ' + t.Months + ' meses posibles.' }}</p>
          <div class="wrap">
            <table>
              <thead>
                <tr><th>Desde</th><th>Hasta</th><th>Primer rebalanceo</th><th class="r">Rebalanceos</th><th class="r">Capital final (US$)</th><th class="r">Ganancia total</th><th class="r">Rendimiento anual</th></tr>
              </thead>
              <tbody><LabRows :rows="t.CalRows" /></tbody>
            </table>
          </div>
        </section>
      </div>
    </div>
  </PageGate>
</template>

<!-- Lab · compare: se pinta con la página del universo y período elegidos en lab/compare/<clave>.json (hash de la ruta). -->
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

const { page, state } = usePage('lab-compare');
const { p, cterm, loaded, go } = useLab('compare');
</script>

<template>
  <PageGate :page="page" :state="state">
    <div>
      <p v-if="!p" class="muted">{{ loaded ? 'No hay datos del Lab. Ejecute topwx backtest (en backend/).' : 'Cargando…' }}</p>
      <div v-else>
        <LabBar :bar="p.Bar" @go="go" />
        <p v-if="p.Empty" class="muted">Sin resultados del modelo skip-month para este universo y período. Ejecute topwx backtest --sweep (en backend/).</p>
        <div v-else>
          <div class="best">
            <p class="line"><strong>{{ p.Headline }}</strong> Diferencia media del resultado típico (N-1 menos N-0): <strong :class="p.AvgClass">{{ p.AvgDiff + ' anual' }}</strong>.</p>
            <p class="line muted">N-0 ordena por lo que subió cada acción en los últimos N meses; N-1 ignora el último mes para no premiar rebotes de corto plazo. Mismos datos, arranques y universo.</p>
          </div>

          <h2>Plazo por plazo</h2>
          <LabRange :r="p.Range1" />
          <div class="wrap">
            <table>
              <thead>
                <tr class="groups">
                  <th></th><th colspan="2" class="typical">Resultado típico (anual)</th><th></th><th colspan="2">Peor / mejor arranque</th><th colspan="2">Capital final típico</th><th></th>
                </tr>
                <tr>
                  <th>Plazo</th><th class="r typical">N-0</th><th class="r typical">N-1</th><th class="r">Diferencia</th>
                  <th class="r">N-0</th><th class="r">N-1</th><th class="r">N-0</th><th class="r">N-1</th><th>Gana</th>
                </tr>
              </thead>
              <tbody><LabRows :rows="p.Rows" /></tbody>
            </table>
          </div>
          <p class="sub note">{{ '«Típico» = mediana de los arranques posibles, con US$ ' + p.Capital + ' iniciales. Una diferencia pequeña en «Gana» no prueba que un modelo sea mejor.' }}</p>

          <div v-if="p.HasHalves">
            <h2>¿Se sostiene en el tiempo?</h2>
            <LabRange :r="p.Range1" />
            <p class="sub">El período se parte en dos mitades (corte cerca del <span>{{ p.Split }}</span>). Si un modelo gana en las dos, su ventaja no depende de un solo tramo del mercado. <strong>{{ p.HalvesText }}</strong></p>
            <div class="wrap">
              <table>
                <thead>
                  <tr class="groups"><th></th><th colspan="3">Primera mitad (anual)</th><th colspan="3">Segunda mitad (anual)</th><th></th></tr>
                  <tr><th>Plazo</th><th class="r">N-0</th><th class="r">N-1</th><th>Gana</th><th class="r">N-0</th><th class="r">N-1</th><th>Gana</th><th>Se sostiene</th></tr>
                </thead>
                <tbody><LabRows :rows="p.HalfRows" /></tbody>
              </table>
            </div>
            <p class="sub note">Con períodos cortos cada mitad tiene pocos rebalanceos: mejor mirar 6 años o más.</p>
          </div>

          <h2>Evolución del capital</h2>
          <div class="toolbar">
            <label>Plazo
              <select :value="cterm" @change="cterm = Number($event.target.value)"><option v-for="c in p.Charts" :key="c.Months" :value="c.Months">{{ c.Months + ' meses' }}</option></select>
            </label>
          </div>
          <p class="sub">Arranque base de cada modelo (un solo caso por modelo), no el promedio.</p>
          <LabChart v-for="c in p.Charts" v-show="c.Months === cterm" :key="c.Months" :chart="c.Chart" />
        </div>
      </div>
    </div>
  </PageGate>
</template>

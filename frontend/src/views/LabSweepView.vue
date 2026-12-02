<!-- Lab · sweep: se pinta con la página del universo y período elegidos en lab/sweep/<clave>.json (hash de la ruta). -->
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

const { page, state } = usePage('lab-sweep');
const { p, loaded, go } = useLab('sweep');
</script>

<template>
  <PageGate :page="page" :state="state">
    <div>
      <p v-if="!p" class="muted">{{ loaded ? 'No hay datos del Lab. Ejecute topwx backtest (en backend/).' : 'Cargando…' }}</p>
      <div v-else>
        <LabBar :bar="p.Bar" @go="go" />
        <div v-if="p.HasBest">
          <div class="best">
            <p class="line">
              <strong>{{ 'Plazo más consistente: ' + p.Steady.Months + ' meses.' }}</strong>{{ ' ' }}
              Su resultado típico es <strong :class="p.Steady.MedianClass">{{ p.Steady.Median + ' anual' }}</strong>{{ ' ' }}
              (mediana de <span>{{ p.Steady.Calendars }}</span> arranques posibles). US$ <span>{{ p.Capital }}</span> terminaron entre US$ <span>{{ p.Steady.CapMin }}</span> y US$ <span>{{ p.Steady.CapMax }}</span>.
            </p>
            <p v-if="p.SameWinner" class="line muted">{{ 'También es el que más dinero dejó con el arranque base (US$ ' + p.TopBase.BaseCapital + ').' }}</p>
            <p v-else class="line">
              <strong>{{ 'Mayor resultado con un solo arranque: ' + p.TopBase.Months + ' meses' }}</strong>
              (US$ <span>{{ p.TopBase.BaseCapital }}</span> con el arranque base), pero con otros arranques terminó entre US$ <span>{{ p.TopBase.CapMin }}</span> y US$ <span>{{ p.TopBase.CapMax }}</span>: es su mejor caso, no lo esperable.
            </p>
          </div>

          <h2>Comparación de plazos</h2>
          <LabRange :r="p.Range1" />
          <p class="sub">De más a menos consistente. Típico, peor y mejor usan todos los arranques posibles; «un solo arranque» es el primer mes.</p>
          <div class="wrap">
            <table>
              <thead>
                <tr class="groups">
                  <th></th><th colspan="2" class="typical">Resultado típico</th><th colspan="2">Peor arranque</th><th colspan="2">Mejor arranque</th><th colspan="2">Un solo arranque (base)</th>
                </tr>
                <tr>
                  <th>Plazo</th><th class="r typical">Anual</th><th class="r typical">Capital final</th><th class="r">Anual</th><th class="r">Capital final</th>
                  <th class="r">Anual</th><th class="r">Capital final</th><th class="r">Anual</th><th class="r">Capital final</th>
                </tr>
              </thead>
              <tbody><LabRows :rows="p.Rows" /></tbody>
            </table>
          </div>
          <p class="sub note">{{ p.Note }}</p>

          <h2>¿Cuánto depende del mes de arranque?</h2>
          <LabRange :r="p.Range1" />
          <p class="sub">Cada barra va del peor al mejor rendimiento anual; la marca es el resultado típico y el círculo, el arranque base. Barra corta = más estable.</p>
          <div class="ranges">
            <div v-for="b in p.Bars" :key="b.Months" class="rrow">
              <span class="lbl">{{ b.Months + ' meses' }}</span>
              <div class="track2">
                <div class="bar" :style="b.Style"></div>
                <div class="median" :style="b.MedianLeft" :title="b.MedianTitle"></div>
                <div class="basedot" :style="b.Dot" :title="b.DotTitle"></div>
              </div>
              <span class="val">{{ b.Label }}</span>
            </div>
            <div class="axis"><span>{{ p.AxisLo }}</span><span>rendimiento anual</span><span>{{ p.AxisHi }}</span></div>
          </div>

          <h2>Evolución del capital por plazo</h2>
          <LabRange :r="p.Range1" />
          <p class="sub">Cada línea es el arranque base de un plazo (un solo caso por plazo), no el promedio.</p>
          <LabChart :chart="p.Chart" />
        </div>
        <p v-else class="muted">Sin resultados de plazos para este universo y período.</p>
      </div>
    </div>
  </PageGate>
</template>

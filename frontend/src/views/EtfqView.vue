<!-- ETFs por gestora: resumen, filtros (gestora, categoría, solo con score) y tabla ordenable y paginada. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import DataTable from '../components/DataTable.vue';
import PageGate from '../components/PageGate.vue';
import { usePage } from '../composables/usePage.js';

const { page, state } = usePage('etfq');
const inicial = { filters: { issuer: '', category: '' }, bools: { scored: true } };
</script>

<template>
  <PageGate :page="page" :state="state">
    <p class="range overview">
      <strong>Datos al cierre del</strong> {{ page.Body.Overview.AsOf }} ·
      <strong>ETFs listados</strong> {{ page.Body.Overview.Listed }} <span class="muted">(de {{ page.Body.Overview.IssuerCount }} gestoras)</span> ·
      <strong>Con score final</strong> {{ page.Body.Overview.Scored }} <span class="muted">({{ page.Body.Overview.Excluded }} fuera por TER o AUM)</span> ·
      <strong>Filtro de elegibilidad</strong> {{ page.Body.Overview.Eligibility }}
      <template v-if="page.Body.Overview.RiskFree"> · <strong>Referencia sin riesgo</strong> {{ page.Body.Overview.RiskFree }} <span class="muted">(su retorno se resta al de cada ETF)</span></template>
    </p>

    <h2>ETFs por gestora</h2>
    <p class="sub wide">{{ page.Body.Intro }}</p>

    <div class="wrap summary">
      <table>
        <thead><tr><th>Gestora</th><th class="r">ETFs listados</th><th class="r">Con momentum</th><th class="r">Con score final</th></tr></thead>
        <tbody>
          <tr v-for="(i, k) in page.Body.Issuers" :key="k"><td><strong>{{ i.name }}</strong></td><td class="r">{{ i.funds }}</td><td class="r">{{ i.ranked }}</td><td class="r">{{ i.scored }}</td></tr>
        </tbody>
      </table>
    </div>

    <DataTable url-key="t" src="tablas/etfq.json" :cols="page.Body.Cols" :initial="inicial" empty-text="Ningún ETF cumple el filtro." :colspan="page.Body.ColSpan">
      <template #controls="{ state: s, count }">
        <div class="tfilters">
          <label>Gestora
            <select v-model="s.filters.issuer" data-filter="issuer"><option value="">Todas</option><option v-for="n in page.Body.IssuerNames" :key="n">{{ n }}</option></select>
          </label>
          <label>Categoría
            <select v-model="s.filters.category" data-filter="category"><option value="">Todas</option><option v-for="n in page.Body.Categories" :key="n">{{ n }}</option></select>
          </label>
          <label class="check"><input v-model="s.bools.scored" type="checkbox" data-filter-bool="scored"> Solo con score final</label>
          <span class="muted" data-count>{{ count }}</span>
        </div>
      </template>
    </DataTable>
    <p class="muted note">{{ page.Body.NotRanked }} ETFs más quedaron fuera por no tener historia suficiente para el plazo más largo, tener huecos de precios o ser de tipo efectivo. TER y AUM son los que informa Yahoo Finance hoy.</p>
  </PageGate>
</template>

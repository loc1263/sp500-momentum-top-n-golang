<!-- Evaluador de empresas: listado con filtros (mercado, sector, veredicto, texto), orden y un punto de color por categoría. -->
<!-- Cada fila lleva a su página (empresa.html#<TICKER>). -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed } from 'vue';
import DataTable from '../components/DataTable.vue';
import EvaluadorCompleto from '../components/EvaluadorCompleto.vue';
import Hint from '../components/Hint.vue';
import PageGate from '../components/PageGate.vue';
import { usePage } from '../composables/usePage.js';

const { page, state } = usePage('evaluador');
const inicial = computed(() => {
  const o = page.value?.Body?.UniverseOp ?? [];
  return { filters: { universe: (o.find((x) => x.Selected) ?? o[0])?.Value ?? '', sector: '', verdict: '' }, bools: { solid: false, cheap: false } };
});
const xlsx = `${import.meta.env.BASE_URL}evaluador.xlsx`;
</script>

<template>
  <PageGate :page="page" :state="state">
    <p class="range overview">
      <strong>Empresas evaluadas</strong> {{ page.Body.Total }} <span class="muted">({{ page.Body.Universes }})</span> ·
      <strong>Datos generados</strong> {{ page.Body.Date }} <span class="muted">(Yahoo Finance, últimos estados publicados)</span> ·
      <strong>Qué evalúa</strong> {{ page.Body.Categories }} categorías <span class="muted">(rentabilidad, crecimiento, caja, deuda, valoración, tendencia y competidores)</span>
    </p>

    <DataTable url-key="t" src="tablas/evaluador.json" :cols="page.Body.Cols" :initial="inicial" empty-text="Ninguna empresa coincide con los filtros." :colspan="page.Body.ColSpan">
      <template #controls="{ state: s }">
        <div class="controls">
          <label>Mercado
            <select v-model="s.filters.universe" data-filter="universe"><option v-for="o in page.Body.UniverseOp" :key="o.Value" :value="o.Value">{{ o.Label }}</option></select>
          </label>
          <label>Sector
            <select v-model="s.filters.sector" data-filter="sector"><option value="">Todos</option><option v-for="x in page.Body.Sectors" :key="x">{{ x }}</option></select>
          </label>
          <label>Veredicto
            <select v-model="s.filters.verdict" data-filter="verdict"><option value="">Todos</option><option v-for="v in page.Body.Verdicts" :key="v.Value" :value="v.Value">{{ v.Label }}</option></select>
          </label>
          <label class="check"><input v-model="s.bools.solid" type="checkbox" data-filter-bool="solid"> Sólida</label>
          <label class="check"><input v-model="s.bools.cheap" type="checkbox" data-filter-bool="cheap"> Barata</label>
          <label class="grow">Buscar
            <input v-model="s.search" type="search" data-search placeholder="Ticker o nombre">
          </label>
          <a class="btn" :href="xlsx" :download="`Evaluador-Analisis-Fundamental-${page.Body.Date.replaceAll('-', '')}.xlsx`" title="Todas las empresas y todas sus métricas en Excel, con color por nivel y sin aplicar los filtros">Exportar Excel</a>
        </div>
        <p class="muted">Haga clic en una empresa para ver su análisis. El veredicto resume las categorías: «Bien» si el promedio es alto y ninguna es una alerta, «Alerta» si es bajo.
          La columna «Sólida y barata» es aparte: marca las empresas con Rentabilidad y Caja en «Bien» y poca deuda frente a lo que generan (sólida) y con P/E, EV/EBITDA y EV/FCF sin ninguno caro (barata). Es un filtro para revisar, no una recomendación; los bancos no califican como sólidos porque no tienen sección de deuda.</p>
      </template>
      <template #head-extra>
        <th v-for="c in page.Body.CatCols" :key="c.Title" class="cat" :title="c.Title">{{ c.Title }}<Hint :text="c.Why" /></th>
      </template>
    </DataTable>
    <p class="muted legend">
      Puntos de las categorías:
      <span class="dotv good"></span> bien · <span class="dotv warn"></span> atención · <span class="dotv bad"></span> alerta ·
      <span class="dotv na"></span> sin datos. En Valoración, «bien» es barata y «alerta» cara.
    </p>
    <EvaluadorCompleto />
  </PageGate>
</template>

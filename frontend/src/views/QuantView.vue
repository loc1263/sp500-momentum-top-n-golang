<!-- Modelo por score: cómo se calcula, carteras de Markowitz y ranking del S&P 500 con tres vistas de columnas. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed } from 'vue';
import DataTable from '../components/DataTable.vue';
import Hint from '../components/Hint.vue';
import PageGate from '../components/PageGate.vue';
import { usePage } from '../composables/usePage.js';

const { page, state } = usePage('quant');
const inicial = computed(() => {
  const v = page.value?.Body?.Views ?? [];
  return { filters: { sector: '' }, view: (v.find((x) => x.Selected) ?? v[0])?.Value ?? null };
});
</script>

<template>
  <PageGate :page="page" :state="state">
    <p class="range overview">
      <strong>Datos al cierre del</strong> {{ page.Body.AsOf }} ·
      <strong>Acciones rankeadas</strong> {{ page.Body.Ranked }} de {{ page.Body.Universe }} <span class="muted">(las del S&amp;P 500 con los tres scores)</span> ·
      <strong>Score final</strong> 0 a 100 <span class="muted">(promedio de los scores de momentum, de salud financiera y técnico)</span>
    </p>

    <h2>Cómo se calcula</h2>
    <div class="cards how">
      <div class="item"><strong>Momentum</strong><p>Cuánto subió cada acción en 12 y 6 meses, sin contar el último. 100 = la mejor.</p></div>
      <div class="item"><strong>Salud financiera</strong>
        <p>Calidad de los últimos balances publicados, en 4 grupos de indicadores.</p>
        <details>
          <summary>Ver grupos</summary>
          <ul>
            <li><b>Rentabilidad:</b> ROE, ROA y márgenes.</li>
            <li><b>Solvencia:</b> deuda/patrimonio, deuda neta/EBITDA, caja/deuda.</li>
            <li><b>Liquidez:</b> liquidez corriente y prueba ácida.</li>
            <li><b>Caja:</b> flujo libre y operativo, conversión de utilidad y años con flujo positivo. Pesa el doble.</li>
          </ul>
          <p>Bancos y aseguradoras se miden solo con rentabilidad.</p>
        </details>
      </div>
      <div class="item"><strong>Técnico</strong>
        <p>Estado del precio y el volumen, en 4 grupos de indicadores.</p>
        <details>
          <summary>Ver grupos</summary>
          <ul>
            <li><b>Tendencia:</b> medias móviles de 20, 50 y 200 ruedas, ADX.</li>
            <li><b>Impulso:</b> MACD, RSI, estocástico, Bollinger.</li>
            <li><b>Volumen:</b> OBV y MFI.</li>
            <li><b>Posición:</b> lugar en el rango de 52 semanas.</li>
          </ul>
          <p>RSI, estocástico y MFI premian la zona alcista y penalizan la sobrecompra.</p>
        </details>
      </div>
      <div class="item"><strong>Score final</strong><p>Promedio de los tres{{ page.Body.WeightsNote }}. Markowitz se calcula sobre las {{ page.Body.TopN }} primeras.</p></div>
    </div>

    <h2>Las {{ page.Body.TopN }} mejores y sus pesos (Markowitz)</h2>
    <p class="sub">{{ page.Body.Constraints }}</p>
    <details class="more">
      <summary>Cómo se estiman retorno y riesgo</summary>
      <p>{{ page.Body.Estimation }}</p>
    </details>
    <p v-if="page.Body.RelaxedNote" class="best">{{ page.Body.RelaxedNote }}</p>
    <p v-if="page.Body.NoMaxReturnNote" class="best">{{ page.Body.NoMaxReturnNote }}</p>
    <div class="wrap">
      <table>
        <thead>
          <tr>
            <th>Ticker</th><th>Empresa</th><th>Sector</th>
            <th class="r">Score<Hint text="Score final, de 0 a 100: promedio de los scores de momentum, salud financiera y técnico." /></th>
            <th class="r">Retorno esp.<Hint text="Retorno anual esperado de la acción: mezcla su retorno de 12 meses con un retorno de largo plazo." /></th>
            <th class="r">Vol. anual<Hint text="Volatilidad anual: cuánto oscila el precio en un año. Más alta = más riesgo." /></th>
            <th v-for="(h, k) in page.Body.MkHead" :key="k" class="r">{{ h.Label }}<Hint v-if="h.Help" :text="h.Help" /></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in page.Body.MkRows" :key="r.Ticker">
            <td><a :href="r.Href" target="_blank" rel="noopener noreferrer" :title="`Ver ${r.Ticker} en stockanalysis.com`"><strong>{{ r.Ticker }}</strong></a></td>
            <td>{{ r.Name }}</td>
            <td class="muted" :title="r.SectorTitle || undefined">{{ r.Sector }}</td>
            <td class="r"><strong>{{ r.Score }}</strong></td>
            <td :class="`r ${r.ExpClass}`">{{ r.ExpRet }}</td>
            <td class="r">{{ r.Vol }}</td>
            <td v-for="(w, k) in r.Weights" :key="k" :class="`r ${w.Class}`">{{ w.Text }}</td>
          </tr>
        </tbody>
        <tfoot>
          <tr v-for="(f, k) in page.Body.MkFoot" :key="k">
            <td colspan="6">{{ f.Label }}<Hint v-if="f.Help" :text="f.Help" /></td>
            <td v-for="(c, j) in f.Cells" :key="j" :class="`r ${c.Class}`">{{ c.Text }}</td>
          </tr>
        </tfoot>
      </table>
    </div>

    <h3>Peso por sector</h3>
    <div class="wrap narrow">
      <table>
        <thead>
          <tr><th>Sector</th><th v-for="(h, k) in page.Body.SectorHead" :key="k" class="r">{{ h.Label }}<Hint v-if="h.Help" :text="h.Help" /></th></tr>
        </thead>
        <tbody>
          <tr v-for="(r, k) in page.Body.SectorRows" :key="k"><td>{{ r.Name }}</td><td v-for="(c, j) in r.Cells" :key="j" :class="`r ${c.Class}`">{{ c.Text }}</td></tr>
        </tbody>
      </table>
    </div>
    <p class="sub note">En negrita, los sectores que llegan al tope de {{ page.Body.SectorCap }}.</p>

    <h2>Ranking del S&amp;P 500</h2>
    <p class="sub">{{ page.Body.RankingNote }}</p>
    <details class="more">
      <summary>Qué significan las columnas</summary>
      <p>Porcentajes: ROE, márgenes, flujo de caja libre (FCF) sobre ventas, capitalización y utilidad, y distancia a las EMA. «Deuda/Patr.» = deuda sobre patrimonio; «Años FCF+» = parte de los últimos 4 años con flujo libre positivo.</p>
    </details>

    <DataTable url-key="t" src="tablas/quant.json" :cols="page.Body.Cols" :initial="inicial" empty-text="Ninguna acción cumple el filtro." :colspan="page.Body.ColSpan">
      <template #controls="{ state: s, count }">
        <div class="tfilters">
          <label>Buscar <input v-model="s.search" type="search" data-search placeholder="ticker o empresa"></label>
          <label>Sector
            <select v-model="s.filters.sector" data-filter="sector"><option value="">Todos</option><option v-for="x in page.Body.Sectors" :key="x">{{ x }}</option></select>
          </label>
          <label>Detalle
            <select v-model="s.view" data-view><option v-for="v in page.Body.Views" :key="v.Value" :value="v.Value">{{ v.Label }}</option></select>
          </label>
          <span class="muted" data-count>{{ count }}</span>
        </div>
      </template>
    </DataTable>
  </PageGate>
</template>

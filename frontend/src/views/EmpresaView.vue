<!-- Detalle de una empresa del evaluador: una sola vista para todas. El ticker sale del hash (empresa.html#AAPL) y la ficha, ya formateada por Go, de empresas/<TICKER>.json. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import Hint from '../components/Hint.vue';
import { useEmpresa } from '../composables/useEmpresa.js';
import { usePage } from '../composables/usePage.js';
import { htmlLimpio } from '../lib/sanitize.js';

const { page } = usePage('empresa');
const { c, loaded, fy, year } = useEmpresa(() => page.value?.SiteName ?? document.title.split(' · ')[0]);
</script>

<template>
  <div>
    <div v-if="!c" class="head">
      <RouterLink class="btn back" to="/evaluador.html">← Volver al listado</RouterLink>
      <p class="muted">{{ loaded ? 'No hay datos de esa empresa en el evaluador.' : 'Cargando…' }}</p>
    </div>

    <div v-else>
      <div class="head">
        <RouterLink class="btn back" to="/evaluador.html">← Volver al listado</RouterLink>
        <h3>
          <a :href="c.TickerHref" target="_blank" rel="noopener noreferrer" :title="'Ver ' + c.Ticker + ' en stockanalysis.com'"><strong>{{ c.Ticker }}</strong></a>
          <span class="name">{{ c.Name }}</span>
          <span :class="['pill', c.Verdict.Level]">{{ c.Verdict.Text }}</span>
        </h3>
        <p class="muted facts">{{ c.Facts }}</p>
        <p v-if="c.Bank" class="muted">Banco o aseguradora: su deuda y su caja son materia prima del negocio, así que caja, deuda y liquidez no se evalúan.</p>
      </div>

      <div class="grid">
        <section v-for="s in c.Sections" :key="s.ID" :class="['sec', { wide: s.Wide }]" :aria-labelledby="'sec-' + s.ID">
          <div class="sec-h">
            <h4 :id="'sec-' + s.ID"><span>{{ s.Title }}</span> <Hint :text="s.Why" /></h4>
            <span :class="['pill', s.Pill.Level]">{{ s.Pill.Text }}</span>
          </div>

          <div v-if="s.Kind === 'peers'">
            <p class="muted intro">{{ s.Intro }}</p>
            <div class="wrap">
              <table>
                <thead>
                  <tr>
                    <th>Métrica</th><th class="r">{{ s.Peers.Ticker }}</th>
                    <th v-for="(h, k) in s.Peers.Heads" :key="k" class="r" :title="h.Name">{{ h.Ticker }}</th>
                    <th class="r">Mediana</th><th>Vs.</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(r, k) in s.Peers.Rows" :key="k">
                    <td><span>{{ r.Name }}</span> <Hint :text="r.Why" /></td>
                    <td :class="['r', 'me', { best: r.MineBest }]">{{ r.Mine }}</td>
                    <td v-for="(v, j) in r.Values" :key="j" :class="['r', { best: v.Best }]">{{ v.Text }}</td>
                    <td class="r">{{ r.Median }}</td>
                    <td><span :class="['pill', r.Pill.Level]">{{ r.Pill.Text }}</span></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <p v-if="s.Kind === 'peers-none'" class="muted">No hay otras empresas de la misma industria o sector en este mercado para comparar.</p>

          <p v-if="s.Kind === 'empty'" class="muted">Sin datos suficientes de Yahoo Finance.</p>

          <div v-if="s.Kind === 'metrics' && s.ID === 'trend'" class="mcards">
            <article v-for="(m, k) in s.Metrics" :key="k" class="mcard">
              <div class="mcard-h">
                <span class="mname"><span>{{ m.Name }}</span> <Hint :text="m.Why" /></span>
                <span :class="['pill', m.Pill.Level]">{{ m.Pill.Text }}</span>
              </div>
              <div class="mval">{{ m.Value }}</div>
              <div v-if="m.Spark" v-html="htmlLimpio(m.Spark)"></div>
              <p v-if="m.Note" class="note muted">{{ m.Note }}</p>
            </article>
          </div>

          <ul v-if="s.Kind === 'metrics' && s.ID !== 'trend'" class="rows">
            <li v-for="(m, k) in s.Metrics" :key="k">
              <div class="row">
                <span class="mname"><span>{{ m.Name }}</span> <Hint :text="m.Why" /></span>
                <span class="mval">{{ m.Value }}</span>
                <span :class="['pill', m.Pill.Level]">{{ m.Pill.Text }}</span>
              </div>
              <div v-if="m.Spark" v-html="htmlLimpio(m.Spark)"></div>
              <div v-if="m.HasRange" class="rng" role="img" :aria-label="'De ' + m.Lo + ' a ' + m.Hi">
                <div class="track"><span class="dot" :style="'left:' + m.Left + '%'"></span></div>
                <div class="lbls"><span>{{ m.Lo }}</span><span>{{ m.Hi }}</span></div>
              </div>
              <p v-if="m.Note" class="note muted">{{ m.Note }}</p>
            </li>
          </ul>
        </section>
      </div>

      <div v-if="c.Flows" class="flows">
        <div class="flows-h">
          <h3>Estados financieros en diagramas</h3>
          <label>Ejercicio
            <select v-model.number="fy"><option v-for="(y, i) in c.Flows.Years" :key="y.Date" :value="i">{{ y.Label + ' · cierre ' + y.Date }}</option></select>
          </label>
        </div>

        <section class="flow-card" aria-labelledby="flow-income">
          <h4 id="flow-income">{{ '¿Cómo gana dinero ' + c.Name + '?' }}</h4>
          <p class="muted intro">Recorre cada dólar de ingresos por el estado de resultados: costo de ventas, gastos operativos e impuestos, hasta lo que queda como utilidad.</p>
          <div v-if="year.Income" class="sankey" v-html="htmlLimpio(year.Income)"></div>
          <p v-else class="muted">{{ year.IncomeNote }}</p>
        </section>

        <section class="flow-card" aria-labelledby="flow-cash">
          <h4 id="flow-cash">{{ '¿A dónde va la caja de ' + c.Name + '?' }}</h4>
          <p class="muted intro">Parte de la utilidad neta y los ajustes sin efectivo, pasa por el flujo operativo y llega a CapEx, flujo libre, recompras, dividendos, pago de deuda y caja retenida.</p>
          <div v-if="year.Cash" class="sankey" v-html="htmlLimpio(year.Cash)"></div>
          <p v-else class="muted">{{ year.CashNote }}</p>
        </section>

        <p class="muted note">{{ 'Cifras en ' + c.Flows.Currency + ', anuales, de Yahoo Finance. Los porcentajes son parte de los ingresos (primer diagrama) o del flujo operativo (segundo). Las partidas que la empresa no desglosa se derivan de las demás para que los flujos cuadren. Solo informativo.' }}</p>
      </div>
    </div>
  </div>
</template>

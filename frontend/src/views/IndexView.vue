<!-- Top actual (Home): un bloque por universo; el selector muestra uno a la vez. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { ref, watch } from 'vue';
import DataTable from '../components/DataTable.vue';
import PageGate from '../components/PageGate.vue';
import { usePage } from '../composables/usePage.js';

const { page, state } = usePage('index');
const universo = ref('');
// Tarjetas en móvil: #, Ticker (título), Retorno, Cap. y Precio a la vista; Peso al expandir.
const tarjetasTop = ['p', 't', 'p', 'p', 'p', ''];
watch(page, (p) => {
  const o = p?.Body?.Options;
  if (Array.isArray(o)) universo.value = (o.find((x) => x.Selected) ?? o[0])?.Value ?? '';
});
</script>

<template>
  <PageGate :page="page" :state="state">
    <div class="tfilters">
      <label>Universo
        <select v-model="universo" data-switch="u">
          <option v-for="o in page.Body.Options" :key="o.Value" :value="o.Value">{{ o.Label }}</option>
        </select>
      </label>
    </div>
    <section v-for="u in page.Body.Universe" v-show="universo === u.Key" :key="u.Key" data-case-of="u" :data-case="u.Key">
      <p class="range overview">
        <strong>Datos al cierre del</strong> {{ u.AsOf }} ·
        <strong>Plazo</strong> {{ u.Months }} meses ·
        <strong>Acciones</strong> {{ u.PickCount }} ·
        <strong>Peso por acción</strong> {{ u.Weight }}
        <template v-if="u.NextRebalance"> · <strong>Próximo rebalanceo</strong> {{ u.NextRebalance }} <span class="muted">(cada {{ u.Months }} meses desde la primera corrida guardada, {{ u.Anchor }})</span></template>
      </p>

      <h2>Top {{ u.PickCount }} de los últimos {{ u.Months }} meses (modelo N-0)</h2>
      <p class="range"><strong>Ventana de retorno:</strong> {{ u.From }} a {{ u.AsOf }} <span class="muted">({{ u.Months }} meses)</span></p>
      <p class="sub">Ponderación igual, rebalanceo cada {{ u.Months }} meses. Cap. aprox. = precio × acciones en circulación hoy.</p>
      <p v-if="u.Changes" class="changes"><strong>Cambios vs. {{ u.Changes.Previous }}:</strong>
        <template v-if="u.Changes.None"> ninguno, la selección se mantiene.</template>
        <template v-else> entran <span class="pos">{{ u.Changes.Entered }}</span> · salen <span class="neg">{{ u.Changes.Exited }}</span> · se mantienen {{ u.Changes.Kept }}</template></p>
      <p v-else-if="u.FirstRun" class="muted">Primera corrida guardada: todavía no hay una selección anterior para comparar.</p>
      <DataTable :rows="u.Picks" :tarjetas="tarjetasTop" :etiquetas="['#', 'Ticker', `Retorno ${u.Months} m`, 'Cap. (US$ B)', 'Precio (US$)', 'Peso']">
        <template #head>
          <th>#</th><th>Ticker</th><th class="r">Retorno {{ u.Months }} meses</th><th class="r">Cap. aprox. (US$ B)</th><th class="r">Precio (US$)</th><th class="r">Peso</th>
        </template>
      </DataTable>

      <template v-if="u.Alternates?.length > 0">
        <h2>Suplentes</h2>
        <p class="sub">Los puestos siguientes al top {{ u.PickCount }}, como reemplazo posible.</p>
        <DataTable :rows="u.Alternates" :tarjetas="tarjetasTop" :etiquetas="['#', 'Ticker', `Retorno ${u.Months} m`, 'Cap. (US$ B)', 'Precio (US$)']">
          <template #head>
            <th>#</th><th>Ticker</th><th class="r">Retorno {{ u.Months }} meses</th><th class="r">Cap. aprox. (US$ B)</th><th class="r">Precio (US$)</th>
          </template>
        </DataTable>
      </template>

      <template v-if="u.Tracking?.length > 0">
        <h2>Seguimiento de selecciones anteriores</h2>
        <p class="sub">Cómo le fue a cada selección guardada desde que se eligió. Dura {{ u.Months }} meses; después figura como cerrada. Con pocas selecciones guardadas todavía no prueba nada.</p>
        <DataTable :rows="u.Tracking">
          <template #head>
            <th>Elegida el</th><th>Medida hasta</th><th class="r">Días</th><th>Estado</th><th>Acciones</th><th class="r">Retorno (ponderación igual)</th>
          </template>
        </DataTable>
      </template>
    </section>
  </PageGate>
</template>

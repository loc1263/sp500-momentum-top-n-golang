<!-- Lista de todas las empresas del S&P 500, con búsqueda por texto y filtro por sector. Un símbolo abre su ficha. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { computed } from 'vue';
import PageGate from '../components/PageGate.vue';
import PanelSeccion from '../components/PanelSeccion.vue';
import PanelTable from '../components/PanelTable.vue';
import { usePage } from '../composables/usePage.js';
import { useParamUrl } from '../composables/useUrlState.js';
import { columnasEmpresas } from '../lib/panel.js';

const { page, state } = usePage('panel-empresas');
const q = useParamUrl('q');
const sector = useParamUrl('sector');
const B = computed(() => page.value?.Body ?? null);

// Búsqueda por símbolo o nombre, sin distinguir mayúsculas.
const filas = computed(() => {
  const t = q.value.trim().toLowerCase();
  return B.value.filas.filter((f) => (!t || f.simbolo.toLowerCase().includes(t) || f.nombre.toLowerCase().includes(t)) && (!sector.value || f.sector === sector.value));
});
const datosCompletos = `${import.meta.env.BASE_URL}panel/empresas.json`;
</script>

<template>
  <PageGate :page="page" :state="state">
    <div v-if="B" id="pn-empresas">
      <p class="muted">{{ B.filas.length }} empresas del S&amp;P 500 · pulsa un símbolo para abrir su ficha</p>
      <PanelSeccion titulo="Datos completos" nota="Todas las empresas con sus métricas de valoración, calidad, riesgo y retorno, tal como las calcula el backend.">
        <a class="btn" :href="datosCompletos" download="empresas.json">Descargar empresas.json</a>
      </PanelSeccion>

      <PanelSeccion titulo="Buscar">
        <div class="controls">
          <label class="grow">Símbolo o nombre
            <input v-model="q" type="search" placeholder="Símbolo o nombre…" autocomplete="off">
          </label>
          <label>Sector
            <select v-model="sector">
              <option value="">Todos los sectores</option>
              <option v-for="s in B.sectores" :key="s" :value="s">{{ s }}</option>
            </select>
          </label>
          <span class="muted pn-cuenta">{{ filas.length }} empresas</span>
        </div>
        <PanelTable :columnas="columnasEmpresas" :filas="filas" descargable="empresas.csv" />
      </PanelSeccion>
    </div>
  </PageGate>
</template>

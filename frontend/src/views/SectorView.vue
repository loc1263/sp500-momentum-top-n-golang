<!-- Sectores: señal de rotación mensual y seguimiento de tendencia de los 11 ETF sectoriales SPDR frente al SPY. -->
<!-- Los datos salen de data/sector.json (topwx sector); los gráficos son SVG que arma lib/sector.js según el ancho disponible. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import PageGate from '../components/PageGate.vue';
import { usePage } from '../composables/usePage.js';
import { htmlLimpio } from '../lib/sanitize.js';
import { PRESETS, colorSector, fecha, filasBarras, filasPeriodo, filasSenal, indiceDesde, lista, refBarras, restar, svgBarras } from '../lib/sector.js';

const { page, state } = usePage('sector');

const D = computed(() => page.value?.Body ?? null);
const ventana = ref('ret20');
const desde = ref('');
const ocultos = ref(new Set());
const caja = ref(null);
const ancho = ref(640);

const medir = () => {
  if (caja.value?.clientWidth) ancho.value = caja.value.clientWidth;
};
let pendiente;
const alCambiarTamano = () => {
  clearTimeout(pendiente);
  pendiente = setTimeout(medir, 120);
};
onMounted(() => window.addEventListener('resize', alCambiarTamano));
onBeforeUnmount(() => {
  window.removeEventListener('resize', alCambiarTamano);
  clearTimeout(pendiente);
});
watch(D, (d) => {
  if (d && !desde.value) desde.value = restar(d, 1);
}, { immediate: true });
watch(caja, medir);

const ult = computed(() => D.value.fechas.length - 1);
const bm = computed(() => D.value.bench?.tk ?? 'el benchmark');
const color = (tk) => colorSector(D.value.series, tk);
const dias = computed(() => (ventana.value === 'ret20' ? '20' : '5'));

const gSenal = computed(() => svgBarras({ filas: filasSenal(D.value), aria: `Retorno de ${D.value.senal.estrategia.replace('retorno de ', '')} de los cinco mejores sectores`, ancho: ancho.value, color }));
const gBarras = computed(() => {
  const ref = refBarras(D.value, ventana.value);
  return svgBarras({ filas: filasBarras(D.value, ventana.value), ref, aria: `Retorno de cada sector en ${dias.value} días, con el de hace 20 días y el del ${ref?.tk ?? 'benchmark'}`, ancho: ancho.value, color });
});

const periodo = (i0, vacio) => {
  const i1 = ult.value;
  const { filas, ref } = filasPeriodo(D.value, i0, i1, ocultos.value);
  const sinFecha = i1 - i0 < 1;
  return svgBarras({
    filas,
    ref,
    aria: `Retorno acumulado de cada sector entre ${fecha(D.value.fechas[i0], true)} y ${fecha(D.value.fechas[i1], true)}${ref ? `, con el de ${ref.tk}` : ''}`,
    vacio: sinFecha ? 'Elige una fecha anterior al último día con datos.' : vacio,
    ancho: ancho.value,
    color,
  });
};
const gSemana = computed(() => periodo(ult.value - 5, 'Activa algún sector en la leyenda.'));
const gDesde = computed(() => periodo(indiceDesde(D.value.fechas, desde.value), 'Activa algún sector en la leyenda.'));

const alternar = (tk) => {
  const s = new Set(ocultos.value);
  if (!s.delete(tk)) s.add(tk);
  ocultos.value = s;
};
const marcado = (n) => restar(D.value, n) === desde.value;
const elegir = (n) => (desde.value = restar(D.value, n));
</script>

<template>
  <PageGate :page="page" :state="state">
    <div v-if="D" id="sx">
      <p class="muted">Datos al cierre del {{ fecha(D.ultima, true) }}. Sectores: {{ D.sectores.map((s) => s.tk).join(', ') }}.</p>

      <section class="sx-card">
        <h3>Señal de rotación mensual</h3>
        <p class="note">Con datos al cierre de {{ D.senal.cierre }} ({{ D.senal.estrategia }}). Entran a la cartera los {{ D.senal.top }} mejores (barras de color); el siguiente queda fuera (barra gris).</p>
        <div ref="caja" class="sx-chart" v-html="htmlLimpio(gSenal)"></div>
        <p class="sx-posicion">Posición actual {{ lista(D.senal.actual) }}: <span :class="['sx-estado', D.senal.rotar ? 'rotar' : 'ok']">{{ D.senal.rotar ? `ROTAR a ${lista(D.senal.nueva)}` : 'MANTENER' }}</span></p>
        <p class="note">Próxima revisión: a partir del {{ fecha(D.senal.revision, true) }}, cuando haya cerrado {{ D.senal.revision_mes }}.</p>
      </section>

      <section class="sx-card">
        <h3>Retorno por sector</h3>
        <p class="note">
          Retorno de los últimos 5 o 20 días hábiles. Cada sector muestra su retorno de hoy (barra verde o roja), el que tenía hace 20 días, al cierre del {{ fecha(D.fechas[ult - 20], true) }} (barra gris), y la marca negra del cierre del {{ fecha(D.referencia, true) }} (hace 5 días).
          La línea punteada es {{ bm }}: los sectores que pasan esa línea le ganan al mercado.
        </p>
        <div class="controls">
          <div class="seg" role="group" aria-label="Ventana del retorno">
            <button type="button" :class="{ active: ventana === 'ret20' }" :aria-pressed="String(ventana === 'ret20')" @click="ventana = 'ret20'">20 días</button>
            <button type="button" :class="{ active: ventana === 'ret5' }" :aria-pressed="String(ventana === 'ret5')" @click="ventana = 'ret5'">5 días</button>
          </div>
        </div>
        <p class="sx-clave muted">
          <span><i class="sx-b1"></i>Hoy</span><span><i class="sx-b2"></i>Hace 20 días</span><span><i class="sx-t"></i>Hace 5 días</span>
          <span v-if="D.bench"><i class="sx-p"></i>{{ D.bench.tk }} (hoy)</span>
        </p>
        <div class="sx-chart" v-html="htmlLimpio(gBarras)"></div>
      </section>

      <section class="sx-card">
        <h3>Última semana</h3>
        <p class="note">Retorno acumulado de cada sector desde el cierre del {{ fecha(D.fechas[ult - 5], true) }} (5 días hábiles). La línea punteada es {{ bm }} en el mismo período.</p>
        <div class="sx-chart" v-html="htmlLimpio(gSemana)"></div>
      </section>

      <section class="sx-card">
        <h3>Desde una fecha</h3>
        <p class="note">Retorno acumulado de cada sector desde el primer día con datos a partir de la fecha elegida hasta el {{ fecha(D.ultima, true) }}. La línea punteada es {{ bm }} en el mismo período.</p>
        <div class="controls">
          <label>Desde<input v-model="desde" type="date" :min="D.fechas[0]" :max="D.fechas[ult - 1]"></label>
          <div class="seg" role="group" aria-label="Atajos de fecha">
            <button v-for="[t, n] in PRESETS" :key="t" type="button" :class="{ active: marcado(n) }" :aria-pressed="String(marcado(n))" @click="elegir(n)">{{ t }}</button>
          </div>
        </div>
        <div class="sx-chart" v-html="htmlLimpio(gDesde)"></div>
      </section>

      <div class="sx-leyenda" role="group" aria-label="Sectores visibles en los gráficos de la última semana y desde una fecha">
        <button v-for="s in D.series" :key="s.tk" type="button" :aria-pressed="String(!ocultos.has(s.tk))" @click="alternar(s.tk)"><i :style="{ background: color(s.tk) }"></i>{{ s.tk }} · {{ s.nombre }}</button>
      </div>
      <p v-if="D.omitidos?.length" class="muted">Sin historia suficiente: {{ D.omitidos.join(', ') }}.</p>
    </div>
  </PageGate>
</template>

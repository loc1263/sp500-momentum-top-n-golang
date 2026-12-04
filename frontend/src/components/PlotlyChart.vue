<!-- Gráfico interactivo de Plotly. La biblioteca (pesada) se baja solo cuando un gráfico está por entrar en pantalla, y los colores salen del tema del sitio. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useTheme } from '../composables/useTheme.js';
import { layoutFinal } from '../lib/panel-graficos.js';

const props = defineProps({ spec: { type: Object, required: true }, alto: { type: Number, default: 420 } });

const el = ref(null);
const { tema } = useTheme();
let Plotly = null;
let observador = null;
let dibujado = false;

// Una sola descarga de Plotly para todos los gráficos de la sesión.
let carga = null;
const cargarPlotly = () => (carga ??= import('plotly.js-cartesian-dist-min').then((m) => m.default ?? m));

const colores = () => {
  const css = getComputedStyle(document.documentElement);
  const texto = css.getPropertyValue('--fg').trim() || '#1f2933';
  const rejilla = css.getPropertyValue('--line').trim() || '#dde3ea';
  return { texto, rejilla };
};

async function dibujar() {
  if (!el.value) return;
  Plotly ??= await cargarPlotly();
  if (!el.value) return;
  const layout = layoutFinal(props.spec.layout, el.value.clientWidth, colores());
  await Plotly.react(el.value, props.spec.data, layout, { displaylogo: false, responsive: true });
  dibujado = true;
}

onMounted(() => {
  if (typeof IntersectionObserver === 'undefined') return void dibujar();
  observador = new IntersectionObserver(
    (entradas) => {
      if (entradas.some((e) => e.isIntersecting)) {
        observador.disconnect();
        dibujar();
      }
    },
    { rootMargin: '300px' },
  );
  observador.observe(el.value);
});

// Con otros datos o con otro tema (el atributo del <html> cambia antes que este watch) se repinta lo ya dibujado.
watch([() => props.spec, tema], () => dibujado && dibujar(), { flush: 'post' });

onBeforeUnmount(() => {
  observador?.disconnect();
  if (Plotly && el.value) Plotly.purge(el.value);
});
</script>

<template>
  <div ref="el" class="pn-grafico" :style="{ height: alto + 'px' }"></div>
</template>

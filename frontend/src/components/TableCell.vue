<!-- Celda de tabla (cellView de Go o celda compacta de tablas/*.json). Go escapa el HTML de las celdas y htmlLimpio lo sanea de nuevo antes del v-html. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed } from 'vue';
import { htmlLimpio } from '../lib/sanitize.js';

// etiqueta y tarjeta ('t' título, 'p' principal) solo los usa la vista de tarjetas en móvil.
const props = defineProps({
  cell: { type: Object, required: true },
  hidden: { type: Boolean, default: false },
  etiqueta: { type: String, default: '' },
  tarjeta: { type: String, default: '' },
});

// v es el valor crudo con que se ordena (data-v).
const attrs = computed(() => ({
  'data-views': props.cell.views || null,
  class: [props.cell.cls, { tit: props.tarjeta === 't', pri: props.tarjeta === 'p' }],
  'data-label': props.etiqueta || null,
  'data-v': props.cell.v || null,
  title: props.cell.title && !props.cell.dot ? props.cell.title : null,
  hidden: props.hidden || null,
}));
</script>

<template>
  <td v-if="cell.html && !cell.href" v-bind="attrs" v-html="htmlLimpio(cell.html)"></td>
  <td v-else v-bind="attrs">
    <a
      v-if="cell.href"
      :href="cell.href"
      :target="cell.ext ? '_blank' : null"
      :rel="cell.ext ? 'noopener noreferrer' : null"
      :title="cell.ext ? `Ver ${cell.text} en stockanalysis.com` : null"
    ><strong v-if="cell.ext || cell.strong">{{ cell.text }}</strong><template v-else>{{ cell.text }}</template></a>
    <template v-else-if="cell.dot"><span :class="['dotv', cell.dot]" :title="cell.title"></span><span class="sr">{{ cell.text }}</span></template>
    <span v-else-if="cell.pill" :class="['pill', cell.pill]">{{ cell.text }}</span>
    <strong v-else-if="cell.strong">{{ cell.text }}</strong>
    <template v-else>{{ cell.text }}</template>
  </td>
</template>

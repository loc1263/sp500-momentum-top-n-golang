<!-- Encabezado ordenable (tcol de Go): botón con la flecha del orden actual y, si hay, la ayuda. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed } from 'vue';
import Hint from './Hint.vue';

const props = defineProps({
  col: { type: Object, required: true },
  sorted: { type: Boolean, default: false },
  desc: { type: Boolean, default: false },
  hidden: { type: Boolean, default: false },
});
defineEmits(['sort']);

const ariaSort = computed(() => (props.sorted ? (props.desc ? 'descending' : 'ascending') : 'none'));
const arrow = computed(() => (props.sorted ? (props.desc ? ' ▼' : ' ▲') : ''));
</script>

<template>
  <th
    :data-views="col.Views || null"
    :class="col.Num ? 'r' : null"
    :data-type="col.Num ? 'num' : 'text'"
    :data-dir="col.Dir"
    :data-initial="col.Initial || null"
    :aria-sort="ariaSort"
    :hidden="hidden || null"
  ><button type="button" class="sort" @click="$emit('sort')">{{ col.Label }}<span class="arrow">{{ arrow }}</span></button><Hint v-if="col.Help" :text="col.Help" /></th>
</template>

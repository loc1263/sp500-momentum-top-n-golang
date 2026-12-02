<!-- Filas de una tabla del Lab; cada una trae Cells con el HTML que armó Go o, si no, el texto. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
defineProps({ rows: { type: Array, default: () => [] } });
</script>

<template>
  <tr v-for="(r, i) in rows" :key="i">
    <template v-for="(c, j) in r.Cells" :key="j">
      <td v-if="c.HTML" :class="c.Class || null" v-html="c.HTML"></td>
      <td v-else :class="c.Class || null">{{ c.Text }}</td>
    </template>
  </tr>
</template>

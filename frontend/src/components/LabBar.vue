<!-- Selectores de período y universo del Lab y glosario; los selectores solo avisan la clave elegida (la vista cambia el hash). -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
defineProps({ bar: { type: Object, required: true } });
const elegido = (opciones) => opciones.find((o) => o.Selected)?.Value;
defineEmits(['go']);
</script>

<template>
  <div class="tfilters">
    <label>Período
      <select :value="elegido(bar.Periods)" @change="$emit('go', $event.target.value)"><option v-for="o in bar.Periods" :key="o.Value" :value="o.Value">{{ o.Label }}</option></select>
    </label>
    <label>Universo
      <select :value="elegido(bar.Universes)" @change="$emit('go', $event.target.value)"><option v-for="o in bar.Universes" :key="o.Value" :value="o.Value">{{ o.Label }}</option></select>
    </label>
  </div>
  <details class="glossary">
    <summary>¿Cómo leer esta página?</summary>
    <dl>
      <dt>Plazo</dt>
      <dd>Cada cuántos meses se revisa la cartera. En cada revisión se miran los últimos N meses y se compran las acciones que más subieron en ese lapso; N meses después se repite.</dd>
      <dt>Rendimiento anual (CAGR)</dt>
      <dd>Cuánto creció el dinero por año, en promedio compuesto. Un 40% anual significa que el capital se multiplica por 1,4 cada año.</dd>
      <dt>Fecha de arranque</dt>
      <dd>El mismo plazo, empezado en meses distintos, da resultados distintos. Por eso se prueban todas las fechas de arranque posibles de cada plazo (un plazo de 6 meses tiene 6).</dd>
      <dt>Resultado típico (mediana)</dt>
      <dd>El resultado del medio entre todos los arranques: la mitad terminó mejor y la mitad peor. Es la mejor idea de lo que se puede esperar, sin depender de una fecha con suerte.</dd>
      <dt>Peor y mejor arranque</dt>
      <dd>Los extremos entre todas las fechas de arranque. Cuanto más separados, más depende el resultado del azar.</dd>
      <dt>Calendario base</dt>
      <dd>Un único arranque: el primer mes del período. Es un caso concreto, no un promedio, y puede ser mucho mejor o peor que lo típico.</dd>
    </dl>
  </details>
</template>

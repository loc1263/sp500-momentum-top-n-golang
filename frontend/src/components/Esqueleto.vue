<!-- Marcador de posición mientras baja una página: título, dos líneas de texto y una tabla. Es decorativo (aria-hidden). -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-03 -->
<script setup>
defineProps({ filas: { type: Number, default: 8 } });
</script>

<template>
  <div class="esq" aria-hidden="true">
    <span class="sk sk-titulo"></span>
    <span class="sk sk-linea"></span>
    <span class="sk sk-linea corta"></span>
    <div class="esq-tabla">
      <span class="sk sk-cab"></span>
      <span v-for="n in filas" :key="n" class="sk sk-fila"></span>
    </div>
  </div>
</template>

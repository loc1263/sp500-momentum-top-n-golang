<!-- Cáscara común de todas las páginas: encabezado, botones Home / About / Tema, pestañas agrupadas y pie. Lee la cáscara que arma Go. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed } from 'vue';
import { RouterLink, useRoute } from 'vue-router';
import { shell } from '../composables/usePage.js';
import { useTheme } from '../composables/useTheme.js';
import { destino } from '../lib/destino.js';

const route = useRoute();
const { etiqueta, alternar } = useTheme();

// Las vistas del Lab se eligen con el hash (universo y período): las pestañas de las otras vistas lo conservan.
const esLab = computed(() => shell.value?.Page?.startsWith('lab_'));
const aRuta = (href, conservarHash = false) => {
  const d = destino(href) ?? { path: '/', hash: '' };
  return conservarHash && esLab.value && d.path.startsWith('/lab-') ? { path: d.path, hash: route.hash } : d;
};
</script>

<template>
  <main class="page">
    <div v-if="!shell" class="reserva-cascara" aria-hidden="true"></div>
    <header v-if="shell" class="top">
      <div class="corner">
        <RouterLink v-slot="{ href, navigate }" custom :to="aRuta(shell.Home.Href)">
          <a :class="['btn', { active: shell.Home.Active }]" :href="href" @click="navigate">{{ shell.Home.Label }}</a>
        </RouterLink>
        <RouterLink v-if="shell.About.Label" v-slot="{ href, navigate }" custom :to="aRuta(shell.About.Href)">
          <a :class="['btn', { active: shell.About.Active }]" :href="href" @click="navigate">{{ shell.About.Label }}</a>
        </RouterLink>
        <button id="theme" class="btn" type="button" aria-label="Cambiar tema claro/oscuro" title="Cambiar tema" @click="alternar">{{ etiqueta }}</button>
      </div>
      <h1>{{ shell.SiteName }}</h1>
      <h2 class="section">{{ shell.Title }}</h2>
      <p class="sub">{{ shell.Sub }}</p>
    </header>

    <nav v-if="shell" class="tabs" aria-label="Secciones">
      <div v-for="(g, i) in shell.Groups" :key="i" class="group">
        <span v-if="g.Label" :class="['cap', { on: g.On }]">{{ g.Label }}</span>
        <div class="row">
          <RouterLink v-for="l in g.Links" :key="l.Href" v-slot="{ href, navigate }" custom :to="aRuta(l.Href, true)">
            <a :class="['tab', { active: l.Active }]" :href="href" :aria-current="l.Active ? 'page' : undefined" @click="navigate">{{ l.Label }}</a>
          </RouterLink>
        </div>
      </div>
    </nav>

    <div class="contenido"><slot /></div>

    <footer v-if="shell">{{ shell.Footer }}</footer>
  </main>
</template>

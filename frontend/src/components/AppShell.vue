<!-- Cáscara común de todas las páginas: encabezado, botones Home / About / Tema, pestañas agrupadas y pie. Lee la cáscara que arma Go. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { RouterLink, useRoute } from 'vue-router';
import { shell } from '../composables/usePage.js';
import { useTheme } from '../composables/useTheme.js';
import { destino } from '../lib/destino.js';
import Buscador from './Buscador.vue';

const { etiqueta, alternar } = useTheme();

const aRuta = (href) => destino(href) ?? { path: '/', hash: '' };

// El pie viene como un solo texto de Go: la fecha de generación y el aviso van en párrafos aparte.
const pie = computed(() => (shell.value?.Footer ?? '').split(/(?<=\.)\s+/).filter(Boolean));
const nav = ref(null);
const abierto = ref(null);
const movil = ref(false);
const route = useRoute();

const activo = (g) => g.Links.some((l) => l.Active);
const cerrar = () => { abierto.value = null; movil.value = false; };
const alternarGrupo = (i) => { abierto.value = abierto.value === i ? null : i; };
const fuera = (e) => { if (nav.value && !nav.value.contains(e.target)) abierto.value = null; };
const tecla = (e) => { if (e.key === 'Escape') cerrar(); };

watch(() => route.fullPath, cerrar);
onMounted(() => { document.addEventListener('click', fuera); document.addEventListener('keydown', tecla); });
onBeforeUnmount(() => { document.removeEventListener('click', fuera); document.removeEventListener('keydown', tecla); });
</script>

<template>
  <main class="page">
    <div v-if="!shell" class="reserva-cascara" aria-hidden="true"></div>
    <header v-if="shell" class="top">
      <div class="barra">
        <h1 class="marca">{{ shell.SiteName }}</h1>
        <div class="corner">
          <Buscador />
          <RouterLink v-slot="{ href, navigate }" custom :to="aRuta(shell.Home.Href)">
            <a :class="['btn', { active: shell.Home.Active }]" :href="href" @click="navigate">{{ shell.Home.Label }}</a>
          </RouterLink>
          <RouterLink v-if="shell.About.Label" v-slot="{ href, navigate }" custom :to="aRuta(shell.About.Href)">
            <a :class="['btn', { active: shell.About.Active }]" :href="href" @click="navigate">{{ shell.About.Label }}</a>
          </RouterLink>
          <button id="theme" class="btn" type="button" aria-label="Cambiar tema claro/oscuro" title="Cambiar tema" @click="alternar">{{ etiqueta }}</button>
        </div>
      </div>
      <h2 class="section">{{ shell.Title }}</h2>
      <p class="sub">{{ shell.Sub }}</p>
    </header>

    <nav v-if="shell" ref="nav" class="tabs" aria-label="Secciones">
      <button class="burger" type="button" :aria-expanded="movil" aria-controls="menu-lista" @click="movil = !movil">
        <span class="burger-icon" aria-hidden="true"></span>Menú
      </button>
      <ul id="menu-lista" :class="['menu', { open: movil }]">
        <li v-for="(g, i) in shell.Groups" :key="i" class="item">
          <RouterLink v-if="g.Links.length === 1" v-slot="{ href, navigate }" custom :to="aRuta(g.Links[0].Href)">
            <a :class="['tab', { active: activo(g) }]" :href="href" :aria-current="activo(g) ? 'page' : undefined" @click="navigate">{{ g.Label || g.Links[0].Label }}</a>
          </RouterLink>
          <template v-else>
            <button :class="['tab', 'drop', { active: activo(g) }]" type="button" aria-haspopup="true" :aria-expanded="abierto === i" @click="alternarGrupo(i)">{{ g.Label }}</button>
            <ul :class="['submenu', { open: abierto === i }]">
              <li v-for="l in g.Links" :key="l.Href">
                <RouterLink v-slot="{ href, navigate }" custom :to="aRuta(l.Href)">
                  <a :class="['sublink', { active: l.Active }]" :href="href" :aria-current="l.Active ? 'page' : undefined" @click="navigate">{{ l.Label }}</a>
                </RouterLink>
              </li>
            </ul>
          </template>
        </li>
      </ul>
    </nav>

    <div class="contenido"><slot /></div>

    <footer v-if="shell">
      <p v-for="(t, i) in pie" :key="i" :class="{ aviso: i > 0 }">{{ t }}</p>
    </footer>
  </main>
</template>

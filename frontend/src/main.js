// Arranque de la app Vue: router, estilos globales y los comportamientos que no dependen de una vista (enlaces de Go, globo de ayudas, conejito).
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { createApp } from 'vue';
import App from './App.vue';
import { instalarConejito } from './lib/bunny.js';
import { instalarGlobo } from './lib/hint-pop.js';
import { instalarEnlaces } from './lib/links.js';
import { router } from './router.js';
import '@fontsource-variable/inter';
import './styles/site.css';

createApp(App).use(router).mount('#app');
instalarEnlaces(router);
instalarGlobo();
instalarConejito();

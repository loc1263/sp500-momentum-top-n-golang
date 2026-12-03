// Rutas del sitio: las mismas direcciones .html de siempre (los hrefs que arma Go siguen valiendo) y el hash libre para el estado.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { createRouter, createWebHistory } from 'vue-router';
import { PAGES } from './pages.js';

const VISTAS = {
  index: () => import('./views/IndexView.vue'),
  about: () => import('./views/AboutView.vue'),
  etfq: () => import('./views/EtfqView.vue'),
  quant: () => import('./views/QuantView.vue'),
  evaluador: () => import('./views/EvaluadorView.vue'),
  visor: () => import('./views/VisorView.vue'),
  empresa: () => import('./views/EmpresaView.vue'),
  desviacion: () => import('./views/DesviacionView.vue'),
  sector: () => import('./views/SectorView.vue'),
  panel: () => import('./views/PanelView.vue'),
  'panel-screening': () => import('./views/PanelScreeningView.vue'),
  'panel-riesgo': () => import('./views/PanelRiesgoView.vue'),
  'panel-empresas': () => import('./views/PanelEmpresasView.vue'),
  'panel-carteras': () => import('./views/PanelCarterasView.vue'),
  'panel-ficha': () => import('./views/PanelFichaView.vue'),
  'panel-cartera': () => import('./views/PanelCarteraView.vue'),
  grafo: () => import('./views/GrafoView.vue'),
};

export const routes = [
  { path: '/', component: VISTAS.index },
  ...PAGES.map((p) => ({ path: `/${p}.html`, component: VISTAS[p] })),
  { path: '/:resto(.*)*', component: () => import('./views/NotFoundView.vue') },
];

// Cambiar solo el hash (ticker) no desplaza la página; una vista nueva vuelve arriba o va al ancla si existe.
export function scrollBehavior(to, from, guardada) {
  if (guardada) return guardada;
  if (to.hash) {
    let el = null;
    try {
      el = document.getElementById(decodeURIComponent(to.hash.slice(1)));
    } catch {}
    if (el) return { el };
  }
  if (to.path === from.path) return false;
  return { top: 0 };
}

export const router = createRouter({ history: createWebHistory(import.meta.env.BASE_URL), routes, scrollBehavior });

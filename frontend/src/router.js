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
  grafo: () => import('./views/GrafoView.vue'),
  'lab-backtest': () => import('./views/LabBacktestView.vue'),
  'lab-sweep': () => import('./views/LabSweepView.vue'),
  'lab-compare': () => import('./views/LabCompareView.vue'),
};

export const routes = [
  { path: '/', component: VISTAS.index },
  ...PAGES.map((p) => ({ path: `/${p}.html`, component: VISTAS[p] })),
  { path: '/lab.html', redirect: (to) => ({ path: '/lab-backtest.html', hash: to.hash }) },
  { path: '/:resto(.*)*', component: () => import('./views/NotFoundView.vue') },
];

// Cambiar solo el hash (ticker, clave del Lab) no desplaza la página; una vista nueva vuelve arriba o va al ancla si existe.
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

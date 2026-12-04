// Configuración de Vite: plugin de Vue, CSP, base del sitio, copias de index.html por página y pruebas (vitest + jsdom).
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { copyFileSync } from 'node:fs';
import { join } from 'node:path';
import vue from '@vitejs/plugin-vue';
import { defineConfig } from 'vite';
import { PAGES } from './src/pages.js';
import { csp } from './vite-csp.js';

// En GitHub Pages el sitio vive en /<repositorio>/: el workflow pasa esa ruta en SITE_BASE. Vite exige la barra final.
const base = process.env.SITE_BASE ? process.env.SITE_BASE.replace(/\/?$/, '/') : '/';

// Pages no reescribe rutas: cada dirección necesita su .html (y un 404.html) con la misma SPA.
const copiarPaginas = () => ({
  name: 'copiar-paginas',
  apply: 'build',
  closeBundle() {
    const dist = join(import.meta.dirname, 'dist');
    for (const p of [...PAGES, '404']) {
      if (p !== 'index') copyFileSync(join(dist, 'index.html'), join(dist, `${p}.html`));
    }
  },
});

export default defineConfig({
  base,
  // Plotly (carga diferida, solo en las páginas del Panel SP500) pesa más de 500 kB por sí solo.
  build: { chunkSizeWarningLimit: 5000 },
  plugins: [vue(), copiarPaginas(), csp()],
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.js'],
    coverage: { provider: 'v8', include: ['src/**/*.{js,vue}'], exclude: ['src/**/*.test.js'], reporter: ['text', 'html'] },
  },
});

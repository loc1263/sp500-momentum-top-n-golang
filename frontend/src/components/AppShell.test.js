// Pruebas de AppShell: cabecera, pestañas con RouterLink, botón de tema y pestañas del Lab que conservan el hash.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';
import { shell } from '../composables/usePage.js';
import AppShell from './AppShell.vue';

const store = new Map();
vi.stubGlobal('localStorage', { getItem: (k) => store.get(k) ?? null, setItem: (k, v) => store.set(k, String(v)) });

const datos = (page, activa) => ({
  Page: page, SiteName: 'Momentum y Scores', Title: 'Titulo', Sub: 'sub', Footer: 'pie',
  Home: { Label: 'Home', Href: 'index.html', Active: false }, About: { Label: 'About', Href: 'about.html', Active: false },
  Groups: [{ Label: 'Grupo', On: true, Links: [{ Label: 'Backtest', Href: 'lab-backtest.html', Active: activa === 0 }, { Label: 'Sweep', Href: 'lab-sweep.html', Active: activa === 1 }] }],
});

async function montar(hash = '') {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:x(.*)*', component: { template: '<i/>' } }] });
  await router.push(`/lab-backtest.html${hash}`);
  const w = mount(AppShell, { global: { plugins: [router] }, slots: { default: '<p id="contenido">hola</p>' } });
  await flushPromises();
  return w;
}

describe('AppShell', () => {
  beforeEach(() => {
    store.clear();
    document.documentElement.dataset.theme = 'dark';
  });

  it('pinta la cáscara de Go y el contenido', async () => {
    shell.value = datos('index', 0);
    const w = await montar();
    expect(w.find('h1').text()).toBe('Momentum y Scores');
    expect(w.find('h2.section').text()).toBe('Titulo');
    expect(w.find('footer').text()).toBe('pie');
    expect(w.find('#contenido').exists()).toBe(true);
    const tab = w.findAll('a.tab');
    expect(tab[0].classes()).toContain('active');
    expect(tab[0].attributes('aria-current')).toBe('page');
    expect(tab[1].attributes('href')).toBe('/lab-sweep.html');
  });

  it('en el Lab las pestañas conservan el hash', async () => {
    shell.value = datos('lab_backtest', 0);
    const w = await montar('#200-10');
    expect(w.findAll('a.tab')[1].attributes('href')).toBe('/lab-sweep.html#200-10');
    expect(w.findAll('a.btn')[0].attributes('href')).toBe('/index.html');
  });

  it('el botón de tema alterna claro / oscuro y lo recuerda', async () => {
    shell.value = datos('index', 0);
    const w = await montar();
    const btn = w.find('#theme');
    expect(btn.text()).toContain('Claro');
    await btn.trigger('click');
    expect(document.documentElement.dataset.theme).toBe('light');
    expect(store.get('theme')).toBe('light');
    expect(btn.text()).toContain('Oscuro');
    await btn.trigger('click');
    expect(document.documentElement.dataset.theme).toBe('dark');
    expect(btn.text()).toContain('Claro');
  });
});

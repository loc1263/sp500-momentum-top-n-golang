// Pruebas de AppShell: cabecera, pestañas con RouterLink, botón de tema.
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
  Groups: [{ Label: 'Grupo', On: true, Links: [{ Label: 'Top', Href: 'index.html', Active: activa === 0 }, { Label: 'ETFs', Href: 'etfq.html', Active: activa === 1 }] }],
});

async function montar() {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:x(.*)*', component: { template: '<i/>' } }] });
  await router.push('/index.html');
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
    const enlaces = w.findAll('a.sublink');
    expect(enlaces[0].classes()).toContain('active');
    expect(enlaces[0].attributes('aria-current')).toBe('page');
    expect(enlaces[1].attributes('href')).toBe('/etfq.html');
    expect(w.find('button.tab').classes()).toContain('active');
  });

  it('el grupo se despliega al pulsar y se cierra con Escape', async () => {
    shell.value = datos('index', 0);
    const w = await montar();
    const btn = w.find('button.tab');
    expect(btn.attributes('aria-expanded')).toBe('false');
    await btn.trigger('click');
    expect(btn.attributes('aria-expanded')).toBe('true');
    expect(w.find('.submenu').classes()).toContain('open');
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    await flushPromises();
    expect(btn.attributes('aria-expanded')).toBe('false');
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

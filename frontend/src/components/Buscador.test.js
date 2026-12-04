// Pruebas de Buscador: atajos «/» y Ctrl+K, carga diferida de índices, navegación con teclado, ir al resultado y cierre.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createMemoryHistory, createRouter } from 'vue-router';

const fetchJSON = vi.hoisted(() => vi.fn());
vi.mock('../lib/fetch-json.js', () => ({ fetchJSON }));

import { shell } from '../composables/usePage.js';
import Buscador from './Buscador.vue';

const respuestas = {
  'data/panel-empresas.json': { Body: { filas: [{ simbolo: 'AAA', nombre: 'Alfa Corp', sector: 'Tech' }, { simbolo: 'ALF', nombre: 'Alfonso SA', sector: 'Salud' }] } },
  'data/panel-carteras.json': { Body: { gestores: [{ slug: 'ana', persona: 'Ana Alfaro', nombre: 'Fondo Ana' }] } },
};

let router;

async function montar() {
  router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:x(.*)*', component: { template: '<i/>' } }] });
  const w = mount(Buscador, { attachTo: document.body, global: { plugins: [router] } });
  await flushPromises();
  return w;
}

const tecla = (key, extra = {}, objetivo = document.body) => objetivo.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...extra }));
const dialogo = () => document.querySelector('[role=dialog]');
const entrada = () => document.querySelector('input[role=combobox]');
const escribir = async (texto) => {
  entrada().value = texto;
  entrada().dispatchEvent(new Event('input', { bubbles: true }));
  await flushPromises();
};
const opciones = () => [...document.querySelectorAll('[role=option]')].map((o) => o.textContent.trim().replace(/\s+/g, ' '));

beforeEach(() => {
  fetchJSON.mockReset();
  fetchJSON.mockImplementation(async (url) => respuestas[url] ?? null);
  shell.value = { Groups: [{ Label: 'Panel', Links: [{ Label: 'Alfa sección', Href: 'quant.html' }] }] };
  document.body.innerHTML = '';
});

describe('Buscador', () => {
  it('abre con el botón, baja los índices una sola vez y enfoca la entrada', async () => {
    const w = await montar();
    expect(dialogo()).toBeNull();
    await w.find('button.buscar').trigger('click');
    await flushPromises();
    expect(dialogo()).not.toBeNull();
    expect(document.activeElement).toBe(entrada());
    tecla('Escape');
    await w.find('button.buscar').trigger('click');
    expect(fetchJSON).toHaveBeenCalledTimes(2);
    w.unmount();
  });

  it('abre con Ctrl+K y con «/» salvo que se esté escribiendo', async () => {
    const w = await montar();
    tecla('k', { ctrlKey: true });
    await flushPromises();
    expect(dialogo()).not.toBeNull();
    tecla('Escape');
    await flushPromises();
    expect(dialogo()).toBeNull();

    const campo = document.body.appendChild(document.createElement('input'));
    tecla('/', {}, campo);
    await flushPromises();
    expect(dialogo()).toBeNull();
    tecla('/', { ctrlKey: true });
    expect(dialogo()).toBeNull();
    tecla('/');
    await flushPromises();
    expect(dialogo()).not.toBeNull();
    w.unmount();
  });

  it('busca en secciones, empresas y gestores con sus grupos', async () => {
    const w = await montar();
    tecla('/');
    await flushPromises();
    await escribir('alf');
    expect(document.querySelectorAll('.bus-grupo')).toHaveLength(3);
    expect(opciones().some((o) => o.startsWith('Alfa sección'))).toBe(true);
    expect(opciones().some((o) => o.startsWith('AAA'))).toBe(true);
    expect(opciones().some((o) => o.startsWith('Ana Alfaro'))).toBe(true);
    await escribir('zzzz');
    expect(document.querySelector('.bus-vacio').textContent).toContain('Sin resultados para «zzzz»');
    w.unmount();
  });

  it('las flechas recorren los resultados y Enter navega al activo', async () => {
    const w = await montar();
    tecla('/');
    await flushPromises();
    await escribir('alf');
    const n = opciones().length;
    const actual = () => [...document.querySelectorAll('[role=option]')].findIndex((o) => o.classList.contains('act'));
    expect(actual()).toBe(0);
    tecla('ArrowUp', {}, entrada());
    await flushPromises();
    expect(actual()).toBe(n - 1);
    tecla('ArrowDown', {}, entrada());
    await flushPromises();
    expect(actual()).toBe(0);
    tecla('Enter', {}, entrada());
    await flushPromises();
    expect(router.currentRoute.value.path).toBe('/quant.html');
    expect(dialogo()).toBeNull();
    w.unmount();
  });

  it('un clic en el resultado navega y un clic en el fondo cierra', async () => {
    const w = await montar();
    tecla('/');
    await flushPromises();
    await escribir('alfa sec');
    document.querySelector('[role=option]').click();
    await flushPromises();
    expect(router.currentRoute.value.path).toBe('/quant.html');

    tecla('/');
    await flushPromises();
    document.querySelector('.bus-fondo').dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
    await flushPromises();
    expect(dialogo()).toBeNull();
    w.unmount();
  });

  it('con otras teclas no hace nada y mover el mouse cambia el activo', async () => {
    const w = await montar();
    tecla('/');
    await flushPromises();
    await escribir('alf');
    const ev = new KeyboardEvent('keydown', { key: 'a', cancelable: true });
    entrada().dispatchEvent(ev);
    expect(ev.defaultPrevented).toBe(false);
    document.querySelectorAll('[role=option]')[1].dispatchEvent(new MouseEvent('mousemove', { bubbles: true }));
    await flushPromises();
    expect(document.querySelectorAll('[role=option]')[1].classList.contains('act')).toBe(true);
    w.unmount();
  });

  it('si los índices no bajan vuelve a intentarlo en la próxima apertura', async () => {
    fetchJSON.mockResolvedValue(null);
    const w = await montar();
    tecla('/');
    await flushPromises();
    tecla('Escape');
    tecla('/');
    await flushPromises();
    expect(fetchJSON).toHaveBeenCalledTimes(4);
    w.unmount();
  });

  it('al desmontar quita los atajos', async () => {
    const w = await montar();
    w.unmount();
    tecla('/');
    await flushPromises();
    expect(dialogo()).toBeNull();
  });
});

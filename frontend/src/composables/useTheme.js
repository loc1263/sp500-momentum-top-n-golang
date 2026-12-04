// Tema claro / oscuro: lee y cambia data-theme en <html> (el script de index.html lo fija antes de pintar) y lo recuerda en localStorage.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { computed, ref } from 'vue';

const actual = ref(typeof document === 'undefined' ? 'dark' : document.documentElement.dataset.theme || 'dark');

// Sin preferencia guardada, el tema acompaña los cambios del sistema.
if (typeof window !== 'undefined' && window.matchMedia) {
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener?.('change', (e) => {
    try {
      if (localStorage.getItem('theme')) return;
    } catch {}
    actual.value = e.matches ? 'dark' : 'light';
    document.documentElement.dataset.theme = actual.value;
  });
}

export function useTheme() {
  const etiqueta = computed(() => (actual.value === 'dark' ? '☀️ Claro' : '🌙 Oscuro'));
  const alternar = () => {
    const oscuro = actual.value !== 'dark';
    actual.value = oscuro ? 'dark' : 'light';
    document.documentElement.dataset.theme = actual.value;
    try {
      localStorage.setItem('theme', actual.value);
    } catch {}
  };
  return { tema: actual, etiqueta, alternar };
}

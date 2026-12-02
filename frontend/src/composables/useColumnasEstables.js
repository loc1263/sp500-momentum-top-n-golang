// Evita que las columnas de una o varias tablas se corran al paginar, filtrar u ordenar: el ancho de cada una solo crece.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-02
import { onMounted, onUpdated, watch } from 'vue';

export function useColumnasEstables(tablas, clave = () => '') {
  const anchos = new Map();

  const lista = () => [tablas.value].flat().filter(Boolean);
  const celdas = (t) => [...(t.tHead?.rows[0]?.cells ?? [])];

  function ajustar() {
    for (const t of lista()) {
      const ths = celdas(t);
      const visto = anchos.get(t) ?? [];
      // Se mide con ancho automático para no fijar el reparto del espacio sobrante.
      t.style.width = 'auto';
      ths.forEach((th, i) => {
        const w = th.offsetWidth;
        if (w > (visto[i] ?? 0)) visto[i] = w;
      });
      t.style.width = '';
      ths.forEach((th, i) => {
        if (visto[i]) th.style.minWidth = `${visto[i]}px`;
      });
      anchos.set(t, visto);
    }
  }

  watch(clave, () => {
    anchos.clear();
    for (const t of lista()) celdas(t).forEach((th) => (th.style.minWidth = ''));
  });
  onMounted(ajustar);
  onUpdated(ajustar);
}

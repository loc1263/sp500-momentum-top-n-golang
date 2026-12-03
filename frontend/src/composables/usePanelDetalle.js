// Detalle del Panel SP500 elegido en el hash de la dirección (panel-ficha.html#AAPL, panel-cartera.html#warren-buffett): baja el archivo
// de ese detalle cada vez que el hash cambia y descarta la respuesta si cambió mientras bajaba.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { ref, shallowRef, watch } from 'vue';
import { useRoute } from 'vue-router';
import { fetchJSON } from '../lib/fetch-json.js';
import { claveHash } from '../lib/panel.js';

// rutaDe(clave) da la ruta del JSON; extra son otros archivos que se piden junto con él (p. ej. las fechas del eje de tiempo).
export function usePanelDetalle({ rutaDe, mayusculas, extra = [] }) {
  const route = useRoute();
  const datos = shallowRef(null);
  const adicionales = shallowRef([]);
  const cargado = ref(false);

  async function cargar() {
    const clave = claveHash(route.hash, mayusculas);
    cargado.value = false;
    const [d, ...otros] = clave ? await Promise.all([fetchJSON(rutaDe(clave)), ...extra.map((r) => fetchJSON(r))]) : [null];
    if (clave !== claveHash(route.hash, mayusculas)) return; // el hash cambió mientras bajaba
    datos.value = d;
    adicionales.value = otros;
    cargado.value = true;
  }

  watch(() => route.hash, cargar, { immediate: true });
  return { datos, adicionales, cargado };
}

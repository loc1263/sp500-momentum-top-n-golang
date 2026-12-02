// Ficha de la empresa del hash de la ruta: pide empresas/<TICKER>.json (un archivo por empresa, ya formateado por Go) cada vez que el
// hash cambia y recuerda el ejercicio elegido en los diagramas de flujos.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { computed, ref, shallowRef, watch } from 'vue';
import { useRoute } from 'vue-router';
import { fetchJSON } from '../lib/fetch-json.js';
import { claveEmpresa } from '../lib/empresa.js';

export function useEmpresa(titulo) {
  const route = useRoute();
  const c = shallowRef(null);
  const loaded = ref(false);
  const fy = ref(0); // posición del ejercicio elegido en los diagramas de flujos
  const year = computed(() => c.value?.Flows?.Years?.[fy.value] ?? {});

  async function load() {
    const key = claveEmpresa(route.hash);
    loaded.value = false;
    const ficha = key ? await fetchJSON(`empresas/${key}.json`) : null;
    if (key !== claveEmpresa(route.hash)) return; // el hash cambió mientras bajaba
    c.value = ficha;
    fy.value = 0;
    loaded.value = true;
  }

  watch(() => route.hash, load, { immediate: true });
  // El título lo pisa usePage al llegar la página: se reasigna cuando cambia la ficha o el título base.
  watch(() => [c.value, titulo()], ([ficha, base]) => ficha && (document.title = `${ficha.Ticker} · ${base}`), { flush: 'post' });
  return { c, loaded, fy, year, load };
}

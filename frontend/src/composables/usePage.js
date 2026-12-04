// Datos de página: baja data/<página>.json (lo escribe topwx site) y deja la cáscara (título, pestañas, pie) en un estado compartido
// que lee AppShell. Estados: cargando, error, missing (Body es el mensaje con el comando a correr) y listo.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

import { onUnmounted, provide, ref, shallowRef } from 'vue';
import { fetchJSON } from '../lib/fetch-json.js';
import { fijarMeta } from '../lib/meta.js';

// La cáscara de la página que se ve; se conserva mientras baja la siguiente para que el encabezado no parpadee.
export const shell = shallowRef(null);

export function usePage(nombre) {
  const page = shallowRef(null);
  const state = ref('loading');
  let vivo = true;
  onUnmounted(() => (vivo = false));

  const cargar = () => {
    state.value = 'loading';
    fetchJSON(`data/${nombre}.json`).then((d) => {
      if (!vivo) return;
      if (!d) {
        shell.value = null;
        state.value = 'error';
        return;
      }
      page.value = d;
      shell.value = d;
      fijarMeta({ titulo: d.DocTitle, descripcion: d.Sub });
      state.value = d.Page === 'missing' ? 'missing' : 'ready';
    });
  };
  // PageGate lo usa para el botón «Reintentar».
  provide('reintentar', cargar);
  cargar();

  return { page, state };
}

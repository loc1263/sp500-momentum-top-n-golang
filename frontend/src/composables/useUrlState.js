// Estado de la vista en la dirección (?clave=valor): se puede compartir y recargar. Se usa replace, así «atrás» vuelve a la página anterior.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

import { ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';

// cambios: { clave: valor | null }; null quita el parámetro. Conserva el hash y los demás parámetros.
export function fijarQuery(router, route, cambios) {
  const query = { ...route.query };
  let hay = false;
  for (const [k, v] of Object.entries(cambios)) {
    if (v === null || v === undefined) {
      if (k in query) {
        delete query[k];
        hay = true;
      }
    } else if (query[k] !== v) {
      query[k] = v;
      hay = true;
    }
  }
  if (hay) router.replace({ query, hash: route.hash });
}

// ref de texto atada a un parámetro; con el valor por defecto el parámetro no aparece.
export function useParamUrl(clave, defecto = '') {
  const route = useRoute();
  const router = useRouter();
  const inicial = route.query[clave];
  const valor = ref(typeof inicial === 'string' ? inicial : defecto);
  watch(valor, (x) => fijarQuery(router, route, { [clave]: x === defecto ? null : x }));
  return valor;
}

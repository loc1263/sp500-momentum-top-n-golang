// Vista del Lab: pide lab/<vista>/<universo>-<años>.json con la clave del hash (lab-backtest.html#200-10) o, sin hash o si no existe, la
// de por defecto (lab/default.json). Los selectores de período y universo solo cambian el hash.
//
// Fecha: 2026-11-27

import { ref, shallowRef, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { fetchJSON } from '../lib/fetch-json.js';

const hashDe = (route) => {
  const t = route.hash.replace(/^#/, '');
  try {
    return decodeURIComponent(t);
  } catch {
    return t;
  }
};

export function useLab(view) {
  const route = useRoute();
  const router = useRouter();
  const p = shallowRef(null);
  const term = ref(null);
  const cterm = ref(null);
  const loaded = ref(false);

  async function load() {
    const hash = hashDe(route);
    let d = /^[A-Za-z0-9._-]+$/.test(hash) ? await fetchJSON(`lab/${view}/${hash}.json`) : null;
    if (!d) {
      const def = (await fetchJSON('lab/default.json'))?.default;
      d = def ? await fetchJSON(`lab/${view}/${def}.json`) : null;
    }
    if (hash !== hashDe(route)) return; // el hash cambió mientras bajaba
    p.value = d;
    term.value = d?.Terms?.find((t) => t.Selected)?.Months ?? null;
    cterm.value = d?.Charts?.find((c) => c.Selected)?.Months ?? null;
    loaded.value = true;
  }

  watch(() => route.hash, load, { immediate: true });
  const go = (key) => router.replace({ hash: `#${key}` });

  return { p, term, cterm, loaded, go };
}

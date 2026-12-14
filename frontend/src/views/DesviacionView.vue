<!-- Canal de desviación estándar: regresión lineal con bandas de ±1 a ±4σ para el S&P 500, los ETF y el IPSA. -->
<!-- Los datos salen de public/desviacion/<universo>/ (topwx desviacion); la vista baja el índice del universo y la serie del instrumento elegido. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed, nextTick, reactive, ref, shallowRef, watch } from 'vue';
import PageGate from '../components/PageGate.vue';
import Pager from '../components/Pager.vue';
import { useColumnasEstables } from '../composables/useColumnasEstables.js';
import { usePage } from '../composables/usePage.js';
import { htmlLimpio } from '../lib/sanitize.js';
import { BANDAS, PAG, claseBanda, claseCelda, claveZ, columnas, datosCaja, filtrar, fmt, historiaCorta, HORIZONTES, ordenar, senal, svgCanal, textoNumerico, zbar } from '../lib/desviacion.js';
import { fetchJSON } from '../lib/fetch-json.js';

const { page, state: estadoPagina } = usePage('desviacion');

const universo = ref('');
const U = shallowRef(null); // universo cargado: { rows, etf, moneda, N, generado, id }
const estado = ref('Cargando…');
const sel = ref('');
const serie = shallowRef(null);
const orden = reactive({ k: 'z', dir: 1 });
const pg = ref(0);
const f = reactive({ q: '', sector: '', banda: '', sig: '', alcista10: false, alcista5: false, alcista3: false, alcista1: false });
const tabla = ref(null);
const detalle = ref(null);
useColumnasEstables(tabla, () => U.value?.id);
let cargaId = 0;
let universoId = 0;

const etf = computed(() => !!U.value?.etf);
const noun = computed(() => (etf.value ? 'ETF' : 'acciones'));
const cols = computed(() => (U.value ? columnas(U.value.etf, U.value.moneda) : []));
const sectores = computed(() => [...new Set((U.value?.rows ?? []).map((r) => r.sector))].sort());
const filas = computed(() => (U.value ? ordenar(filtrar(U.value.rows, f), orden.k, orden.dir) : []));
const pagina = computed(() => Math.min(pg.value, Math.max(1, Math.ceil(filas.value.length / PAG)) - 1));
const visibles = computed(() => filas.value.slice(pagina.value * PAG, (pagina.value + 1) * PAG));
const filaSel = computed(() => U.value?.rows.find((x) => x.ticker === sel.value));

const zk = computed(() => claveZ(etf.value));
const completas = computed(() => {
  const ok = U.value.rows.filter((r) => !historiaCorta(r, 10));
  return ok.length ? ok : U.value.rows;
});
const barata = computed(() => completas.value.reduce((a, b) => (b[zk.value] < a[zk.value] ? b : a), completas.value[0]));
const cortas = computed(() => U.value.rows.filter((r) => historiaCorta(r, 10)).length);
const c10 = computed(() => U.value.rows.filter((r) => senal(r, 10)));
const c5 = computed(() => U.value.rows.filter((r) => senal(r, 5)));
const c3 = computed(() => U.value.rows.filter((r) => senal(r, 3)));
const c1 = computed(() => U.value.rows.filter((r) => senal(r, 1)));
const cualquiera = computed(() => U.value.rows.filter((r) => HORIZONTES.some((h) => senal(r, h))));
const tarjetas = computed(() => [
  ['', 'Universo analizado', U.value.rows.length, `${noun.value} con historia suficiente${cortas.value ? `; ${cortas.value} con historia corta no cuentan en los horizontes que no alcanzan` : ''}`],
  ['c10', '-3σ a 10 años', c10.value.length, `${noun.value} tocando la banda inferior`],
  ['c5', '-3σ a 5 años', c5.value.length, `${noun.value} tocando la banda inferior`],
  ['c3', '-3σ a 3 años', c3.value.length, `${noun.value} tocando la banda inferior`],
  ['c1', '-3σ a 1 año', c1.value.length, `${noun.value} tocando la banda inferior`],
  ['barata', 'Más barata hoy', barata.value.ticker, `${etf.value ? 'z log' : 'z'} ${fmt(barata.value[zk.value])} a 10 años`],
]);

const mostrar = async (ticker, desplazar = true) => {
  if (!U.value.rows.some((x) => x.ticker === ticker)) return;
  const id = ++cargaId;
  const s = await fetchJSON(`desviacion/${U.value.id}/series/${encodeURIComponent(ticker)}.json`);
  if (id !== cargaId) return;
  sel.value = ticker;
  serie.value = s;
  await nextTick();
  fijarDetalle(false);
  if (desplazar) {
    await nextTick();
    detalle.value?.scrollIntoView?.({ behavior: 'smooth', block: 'start' });
  }
};

// Fija la altura del detalle mientras llega la serie nueva para que la página no se acorte y vuelva a crecer.
const fijarDetalle = (fijar) => {
  if (detalle.value) detalle.value.style.minHeight = fijar ? `${detalle.value.offsetHeight}px` : '';
};

async function cargar(id) {
  universo.value = id;
  const mia = ++universoId;
  estado.value = 'Cargando…';
  fijarDetalle(true);
  const datos = await fetchJSON(`desviacion/${id}/index.json`);
  if (mia !== universoId) return;
  estado.value = datos ? '' : 'No se pudo cargar este universo.';
  if (!datos) {
    U.value = null;
    fijarDetalle(false);
    return;
  }
  U.value = datos;
  Object.assign(orden, { k: claveZ(datos.etf), dir: 1 });
  pg.value = 0;
  Object.assign(f, { q: '', sector: '', banda: '', sig: '', alcista10: false, alcista5: false, alcista3: false, alcista1: false });
  sel.value = '';
  serie.value = null;
  mostrar(cualquiera.value.length ? cualquiera.value[0].ticker : barata.value.ticker, false);
}

watch(
  () => page.value,
  (p) => {
    const u = p?.Body?.Universos;
    if (!u?.length || universo.value) return;
    cargar((u.find((x) => x.Selected) ?? u[0]).ID);
  },
  { immediate: true },
);
watch(f, () => (pg.value = 0));

const verTabla = () => tabla.value?.scrollIntoView?.({ behavior: 'smooth', block: 'start' });

function kpi(k) {
  if (k === 'barata') return mostrar(barata.value.ticker);
  Object.assign(f, { q: '', sector: '', banda: '', alcista10: false, alcista5: false, sig: k });
  pg.value = 0;
  nextTick(verTabla);
}

function ordenarPor(k) {
  Object.assign(orden, { k, dir: orden.k === k ? -orden.dir : 1 });
  pg.value = 0;
}

function ir(go) {
  const ultima = Math.max(0, Math.ceil(filas.value.length / PAG) - 1);
  pg.value = { first: 0, prev: pagina.value - 1, next: pagina.value + 1, last: ultima }[go];
  nextTick(() => tabla.value?.scrollIntoView?.({ block: 'start' }));
}

const seniales = (r) => HORIZONTES.map((h) => (datosCaja(r, h).z <= -3 ? `${h}a ${fmt(datosCaja(r, h).z)}` : '')).filter(Boolean).join(' · ');
</script>

<template>
  <PageGate :page="page" :state="estadoPagina">
    <div id="dv">
      <div class="controls">
        <div id="dv-universos" class="seg" role="tablist" aria-label="Universo">
          <button
            v-for="u in page.Body.Universos"
            :key="u.ID"
            type="button"
            role="tab"
            :data-u="u.ID"
            :aria-selected="String(universo === u.ID)"
            :class="universo === u.ID ? 'active' : null"
            @click="cargar(u.ID)"
          >{{ u.Label }}</button>
        </div>
        <span v-if="estado" id="dv-estado" class="muted">{{ estado }}</span>
        <span v-else-if="U" id="dv-sello" class="muted">Datos al <b>{{ U.generado }}</b> · <b>{{ U.rows.length }}</b> {{ noun }} · canal de <b>{{ U.N }}</b> sesiones<template v-if="U.moneda === 'CLP'"> · precios en pesos chilenos</template></span>
      </div>

      <div v-if="U" id="dv-contenido">
        <div id="dv-kpis" class="cards">
          <button v-for="[k, t, n, d] in tarjetas" :key="k || 'todo'" type="button" :class="['item', 'dv-kpi', { bad: k.startsWith('c') }]" :data-k="k" @click="kpi(k)"><strong>{{ t }}</strong><span class="dv-n">{{ n }}</span><span class="muted">{{ d }}</span></button>
        </div>

        <h3 class="dv-h">Señales de compra · tocan -3σ o -4σ</h3>
        <p class="muted">Instrumentos cuyo precio de hoy está en -3σ o más abajo en el canal de 10, 5, 3 o 1 año. Haga clic para ver sus gráficos.</p>
        <div id="dv-chips" class="dv-chips">
          <template v-if="cualquiera.length">
            <button v-for="r in cualquiera" :key="r.ticker" type="button" :class="['dv-chip', { on: r.ticker === sel }]" :data-t="r.ticker" @click="mostrar(r.ticker)"><b>{{ r.ticker }}</b><small>{{ seniales(r) }}</small></button>
          </template>
          <p v-else class="muted">Hoy {{ etf ? 'ningún ETF' : 'ninguna acción' }} toca -3σ en ningún canal (10, 5, 3 y 1 año).</p>
        </div>

        <h3 class="dv-h">Instrumento seleccionado</h3>
        <div id="dv-detalle" ref="detalle">
          <div v-if="filaSel" class="dv-par">
            <div v-for="h in HORIZONTES" :key="h" class="dv-caja">
              <div class="dv-caja-top">
                <div><div class="dv-cap">Canal de {{ h }} {{ h === 1 ? 'año' : 'años' }}</div><strong class="dv-tk">{{ filaSel.ticker }}</strong> <span>{{ filaSel.name }}</span></div>
                <span :class="['pill', claseBanda(datosCaja(filaSel, h).banda)]">{{ datosCaja(filaSel, h).banda }}</span>
              </div>
              <p class="muted dv-meta">{{ filaSel.sector }} · Tendencia {{ fmt(datosCaja(filaSel, h).pendiente, 1) }}% anual<template v-if="datosCaja(filaSel, h).bajista"> · <b class="dv-dn">▼ bajista</b></template><template v-if="datosCaja(filaSel, h).corta"> · historia corta ({{ filaSel.sesiones }} sesiones)</template></p>
              <div class="dv-stats">
                <div><span>Precio</span><b>{{ fmt(filaSel.close) }}</b></div>
                <div><span>z</span><b :class="datosCaja(filaSel, h).z <= -3 ? 'neg' : ''">{{ fmt(datosCaja(filaSel, h).z) }}</b></div>
                <div><span>Banda -3σ</span><b>{{ datosCaja(filaSel, h).m3 > 0 ? fmt(datosCaja(filaSel, h).m3) : '—' }}</b></div>
                <div><span>Banda -4σ</span><b>{{ datosCaja(filaSel, h).m4 > 0 ? fmt(datosCaja(filaSel, h).m4) : '—' }}</b></div>
              </div>
              <div v-if="serie" v-html="htmlLimpio(svgCanal(serie, filaSel.ticker, h))"></div>
              <p v-else class="muted">No se pudo cargar el gráfico.</p>
              <p class="dv-leyenda muted"><span><i class="l-precio"></i>Precio</span><span><i class="l-reg"></i>Regresión</span><span><i class="l-ambar"></i>-1σ / -2σ</span><span><i class="l-rojo"></i>-3σ / -4σ</span><span><i class="l-verde"></i>+1σ / +2σ</span><span><i class="l-azul"></i>+3σ / +4σ</span></p>
            </div>
          </div>
        </div>

        <h3 class="dv-h">Ranking completo</h3>
        <p class="muted">De más barato a más caro según z a 10 años (z log en ETF). Haga clic en un encabezado para ordenar y en una fila para ver su canal.</p>
        <div class="controls">
          <label class="grow">Buscar
            <input id="dv-q" v-model="f.q" type="search" placeholder="Ticker o nombre">
          </label>
          <label>Sector<select id="dv-fs" v-model="f.sector"><option value="">Todos {{ etf ? 'las categorías' : 'los sectores' }}</option><option v-for="s in sectores" :key="s" :value="s">{{ s }}</option></select></label>
          <label>Banda<select id="dv-fb" v-model="f.banda"><option value="">Todas las bandas</option><option v-for="b in BANDAS" :key="b">{{ b }}</option></select></label>
          <label>Señal
            <select id="dv-fm" v-model="f.sig">
              <option value="">Todas las señales</option>
              <option value="c10">-3σ a 10 años</option>
              <option value="c5">-3σ a 5 años</option>
              <option value="c3">-3σ a 3 años</option>
              <option value="c1">-3σ a 1 año</option>
              <option value="any">-3σ a cualquier plazo</option>
            </select>
          </label>
          <label class="dv-ck"><input id="dv-fd" v-model="f.alcista10" type="checkbox"> Solo alcista 10 años</label>
          <label class="dv-ck"><input id="dv-fd5" v-model="f.alcista5" type="checkbox"> Solo alcista 5 años</label>
          <label class="dv-ck"><input id="dv-fd3" v-model="f.alcista3" type="checkbox"> Solo alcista 3 años</label>
          <label class="dv-ck"><input id="dv-fd1" v-model="f.alcista1" type="checkbox"> Solo alcista 1 año</label>
        </div>
        <div class="wrap">
          <table id="dv-tabla" ref="tabla">
            <thead>
              <tr>
                <th v-for="c in cols" :key="c[0]" :class="c[2] ? null : 'r'" :aria-sort="orden.k === c[0] ? (orden.dir > 0 ? 'ascending' : 'descending') : 'none'"><button type="button" class="sort" :data-k="c[0]" @click="ordenarPor(c[0])">{{ c[1] }}<span class="arrow">{{ orden.k === c[0] ? (orden.dir > 0 ? ' ▲' : ' ▼') : '' }}</span></button></th>
              </tr>
            </thead>
            <tbody>
              <template v-if="visibles.length">
                <tr v-for="r in visibles" :key="r.ticker" :data-t="r.ticker" :class="r.ticker === sel ? 'marked' : null" @click="mostrar(r.ticker)">
                  <td v-for="c in cols" :key="c[0]" :class="claseCelda(r, c)">
                    <span v-if="c[0] === 'banda'" :class="['pill', claseBanda(r.banda)]">{{ r.banda }}</span>
                    <span v-else-if="['z', 'z5', 'z3', 'z1'].includes(c[0])" class="dv-zc">{{ fmt(r[c[0]]) }}<span class="dv-zb"><i :style="`${zbar(r[c[0]]).lado}:50%;width:${zbar(r[c[0]]).ancho}%;background:${zbar(r[c[0]]).color}`"></i></span></span>
                    <template v-else-if="c[2]">{{ r[c[0]] }}</template>
                    <template v-else-if="c[0] === 'rank'">{{ r.rank }}</template>
                    <template v-else>{{ textoNumerico(r, c[0]) }}</template>
                    <template v-if="c[0] === 'ticker' && r.bajista"> <span class="dv-dn" title="Tendencia bajista">▼</span></template>
                  </td>
                </tr>
              </template>
              <tr v-else><td :colspan="cols.length">Sin resultados para estos filtros.</td></tr>
            </tbody>
          </table>
        </div>
        <Pager id="dv-pager" label="Páginas de la tabla" :page="pagina" :size="PAG" :total="filas.length" @go="ir" />

        <details class="dv-nota">
          <summary>Cómo leer esta sección</summary>
          <p v-if="U.moneda === 'CLP'" id="dv-nota-clp"><b>IPSA:</b> precios y capitalización en pesos chilenos (CLP), de Yahoo Finance (bolsa de Santiago). La lista de acciones es fija (<code>backend/internal/desviacion/ipsa_lista.csv</code>) y se actualiza a mano cuando cambia la composición del índice, normalmente cada enero. Varias acciones tienen poca liquidez y los precios ajustados pueden mostrar saltos.</p>
          <p v-if="U.etf" id="dv-nota-etf"><b>ETF:</b> los índices crecen de forma exponencial, por eso el ranking se ordena por <b>z log</b> y la banda lineal puede engañar. Las señales -3σ son raras en índices amplios. Bonos y materias primas pueden pasar años sin tendencia o cambiar de régimen, así que su canal es menos fiable. La lista es la misma de «ETFs por gestora» (iShares, Vanguard, SPDR, Invesco y Schwab, los que tienen historia suficiente) y se renueva con cada corrida; incluye ETF apalancados e inversos, cuyo precio decae por el rebalanceo diario y no sigue una tendencia estable, así que su canal no es interpretable.</p>
          <p>Regresión lineal del cierre ajustado de las últimas 2500 sesiones (≈10 años), con bandas a ±1, ±2, ±3 y ±4 desviaciones estándar de los residuos (como el indicador de TradingView, escala lineal). <b>z</b> = (precio − línea) / σ.</p>
          <p><b>Dist. -3σ / -4σ %</b>: cuánto debe moverse el precio para tocar la banda; negativo = tiene que caer, positivo = ya está por debajo de la banda; «—» = la banda cae bajo 0.</p>
          <p><b>z 5a</b>, <b>z 3a</b> y <b>z 1a</b> son el mismo cálculo con solo los últimos 5, 3 y 1 años (≈1250, 750 y 250 sesiones), cada uno con su propia regresión y bandas. <b>z log</b> repite el cálculo en escala logarítmica, más justo para acciones que crecieron mucho.</p>
          <p>La marca <span class="dv-dn">▼</span> junto al ticker señala una regresión con pendiente negativa: estar en -3σ puede reflejar una caída estructural y no solo un precio bajo. Las acciones con menos de 500 sesiones no se incluyen; las de menos de 2500 usan lo disponible.</p>
          <p><b>Aviso:</b> esta sección es solo informativa y educativa. No constituye asesoría financiera ni recomendación de compra o venta. Depende de datos de terceros (Yahoo Finance) y el desempeño pasado no garantiza resultados futuros.</p>
        </details>
      </div>
    </div>
  </PageGate>
</template>

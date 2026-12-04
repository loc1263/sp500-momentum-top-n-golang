<!-- Grafo: relaciones entre empresas tecnológicas de EE. UU. (suministra, invierte, compite) dibujadas en un canvas interactivo. -->
<!-- Los datos salen de public/grafo/grafo.json (tools/grafo/grafo_tech.py); el panel es Vue y el dibujo vive en lib/grafo.js. -->
<!-- Autor: Luis Oyanader C + Claude -->
<!-- Fecha: 2026-12-01 -->
<script setup>
import { computed, onMounted, onUnmounted, ref, shallowRef, toRaw, watch } from 'vue';
import { usePage } from '../composables/usePage.js';
import { fetchJSON } from '../lib/fetch-json.js';
import { TIPOS, crearGrafo, infoSectores } from '../lib/grafo.js';
import { safeUrl } from '../lib/safe.js';

usePage('grafo');

const lienzo = ref(null);
const DATOS = shallowRef(null);
const estado = ref('Cargando…');
const detalle = shallowRef(null);

const vista = ref('grafo');
const tipos = ref(Object.keys(TIPOS));
const fuentes = ref([]);
const sectores = ref([]);
const umbral = ref(0);
const marcar = ref(true);

const info = computed(() => (DATOS.value ? infoSectores(DATOS.value) : { sectores: [], colorSector: {} }));
const nota = computed(() => {
  const C = DATOS.value?.cuello;
  return C
    ? `Empresa con al menos ${C.dependientes} clientes visibles, de los cuales al menos ${C.sin_alternativa} ` +
        `(y ${Math.round(C.fraccion * 100)} % o más) no tienen otro proveedor de su mismo sector. Depende de las fuentes activas.`
    : '';
});

let grafo = null;
let vivo = true;

const opciones = () => ({
  vista: vista.value, tipos: [...toRaw(tipos.value)], fuentes: [...toRaw(fuentes.value)], sectores: [...toRaw(sectores.value)], umbral: Number(umbral.value), marcar: marcar.value,
});
watch([vista, tipos, fuentes, sectores, umbral, marcar], () => grafo?.actualizar(opciones()), { deep: true });

onMounted(async () => {
  const d = await fetchJSON('grafo/grafo.json');
  if (!vivo) return;
  if (!d) {
    estado.value = 'No se pudo cargar grafo/grafo.json. Ejecute python tools/grafo/grafo_tech.py y vuelva a armar el sitio.';
    return;
  }
  estado.value = '';
  DATOS.value = d;
  fuentes.value = d.fuentes.filter((f) => f.activa).map((f) => f.id);
  sectores.value = infoSectores(d).sectores;
  umbral.value = d.umbral;
  grafo = crearGrafo(lienzo.value, d, { onDetalle: (x) => (detalle.value = x) });
});

// Al salir de la vista se cancela la animación y se quitan los listeners del canvas.
onUnmounted(() => {
  vivo = false;
  grafo?.destruir();
  grafo = null;
});

const lista = (arr) => (arr.length ? arr.join(', ') : '—');
const recorte = (t) => `“${t.slice(0, 260)}${t.length > 260 ? '…' : ''}”`;
</script>

<template>
  <div id="grafo" class="grafo">
    <div class="grafo-lienzo"><canvas id="grafo-c" ref="lienzo" aria-label="Grafo de relaciones entre empresas"></canvas><p id="grafo-estado" class="grafo-estado muted">{{ estado }}</p></div>
    <aside class="grafo-panel">
      <h3>Vista</h3>
      <label><input v-model="vista" type="radio" name="vista" value="grafo"> Grafo (enlaces dibujados)</label>
      <label><input v-model="vista" type="radio" name="vista" value="burbujas"> Burbujas (tamaño = conexiones)</label>
      <label><input v-model="vista" type="radio" name="vista" value="burbujas3d"> Burbujas 3D</label>
      <h3>Tipo de enlace</h3>
      <div id="grafo-tipos">
        <label v-for="(t, k) in TIPOS" :key="k"><input v-model="tipos" type="checkbox" :value="k"> <span class="sw" :style="`background:${t.color}33;border-color:${t.color}`"></span>{{ t.txt }}</label>
      </div>
      <h3>Mostrar enlaces de</h3>
      <div id="grafo-fuentes">
        <label v-for="f in DATOS?.fuentes ?? []" :key="f.id"><input v-model="fuentes" type="checkbox" :value="f.id"> <span class="sw" :style="`background:${f.color}33;border-color:${f.color}`"></span>{{ f.txt }}</label>
      </div>
      <h3>Confianza mínima (10-K y 8-K) <span id="grafo-umbralv" class="muted">{{ DATOS ? umbral : '' }}</span></h3>
      <input id="grafo-umbral" v-model="umbral" type="range" min="0" max="12" step="1" aria-label="Confianza mínima">
      <h3>Cuellos de botella</h3>
      <label><input id="grafo-marcar" v-model="marcar" type="checkbox"> <span class="sw ring"></span>Marcar con anillo rojo</label>
      <p id="grafo-cuellonota" class="nota">{{ nota }}</p>
      <h3>Sector</h3>
      <div id="grafo-sectores">
        <label v-for="s in info.sectores" :key="s"><input v-model="sectores" type="checkbox" :value="s"> <span class="sw" :style="`background:${info.colorSector[s]}33;border-color:${info.colorSector[s]}`"></span>{{ s }}</label>
      </div>
      <h3>Detalle</h3>
      <div id="grafo-detalle">
        <p v-if="!detalle" class="nota">Pasa el cursor sobre una empresa o arrástrala.</p>
        <template v-else>
          <p><b>{{ detalle.nombre }}</b> ({{ detalle.tk }}){{ detalle.us ? '' : ' · no cotiza en EE. UU.' }}<br>{{ detalle.sector }}</p>
          <p><b>Proveedores:</b> {{ lista(detalle.proveedores) }}</p><p><b>Clientes:</b> {{ lista(detalle.clientes) }}</p>
          <p><b>Invierte en:</b> {{ lista(detalle.invierte) }}</p><p><b>Recibe inversión de:</b> {{ lista(detalle.recibe) }}</p>
          <p><b>Competidores:</b> {{ lista(detalle.rivales) }}</p><p><b>Acuerdos con:</b> {{ lista(detalle.acuerdos) }}</p>
          <p v-if="detalle.cuello"><b class="cuello">Cuello de botella:</b> {{ detalle.cuello.dep }} clientes visibles, {{ detalle.cuello.sinAlt }} sin proveedor alternativo en su sector</p>
          <template v-if="detalle.evidencias.length">
            <h3>Evidencia</h3>
            <p v-for="(e, i) in detalle.evidencias" :key="i">
              <b>{{ e.de }} {{ e.flecha ? '→' : '–' }} {{ e.a }}</b> ({{ e.tipo }}, {{ e.fuente }}{{ e.confianza == null ? '' : ', confianza ' + e.confianza }})
              <template v-if="e.doc"> · <a :href="safeUrl(e.doc.url)" target="_blank" rel="noopener noreferrer">{{ e.doc.doc }} {{ e.doc.form }} {{ e.doc.fecha }}</a><br>{{ recorte(e.doc.frase) }}</template>
              <template v-else> · sin documento de respaldo</template>
            </p>
          </template>
        </template>
      </div>
      <p class="nota">Borde punteado: no cotiza en EE. UU. Los enlaces de 10-K, 13F y 8-K provienen de documentos de la SEC (últimos 3 años); los de «Memoria de Claude» no tienen documento y están apagados por defecto. Las empresas sin enlaces visibles no se dibujan. No es un listado exhaustivo: los informes casi nunca nombran a sus clientes.</p>
    </aside>
  </div>
</template>

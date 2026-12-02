// Cursor y cuadro de valores de los gráficos de capital: al mover el mouse sobre el SVG marca la fecha más cercana y lista el valor
// de cada serie visible. Usa los datos incrustados en data-chart (escalas y puntos), sin dependencias. initChart activa un gráfico y
// devuelve la función que quita sus listeners; LabChart la llama cada vez que cambia el HTML y al desmontarse.
//
// Fecha: 2026-11-20

const W = 800, H = 280;
const NS = 'http://www.w3.org/2000/svg';
const usd = new Intl.NumberFormat('es-AR', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const day = (d) => Date.parse(`${d}T00:00:00Z`) / 864e5;

const activos = new WeakMap();

// Quita los listeners de un gráfico activado y permite activarlo de nuevo.
export function disposeChart(chart) {
  activos.get(chart)?.();
}

export function initChart(chart) {
  if (chart.dataset.ready) return () => disposeChart(chart);
  chart.dataset.ready = '1';
  const ac = new AbortController();
  const { signal } = ac;
  const dispose = () => {
    ac.abort();
    delete chart.dataset.ready;
    activos.delete(chart);
  };
  activos.set(chart, dispose);
  const c = JSON.parse(chart.dataset.chart);
  const svg = chart.querySelector('svg');
  const tip = chart.querySelector('.tip');
  const dates = [...new Set(c.s.flatMap((s) => s.p.map((p) => p[0])))].sort();
  if (!dates.length) return dispose;
  const x = (d) => c.ml + ((day(d) - c.x0) / (c.x1 - c.x0 || 1)) * c.iw;
  const y = (v) => c.mt + c.ih - ((v - c.y0) / (c.y1 - c.y0 || 1)) * c.ih;

  const layer = document.createElementNS(NS, 'g');
  svg.appendChild(layer);

  function clear() {
    layer.replaceChildren();
    tip.hidden = true;
  }

  svg.addEventListener('pointerleave', clear, { signal });
  svg.addEventListener('pointermove', (e) => {
    const box = svg.getBoundingClientRect();
    const px = ((e.clientX - box.left) / box.width) * W;
    const target = c.x0 + ((px - c.ml) / c.iw) * (c.x1 - c.x0);
    const date = dates.reduce((a, b) => (Math.abs(day(b) - target) < Math.abs(day(a) - target) ? b : a), dates[0]);
    layer.replaceChildren();
    const line = document.createElementNS(NS, 'line');
    line.setAttribute('class', 'cursor');
    Object.entries({ x1: x(date), x2: x(date), y1: c.mt, y2: c.mt + c.ih }).forEach(([k, v]) => line.setAttribute(k, v));
    layer.appendChild(line);
    tip.replaceChildren();
    const head = document.createElement('strong');
    head.textContent = date;
    tip.appendChild(head);
    for (const s of c.s) {
      const p = s.p.find((q) => q[0] === date);
      if (!p) continue;
      const dot = document.createElementNS(NS, 'circle');
      Object.entries({ cx: x(date), cy: y(p[1]), r: 4 }).forEach(([k, v]) => dot.setAttribute(k, v));
      dot.style.fill = s.c;
      layer.appendChild(dot);
      const row = document.createElement('div');
      const swatch = document.createElement('span');
      swatch.className = 'dot';
      swatch.style.background = s.c;
      row.append(swatch, `${s.n}: ${usd.format(p[1])}`);
      tip.appendChild(row);
    }
    tip.hidden = false;
    // En píxeles reales: en pantallas angostas el SVG se encoge y el cuadro (ancho fijo) no debe salirse del gráfico
    const bw = chart.clientWidth;
    const left = (x(date) / W) * bw + 12;
    tip.style.left = `${Math.max(4, left + tip.offsetWidth > bw - 4 ? (x(date) / W) * bw - tip.offsetWidth - 12 : left)}px`;
  }, { signal });
  return dispose;
}

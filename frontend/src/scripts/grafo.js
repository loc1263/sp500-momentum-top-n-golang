// Grafo de relaciones entre empresas tecnológicas: baja grafo/grafo.json y lo dibuja en un canvas con tres vistas
// (grafo con enlaces, burbujas y burbujas 3D), filtros por tipo, fuente, confianza y sector, y detalle con la evidencia.
// Los colores de texto y fondo salen de las variables CSS del sitio, así que sigue el tema claro/oscuro.
// Portado de Cadena_Suministros/grafo_tech.plantilla.html.
//
// Fecha: 2026-11-28

import { fetchJSON } from './fetch-json.js';

const TIPOS = {
  suministra: { txt: 'Suministra a', color: '#534AB7', flecha: true },
  invierte: { txt: 'Invierte en', color: '#0F6E56', flecha: true },
  acuerdo: { txt: 'Acuerdo con', color: '#BA7517', flecha: false },
  compite: { txt: 'Compite con', color: '#A32D2D', flecha: false, dash: [5, 4] },
};
const PALETA = ['#534AB7', '#0F6E56', '#BA7517', '#A32D2D', '#185FA5', '#993556', '#3B6D11', '#5F5E5A', '#854F0B', '#0E7490', '#C2410C', '#6D28D9', '#DB2777'];
const FUENTE_TXT = '12px system-ui, -apple-system, "Segoe UI", Roboto, Arial, sans-serif';
const ROJO = '#c8202d';

const $ = (id) => document.getElementById(id);
const esc = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
const urlSegura = (u) => (/^https?:\/\//i.test(u) ? esc(u) : '#');

// t > 0 aclara el color hacia blanco; t < 0 lo oscurece hacia negro.
function mezclar(hex, t) {
  const v = parseInt(hex.slice(1), 16);
  const destino = t > 0 ? 255 : 0;
  const k = Math.abs(t);
  const canal = (d) => Math.round(((v >> d) & 255) * (1 - k) + destino * k);
  return `rgb(${canal(16)},${canal(8)},${canal(0)})`;
}

// Cuello de botella: X tiene al menos `dependientes` clientes visibles y, de ellos, una fracción mínima no tiene otro
// proveedor de su mismo sector entre los enlaces visibles. Solo cuenta lo que muestran las fuentes activas.
export function calcularCuellos(vis, cfg) {
  const clientesDe = new Map();
  const provDe = new Map();
  const conjunto = (m, k) => m.get(k) || m.set(k, new Set()).get(k);
  for (const e of vis) {
    if (e.t !== 'suministra') continue;
    conjunto(clientesDe, e.a).add(e.b);
    conjunto(provDe, e.b).add(e.a);
  }
  const res = new Map();
  for (const [x, clientes] of clientesDe) {
    let sinAlt = 0;
    for (const c of clientes) if ([...provDe.get(c)].every((p) => p === x || p.s !== x.s)) sinAlt++;
    if (clientes.size >= cfg.dependientes && sinAlt >= cfg.sin_alternativa && sinAlt / clientes.size >= cfg.fraccion) {
      res.set(x, { dep: clientes.size, sinAlt });
    }
  }
  return res;
}

export async function iniciar() {
  const estado = $('grafo-estado');
  const DATOS = await fetchJSON('grafo/grafo.json');
  if (!DATOS) {
    estado.textContent = 'No se pudo cargar grafo/grafo.json. Ejecute python tools/grafo/grafo_tech.py y vuelva a armar el sitio.';
    return;
  }
  estado.textContent = '';

  const cv = $('grafo-c');
  const ctx = cv.getContext('2d');
  const sectores = [...new Set(DATOS.nodos.map((n) => n.s))];
  const colorSector = Object.fromEntries(sectores.map((s, i) => [s, PALETA[i % PALETA.length]]));
  const UMBRALIZADAS = new Set(DATOS.umbralizadas);
  const NOMBRE_FUENTE = Object.fromEntries(DATOS.fuentes.map((f) => [f.id, f.txt]));
  const activos = {
    tipos: new Set(Object.keys(TIPOS)),
    sectores: new Set(sectores),
    fuentes: new Set(DATOS.fuentes.filter((f) => f.activa).map((f) => f.id)),
  };

  let umbral = DATOS.umbral;
  let vista = 'grafo';
  let marcarCuellos = true;
  let conectados = new Set();
  let cuellos = new Map();
  let grados = new Map();
  let foco = null;
  let arrastre = null;
  let energia = 1;
  let W = 0;
  let H = 0;
  let dpr = 1;
  let tema = { fg: '#202b4d', muted: '#526a9d' };

  const enBurbujas = () => vista !== 'grafo';
  // En pantallas chicas todo se encoge (repulsión, largo de enlaces y radios) para que los nodos quepan sin amontonarse.
  const escala = () => Math.max(0.45, Math.min(1, Math.min(W, H) / 650));
  const pasa = (s, v) => activos.fuentes.has(s) && (!UMBRALIZADAS.has(s) || v.p >= umbral);

  const nodos = DATOS.nodos.map((n) => ({ ...n, x: 0, y: 0, vx: 0, vy: 0, r: 9, fijo: false }));
  const porId = Object.fromEntries(nodos.map((n) => [n.id, n]));
  const enlaces = DATOS.enlaces.map((e) => ({ ...e, a: porId[e.o], b: porId[e.d] }));
  const enlaceVisible = (e) =>
    Object.entries(e.src).some(([s, v]) => pasa(s, v)) && activos.tipos.has(e.t) && activos.sectores.has(e.a.s) && activos.sectores.has(e.b.s);

  // Cada sector tiene un ancla en un círculo para que los grupos se separen.
  const anclas = Object.fromEntries(sectores.map((s, i) => [s, (i / sectores.length) * Math.PI * 2]));

  function leerTema() {
    const css = getComputedStyle(document.documentElement);
    tema = { fg: css.getPropertyValue('--fg').trim() || tema.fg, muted: css.getPropertyValue('--muted').trim() || tema.muted };
  }

  function ajustar(inicial) {
    dpr = window.devicePixelRatio || 1;
    const nuevoW = cv.clientWidth;
    const nuevoH = cv.clientHeight;
    if (!nuevoW || !nuevoH) return;
    const antesW = W;
    const antesH = H;
    W = nuevoW;
    H = nuevoH;
    cv.width = W * dpr;
    cv.height = H * dpr;
    if (inicial) {
      nodos.forEach((n) => {
        const t = anclas[n.s] + (Math.random() - 0.5) * 0.8;
        n.x = W / 2 + Math.cos(t) * W * 0.3;
        n.y = H / 2 + Math.sin(t) * H * 0.3;
      });
    } else if (antesW && antesH) {
      nodos.forEach((n) => {
        n.x *= W / antesW;
        n.y *= H / antesH;
      });
    }
    energia = 1;
  }

  function objetivoRadios() {
    if (!enBurbujas()) {
      const k = Math.max(0.7, escala());
      return (n) => (9 + Math.sqrt(grados.get(n) || 0) * 2.2) * k;
    }
    let suma = 0;
    for (const n of nodos) if (conectados.has(n)) suma += grados.get(n) || 0;
    const k = Math.sqrt((0.42 * W * H) / (Math.PI * Math.max(1, suma)));
    const tope = Math.min(W, H) * 0.22;
    return (n) => Math.min(tope, Math.max(13, k * Math.sqrt(grados.get(n) || 0)));
  }

  function fisicaGrafo(vis) {
    const k = escala();
    for (const a of vis) {
      for (const b of vis) {
        if (a === b) continue;
        const dx = a.x - b.x;
        const dy = a.y - b.y;
        const d2 = dx * dx + dy * dy + 40;
        const f = (1800 * k * k) / d2;
        const d = Math.sqrt(d2);
        a.vx += (dx / d) * f;
        a.vy += (dy / d) * f;
      }
      const t = anclas[a.s];
      const r = Math.min(W, H) * 0.32;
      a.vx += (W / 2 + Math.cos(t) * r - a.x) * 0.004;
      a.vy += (H / 2 + Math.sin(t) * r - a.y) * 0.004;
    }
    for (const e of enlaces) {
      if (!enlaceVisible(e)) continue;
      const dx = e.b.x - e.a.x;
      const dy = e.b.y - e.a.y;
      const d = Math.hypot(dx, dy) || 1;
      const f = (d - (e.t === 'compite' ? 160 : 110) * k) * 0.006;
      e.a.vx += (dx / d) * f;
      e.a.vy += (dy / d) * f;
      e.b.vx -= (dx / d) * f;
      e.b.vy -= (dy / d) * f;
    }
  }

  function fisicaBurbujas(vis) {
    for (const a of vis) {
      a.vx += (W / 2 - a.x) * 0.0025 + (Math.random() - 0.5) * 0.08;
      a.vy += (H / 2 - a.y) * 0.0025 + (Math.random() - 0.5) * 0.08;
    }
    for (let pasada = 0; pasada < 2; pasada++) {
      for (let i = 0; i < vis.length; i++) {
        for (let j = i + 1; j < vis.length; j++) {
          const a = vis[i];
          const b = vis[j];
          const dx = b.x - a.x;
          const dy = b.y - a.y;
          const d = Math.hypot(dx, dy) || 0.01;
          const minimo = a.r + b.r + 2;
          if (d >= minimo) continue;
          const empuje = (minimo - d) / 2;
          const ux = dx / d;
          const uy = dy / d;
          if (!a.fijo) {
            a.x -= ux * empuje;
            a.y -= uy * empuje;
          }
          if (!b.fijo) {
            b.x += ux * empuje;
            b.y += uy * empuje;
          }
        }
      }
    }
  }

  function paso() {
    const visibles = enlaces.filter(enlaceVisible);
    conectados = new Set(visibles.flatMap((e) => [e.a, e.b]));
    cuellos = calcularCuellos(visibles, DATOS.cuello);
    grados = new Map();
    for (const e of visibles) for (const n of [e.a, e.b]) grados.set(n, (grados.get(n) || 0) + 1);
    const objetivo = objetivoRadios();
    for (const n of nodos) n.r += (objetivo(n) - n.r) * 0.2;
    const vis = nodos.filter((n) => conectados.has(n));
    if (enBurbujas()) fisicaBurbujas(vis);
    else fisicaGrafo(vis);
    for (const n of vis) {
      if (n.fijo) {
        n.vx = n.vy = 0;
        continue;
      }
      n.vx *= 0.82;
      n.vy *= 0.82;
      n.x = Math.max(n.r, Math.min(W - n.r, n.x + n.vx * energia));
      n.y = Math.max(n.r, Math.min(H - n.r, n.y + n.vy * energia));
    }
    energia = Math.max(0.15, energia * 0.995);
  }

  // Relleno de esfera sobre el círculo ya trazado: gradiente al 50 % de opacidad con luz arriba a la izquierda,
  // sombra proyectada y brillo; el borde y el brillo quedan opacos para que se lea como vidrio.
  function esfera(n, c) {
    const { x, y, r } = n;
    ctx.save();
    ctx.globalAlpha *= 0.5;
    ctx.shadowColor = 'rgba(0,0,0,.28)';
    ctx.shadowBlur = r * 0.45;
    ctx.shadowOffsetY = r * 0.16;
    const g = ctx.createRadialGradient(x - r * 0.35, y - r * 0.4, r * 0.08, x, y, r);
    g.addColorStop(0, mezclar(c, 0.55));
    g.addColorStop(0.5, c);
    g.addColorStop(1, mezclar(c, -0.4));
    ctx.fillStyle = g;
    ctx.fill();
    ctx.restore();
    const brillo = ctx.createRadialGradient(x - r * 0.38, y - r * 0.45, 0, x - r * 0.38, y - r * 0.45, r * 0.42);
    brillo.addColorStop(0, 'rgba(255,255,255,.65)');
    brillo.addColorStop(1, 'rgba(255,255,255,0)');
    ctx.beginPath();
    ctx.arc(x - r * 0.38, y - r * 0.45, r * 0.42, 0, Math.PI * 2);
    ctx.fillStyle = brillo;
    ctx.fill();
    ctx.beginPath();
    ctx.arc(x, y, r, 0, Math.PI * 2);
  }

  function dibujar() {
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, W, H);
    const vecinos = foco
      ? new Set(enlaces.filter((e) => enlaceVisible(e) && (e.a === foco || e.b === foco)).flatMap((e) => [e.a, e.b]))
      : null;

    for (const e of enlaces) {
      if (!enlaceVisible(e)) continue;
      if (enBurbujas() && !(foco && (e.a === foco || e.b === foco))) continue;
      const t = TIPOS[e.t];
      const resaltado = !foco || e.a === foco || e.b === foco;
      ctx.globalAlpha = resaltado ? (foco ? 0.95 : 0.4) : 0.05;
      ctx.strokeStyle = ctx.fillStyle = t.color;
      ctx.lineWidth = foco && resaltado ? 1.8 : 1;
      ctx.setLineDash(t.dash || []);
      const dx = e.b.x - e.a.x;
      const dy = e.b.y - e.a.y;
      const d = Math.hypot(dx, dy) || 1;
      const ux = dx / d;
      const uy = dy / d;
      const x2 = e.b.x - ux * (e.b.r + 2);
      const y2 = e.b.y - uy * (e.b.r + 2);
      ctx.beginPath();
      ctx.moveTo(e.a.x + ux * e.a.r, e.a.y + uy * e.a.r);
      ctx.lineTo(x2, y2);
      ctx.stroke();
      if (t.flecha) {
        ctx.setLineDash([]);
        ctx.beginPath();
        ctx.moveTo(x2, y2);
        ctx.lineTo(x2 - ux * 8 - uy * 3.5, y2 - uy * 8 + ux * 3.5);
        ctx.lineTo(x2 - ux * 8 + uy * 3.5, y2 - uy * 8 - ux * 3.5);
        ctx.closePath();
        ctx.fill();
      }
    }
    ctx.setLineDash([]);

    ctx.font = FUENTE_TXT;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    for (const n of nodos) {
      if (!conectados.has(n)) continue;
      const c = colorSector[n.s];
      const opaco = !vecinos || n === foco || vecinos.has(n);
      ctx.globalAlpha = opaco ? 1 : 0.12;
      if (marcarCuellos && cuellos.has(n)) {
        ctx.beginPath();
        ctx.arc(n.x, n.y, n.r + 4, 0, Math.PI * 2);
        ctx.strokeStyle = ROJO;
        ctx.lineWidth = 2.5;
        ctx.stroke();
      }
      ctx.beginPath();
      ctx.arc(n.x, n.y, n.r, 0, Math.PI * 2);
      if (vista === 'burbujas3d') esfera(n, c);
      else {
        ctx.fillStyle = c + (enBurbujas() ? 'd9' : '40');
        ctx.fill();
      }
      ctx.strokeStyle = c;
      ctx.lineWidth = n === foco ? 2.5 : 1.2;
      ctx.setLineDash(n.us ? [] : [3, 3]);
      ctx.stroke();
      ctx.setLineDash([]);
      const rotulo = n.tk.length > 5 ? n.n.split(' ')[0] : n.tk;
      if (enBurbujas()) {
        const tam = Math.max(9, Math.min(n.r * 0.5, 24));
        const grande = n.r > 26;
        ctx.fillStyle = vista === 'burbujas3d' ? tema.fg : '#fff';
        ctx.font = `600 ${tam}px system-ui, -apple-system, "Segoe UI", Roboto, Arial, sans-serif`;
        ctx.fillText(rotulo, n.x, n.y - (grande ? tam * 0.45 : 0));
        if (grande) {
          ctx.font = `${Math.max(9, tam * 0.6)}px system-ui, -apple-system, "Segoe UI", Roboto, Arial, sans-serif`;
          ctx.fillText(`${grados.get(n) || 0} enlaces`, n.x, n.y + tam * 0.6);
        }
        ctx.font = FUENTE_TXT;
      } else {
        ctx.fillStyle = tema.fg;
        ctx.fillText(rotulo, n.x, n.y);
        if (n === foco || n.r > 14) {
          ctx.fillStyle = tema.muted;
          ctx.fillText(n.n, n.x, n.y + n.r + 9);
        }
      }
    }
    ctx.globalAlpha = 1;
  }

  function bucle() {
    paso();
    dibujar();
    requestAnimationFrame(bucle);
  }

  // Detalle de la empresa bajo el cursor: proveedores, clientes, inversiones, rivales, acuerdos y evidencia.
  const textoCuello = (n) =>
    cuellos.has(n)
      ? `<p><b class="cuello">Cuello de botella:</b> ${cuellos.get(n).dep} clientes visibles, ${cuellos.get(n).sinAlt} sin proveedor alternativo en su sector</p>`
      : '';

  function evidencias(vis, n) {
    const filas = [];
    for (const e of vis) {
      if (e.a !== n && e.b !== n) continue;
      for (const [s, v] of Object.entries(e.src)) {
        if (!pasa(s, v)) continue;
        const x = v.ev[0];
        const quien = `<b>${esc(e.a.tk)} ${TIPOS[e.t].flecha ? '→' : '–'} ${esc(e.b.tk)}</b> (${e.t}, ${esc(NOMBRE_FUENTE[s])}${v.p == null ? '' : ', confianza ' + v.p})`;
        filas.push(
          x
            ? `<p>${quien} · <a href="${urlSegura(x.url)}" target="_blank" rel="noopener">${esc(x.doc)} ${esc(x.form)} ${esc(x.fecha)}</a><br>“${esc(x.frase.slice(0, 260))}${x.frase.length > 260 ? '…' : ''}”</p>`
            : `<p>${quien} · sin documento de respaldo</p>`,
        );
      }
    }
    return filas.length ? '<h3>Evidencia</h3>' + filas.slice(0, 8).join('') : '';
  }

  function detalle(n) {
    const el = $('grafo-detalle');
    if (!n) {
      el.innerHTML = '<p class="nota">Pasa el cursor sobre una empresa o arrástrala.</p>';
      return;
    }
    const lista = (arr) => (arr.length ? arr.map((x) => esc(x.tk)).join(', ') : '—');
    const vis = enlaces.filter(enlaceVisible);
    const otro = (e) => (e.a === n ? e.b : e.a);
    const prov = vis.filter((e) => e.t === 'suministra' && e.b === n).map((e) => e.a);
    const cli = vis.filter((e) => e.t === 'suministra' && e.a === n).map((e) => e.b);
    const inv = vis.filter((e) => e.t === 'invierte' && e.a === n).map((e) => e.b);
    const invd = vis.filter((e) => e.t === 'invierte' && e.b === n).map((e) => e.a);
    const rival = vis.filter((e) => e.t === 'compite' && (e.a === n || e.b === n)).map(otro);
    const acu = vis.filter((e) => e.t === 'acuerdo' && (e.a === n || e.b === n)).map(otro);
    el.innerHTML = `<p><b>${esc(n.n)}</b> (${esc(n.tk)})${n.us ? '' : ' · no cotiza en EE. UU.'}<br>${esc(n.s)}</p>
      <p><b>Proveedores:</b> ${lista(prov)}</p><p><b>Clientes:</b> ${lista(cli)}</p>
      <p><b>Invierte en:</b> ${lista(inv)}</p><p><b>Recibe inversión de:</b> ${lista(invd)}</p>
      <p><b>Competidores:</b> ${lista(rival)}</p><p><b>Acuerdos con:</b> ${lista(acu)}</p>${textoCuello(n)}${evidencias(vis, n)}`;
  }

  // Cursor, arrastre y toque con eventos de puntero.
  function nodoEn(px, py) {
    let mejor = null;
    for (const n of nodos) if (conectados.has(n) && Math.hypot(n.x - px, n.y - py) <= n.r + 3) mejor = n;
    return mejor;
  }
  function pos(ev) {
    const r = cv.getBoundingClientRect();
    return [ev.clientX - r.left, ev.clientY - r.top];
  }
  function enfocar(n) {
    if (n !== foco) {
      foco = n;
      detalle(n);
    }
  }
  cv.addEventListener('pointerdown', (ev) => {
    const n = nodoEn(...pos(ev));
    if (!n) return;
    arrastre = n;
    n.fijo = true;
    energia = 1;
    cv.setPointerCapture(ev.pointerId);
    enfocar(n);
  });
  const soltar = () => {
    if (arrastre) {
      arrastre.fijo = false;
      arrastre = null;
    }
  };
  // El lienzo deja pasar el scroll vertical con el dedo; solo si el toque cae sobre una empresa se bloquea para poder arrastrarla.
  cv.addEventListener('touchstart', (ev) => {
    const t = ev.touches[0];
    if (t && nodoEn(...pos(t))) ev.preventDefault();
  }, { passive: false });
  cv.addEventListener('pointerup', soltar);
  cv.addEventListener('pointercancel', soltar);
  cv.addEventListener('pointermove', (ev) => {
    const [x, y] = pos(ev);
    if (arrastre) {
      arrastre.x = x;
      arrastre.y = y;
    }
    const n = arrastre || nodoEn(x, y);
    cv.style.cursor = n ? 'grab' : 'default';
    if (ev.pointerType !== 'touch' || arrastre) enfocar(n);
  });
  cv.addEventListener('pointerleave', () => {
    if (!arrastre && !matchMedia('(pointer: coarse)').matches) enfocar(null);
  });

  // Controles del panel.
  function filtro(contenedor, items, set) {
    const cont = $(contenedor);
    for (const [clave, txt, color] of items) {
      const l = document.createElement('label');
      l.innerHTML = `<input type="checkbox" ${set.has(clave) ? 'checked' : ''}> <span class="sw" style="background:${color}33;border-color:${color}"></span>${esc(txt)}`;
      l.querySelector('input').addEventListener('change', (ev) => {
        if (ev.target.checked) set.add(clave);
        else set.delete(clave);
        energia = 1;
        if (foco) detalle(foco);
      });
      cont.appendChild(l);
    }
  }
  filtro('grafo-tipos', Object.entries(TIPOS).map(([k, t]) => [k, t.txt, t.color]), activos.tipos);
  filtro('grafo-fuentes', DATOS.fuentes.map((f) => [f.id, f.txt, f.color]), activos.fuentes);
  filtro('grafo-sectores', sectores.map((s) => [s, s, colorSector[s]]), activos.sectores);

  const barra = $('grafo-umbral');
  const valor = $('grafo-umbralv');
  barra.value = umbral;
  valor.textContent = umbral;
  barra.addEventListener('input', () => {
    umbral = +barra.value;
    valor.textContent = umbral;
    energia = 1;
    if (foco) detalle(foco);
  });
  document.querySelectorAll('input[name="vista"]').forEach((r) =>
    r.addEventListener('change', () => {
      if (r.checked) {
        vista = r.value;
        energia = 1;
      }
    }),
  );
  $('grafo-marcar').addEventListener('change', (ev) => {
    marcarCuellos = ev.target.checked;
  });
  const C = DATOS.cuello;
  $('grafo-cuellonota').textContent =
    `Empresa con al menos ${C.dependientes} clientes visibles, de los cuales al menos ${C.sin_alternativa} ` +
    `(y ${Math.round(C.fraccion * 100)} % o más) no tienen otro proveedor de su mismo sector. Depende de las fuentes activas.`;

  leerTema();
  new MutationObserver(leerTema).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  new ResizeObserver(() => ajustar(false)).observe(cv.parentElement);
  ajustar(true);
  bucle();
}

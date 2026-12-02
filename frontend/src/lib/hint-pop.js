// Globo de ayuda para pantallas táctiles: las ayudas (?) y los puntos de color llevan su texto en title, que el tacto no muestra;
// un toque lo abre en un globo. Se instala una sola vez para toda la app.
//
// Fecha: 2026-11-19

export function instalarGlobo() {
  let pop = null;
  const close = () => {
    pop?.remove();
    pop = null;
  };
  const onClick = (e) => {
    const t = e.target.closest?.('.hint, .dotv');
    const again = pop && pop.dataset.for === t?.title;
    close();
    if (!t?.title || again || !window.matchMedia('(hover: none)').matches) return;
    pop = document.createElement('div');
    pop.className = 'hint-pop';
    pop.setAttribute('role', 'status');
    pop.dataset.for = t.title;
    pop.textContent = t.title;
    document.body.append(pop);
    const r = t.getBoundingClientRect();
    pop.style.left = `${Math.max(12, Math.min(r.left, window.innerWidth - pop.offsetWidth - 12))}px`;
    pop.style.top = `${r.bottom + 6 + pop.offsetHeight > window.innerHeight ? r.top - pop.offsetHeight - 6 : r.bottom + 6}px`;
  };
  document.addEventListener('click', onClick);
  window.addEventListener('scroll', close, { passive: true });
  return () => {
    close();
    document.removeEventListener('click', onClick);
    window.removeEventListener('scroll', close);
  };
}

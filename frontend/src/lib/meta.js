// Metadatos de la página actual (título, description y og:*): cada vista los fija al cargar sus datos.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

function meta(atributo, nombre, contenido) {
  let el = document.head.querySelector(`meta[${atributo}="${nombre}"]`);
  if (!el) {
    el = document.createElement('meta');
    el.setAttribute(atributo, nombre);
    document.head.appendChild(el);
  }
  el.setAttribute('content', contenido);
}

export function fijarMeta({ titulo, descripcion }) {
  if (titulo) {
    document.title = titulo;
    meta('property', 'og:title', titulo);
  }
  if (descripcion) {
    meta('name', 'description', descripcion);
    meta('property', 'og:description', descripcion);
  }
}

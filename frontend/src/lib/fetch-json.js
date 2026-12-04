// Baja un JSON de public/ (ruta relativa a la raíz del sitio) y lo recuerda mientras la página siga abierta. null si no existe o falla
// (el fallo no se recuerda, así un reintento vuelve a pedirlo).
//
// Fecha: 2026-11-27

const cache = new Map();

export const fetchJSON = (url) => {
  if (!cache.has(url)) {
    cache.set(
      url,
      fetch(import.meta.env.BASE_URL + url)
        .then((r) => (r.ok ? r.json() : null))
        .catch(() => null)
        .then((d) => {
          if (d === null) cache.delete(url);
          return d;
        }),
    );
  }
  return cache.get(url);
};

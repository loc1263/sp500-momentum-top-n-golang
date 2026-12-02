// Clave de la ficha de una empresa a partir del hash (empresa.html#AAPL). Misma regla que companyKey en Go: mayúsculas y lo raro
// reemplazado por «_».
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

export const claveEmpresa = (hash) => {
  let t = hash.replace(/^#/, '');
  try {
    t = decodeURIComponent(t);
  } catch {}
  return t.toUpperCase().replace(/[^A-Za-z0-9._-]/g, '_');
};

// Enlaces seguros: los hrefs vienen de JSON ajeno al código, así que solo se aceptan relativos o http(s).
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-01

// Relativo o http(s): nunca javascript: ni data:.
export const safeHref = (u) => (/^[a-z][a-z0-9+.-]*:/i.test(u) && !/^https?:/i.test(u) ? '#' : u);

// Solo http(s).
export const safeUrl = (u) => (/^https?:\/\//i.test(u) ? u : '#');

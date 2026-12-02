# Frontend (Vue + Vite)

SPA de Vue 3 (Composition API, JavaScript) con vue-router y Vite. Los datos de cada página los genera el backend (`topwx site`, o el final de
`topwx pipeline`) en `public/data/<página>.json` y el resto de `public/` (`empresas/<TICKER>.json`, `lab/<vista>/<clave>.json`, `tablas/`,
`visor/`, `desviacion/`, `evaluador.xlsx`); no se versionan (salvo `public/grafo/grafo.json`). Cada vista baja su JSON al abrirse.

```
npm install
npm run dev        # http://localhost:5173
npm run build      # frontend/dist
npm run preview
npm test           # vitest + jsdom + @vue/test-utils (src/**/*.test.js)
```

- Rutas: las mismas direcciones `.html` de siempre (`visor.html`, `empresa.html#AAPL`, `lab-backtest.html#200-10`...), así los enlaces que arma Go
  siguen valiendo. El hash lleva el estado (ticker, clave del Lab). `lab.html` redirige a `lab-backtest.html`. La lista de páginas está en `src/pages.js`.
- Al construir, un plugin de `vite.config.js` copia `dist/index.html` a un `.html` por ruta y a `404.html`, para que abrir o recargar una dirección
  responda 200 en GitHub Pages.
- `SITE_BASE=/<repo> npm run build` publica bajo una subruta (GitHub Pages).
- `src/views`: una vista por página; `src/components`: cáscara (`AppShell`), tablas (`DataTable`...) y piezas del Lab; `src/composables`: datos de página,
  tema, empresa y Lab; `src/lib`: lógica sin Vue (tablas, Visor, desviación, grafo en canvas, gráficos, enlaces); los tests van junto (`*.test.js`).
- `src/styles/site.css`: estilos y temas; las reglas para móvil (≤ 640 px) están en los bloques `@media`. El sitio debe verse bien en PC y smartphones.
- Sin saltos de diseño: lo que carga tarde reserva su espacio (`scrollbar-gutter`, `.page` de alto mínimo con el pie al fondo, `thead.sin-datos` en las tablas,
  alturas mínimas en la cáscara, el detalle de Desviación y el panel del Grafo) y `useColumnasEstables` evita que las columnas se corran al paginar o filtrar.

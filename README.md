# sp500-momentum-top-n-golang

**Momentum y Scores.** Estrategia de momentum sobre el S&P 500: cada N meses se compran, con ponderación igual, las N
acciones que más subieron en los últimos N meses. El proyecto muestra qué elegiría hoy esa estrategia en un sitio web
estático. Además rankea ETFs y acciones con un modelo por score, para EE. UU.

**Ver el sitio: https://loc1263.github.io/sp500-momentum-top-n-golang/** (se actualiza solo cada día hábil).

> **Aviso:** es una herramienta de análisis, no una recomendación de inversión. No incluye comisiones ni impuestos y tiene
> sesgos de datos (ver [Limitaciones](TECHNICAL.md#limitaciones)).

## Qué incluye

La barra de pestañas tiene nueve grupos: **Momentum** (Top actual), **ETFs**, **Acciones por score**, **Análisis fundamental** (Evaluador de empresas), **Visor**, **Sectores**, **Panel SP500**, **Desviación estándar** y **Grafo**.

- **Top actual**: las N acciones líderes hoy, con suplentes, cambios y próximo rebalanceo.
- **ETFs por gestora**: los ETFs de iShares, Vanguard, SPDR, Invesco y Schwab, con momentum y calidad (costo y tamaño).
- **Modelo por score (EEUU)**: score de momentum, de salud financiera y técnico para cada acción del S&P 500, y Markowitz sobre las mejores.
- **Evaluador de empresas**: análisis fundamental propio de cada acción del S&P 500 (rentabilidad, crecimiento, caja, deuda, valoración, tendencia y comparación con competidores), con un veredicto por categoría. Es independiente de los scores.
- **Visor**: rendimientos de 1 a 12 meses y de 1 a 5 años, Sharpe, beta, caída máxima y comparación contra SPY de las acciones de EE. UU. con capitalización mayor a 100 B y de los 300 ETFs de mayor AUM, con búsqueda, filtros y orden por columna, fila marcada con un clic y descarga en CSV.
  Incluye la tabla **Más de 50 años**: acciones de EE. UU. de empresas fundadas hace más de 50 años, con ticker, sector, año de fundación, el rendimiento de cada uno de los últimos 5 años calendario y el anualizado y acumulado a 5 años.
- **Sectores**: los 11 ETF sectoriales SPDR. Muestra la señal de rotación mensual (los 4 con mejor retorno de los últimos 12 meses cerrados, contra la posición del cierre anterior: MANTENER o ROTAR, y la fecha de la próxima revisión) y el seguimiento de tendencia: retorno a 5 y 20 días frente a hace 5 y 20 días, y retorno de la última semana o desde una fecha elegida, siempre contra el SPY. Lo calcula `topwx sector` (paso opcional del pipeline).
- **Panel SP500**: calidad, valor, riesgo y carteras de gestores de las empresas del S&P 500, con precios de Yahoo Finance y estados financieros de la SEC (10-K y 10-Q). Tiene cinco pestañas: **Resumen**; **Screening** (cada métrica de calidad y de valor como percentil dentro de su sector, con un puntaje y alertas de valores extremos); **Riesgo y retorno** (CAGR, volatilidad, Sharpe, caída máxima, beta, correlaciones entre sectores y extremos de Sharpe); **Empresas** (búsqueda, filtro por sector y descarga de los datos) con una **ficha** por empresa (valoración y calidad frente a la mediana de su sector, precio, fundamentales trimestrales, comparables y gestores que la tienen); y **Carteras 13F** de 12 gestores conocidos (consenso, compras y ventas del trimestre, y una página por gestor). Lo calcula `topwx panel` (paso opcional del pipeline) y requiere el contacto que exige la SEC en la variable `SEC_USER_AGENT`. Es un proyecto migrado de Rust, Python y Astro a Go y Vue.
- **Desviación estándar**: canal de regresión lineal del precio con bandas a ±1, ±2, ±3 y ±4 desviaciones estándar (como el indicador de TradingView), en ventanas de 10, 5, 3 y 1 año, para el S&P 500, los ETF de «ETFs por gestora» y el IPSA de Chile. Muestra el resumen, las señales (precio en -3σ o -4σ), el gráfico de cada canal y el ranking completo con filtros y orden por columna. Lo calcula `topwx desviacion` (paso opcional del pipeline).
- **Grafo**: relaciones entre unas 90 empresas tecnológicas de EE. UU. (quién suministra a quién, quién invierte en quién y quién compite con quién), con vistas de grafo y burbujas, filtros por tipo, fuente, confianza y sector, marca de cuellos de botella y la frase del documento de la SEC que respalda cada enlace. Los datos los actualiza solo cada lunes el workflow `grafo.yml` (descarga de la SEC, validación de calidad y nueva publicación); a mano: `python tools/grafo/actualizar.py`, que requiere la variable `SEC_USER_AGENT`.
- **About**: tarjetas que explican los conceptos (momentum, Sharpe, Markowitz, mínima varianza, scores...), las fuentes y los límites.

## Requisitos

- [Go](https://go.dev/dl/) 1.26 o superior
- [Node.js](https://nodejs.org/) 22.12 o superior (para armar el sitio con Vite)
- Conexión a internet

## Cómo ejecutarlo

```
git clone https://github.com/loc1263/sp500-momentum-top-n-golang.git
cd sp500-momentum-top-n-golang/backend
```

**1. Generar los datos** (la primera vez tarda varios minutos; luego solo actualiza lo que falta)

```
go run ./cmd/topwx pipeline
```

El pipeline termina dejando en `frontend/` (app Vue con Vite, en la raíz del repositorio) los datos de cada página. Con `--skip-site` no los genera.
`go run ./cmd/topwx site` los regenera a partir de los JSON de `backend/output/`, sin volver a descargar nada.

**2. Abrir la web**

```
cd ../frontend
npm install        # solo la primera vez
npm run dev        # desarrollo: http://localhost:4321
```

Para el sitio estático final: `npm run build` (queda en `frontend/dist`) y `npm run preview` para verlo. Para actualizar los resultados, repita el paso 1.

## Problemas frecuentes

| Síntoma | Solución |
|---|---|
| Una página dice «No se pudo cargar el JSON...» o «Sin Top actual» | Falta el paso 1: ejecute `go run ./cmd/topwx pipeline` en `backend/` y vuelva a generar el sitio |
| El navegador no abre `localhost` | Use `http://127.0.0.1:4321` o elija otro puerto con `npm run dev -- --port 3000` |
| Errores `TOP-NET-...` durante la descarga | Suelen ser límites de Yahoo Finance o de red; reintente más tarde |

## Más información

- [`TECHNICAL.md`](TECHNICAL.md): cómo funciona, comandos y opciones, modelo por score, configuración, base de datos,
  códigos de error, estructura y tests.
- [`backend/README.md`](backend/README.md): paquetes del backend y rendimiento.

Los datos vienen de Yahoo Finance (vía [`gohoo`](https://github.com/loc1263/gohoo)), de
[`hanshof/sp500_constituents`](https://github.com/hanshof/sp500_constituents) y de Wikipedia. Proyecto de uso personal
y educativo.

## Licencia

[MIT](LICENSE)

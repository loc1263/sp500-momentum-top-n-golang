# Backend en Go

Backend en Go. Usa un `config.toml`,
una base SQLite y los JSON de datos (`output/`) con los que genera el sitio estático; los datos de Yahoo Finance salen de [gohoo](https://github.com/loc1263/gohoo).

## Requisitos

- [Go](https://go.dev/dl/) 1.26 o superior (sin cgo: SQLite es [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)).
- Conexión a internet para las descargas.

## Cómo ejecutarlo

Desde esta carpeta (las rutas del `config.toml` son relativas a ella):

```
go build -o bin/topwx ./cmd/topwx    # bin/topwx.exe en Windows (bin/ está ignorada por git)
./bin/topwx pipeline                # todo: Top actual, ETFs, modelo por score, evaluador, JSON, sitio estático y limpieza
```

o sin compilar: `go run ./cmd/topwx pipeline`.

| Comando | Opciones |
|---|---|
| `topwx pipeline` | `[--no-cache] [--tests] [--skip-...]` |
| `topwx actual` | `[--months N] [--top-n N] [--large-cap] [--min-cap-billions N] [--no-cache]` |
| `topwx etfq` | `[--top-n N]` |
| `topwx quant` | `[--no-cache]` |
| `topwx evaluator` | `[--no-cache]` |
| `topwx visor` | |
| `topwx desviacion` | |
| `topwx sector` | |
| `topwx panel` | `[precios] [sec] [indicadores] [carteras] [analisis] [--simbolos A,B] [--limite N] [--anios N]` |
| `topwx export` | |
| `topwx prune` | |

Todos aceptan `--config otro.toml` y `--help`. `--tests` corre `go test ./...` antes del pipeline.

La base y los logs quedan en `backend/data/` y `backend/log/`; el binario compilado, en `backend/bin/`. Lo que se versiona
en git vive en `backend/history/`: el historial (`history.json`).

## Estructura

```
cmd/topwx            punto de entrada: los comandos
internal/config     config.toml tipado (claves desconocidas = TOP-CFG-004)
internal/errs       catálogo de códigos TOP-XXX-NNN
internal/console    resumen del Top actual y de cada etapa del Panel (el log y la salida genérica vienen de gologx)
internal/db         SQLite: migraciones (PRAGMA user_version) y metadatos de caché
internal/repo       todo el SQL del proyecto
internal/yahoo      gohoo con ritmo de requests, reintentos ante rate limit y clasificación de errores
internal/market     composición del S&P 500 (CSV + Wikipedia), precios, acciones en circulación y universos
internal/engine     matriz de precios con ventanas O(1) y ranking por retorno
internal/actual     Top actual y rotación
internal/etf        score de momentum ajustado por riesgo de un ETF (lo usa etfq)
internal/etfq       ETFs de iShares, Vanguard, SPDR, Invesco y Schwab: momentum y calidad (TER y AUM)
internal/quant      scores de momentum, salud y técnico, Markowitz (puntos interiores) y el JSON del modelo
internal/evaluator  evaluador de empresas: análisis fundamental del S&P 500 (propio, solo usa gohoo y la lista de tickers)
internal/desviacion canal de desviación estándar (regresión y bandas ±1..±4σ) del S&P 500, ETF e IPSA (propio, solo usa gohoo)
internal/sector     sectores: señal de rotación mensual y seguimiento de tendencia de los 11 ETF sectoriales SPDR (propio, solo usa gohoo)
internal/panel      Panel SP500: precios, fundamentales de la SEC, indicadores, carteras 13F y análisis (screening, riesgo, JSON del sitio); propio, usa gohoo y la API de la SEC
internal/visor      visor: rendimientos, riesgo y comparación contra SPY de acciones grandes y ETFs (propio, solo usa gohoo)
internal/report     el JSON de datos (Top actual, ETFs y modelo por score)
internal/site       datos del sitio (un JSON por página para la app Vue de ../frontend): Visor, Top actual, ETFs, Quant, Evaluador, Sectores, Panel SP500 y About
internal/xlsx       escritor mínimo de archivos .xlsx (colores y formatos de número) con solo la biblioteca estándar; lo usa el sitio
internal/history    historial del Top actual y de ETFs en JSON versionado (la base SQLite es solo caché)
internal/cleanup    limpieza de caché vencida y precios fuera de la ventana
internal/pipeline   el pipeline completo
```

## Detalles de diseño

- **Sin reportes HTML.** El sitio los reemplaza; `output/` solo guarda los JSON de datos. El Top actual imprime por consola las notas de rotación.
- **Descargas.** gohoo pide cada ticker por separado: precios con `ChartRange` ajustado por splits y dividendos, acciones en
  circulación por cotizaciones en lote (con `Info` de respaldo) y datos financieros por `Info` + `fundamentals-timeseries`.
  Las requests salen a ≈25 por segundo como máximo y, ante rate limit, gohoo reintenta 3 veces esperando 10, 20 y 40 s
  (`TOP-NET-006`).
- **Markowitz.** Cada cartera es la solución exacta de un programa cuadrático convexo (puntos interiores propios); con pesos
  empatados el orden puede cambiar.
- `TOP-NET-007` cubre cualquier error de Yahoo.

## Rendimiento

Con los datos en caché (sin descargas), sobre la base de 12 años: `actual` tarda unos 0,50 s, `quant` 2,3 s y `export` 0,39 s. Lo que lo explica:

- **SQLite en WAL con `synchronous=NORMAL`.** Sin esto, cada corrida guardada sería un `fsync`. La base sigue consistente ante
  cualquier corte; solo un corte de luz puede perder las últimas transacciones. Al lado del `.db` aparecen `-wal` y `-shm`
  mientras hay un comando abierto. Además: caché de 64 MB, archivo mapeado en memoria y temporales en RAM.
- **Ordenamiento sin reflexión** (`slices.SortStableFunc`) y **GC menos frecuente** (`GOGC=400` con tope blando de 2 GB).
- **Log a archivo con búfer** de 64 KB (los avisos y errores se vuelcan al instante) y sin armar los mensajes que nadie ve.
- **Carga parcial de precios** en `quant`: solo usa el último año, así que lee 450 días en vez de los 12 años.
- **Tickers sin acciones en circulación** (dados de baja): Yahoo no los informa; se anotan por el día en `meta` y no se
  vuelven a pedir en cada corrida (con `--no-cache` sí).

Lo que no mejoró: leer los ~1,8 millones de precios desde SQLite (≈1,3 s) lo domina el driver; leerlos en paralelo con varias
conexiones no ayudó (se pelean por los mutex del driver), así que se dejó una sola lectura. Para perfilar cualquier comando:
`TOPWX_CPUPROFILE=cpu.prof topwx actual` y `go tool pprof -top -cum topwx cpu.prof`.

## Tests

```
go test ./...
```

No usan la red: Yahoo se simula con un servidor local. Los indicadores técnicos, la media exponencial con huecos, el score
de salud, la covarianza de Ledoit-Wolf y la frontera de Markowitz se comparan contra valores de referencia calculados con herramientas
estadísticas externas (`internal/quant/testdata/reference.json`).

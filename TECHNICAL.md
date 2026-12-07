# Documentación técnica

Detalle de funcionamiento, comandos, configuración, base de datos y códigos de error de
`sp500-momentum-top-n-golang`. Para instalar y ejecutar el proyecto, ver el [README](README.md); para los paquetes del
backend y el rendimiento, [`backend/README.md`](backend/README.md).

## Cómo funciona

1. **Composición del índice (Point-in-Time).** Se descarga el CSV histórico del repositorio
   [`hanshof/sp500_constituents`](https://github.com/hanshof/sp500_constituents), que llega hasta cierta
   fecha. Lo posterior se completa con las altas y bajas de la tabla de cambios de Wikipedia
   ([Historical components of the S&P 500](https://en.wikipedia.org/wiki/Historical_components_of_the_S%26P_500)).
   La lista actual de Wikipedia se usa para verificar y para fechas posteriores al último cambio.
2. **Alias de tickers.** Las tablas usan símbolos distintos tras un renombre (por ejemplo `BK` y `BNY`);
   `[tickers.aliases]` los unifica con el símbolo vigente en Yahoo.
3. **Precios.** Se bajan con `gohoo` (precios ajustados, un ticker por request) para todos los tickers que estuvieron en el índice
   durante el histórico, en lotes de 100. Si Yahoo rechaza tickers por rate limit, se reintentan hasta 3 veces
   esperando 10, 20 y 40 s (`TOP-NET-006`); si siguen rechazados quedan sin datos y se informa como error
   (`TOP-NET-005`). Los tickers dados de baja (esperables) solo quedan en el log a nivel DEBUG y se anotan en
   `no_data_tickers`: no se vuelven a pedir hasta pasados `[data] no_data_ttl_days` días (30), ni siquiera con
   `--no-cache`.
4. **Top actual.** Se rankean las acciones del índice por retorno de los últimos N meses (N x 21 ruedas), se eligen las
   `top_n` y se mantienen N meses. El plazo sale de `[actual] months`.
5. **Caché.** Todo se guarda en SQLite. Si se vuelve a correr el mismo día se reutiliza lo descargado;
   `--no-cache` fuerza una descarga nueva, pero no repite dentro de la misma corrida lo que ya bajó (p. ej. las
   acciones en circulación), y `topwx pipeline` lo aplica solo al primer paso que descarga: los siguientes leen de
   SQLite lo que ese paso acaba de guardar. Las acciones en circulación cambian por trimestre, así que se
   reutilizan hasta `[data] shares_ttl_days` días (30 por defecto) aunque sean de otro día. Si es otro día, los
   precios se actualizan de forma incremental: solo se baja lo que falta desde la última descarga (tickers
   nuevos completos; un ticker que pagó dividendo o hizo split desde entonces se vuelve a bajar entero, porque su
   precio ajustado cambió). Una descarga completa solo ocurre con `--no-cache`, sin datos guardados o si se pide
   más histórico que el guardado (`history_years` mayor).

### Universo y capitalización

Por defecto compite todo el índice. Con `--large-cap` o `--min-cap-billions N` solo compiten las empresas con
capitalización aproximada de al menos N miles de millones de US$ (10 = large-cap + mega-cap, 200 = mega-cap).
La capitalización se aproxima con **precio de esa fecha x acciones en circulación actuales**, porque Yahoo
no entrega la serie histórica de acciones gratis. La columna `Cap. aprox.` de las tablas es solo informativa
cuando no se filtra.

### Limitaciones

- **Capitalización aproximada.** Usa las acciones en circulación de hoy, así que la capitalización de una fecha pasada es
  solo una aproximación.
- **Sin costos.** No incluye comisiones, impuestos ni deslizamiento (slippage) y asume ponderación igual.
- **Dependencias externas.** Los datos vienen de Yahoo Finance, un repositorio de GitHub y Wikipedia. Si
  cambia el formato de alguna fuente, el script avisa en el log y sigue con lo que tenga guardado en SQLite.

## Uso

Los comandos del backend se corren desde `backend/` (las rutas del config son relativas a esa carpeta). Abajo `topwx` es
`go run ./cmd/topwx` o el binario que deja `go build -o bin/topwx ./cmd/topwx`.

### Generar y abrir el sitio

El sitio tiene dos partes: Go deja los datos de cada página y una SPA de Vue 3 con Vite (`frontend/`) los baja y los pinta en el navegador.

```
topwx pipeline                          # datos + JSON + datos del sitio en ../frontend (public/data y public)
topwx site                              # regenera esos datos desde los JSON de output/ (sin descargar nada)
topwx site --out ../frontend --report output/report.json --visor output/visor.json --evaluator output/evaluator.json
cd ../frontend
npm install                             # solo la primera vez
npm run dev                             # desarrollo en http://localhost:5173
npm run build                           # SPA estática en frontend/dist (npm run preview para verla)
npm test                                # tests de la lógica y los componentes (vitest + jsdom)
```

`topwx site` (paquete `internal/site`) lee `output/report.json` (Top actual, ETFs, modelo por score y About), `output/evaluator.json`
(Evaluador) y `output/visor.json` (Visor), que dejan `topwx pipeline`, `topwx export`, `topwx evaluator` y `topwx visor`, y escribe en la app
Vue un JSON por página en `frontend/public/data/` (tablas ya formateadas, gráficos SVG y números es-AR) y, en `frontend/public/`, `empresas/<TICKER>.json`
y `evaluador.xlsx`. Si falta un JSON, esa página dice qué comando correr y el resto se genera igual. Primero hay que haber corrido
el pipeline al menos una vez. Esos datos no se versionan. La SPA (`frontend/src/views`, `components`) baja el JSON de su página y la pinta; `npm run build` copia `index.html` a un `.html` por
ruta y a `404.html` para que abrir o recargar una dirección responda 200, sin servidor, y `frontend/dist` se puede publicar en cualquier hosting estático. En una subruta (GitHub Pages) se arma con
`SITE_BASE=/<repositorio> npm run build`. Requiere Node.js 22.12 o superior.

Para no generar cientos de archivos, el evaluador no tiene una página por empresa: es una página y
Go deja los datos ya formateados en archivos JSON chicos (`empresas/<TICKER>.json`) que el navegador pide solo cuando los necesita y que la vista de Vue (`EmpresaView`) pinta en el navegador. La
empresa se elige con el hash de la dirección (`empresa.html#AAPL`). Los scripts
son módulos, así que el sitio no abre con `file://`: use `npm run preview` o un servidor estático. Sin JavaScript, ninguna página muestra contenido.

### Pipeline completo

```
cd backend
topwx pipeline                           # todo: actualiza datos, Top actual, JSON y datos del sitio (luego npm run build en frontend/)
topwx pipeline --tests          # corre antes los tests
topwx pipeline --no-cache       # descarga todo de nuevo (solo el primer paso que descarga; los demás leen lo que acaba de guardar)
topwx pipeline --skip-actual    # omite el Top actual
topwx pipeline --skip-etfq      # omite los ETFs por gestora
topwx pipeline --skip-quant     # omite el modelo por score
topwx pipeline --skip-evaluator # omite el evaluador de empresas
topwx pipeline --skip-visor     # omite el visor de acciones grandes y ETFs
topwx pipeline --skip-desviacion # omite el canal de desviación estándar
topwx pipeline --skip-sector     # omite la página Sectores
topwx pipeline --skip-panel      # omite el Panel SP500
topwx pipeline --skip-site      # no genera el sitio estático al final
```

Cada paso corre en su propio proceso y, si uno falla, se corta. Al final imprime el tiempo de cada paso.
Las excepciones son el evaluador de empresas, el visor y el canal de desviación estándar, que son pasos **opcionales**: si falla (por ejemplo por un límite de Yahoo) se avisa y el pipeline sigue, así el resto se exporta y se publica igual; el resumen lo marca como «FALLÓ (opcional, se siguió)» y el código de salida no cambia.

### Scripts sueltos

```
topwx actual                         # Top N de hoy (plazo y top_n del config)
topwx actual --months 6 --top-n 3    # otro plazo / otra cantidad
topwx actual --min-cap-billions 200  # solo mega-cap
topwx etfq                           # ETFs de iShares, Vanguard, SPDR, Invesco y Schwab: momentum y calidad
topwx prune                            # borra la caché vencida y los precios fuera de la ventana
go test ./...                                 # tests del backend
```

### Top actual (`topwx actual`)

Toma la lista actual del S&P 500 (con los alias de tickers),
calcula el retorno de las últimas N x 21 ruedas y muestra las `top_n` mejores con ponderación igual.
Usa `[actual] months` y `top_n` del `config.toml`, y acepta `--months`, `--top-n`, `--large-cap`,
`--min-cap-billions`, `--no-cache` y `--config`. Por defecto: 3 meses y 4 acciones.

Reutiliza la base `data/topwx.db`: si ya se descargaron los precios hoy, los lee de ahí y solo baja lo que
falte; si no, descarga la ventana reciente sin tocar el histórico guardado. Cada resultado se guarda en la tabla
`actual_picks`. El último dato de la ventana es el precio más reciente disponible, que durante la
rueda puede ser intradía.

Además del Top, muestra:

- **Suplentes:** los `[actual] alternates` puestos siguientes al `top_n` (4 por defecto), con el mismo criterio
  de ranking, para evaluar el reemplazo de alguna acción del top. No tienen peso asignado y no afectan
  la comparación con la corrida anterior. Se guardan en la tabla `actual_alternates`.
- **Cambios vs. la corrida anterior:** qué tickers entran, salen y se mantienen respecto de la última selección
  guardada en `actual_picks` (mismo plazo y universo).
- **Próximo rebalanceo:** el primer inicio de mes de la grilla "cada N meses" contada desde la primera corrida
  guardada. Es una referencia.
- **Tickers excluidos:** los que tienen huecos de precios en la ventana no se pueden rankear y quedan listados como advertencia en la consola y en el log.
- **Seguimiento de selecciones anteriores (solo en la web):** para cada selección guardada en `actual_picks`, el
  retorno de ponderación igual entre el precio de cuando se eligió y el último precio disponible en la base,
  sin pasar de los N meses que dura la tenencia. Pasado ese plazo figura como *cerrada*. Hace falta acumular selecciones (una por corrida con datos de un día nuevo) antes de que diga algo.

Correr el script dos veces con los mismos datos reemplaza el resultado en lugar de duplicarlo.

### Evaluador de empresas (`topwx evaluator`)

Análisis fundamental de cada acción del **S&P 500 actual** (~500 empresas), una foto de hoy. Es una
sección aparte: **no usa ni modifica** los scores, el ranking, las tablas de precios ni `fundamentals` de los otros modelos. De ellos
toma solo las listas de tickers (el S&P 500 actual de la base). Los datos salen de Yahoo Finance
vía `gohoo` (`quoteSummary`, `fundamentals-timeseries` y el historial diario de 1 año: 3 requests por empresa, más uno del S&P 500; ~70 segundos en total) y no se guardan en SQLite:
cada corrida los baja de nuevo y reemplaza el JSON.

```
topwx evaluator             # ~70 segundos
```

El resultado es `[evaluator] output` (`output/evaluator.json`, ignorado por git como `report.json`), que la página
carga solo al abrirse. Trae un diccionario de métricas (nombre, unidad y explicación, una sola vez) y, por empresa, las categorías con
sus métricas, nivel (`good`, `warn`, `bad`, `info`, `na`) y veredicto. Los umbrales están en `internal/evaluator/analyze.go`.

| Categoría | Métricas |
|---|---|
| Rentabilidad | margen neto, margen operativo del último trimestre, ROE, ROIC, margen bruto (informativo) |
| Crecimiento | crecimiento de ingresos y del EPS, calidad de la utilidad (Forward P/E ÷ P/E) |
| Caja | flujo de caja libre, su margen, cobertura del capex, rendimiento sobre la capitalización y payout (solo si paga dividendo) |
| Deuda y liquidez | deuda neta, deuda neta/EBITDA, años de flujo operativo para pagarla, cobertura de intereses, liquidez corriente, deuda/patrimonio |
| Valoración | P/E, Forward P/E, EV/EBITDA, EV/FCF, PEG, P/S y P/B (informativos), tendencia del precio (precio frente a la SMA 200, rendimiento de 3 y 6 meses, distancia al máximo de 52 semanas), potencial al precio objetivo, posición en el rango de 52 semanas, beta, dividendo, consenso (las tres últimas son informativas) |
| Tendencia | ingresos, utilidad, EPS, flujo libre, margen operativo, margen bruto y deuda de hasta 5 años fiscales (CAGR o variación; Yahoo suele traer 4) |
| Vs. competidores | las métricas clave frente a la mediana de hasta `[evaluator] peers` = 3 empresas de la misma industria (si no hay, del mismo sector) y mercado, con la capitalización más cercana |

- **Fuente de los datos de caja y resultado**: las series de 12 meses (`trailing*`) mandan sobre `quoteSummary`, porque `freeCashflow` y `ebitda` de
  `quoteSummary` no cuadran con los estados financieros (en MSFT el FCF de `quoteSummary` era 3 mil millones contra 60 reales). Con esas series se
  calculan el EV (capitalización + deuda − caja; sin dato si las monedas difieren), EV/EBITDA, EV/FCF, deuda neta/EBITDA y ROIC
  (EBIT × (1 − tasa) ÷ capital invertido).
- **Diagramas de flujos** (ficha de la empresa, `internal/evaluator/statements.go` y `internal/site/flows.go`, `sankey.go`): dos diagramas Sankey por ejercicio anual
  (Yahoo trae hasta 4): *ingresos* (ingresos → costo de ventas y utilidad bruta → gastos operativos (SG&A, I+D) y utilidad operativa → antes de impuestos → impuestos y utilidad neta)
  y *caja* (utilidad neta, pago en acciones, depreciación y capital de trabajo → flujo operativo → CapEx y flujo libre → recompras, dividendos, pago de deuda y caja retenida).
  Los datos son series anuales que se suman a la descarga compartida de `internal/company` (`Types`; subir `version` obliga a bajar de nuevo el caché). Las partidas que no se
  informan se derivan de las demás para que los flujos cuadren (impuestos = antes de impuestos − utilidad neta; capital de trabajo = flujo operativo − utilidad neta − pago en acciones − depreciación).
  Si el ejercicio tuvo pérdida, flujo libre negativo o la empresa no informa costo de ventas (bancos y aseguradoras), el diagrama no se dibuja y la ficha dice por qué. El SVG sale
  de Go y se inserta tal cual; en pantallas angostas se desplaza de lado. No hay desglose de ingresos por línea de negocio: Yahoo no lo entrega.
- **Umbrales de valoración**: EV/EBITDA barato bajo 10 y caro sobre 18; EV/FCF bajo 15 y sobre 30; PEG bajo 1 y sobre 2 (como el P/E: bajo 15 y sobre 30).
  Un resultado negativo es «Sin utilidad», «Sin caja libre» o «Sin crecimiento». Deuda neta/EBITDA: bajo 2× bien, sobre 3× alerta. ROIC: 15 % o más bien, bajo 10 % alerta.
  Payout: bajo 60 % bien, sobre 80 % alerta.
- **Sólida y barata** (columna y filtros del listado, `internal/evaluator/screen.go`): *sólida* = Rentabilidad y Caja en «Bien» y solvencia en «Bien» (deuda neta/EBITDA hasta 2× o caja neta y, si hay dato, cobertura de intereses de 8× o más; no usa el veredicto de Deuda y liquidez porque deuda/patrimonio y la liquidez corriente se distorsionan en empresas que recompran acciones o en redes de pago);
  *barata* = al menos dos de P/E, EV/EBITDA y EV/FCF con dato y ninguno en «Caro». No usa el veredicto de Valoración, que también promedia beta y
  potencial al precio objetivo. Se calcula en el sitio a partir de los niveles ya guardados, así que no cambia el JSON. Los bancos no califican como
  sólidos (sin EBITDA). Es un filtro para revisar, no una recomendación.
- **Exportar Excel** (botón del listado, `evaluador.xlsx`): todas las empresas y todas las métricas, sin aplicar los filtros de la página. Cada valor lleva el color
  de su nivel (verde, amarillo, rojo; las informativas y sin dato quedan sin color) y los números van como números con su formato, para ordenarlos y filtrarlos.
  Lo arma `internal/site/evaluator_xlsx.go` con `internal/xlsx` al generar el sitio, así que se actualiza solo con `topwx site` o el pipeline.
- **Tendencia del precio** (`internal/evaluator/momentum.go`, en Valoración; sale del historial diario de 1 año): precio sobre su SMA 200 es «Bien» y bajo ella «Alerta».
  Rendimiento de 3 y 6 meses: «Bien» si es positivo y no queda bajo el S&P 500 en el mismo plazo; «Atención» si cumple solo una de las dos cosas (sube menos que el
  índice, o cae menos que él); «Alerta» si cae y además rinde menos que el índice. Distancia al máximo de 52 semanas: hasta 10 % «Bien», hasta 15 % «Atención», más «Alerta».
  Estas métricas también cuentan en el veredicto de Valoración, y miden el precio y no si la empresa es barata: la columna «Sólida y barata» no las usa.
  Sin historial del S&P 500, el rendimiento solo se compara con cero.
- **ROE**: sobre 60 % queda en «Atención» con la etiqueta «Muy alto», porque suele ser un patrimonio muy pequeño (recompras o pérdidas) y no eficiencia.
- **Veredicto**: «Bien» si el promedio de los niveles es alto (≥ 1,5 sobre 2) y ninguno es alerta, «Alerta» si es bajo (< 0,9). El
  general aplica la misma regla a los veredictos de las categorías. Las métricas informativas y sin datos no cuentan.
- **Bancos y aseguradoras** (sector `Financial Services` sin liquidez corriente): su deuda y su caja son materia prima del negocio,
  así que caja, deuda y liquidez no se evalúan. Visa y Mastercard, que sí informan liquidez, se miden con todo.
- **Monedas**: el precio y la capitalización van en la moneda de cotización (USD u otra); los montos de los estados financieros, en la
  suya (`fin_currency`, algunas empresas extranjeras informan en otra). Si difieren no se calcula el rendimiento de caja libre.
- **Cobertura mínima**: si menos de `[evaluator] min_coverage` (50%) de las empresas tienen datos, no se guarda el resultado y se
  conserva el JSON anterior (`TOP-EVA-002`). Las empresas sin datos se avisan con `TOP-EVA-001`.

### Visor (`topwx visor`)

Tabla de **rendimientos, riesgo y comparación contra SPY** de las acciones de EE. UU. con capitalización mayor a 100 B (mega cap desde
200 B) y de los 300 ETFs de mayor AUM (más los de `[visor] tickers`), una foto de hoy. Es una sección aparte: arma su
propio universo con el screener de Yahoo (`gohoo`) y no usa la base SQLite ni los otros modelos. Cada corrida baja de nuevo el
historial de 6 años (con dividendos) de cada instrumento y reemplaza el JSON (~450 instrumentos, ~50 segundos).

```
topwx visor
```

El resultado es `[visor] output` (`output/visor.json`, ignorado por git), con una tabla por tipo (`acciones`, `etf` y `veteranas`):
columnas, filas (`null` = sin dato) y cómo se formatea y se colorea cada columna; el sitio solo la dibuja.

| Columna | Cálculo |
|---|---|
| `ret_1m` … `ret_12m`, `ret_1y`, `ret_2y`, `ret_3y`, `ret_5y` | retorno acumulado %, con cierres ajustados; un mes = 21 ruedas y un año = 252 |
| `sharpe` | (CAGR a 3 años − `[visor] rf`) ÷ volatilidad anual a 3 años. No es el Sharpe clásico sobre retornos en exceso |
| `beta` | covarianza con SPY ÷ varianza de SPY, retornos diarios de 3 años (mínimo 252 fechas en común) |
| `max_drawdown`, `dist_max52`, `vs_ma200` | mayor caída a 5 años; distancia al máximo de 252 ruedas; precio contra la media de 200 ruedas |
| `rel_spy_1y`, `rel_spy_3y`, `ytd_vs_spy`, `vs_spy` | rendimiento menos el de SPY; `SUPERA` si el YTD supera al de SPY |
| `dividend_yield` | dividendos de los últimos 365 días ÷ último cierre |
| `verdes` | cantidad de celdas verdes de la fila (mismas reglas que el color de la tabla, definidas en `internal/visor/table.go`) |

- **Más de 50 años** (`veteranas`): acciones de EE. UU. con capitalización mayor a `[visor] veteran_cap_min_billions` (5 B) de empresas
  fundadas hace al menos `[visor] veteran_years` (50) años. Yahoo no tiene un campo de fundación: el año sale del resumen del negocio
  (`longBusinessSummary`) buscando «founded / established in AAAA» y, si no hay, «incorporated / organized / formed in AAAA»
  (`visor.FoundedYear`); si el resumen no lo dice, la empresa no aparece. «Incorporated» es la constitución legal y a veces no
  coincide con la fundación. Como pedir el `Info` de miles de acciones topa con el límite de Yahoo y el año no cambia, se guarda en
  `[visor] veteran_cache` (`data/founded.json`, que el workflow restaura entre corridas) y cada corrida solo consulta las que faltan;
  las que Yahoo no contesta se reintentan en la siguiente (la primera corrida es lenta). Columnas: `ticker`, `nombre`, `sector`,
  `fundada` (año), `anio_AAAA` (rendimiento % de cada uno de los últimos 5 años calendario completos: cierre de diciembre contra el de
  diciembre anterior, sin el año en curso), `ytd` (rendimiento del año en curso), `anualizado_5a` y `acumulado_5a` (esos cinco rendimientos compuestos y su media
  geométrica anual; `null` si falta alguno) y `market_cap_B`. No tiene `verdes` ni comparación contra SPY.
- **Color**: los rendimientos, `vs_ma200` y los relativos son verdes si son > 0 y rojos si son < 0. Verde también: Sharpe > 1, caída
  máxima ≥ −25%, distancia al máximo ≥ −10%, dividendo ≥ 2% y TER ≤ 0,20% (solo ETFs).
- **Apalancados**: se descartan los ETFs apalancados e inversos del universo (por nombre y categoría, `visor.IsLeveraged`), salvo los de
  `[visor] tickers` o con `include_leveraged = true`. Las acciones preferentes (sin capitalización propia) quedan fuera.
- **Caché de historial**: `[visor] history_cache` (`data/visor_history`, un `.json.gz` por instrumento con el cierre ajustado de 6 años y
  los dividendos). Cada corrida pide a Yahoo solo desde 7 días antes de la última fecha guardada y compara esas barras repetidas con
  las guardadas (sin la última, que puede ser de una rueda abierta; tolerancia relativa de 1e-5). Si difieren (dividendo o ajuste que
  reescribió el pasado), si Yahoo informa un split o si no hay solape que comparar, se baja el historial completo de ese ticker. Vacío
  desactiva la caché. Si se borra la carpeta, la corrida siguiente baja todo como antes.
- **Cobertura mínima**: si menos de `[visor] min_coverage` (50%) de los instrumentos de un tipo tienen datos, no se guarda nada y se
  conserva el JSON anterior (`TOP-VIS-004`). Los que no tienen historial se avisan con `TOP-VIS-003`.

### Desviación estándar (`topwx desviacion`)

Canal de regresión lineal del cierre ajustado con bandas a ±1, ±2, ±3 y ±4σ (σ de los residuos, ddof = 1, escala lineal, como el indicador de
TradingView). Para cada instrumento calcula el canal largo (2500 sesiones, ~10 años) y el corto (1250, con su propia regresión), el z de hoy
(`(precio − recta) / σ`), el z en escala logarítmica (`z_log`), el precio de las bandas -3σ y -4σ y el % que falta para tocarlas. Es una sección
aparte: arma su propio universo y baja `[desviacion] years` (11) años de precios en cada corrida, sin usar SQLite.

```
topwx desviacion
```

- **Universos** (`internal/desviacion/universo.go`): S&P 500 (tabla vigente de Wikipedia: símbolo, nombre y sector GICS; capitalización con
  `Quotes`), ETF (los mismos de «ETFs por gestora»: se leen del último reporte de `topwx etfq` en SQLite, con su categoría, así que el paso debe
  correr después de etfq; sin ese reporte el universo falla con `TOP-DES-001`) e IPSA (`ipsa_lista.csv`, tickers `.SN`, precios en CLP).
  La lista del IPSA se edita a mano y va incluida en el binario (`go:embed`); cambia cada enero. El ranking va por `z` y, en ETF, por `z_log`.
- **Salida** (`[desviacion] output_dir`, `output/desviacion/`, ignorada por git): por universo, `<id>/index.json` (tabla) y
  `<id>/series/<TICKER>.json` (precios semanales y coeficientes de ambas regresiones). `topwx site` los copia a `frontend/public/desviacion/` y
  `desviacion.js` baja la tabla al abrir la página y la serie al elegir un instrumento.
- **Omitidos**: los instrumentos con menos de 500 sesiones no entran; los de menos de 2500 usan lo disponible (`historia_corta`).
- **Cobertura mínima**: si menos de `[desviacion] min_coverage` (50%) de un universo tiene precios, ese universo no se guarda y se conserva el
  anterior (`TOP-DES-003`); un universo que falla no detiene a los demás (`TOP-DES-001`) y solo es error que ninguno quede listo (`TOP-DES-004`).

### Sectores (`topwx sector`)

Señal de rotación mensual y seguimiento de tendencia de los 11 ETF sectoriales SPDR (XLB, XLC, XLE, XLF, XLI, XLK, XLP, XLRE, XLU, XLV, XLY),
con SPY de benchmark. Es una sección aparte: baja `[sector] years` (5) años de precios diarios en cada corrida, sin usar SQLite. Los tickers y
nombres están en `internal/sector/sector.go`.

```
topwx sector
```

- **Señal** (`internal/sector/senal.go`): del precio diario se toma el último de cada mes cerrado (el mes en curso se descarta) y se rankean los
  ETF por retorno de `[sector] lookback` (12) meses. La posición nueva son los `[sector] top` (4) mejores, con igual peso, al último cierre; la
  posición actual es la del cierre anterior. Si difieren, la señal es ROTAR. No hace falta simular el histórico porque la selección no depende
  de costos ni de capital. XLRE (desde 2015) y XLC (desde 2018) entran al ranking al cumplir los meses de la ventana. La próxima revisión es el
  primer día del mes siguiente, cuando el mes en curso ya está cerrado.
- **Tendencia** (`internal/sector/tendencia.go`): retorno a 5 y 20 días hábiles, el mismo medido hace 5 y 20 días, si el precio está sobre su
  media de 50 días y si el retorno de 20 días sube, baja o se mantiene (umbral de 0,2 puntos) frente a hace 5 días. Los sectores con menos de 55
  sesiones quedan en `omitidos`.
- **Salida** (`[sector] output`, `output/sector.json`, ignorada por git): tendencia, series de precios alineadas a un calendario común, SPY y
  señal. `topwx site` lo pasa como cuerpo de `data/sector.json` y `sector.js` dibuja los gráficos de barras en SVG.
- **Cobertura mínima**: si faltan los precios del SPY o menos de `[sector] min_coverage` (50%) de los sectores tiene datos, no se guarda nada y
  se conserva el JSON anterior (`TOP-SEC-002`). Los ETF sin precios se avisan con `TOP-SEC-001`.

### Panel SP500 (`topwx panel`)

Migración del proyecto «Panel de datos del S&P 500» (que estaba en Rust, Python y Astro) a Go y Vue. Descarga los precios de las empresas del
índice (Yahoo, vía `gohoo`) y sus estados financieros (SEC EDGAR), calcula indicadores, screening de calidad y valor, riesgo y retorno, y
trae las carteras de gestores conocidos (formularios 13F). No usa SQLite: cada etapa deja archivos CSV en `[panel] output_dir`
(`output/panel/`, ignorada por git) y el análisis deja los JSON del sitio en `output/panel/web/`.

```
topwx panel                                   # las cinco etapas
topwx panel precios sec                       # solo esas (las etapas y las opciones se pueden mezclar)
topwx panel analisis                          # recalcula el análisis con los archivos que ya hay, sin descargar nada
topwx panel --simbolos AAPL,MSFT,BRK.B        # modo parcial: los archivos llevan el sufijo _parcial y no pisan los completos
```

- **Contacto de la SEC.** La SEC exige identificarse en cada solicitud con «Nombre correo@dominio.com». Se toma de la variable de entorno
  `SEC_USER_AGENT` (en GitHub, el secreto del mismo nombre, que también usa `grafo.yml`) o de `[panel.sec] user_agent` en
  `backend/config.local.toml`, que no se versiona; `config.toml` es público y no debe llevarlo. Sin contacto, `topwx panel` falla de entrada
  con `TOP-PAN-001`, antes de descargar nada. El contacto solo se envía a sec.gov.
- **Etapas** (`internal/panel/`). `precios` y `sec` corren en paralelo (servidores distintos); `indicadores` necesita a ambas; `carteras` corre
  después de la SEC (el límite de la SEC es por IP: 10 solicitudes por segundo, se usan 8); `analisis` cierra.
  - `precios` (`precios.go`): `Close` sin ajustar, `AdjClose` (con dividendos) y splits de `[panel.prices] years` (5) años, más las referencias
    `^GSPC` (beta y correlación) y `^IRX` (tasa libre de riesgo del Sharpe). Un símbolo cuyo último precio es anterior al del resto se avisa.
    Archivos: `sp500_precios.csv`, `sp500_splits.csv`, `referencias.csv` y `sp500_empresas.csv` (con sector GICS).
  - `sec` (`sec.go`, `companyfacts.go`, `fundamentales.go`): baja el `companyfacts` XBRL de cada empresa y arma `sec_fundamentales.csv` (una
    fila por empresa y período Q, 6M, 9M o FY, una columna por métrica de `[[panel.fundamentals.metrics]]`; el primer concepto con dato gana)
    y `sec_acciones.csv` (los hechos de acciones en circulación que usa la valoración). Para cada período se usa el hecho presentado más
    recientemente (`Filed` máximo): las cifras son las últimas reexpresadas, no las originales.
  - `indicadores` (`periodos.go`, `valoracion.go`, `estadisticas.go`): trimestres derivados de los acumulados (Q4 = FY − 9M; el TTM suma el año
    fiscal previo), márgenes, retornos, apalancamiento y crecimiento (`sp500_indicadores.csv`), y la valoración actual (`sp500_valoracion.csv`).
    Un ratio queda vacío si el denominador es nulo o negativo, y los cambios interanuales si la base es ≤ 0. La deuda total suma la deuda de
    largo plazo, la porción corriente (sin contarla dos veces) y los arrendamientos financieros. Los símbolos con historia corta (p. ej. XOM, HONA,
    VYLR) no tienen año fiscal completo y quedan fuera.
  - `carteras` (`carteras.go`, `xml13f.go`): 13F-HR originales de los gestores de `[[panel.portfolios.managers]]` (últimos `quarters`),
    con las filas de sub-gestores sumadas por título. Algunos gestores informan el valor en miles de dólares: se detecta por el precio mediano
    implícito (`min_median_price`) y se corrige. Archivo: `carteras.csv`.
  - `analisis` (`screening.go`, `riesgo.go`, `holdings.go`, `exportar.go`, `carteras_export.go`): calcula todo y escribe `web/` (ver abajo).
- **Capitalización.** Precio sin ajustar por dividendos × acciones, llevadas a la base actual con los splits posteriores a su informe. La fuente
  de las acciones queda en `SharesCheck`: `ok` (la portada la respalda el balance o el promedio diluido), `sin_verificar`, `inconsistente`
  (sin capitalización), `promedio_diluido` (sin portada, con P/S verosímil entre `ps_min` y `ps_max`) y `sin_acciones`. Algunas empresas con varias
  clases de acciones quedan sin valoración.
- **Screening.** Cada métrica de `[[panel.quality]]` y `[[panel.value]]` se convierte en un percentil (0-100, promedio de empates) dentro del sector
  (o del universo si el sector tiene menos de `min_sector_companies` datos); cada grupo promedia sus métricas, cada eje sus grupos y el puntaje
  es `quality_weight` × calidad + `value_weight` × valor. Las alertas de `[panel.alerts]` marcan valores extremos en la columna «Revisar».
- **Riesgo.** Retornos diarios con `AdjClose` que no cruzan huecos de datos; Sharpe con el promedio de `^IRX` en el período; beta y correlación
  frente a `^GSPC` (o el promedio simple del universo si faltara); con menos de `min_sessions` sesiones no hay métricas anuales.
- **Carteras.** Los emisores de los 13F se emparejan con el S&P 500 por nombre normalizado (sin puntuación, abreviaturas expandidas, sin sufijos, con
  nombres cortados a ~30 caracteres); los casos conocidos se corrigen en `[panel.holdings] alias`. Los cambios (nueva, aumentada, reducida, igual,
  vendida) comparan acciones con el trimestre anterior, ajustadas por los splits. El consenso solo cuenta gestores cuyo último 13F no es más
  antiguo que `max_age_days` respecto del más reciente.
- **Salida del análisis** (`output/panel/web/`): `meta.json` (con `version`: un cambio incompatible exige subirla en `exportar.go` y en `site`),
  `empresas.json`, `mercado.json`, `fichas/<SIMBOLO>.json`, `carteras.json` y `carteras/<CIK>.json`. Los datos ausentes salen como `null`,
  nunca como NaN. `topwx site` los lee (`internal/site/panel_page.go`), calcula las medianas por sector, los comparables y los gestores de cada
  empresa y escribe `frontend/public/panel/` (una ficha por empresa y un archivo por gestor, que la vista pide solo cuando los necesita).
- **Cobertura mínima.** Si fallan más de `[panel] max_failed` símbolos en `precios` o `sec`, no se guarda la etapa y se conserva el archivo anterior
  (`TOP-PAN-003`). Todos los archivos se escriben a un archivo parcial que se renombra al terminar: una corrida interrumpida no deja datos truncados.
- **Fiabilidad.** Nada se rellena ni se interpola: un dato que falta deja vacío lo que depende de él, y lo que se omite queda en el log
  (`TOP-PAN-006`). Antes de dar un cambio por bueno se compara con una corrida del proyecto original (mismos CSV de entrada: el JSON de salida
  coincide con tolerancia 1e-9).
- **Límites de los datos.** El universo son las empresas que hoy integran el índice (sesgo de supervivencia). Los fundamentales son los últimos
  reexpresados, no sirven para simular lo que se sabía en cada fecha. Los 13F son una foto trimestral con hasta 45 días de retraso, solo de
  acciones de EE. UU., sin posiciones cortas ni efectivo. `AdjClose` varía en la 6.ª cifra significativa entre descargas por el redondeo de
  Yahoo. Yahoo puede limitar las IP de los runners de GitHub.
- **Diferencias con el proyecto original.** Los archivos intermedios son CSV sin `Open`, `High`, `Low` ni `Volume` (no se usaban), con los splits
  como razón y sin el CSV largo de 593 MB de `companyfacts`: `sec_acciones.csv` guarda solo los hechos de acciones. No se escriben
  `screening.csv` ni `riesgo.csv`. La ficha de una empresa muestra la variación de acciones de cada gestor.

### Modelo por score (`topwx quant`)

Un score para cada acción del S&P 500 actual, es una foto de hoy. Corre dentro del pipeline, deja todo en
SQLite (`quant_runs`, `fundamentals` y `ohlcv`) y en el JSON que lee la web.

```
topwx quant             # ~1-2 minutos (baja datos financieros y OHLCV de ~500 empresas)
topwx quant --no-cache  # vuelve a descargar precios, OHLCV y datos financieros
```

1. **Score de momentum (0-100)**: promedio del ranking de cada acción en el retorno de 12 y de 6 meses, sin contar el último
   mes (momentum 12-1 y 6-1), entre todas las que tienen un año completo de precios.
2. **Score de salud financiera (0-100)**: se bajan de Yahoo Finance los indicadores de los últimos estados financieros de
   cada empresa (se reutilizan `[quant] fundamentals_ttl_days` días) y se rankean en cuatro grupos; cada grupo promedia su
   ranking en los indicadores que tenga y la salud promedia los grupos disponibles:
   - *Rentabilidad*: ROE, ROA, margen operativo y margen neto.
   - *Solvencia*: deuda/patrimonio, deuda neta/EBITDA y caja/deuda (menos deuda es mejor; patrimonio negativo o EBITDA no
     positivo con deuda neta cuentan como lo peor).
   - *Liquidez*: liquidez corriente y prueba ácida.
   - *Generación de caja*: flujo de caja libre (FCF) y flujo operativo sobre ventas, FCF sobre la capitalización, conversión de
     la utilidad en caja (FCF / utilidad neta, entre -100% y 200%; sin utilidad positiva no se mide), flujo operativo sobre la
     deuda y consistencia (parte de los últimos 4 años, de los estados anuales, con FCF positivo; hacen falta al menos 3).
     Una empresa que genera caja de forma sostenida es más confiable, así que este grupo pesa el doble en la salud
     (`[quant] health_weights`, en el orden rentabilidad, solvencia, liquidez y caja).

   Los bancos y aseguradoras (sector *Financial Services* sin liquidez corriente informada) no tienen deuda neta, liquidez ni flujo de caja comparables, así que
   solo se miden con rentabilidad. El selector «Detalle» de la tabla de la web muestra, en lugar de los indicadores, el score (0-100) de
   cada grupo de salud (y los «Grupos medidos», de 4) o de cada grupo técnico.
3. **Score técnico (0-100)**: se bajan de Yahoo los precios de apertura, máximo, mínimo y cierre ajustados y el volumen del
   último año y medio (se guardan en `ohlcv` y se renuevan una vez por día). Cada indicador se traduce a una señal de 0 a 1
   (1 = lo más alcista); las señales se promedian en cuatro grupos y el score es la posición de la acción según el
   promedio de los grupos:
   - *Tendencia*: precio sobre las EMA de 20, 50 y 200, EMA 20 sobre la 50 y la 50 sobre la 200, y dirección y fuerza de la
     tendencia (ADX de 14 con +DI y -DI).
   - *Impulso*: MACD (12, 26, 9: línea sobre la señal, línea sobre cero e histograma creciente), RSI de 14, estocástico lento
     (14, 3) y posición en las bandas de Bollinger (20, 2).
   - *Volumen*: OBV sobre su EMA de 20 y sobre su nivel de hace 20 ruedas, y MFI de 14.
   - *Posición*: cercanía al máximo de 52 semanas y lugar dentro del rango de 52 semanas.

   El RSI, el estocástico y el MFI no premian cualquier valor alto: favorecen la zona alcista (hasta 70, 80 y 70) y penalizan
   levemente la sobrecompra. Se calculan con una implementación propia (RSI y MACD coinciden con una referencia escrita a
   mano en los tests).
4. **Score final**: promedio de los tres (`[quant] weights` permite darles otro peso). La tabla definitiva ordena por él (las
   acciones sin momentum, por tener menos de un año de precios, sin datos financieros o sin datos técnicos quedan fuera y
   se listan).
5. **Markowitz** sobre las `top_n` (10) primeras, sin posiciones cortas y con un máximo de `w_max` por acción, un mínimo de `w_min` en las que se compran (0 o al menos `w_min`; se quitan de a una las de menor peso y se reoptimiza, una heurística) y de `sector_max` por sector (el sector sale de Yahoo; si con los
   sectores de las 10 acciones no se puede invertir todo, el tope se sube lo mínimo necesario y la web lo avisa). Tres carteras: máximo
   retorno con volatilidad anual de hasta `vol_target`, máximo Sharpe y mínima varianza (si el riesgo objetivo es menor que la
   mínima volatilidad posible, la primera se omite y la web lo avisa). La covarianza es la de Ledoit-Wolf de los últimos 252
   días; el retorno esperado de cada acción es su retorno de los últimos 252 días (limitado a ±100%) con un peso de
   `mu_shrink` más el resto en un retorno de largo plazo (`risk_free` + `equity_premium`), porque el retorno pasado de una
   sola acción es muy ruidoso y el de las líderes de momentum, desmesurado. **Los retornos esperados son una suposición: los
   pesos salen sobre todo del riesgo y deben leerse como orientativos.**

Límites: los datos financieros son una foto (no hay histórico, así que no se puede probar si el score habría funcionado); los
indicadores técnicos de tendencia se parecen mucho al momentum, así que el score final pesa dos veces ideas parecidas;
Yahoo puede tener datos faltantes o desactualizados (el flujo de caja libre de los últimos 12 meses, en particular, a veces no
coincide con los estados anuales); los promedios de rankings tratan igual a todos los indicadores; y el
S&P 500 actual no incluye a las empresas que salieron del índice.

### ETFs por gestora (`topwx etfq`)

Los ETFs de **iShares, Vanguard, SPDR (State Street), Invesco y
Schwab** rankeados por momentum **y por calidad** (costo y tamaño), **sin backtest**. Es la primera fase del modelo
multi-factor de [`docs/modelo-multifactor-etfs.md`](docs/modelo-multifactor-etfs.md): solo TER y AUM.

```
topwx etfq                # corre todo y guarda el resultado (la web lo muestra en «ETFs por gestora»)
topwx etfq --top-n 30     # más filas en la consola (el JSON del sitio trae todos)
topwx pipeline --skip-etfq
```

**De dónde sale cada dato.** Todo viene de Yahoo Finance: las páginas de las gestoras bloquean las descargas automáticas, y el
screener de Yahoo filtra por gestora (`fundFamily`) y trae en la misma consulta la lista de ETFs de EE. UU., el TER
(`netExpenseRatio`, en % anual) y el AUM (`netAssets`, en US$). La categoría (Morningstar, p. ej. «Large Blend») sale de `Info` y
se guarda en SQLite (`[etfq] category_ttl_days`). Los nombres de las gestoras son los de Yahoo (`[etfq] families`).

**Score.**
1. **Momentum:** retorno ajustado por riesgo. Para cada plazo de `[etfq] horizons_months` (3, 6 y 12 meses por defecto):
   `(retorno del plazo - retorno de la referencia libre de riesgo) / (volatilidad anual x raíz(meses/12))`; el score es el
   promedio de esos cocientes. La referencia es `[etfq] risk_free_ticker` (VUSB, bonos ultracortos): sin restarla, un ETF casi sin
   riesgo ganaría siempre. Los ETFs de tipo efectivo (volatilidad anual menor a `[etfq] min_vol`) no rankean. Se calcula para
   todos los ETFs de las cinco gestoras.
2. **Filtro de elegibilidad:** un ETF con TER mayor que `[etfq] max_ter` o AUM menor que `min_aum_millions` queda fuera del ranking
   final (se ve en la web con su motivo). Un dato que falta no excluye.
3. **Posiciones (0-100):** el momentum se compara con todos los ETFs elegibles; el TER (menos es mejor) y el AUM (más es mejor), con los
   de **su misma categoría, sea cual sea la gestora** (así VOO, IVV y SPY compiten entre sí). Se usan posiciones y no Z-scores
   para que unos pocos ETFs enormes no compriman a los demás.
4. **Calidad** = promedio ponderado de las posiciones de TER y AUM (`quality_weights`, 4 y 1 por defecto). Un ETF sin uno de los
   dos usa solo el otro; sin ninguno no tiene score final.
5. **Final** = `(1 - quality_weight)` × momentum + `quality_weight` × calidad (25 % de calidad por defecto).

Las limitaciones están en [`docs/modelo-multifactor-etfs.md`](docs/modelo-multifactor-etfs.md): la categoría de Yahoo es un dato de hoy,
el TER es el último informado y los pesos no están validados (no hay backtest). Un ETF sin historia suficiente para el plazo más largo,
con huecos o de tipo efectivo no entra (se cuenta en la web). Un aviso `TOP-GES-001` indica que una gestora no devolvió ETFs.

## Configuración (`backend/config.toml`)

Los valores de la columna «Por defecto» son los que se usan si la clave no está en el archivo; el `config.toml`
incluido puede traer otros. Las secciones `[sector]` y `[panel.*]` (Panel SP500: precios, SEC, fundamentales, indicadores, screening, riesgo, carteras)
se documentan en sus apartados; los valores por defecto del panel, con la lista de métricas XBRL y de gestores, están en `internal/config/panel.toml`.
Un `backend/config.local.toml` (ignorado por git) se superpone a `config.toml` clave por clave.

| Sección | Clave | Por defecto | Descripción |
|---|---|---|---|
| `[data]` | `history_years` | `12` | Años de histórico a descargar (composición y precios) |
| | `db_path` | `"data/topwx.db"` | Base SQLite |
| | `historical_url` | CSV de `hanshof` | Composición histórica del S&P 500 |
| | `wikipedia_url`, `wikipedia_changes_url` | páginas de Wikipedia | Lista actual y altas/bajas del índice |
| | `user_agent` | `"Mozilla/5.0"` | User-Agent de las descargas a Wikipedia |
| | `http_timeout`, `historical_timeout` | `30`, `60` | Timeouts HTTP en segundos (Wikipedia / CSV histórico) |
| | `batch_size` | `100` | Tickers por lote al pedir precios a Yahoo |
| | `shares_workers` | `8` | Hilos en paralelo para las acciones en circulación |
| | `price_overlap_days`, `stale_days`, `price_drift_tolerance` | `7`, `30`, `0.0001` | Actualización incremental: días de solape, días sin cotizar para dar un ticker de baja y diferencia que fuerza a rebajarlo completo |
| | `shares_ttl_days` | `30` | Días que se reutilizan las acciones en circulación guardadas (cambian por trimestre); `--no-cache` las vuelve a pedir |
| | `no_data_ttl_days` | `30` | Días que no se vuelve a pedir un ticker que Yahoo dijo que no existe o está dado de baja (`0` = pedirlos siempre) |
| `[actual]` | `months` | `3` | Plazo del Top actual: ranking de N meses y rebalanceo cada N meses |
| | `top_n` | `4` | Cantidad de acciones del Top |
| | `alternates` | `4` | Suplentes del Top actual: puestos posteriores al `top_n` que se muestran como reemplazo posible (`0` = ninguno) |
| | `trading_days_per_month` | `21` | Ruedas por mes para convertir meses en ventana de ranking |
| `[tickers.aliases]` | `VIEJO = "NUEVO"` | 6 renombres | Unifica símbolos renombrados |
| `[universe]` | `min_cap_billions` | `10` | Umbral de `--large-cap` (miles de millones de US$) |
| | `sweep_min_cap_billions` | `[0, 10, 200]` | Universos del Top actual que corre el pipeline (0 = índice completo) |
| `[output]` | `report_json` | `"output/report.json"` | JSON de datos (Top actual, ETFs, modelo por score) que lee `topwx site` |
| | `history_file` | `"history/history.json"` | Historial del Top actual, suplentes y ETFs, versionado en git (ver [Historial en JSON](#historial-en-json)); `""` = desactivado |
| | `log_dir` | `"log"` | Carpeta de los logs |
| | `log_file`, `console_log`, `log_days` | `topwx.log`, `topwx_console.log`, `7` | Log de depuración, copia de la consola y días que se conservan de cada uno |
| `[etfq]` | `horizons_months` | `[3, 6, 12]` | Plazos del retorno ajustado por riesgo; el score es el promedio de sus cocientes |
| | `min_vol` | `0.01` | Volatilidad anual mínima para entrar al ranking (1%): los ETFs por debajo son de tipo efectivo (letras del Tesoro, bonos ultracortos) y quedan fuera; `0` = rankear todos |
| | `risk_free_ticker` | `"VUSB"` | ETF cuyo retorno se resta al de cada ETF (referencia libre de riesgo); `""` = no restar |
| | `families` | iShares, Vanguard, State Street Investment Management (SPDR), Invesco y Schwab ETFs | Gestoras a incluir, como `[[etfq.families]]` con `name` (el `fundFamily` de Yahoo) y `label` (el nombre que se muestra) |
| | `top_n` | `20` | Cuántos ETFs se muestran en la consola (el JSON del sitio trae todos) |
| | `max_ter` | `0.50` | TER máximo en % anual para ser elegible; `0` = sin tope |
| | `min_aum_millions` | `100` | AUM mínimo en millones de US$ para ser elegible; `0` = sin mínimo |
| | `quality_weight` | `0.25` | Peso de la calidad en el score final (0-1); el resto es momentum |
| | `quality_weights` | `[4, 1]` | Peso del TER y del AUM dentro de la calidad |
| | `category_ttl_days` | `30` | Días que se reutiliza la categoría guardada de cada ETF |
| `[quant]` | `weights` | `[1, 1, 1]` | Peso de cada score en el final: momentum, salud financiera y técnico |
| | `health_weights` | `[1, 1, 1, 2]` | Peso de cada grupo en el score de salud: rentabilidad, solvencia, liquidez y caja (un grupo sin datos no cuenta) |
| | `top_n` | `10` | Acciones del ranking final sobre las que corre Markowitz |
| | `vol_target`, `w_max`, `sector_max` | `0.20`, `0.25`, `0.40` | Volatilidad anual máxima de la cartera de máximo retorno, y peso máximo por acción y por sector |
| | `w_min` | `0.10` | Peso mínimo de cada posición (0 o al menos `w_min`; `0` lo desactiva) |
| | `w_step` | `0.01` | Los pesos finales se redondean a múltiplos de `w_step` (`0.01` = porcentajes enteros; `0` = sin redondear) |
| | `mu_shrink`, `risk_free`, `equity_premium` | `0.25`, `0.04`, `0.05` | Retorno esperado = `mu_shrink` x retorno de los últimos 12 meses + el resto x (`risk_free` + `equity_premium`); `risk_free` también para el Sharpe |
| | `fundamentals_ttl_days` | `7` | Días que se reutilizan los datos financieros descargados |

## Salidas y depuración

### Reportes

El backend en Go no genera reportes HTML: los resultados se ven en el sitio (`topwx site`) y por consola.

### Consola

El log y la salida de terminal vienen de la librería `gologx` (`github.com/loc1263/gologx`, versión fijada en `go.mod`; sus reglas
están en su [README](https://github.com/loc1263/gologx)). Su paquete `gologx/ui` es el único que importa [pterm](https://github.com/pterm/pterm):
estilos (`ui.Style`, `ui.Paint`), títulos (`ui.Section`), tablas (`ui.Table`) y ajuste de texto con sangría (`ui.Wrap`). El código
del proyecto (`console`, `pipeline`) no escribe secuencias ANSI: pide el formato a gologx. Lo propio de topwx es `internal/console`
(resumen del Top actual y de las etapas del Panel) y `config.Output.LogOptions` (archivos, días, patrón de códigos `TOP-XXX-NNN` y
catálogo de `internal/errs`). Sin terminal (archivo, pipe) o con `NO_COLOR` la salida es texto plano.

Las tablas de selecciones tienen una fila por rebalanceo: `Fecha`, los tickers `#1`..`#N` con su retorno,
`Cap. aprox. (US$ B)` (informativa), `Capital (US$)` (valor al entrar a esa fila) y `Gan/Pérd` (acumulado
vs. el capital inicial, en verde si es positivo). Se puede desactivar el color con la variable `NO_COLOR=1`.

Los títulos y marcos de los resúmenes (cada paso del pipeline, `RESUMEN` y `RESUMEN DE AVISOS Y ERRORES`) salen en
**verde**. Los avisos del log salen en **amarillo** y los errores en **rojo** (incluidos los mensajes que cortan un
comando). Solo si la salida es una terminal: al redirigir a archivo o pipe, o con
`NO_COLOR=1`, va sin color. El archivo de log nunca lleva códigos de color.

Al terminar cada comando (y `topwx pipeline`, con los de todos sus pasos juntos) se imprime un **resumen de avisos y
errores** agrupado por código, con cuántas veces ocurrió, un ejemplo y qué hacer según la tabla de
[códigos de error](#códigos-de-error-y-aviso); los errores van primero. Si no hubo ninguno, no se imprime nada.

### Historial en JSON

La base SQLite es **solo caché**: todo lo que contiene se puede volver a bajar o calcular, salvo el historial de
`actual_picks`, `actual_alternates` y `etf_scores` (de ahí salen la comparación con la corrida anterior, el calendario de
rebalanceo y el seguimiento). Ese historial se guarda además en `backend/history/history.json`, que **sí se versiona en git**:

- Al terminar cualquier comando que exporta (`actual`, `etfq`, `quant`, `export`, `pipeline`) se reescribe el
  archivo con el contenido actual de esas tres tablas (una fila por línea, para que `git diff` se lea bien). Si no hubo
  cambios, no se toca.
- Al arrancar cualquier comando, si la base no tiene historial (base nueva, caché de CI perdido) se restaura desde el archivo.
  Si la base ya tiene historial, no se toca.

Así se puede borrar `backend/data/` sin perder nada importante: solo hay que volver a descargar los precios. Para usar el
historial en otro entorno basta con clonar el repositorio.

### SQLite (`backend/data/topwx.db`)

| Tabla | Contenido |
|---|---|
| `constituents_history` | Composición histórica (CSV) |
| `index_changes` | Altas y bajas de Wikipedia |
| `constituents_current` | Lista actual de Wikipedia |
| `prices` | Precios ajustados por ticker y fecha |
| `no_data_tickers` | Tickers que Yahoo dijo que no existen o están dados de baja y la fecha de consulta (no se vuelven a pedir durante `no_data_ttl_days`) |
| `shares` | Acciones en circulación actuales (para la capitalización aproximada) |
| `meta` | Fechas de descarga y rango de precios (control del caché) |
| `etf_scores` | Histórico del ranking de ETFs de Vanguard por corrida (fecha de datos, posición, score, volatilidad, caída máxima, distancia a la SMA200, retornos por plazo). Ya no se escribe: se conserva por el historial en git |
| `etfq_category` | Categoría de cada ETF de las gestoras y el día en que se bajó (caché de `[etfq] category_ttl_days`) |
| `etfq_runs` | Último resultado de los ETFs por gestora (JSON: ranking con momentum, TER, AUM y calidad) |
| `fundamentals` | Últimos datos financieros descargados de cada empresa (JSON) y su fecha |
| `ohlcv` | Apertura, máximo, mínimo, cierre ajustado y volumen diarios del último año y medio de cada acción del S&P 500 (para los indicadores técnicos) |
| `quant_runs` | Último resultado del modelo por score (JSON: ranking y Markowitz) |
| `actual_picks`, `actual_alternates` | Resultados de `topwx actual` (fecha de datos, plazo, ticker, retorno, precio, capitalización) y sus suplentes |

### Limpieza de la base

`topwx prune` (que `topwx pipeline` corre como último paso; se omite con `--skip-prune`) borra:

- los precios anteriores a la ventana de `[data] history_years`;
- los datos de caché ya vencidos (acciones en circulación, datos financieros y tickers sin datos), y luego compacta
  la base.

No se toca `actual_picks` ni `etf_scores` (historial del Top actual y de los ETFs: de ahí salen el calendario de
rebalanceo, la comparación con la corrida anterior y el seguimiento; pesan muy poco) ni los precios dentro de la
ventana. Los logs de `log/` se sobrescriben en cada corrida, no se acumulan. Las tablas `runs`, `selections` y `equity`
del antiguo backtest se eliminan al abrir la base (migración v6).

### Depuración

Cada ejecución agrega sus líneas a `log/topwx.log` (un solo archivo) con nivel DEBUG: respuestas HTTP, forma de las
tablas, tickers sin datos, filtros de capitalización y retornos por período. Al abrirlo se borran las entradas con más de
`log_days` días (7 por defecto); la consola muestra solo el nivel INFO. `log/topwx_console.log` guarda lo mismo que sale por consola (INFO, tablas y resúmenes, sin colores),
con una línea de fecha al inicio de cada corrida, y se limpia igual. Los avisos y errores llevan un ID estable (`TOP-BKT-003: ...`).

## Códigos de error y aviso

Cada aviso, error y excepción del proyecto lleva un ID estable al principio del mensaje, al estilo de Oracle
(`ORA-00942`):

```
2026-10-20 15:31:22,327 [WARN] TOP-BKT-003: Pocos tickers disponibles en 2016-11-01
```

Formato: `TOP-<ÁREA>-<NNN>`.

| Área | Qué cubre |
|---|---|
| `CFG` | Configuración y fechas |
| `NET` | Descargas (Yahoo, GitHub, Wikipedia) |
| `DAT` | Calidad y faltantes de datos |
| `BKT` | Ranking de precios |
| `ACT` | Top actual |
| `ETF` | Referencia libre de riesgo de los ETFs |
| `GES` | ETFs por gestora |
| `QNT` | Modelo por score |
| `EVA` | Evaluador de empresas |

**Aviso** = se continúa con lo que haya. **Error** = la operación se corta o falla.

Para buscar en el log: `grep TOP-BKT backend/log/topwx.log`.

| ID | Nivel | Qué significa | Qué hacer |
|---|---|---|---|
| `TOP-CFG-001` | Aviso | No existe el archivo de configuración | Se usan los valores por defecto. Crea config.toml o pasa --config con la ruta correcta. |
| `TOP-CFG-004` | Error | Sección o clave desconocida en la configuración | Casi siempre es un typo en config.toml: compáralo con backend/config.toml. |
| `TOP-CFG-005` | Error | Valor inválido en la configuración | Corrige en config.toml las claves que indica el mensaje (por ejemplo `batch_size` o `months` en 0, o una fracción fuera de 0 a 1). |
| `TOP-NET-001` | Error | Falló la descarga de la composición del índice | Revisa la conexión; se usa lo guardado en SQLite. Reintenta o usa --no-cache. |
| `TOP-NET-002` | Aviso | Se usa la composición guardada en SQLite | Los datos pueden estar desactualizados; vuelve a correr cuando haya conexión. |
| `TOP-NET-003` | Error | Falló la descarga de la lista actual del S&P 500 | Se usa la guardada en SQLite (puede ser vieja). Revisa la conexión. |
| `TOP-NET-004` | Error | No se encontró la tabla de cambios en Wikipedia | Es probable que Wikipedia cambiara el formato de la página; hay que ajustar el lector. |
| `TOP-NET-005` | Error | Yahoo limitó las solicitudes (rate limit) y quedaron tickers sin datos | Ya se reintentó con espera. Vuelve a correr más tarde; los tickers afectados no entran en el ranking. |
| `TOP-NET-006` | Aviso | Yahoo limitó las solicitudes; se reintenta tras una espera | No requiere acción: si el reintento funciona no se pierde nada. |
| `TOP-NET-007` | Aviso | Yahoo informó un error al descargar | Revisa el mensaje original; los tickers afectados pueden quedar sin datos. |
| `TOP-DAT-001` | Aviso | Filas con fecha no interpretable en la tabla de cambios | Se ignoran. Si son muchas, el formato de la fuente cambió. |
| `TOP-DAT-002` | Aviso | Sin composición histórica para esa fecha | Esa fecha queda sin constituyentes; revisa history_years y el CSV histórico. |
| `TOP-DAT-003` | Aviso | Sin dato de acciones en circulación para algunos tickers | Su capitalización queda en n/d y no entran en un universo filtrado por capitalización. |
| `TOP-DAT-004` | Error | No hay lista actual del S&P 500 | No se descargó ni existe en SQLite. Corre con conexión a internet. |
| `TOP-DAT-005` | Aviso | Sin datos financieros para algunos tickers | Quedan fuera del score de salud y del ranking final; suele ser un límite de Yahoo o un ticker nuevo. Vuelve a correr más tarde. |
| `TOP-DAT-006` | Aviso | Sin precios de apertura, máximo, mínimo o volumen para algunos tickers | Quedan fuera del score técnico y del ranking final; suele ser un límite de Yahoo o un ticker nuevo. Vuelve a correr más tarde. |
| `TOP-DAT-007` | Error | La base SQLite es de una versión más nueva del programa | Actualiza el código (git pull) o usa otra base en [data] db_path; no se modifica la base. |
| `TOP-BKT-001` | Error | El backtest no generó ningún rebalanceo | Revisa las fechas, el histórico descargado y que el universo no sea demasiado chico. |
| `TOP-BKT-002` | Aviso | Sin constituyentes en la fecha de rebalanceo | Se omite ese rebalanceo. |
| `TOP-BKT-003` | Aviso | Pocos tickers disponibles en la fecha de rebalanceo | Se omiten esos rebalanceos (menos de 10 candidatos); se avisa una vez por universo y período con el rango de fechas. Frecuente en mega-cap con períodos largos. |
| `TOP-BKT-004` | Aviso | Ventana de precios insuficiente para rankear | Se omite ese rebalanceo. |
| `TOP-BKT-005` | Aviso | Sin precios para mantener la selección durante el período | El retorno de ese período no se computa. |
| `TOP-BKT-006` | Aviso | Un plazo/calendario de arranque no produjo resultado | Se omite ese calendario; el resto continúa. |
| `TOP-ACT-001` | Error | No hay ruedas de precios suficientes | Descarga más historia (--no-cache) o reduce el plazo en meses. |
| `TOP-ACT-002` | Aviso | Tickers con huecos en la ventana quedan fuera del ranking | Misma regla que el backtest. Revisa si Yahoo falló para esos tickers y reintenta. |
| `TOP-ETF-005` | Aviso | La referencia libre de riesgo no está disponible | El score se calcula sin restarla (los ETFs casi sin riesgo quedan arriba). Revisa [etfq] risk_free_ticker: debe ser un ETF de las gestoras y tener historia completa. |
| `TOP-GES-001` | Aviso | Una gestora no devolvió ETFs | Yahoo falló o no conoce ese nombre. Revisa `[etfq] families`: `name` debe ser el `fundFamily` de Yahoo (p. ej. 'iShares'). Las demás gestoras siguen. |
| `TOP-GES-002` | Aviso | ETFs sin categoría | Yahoo no informó la categoría: esos ETFs se comparan entre sí como 'Sin categoría'. Se reintenta en la próxima corrida. |
| `TOP-GES-003` | Error | Ningún ETF de las gestoras se pudo rankear | Revisa la conexión y `[etfq] families`; los ETFs nuevos entran cuando acumulan historia para el plazo más largo. |
| `TOP-QNT-001` | Error | No hay acciones suficientes para el ranking del modelo por score | Descarga más historia (`--no-cache`) o baja `[quant] top_n`; revisa también `TOP-DAT-005`. |
| `TOP-EVA-001` | Aviso | Empresas sin datos fundamentales en Yahoo | Quedan fuera del evaluador y se reintentan en la próxima corrida. |
| `TOP-EVA-003` | Aviso | Una de las listas de empresas está vacía | El evaluador sigue con las demás. Para el S&P 500, corre antes `topwx actual` o el pipeline completo; si no quieres ese universo, pon `[evaluator] sp500 = false`. |
| `TOP-EVA-002` | Error | Se obtuvieron datos de muy pocas empresas | No se guardó el resultado para no reemplazar el anterior con uno incompleto. Suele ser un límite de Yahoo: reintenta más tarde o baja `[evaluator] min_coverage`. |
| `TOP-VIS-001` | Error | No se pudo bajar el historial de SPY | SPY es la referencia de beta y de los rendimientos relativos. Revisa la conexión o reintenta más tarde (suele ser un límite de Yahoo). |
| `TOP-VIS-002` | Error | El screener de Yahoo no devolvió instrumentos | Revisa la conexión y `[visor]` (`cap_min_billions`, `etf_top`, `etf_aum_min_millions`); reintenta más tarde. |
| `TOP-VIS-003` | Aviso | Instrumentos sin historial en Yahoo | Quedan fuera de la tabla; se reintentan en la próxima corrida. |
| `TOP-VIS-004` | Error | Se obtuvieron datos de muy pocos instrumentos | No se guardó el resultado para no reemplazar el anterior con uno incompleto. Suele ser un límite de Yahoo: reintenta más tarde o baja `[visor] min_coverage`. |
| `TOP-DES-001` | Aviso | No se pudo calcular un universo del canal de desviación | Se conserva el resultado anterior de ese universo y se sigue con los demás. Revisa la conexión o reintenta más tarde. |
| `TOP-DES-002` | Aviso | Instrumentos sin precios en Yahoo para el canal de desviación | Quedan fuera del ranking; se reintentan en la próxima corrida. |
| `TOP-DES-003` | Error | Se obtuvieron precios de muy pocos instrumentos del universo | No se guardó el universo para no reemplazar el anterior con uno incompleto. Suele ser un límite de Yahoo: reintenta más tarde o baja `[desviacion] min_coverage`. |
| `TOP-DES-004` | Error | No se pudo calcular ningún universo del canal de desviación | Revisa la conexión y el log de la corrida; reintenta más tarde. |
| `TOP-SEC-001` | Aviso | ETF sectoriales sin precios en Yahoo | Quedan fuera de la señal y del seguimiento; se reintentan en la próxima corrida. |
| `TOP-SEC-002` | Error | Se obtuvieron precios de muy pocos ETF sectoriales | No se guardó el resultado para no reemplazar el anterior con uno incompleto. Suele ser un límite de Yahoo: reintenta más tarde o baja `[sector] min_coverage`. |
| `TOP-PAN-001` | Error | Falta el contacto para la SEC | La SEC exige identificarse con «Nombre correo@dominio.com». Define la variable de entorno `SEC_USER_AGENT` (en GitHub, el secreto del mismo nombre) o `[panel.sec] user_agent` en `config.local.toml`. |
| `TOP-PAN-002` | Aviso | Símbolos sin datos en el Panel SP500 | Quedan fuera del panel; se reintentan en la próxima corrida. El detalle de cada causa está en el log. |
| `TOP-PAN-003` | Error | Se superó el máximo de símbolos fallidos de una etapa del Panel SP500 | No se guardó la etapa para no reemplazar el resultado anterior con uno incompleto. Suele ser un límite de Yahoo o de la SEC: reintenta más tarde o sube `[panel] max_failed`. |
| `TOP-PAN-004` | Error | Falta un archivo de una etapa anterior del Panel SP500 | Corre antes las etapas que lo generan: `topwx panel precios sec` (o sin etapas, para correr todas). |
| `TOP-PAN-005` | Aviso | No se pudo leer el 13F de un gestor | Se omite ese trimestre o gestor; el resto de las carteras se publica igual. |
| `TOP-PAN-006` | Aviso | Dato del Panel SP500 a revisar | No se alteró ni se rellenó: el campo queda vacío o el símbolo fuera del cálculo, y el motivo está en el log. |
| `TOP-SEC-003` | Error | No se pudo calcular la señal o el seguimiento de sectores | Faltan datos: la señal necesita `[sector] lookback` + 2 meses cerrados y el seguimiento 55 sesiones. Sube `[sector] years` o reintenta más tarde. |

## Estructura y desarrollo

```
backend/           # Go: Top actual, ranking de ETFs, modelo por score, evaluador de empresas, visor, datos del sitio y base SQLite
  config.toml         # configuración
  history/            # datos que se versionan en git: el historial
  cmd/topwx/           # línea de comandos: actual, etfq, quant, evaluator, visor, desviacion, sector, panel, export, site, prune y pipeline
  internal/           # la lógica, un paquete por responsabilidad (internal/site genera los datos del sitio)
  output/             # JSON de datos que lee topwx site (report.json, evaluator.json, visor.json, sector.json); se crea solo
frontend/             # app Vue (Vite) del sitio; public/data y el resto de public/ los genera topwx site (no se versionan)
```

| Comando | Para qué sirve |
|---|---|
| `topwx actual` | Top N de hoy: las acciones del S&P 500 con mejor retorno en el plazo configurado |
| `topwx etfq` | ETFs de iShares, Vanguard, SPDR, Invesco y Schwab: momentum y calidad (TER y AUM) dentro de su categoría |
| `topwx quant` | Modelo por score: scores de momentum, de salud financiera y técnico del S&P 500 y Markowitz sobre las mejores |
| `topwx evaluator` | Evaluador de empresas: análisis fundamental del S&P 500; escribe `output/evaluator.json` |
| `topwx visor` | Visor: rendimientos, riesgo y comparación contra SPY de las acciones grandes y los ETFs de mayor AUM; escribe `output/visor.json` |
| `topwx desviacion` | Canal de desviación estándar del S&P 500, ETF e IPSA; escribe `output/desviacion/` |
| `topwx panel` | Panel SP500: precios, fundamentales de la SEC, indicadores, carteras 13F y análisis; escribe `output/panel/` |
| `topwx sector` | Sectores: señal de rotación mensual y tendencia de los 11 ETF sectoriales SPDR; escribe `output/sector.json` |
| `topwx pipeline` | Pipeline completo: Top actual de cada universo + ETFs + modelo por score + evaluador + visor + desviación estándar + sectores + panel SP500 + JSON + datos del sitio + limpieza |
| `topwx prune` | Limpieza de lo viejo: caché vencida y precios fuera de la ventana (el pipeline la corre al final) |
| `topwx site` | Genera los datos del sitio en `frontend/` (app Vue; `npm run build` arma la SPA) |
| `topwx export` | Escribe el JSON en `output/report.json` (lo hacen solos los comandos al terminar) |
| `backend/data/`, `backend/log/` | Base SQLite y logs; se crean solos |

El detalle de los paquetes de `backend/internal/` (config, db, repo, yahoo, market, engine, actual, etf, etfq, quant,
report, cleanup, pipeline...) está en [`backend/README.md`](backend/README.md).

**Sitio: datos (`backend/internal/site/`)**

| Archivo | Responsabilidad |
|---|---|
| `site.go`, `build.go` | Paquete; `build.go` lee los JSON (`LoadInputs`), arma los datos de cada página y los escribe en `frontend/` (`Build`); si falta un JSON, la página lo avisa |
| `shell.go` | Cáscara común: encabezado, pestañas en nueve grupos (Momentum, ETFs, Acciones por score, Análisis fundamental, Visor, Sectores, Panel SP500, Desviación estándar y Grafo), Home / About / tema, subtítulo y pie (fecha de generación y aviso de que no es una recomendación de inversión) |
| `actual_page.go` | Top actual (Home): un bloque por universo con selector, cambios, suplentes y seguimiento |
| `etfq_page.go`, `quant_page.go` | ETFs por gestora y modelo por score (cómo se calcula, Markowitz y ranking) |
| `evaluator_page.go`, `evaluator_xlsx.go`, `evalfmt.go` | Evaluador: listado, ficha de cada empresa (`empresas/<TICKER>.json`) y exportación a Excel |
| `desviacion_page.go` | Desviación estándar: copia `output/desviacion/` a `public/desviacion/` y arma el selector de universos |
| `panel_page.go` | Panel SP500: lee `output/panel/web/`, arma el cuerpo de cada página, la ficha de cada empresa (con medianas del sector, comparables y gestores) y la cartera de cada gestor en `public/panel/` |
| `sector_page.go` | Sectores: pasa `output/sector.json` como cuerpo de la página |
| `table_data.go` | Filas de las tablas grandes: las saca del JSON de la página y las escribe en `public/tablas/<nombre>.json` (claves cortas que lee `table.js`) |
| `visor_page.go`, `visor_format.go` | Visor: la página lleva solo pestañas y encabezados; cada sección va a `public/visor/<sección>.json` con las celdas ya formateadas y los valores crudos para filtrar, ordenar y descargar CSV |
| `about_page.go` | About: qué se muestra, conceptos, fuentes y límites |
| `format.go`, `table.go` | Formato es-AR (porcentajes, dinero, miles) y piezas comunes de las tablas (encabezados, filas, celdas, clases de color) |

**Sitio: presentación (`frontend/`, Vue + Vite)**

| Ruta | Responsabilidad |
|---|---|
| `index.html`, `vite.config.js` | Entrada de Vite (metas, tema) y configuración: `SITE_BASE`, copias de `index.html` por página y `404.html`, y vitest |
| `src/main.js`, `App.vue`, `router.js`, `pages.js` | Arranque, raíz, rutas `.html` y lista de páginas |
| `src/components/AppShell.vue` | Cáscara común de todas las páginas |
| `src/views/*.vue` | Una vista por página |
| `src/components/` | Tablas (`DataTable`, `TableCell`, `SortHeader`, `Pager`, `Hint`) |
| `src/composables/` | `usePage` (JSON de página), `useTheme`, `useEmpresa`, `useColumnasEstables` (el ancho de cada columna solo crece, así no se corren al paginar o filtrar) |
| `src/lib/desviacion.js` | Desviación estándar: baja el universo elegido, arma resumen, señales y ranking, y dibuja en SVG el canal de 10, 5, 3 y 1 año de cada instrumento |
| `src/lib/sector.js` | Sectores (con `SectorView.vue`): filas de cada gráfico, fechas y SVG de barras horizontales con marcas de hace 5 y 20 días y línea del SPY |
| `src/lib/panel.js`, `panel-graficos.js` | Panel SP500: formatos es-AR, columnas de las tablas, orden, CSV y especificaciones de los gráficos de Plotly (con los colores del tema) |
| `src/components/PlotlyChart.vue`, `PanelTable.vue`, `PanelCards.vue`, `PanelSeccion.vue` | Panel SP500: gráfico de Plotly (la biblioteca se baja solo al acercarse a un gráfico), tabla ordenable con descarga a CSV, tarjetas de indicadores y secciones |
| `src/views/Panel*View.vue` | Panel SP500: Resumen, Screening, Riesgo, Empresas, Ficha (`panel-ficha.html#AAPL`), Carteras y Cartera de un gestor (`panel-cartera.html#slug`) |
| `src/lib/table.js` | Lógica pura de las tablas: filtros, búsqueda, orden y paginación. Las tablas grandes (Modelo por score, ETFs por gestora y Evaluador) bajan sus filas de `tablas/<nombre>.json` y pintan solo la página actual; las chicas (Top actual) llevan las filas en `data/<página>.json` |
| `src/lib/visor.js` | Visor (con `VisorView.vue`): baja `visor/<sección>.json` al abrir cada pestaña, filtra, ordena y pinta solo las 12 filas de la página actual |
| `src/lib/empresa.js`, `fetch-json.js` | Clave de la ficha según el hash y descarga de JSON con caché (la ficha incluye los diagramas de flujos) |
| `tools/grafo/` | Datos del grafo (Python, solo biblioteca estándar): `catalogo.py` (empresas y enlaces curados), `sec.py` (cliente de la SEC con reintentos), `extraer_10k/13f/8k.py`, `calidad.py` (validación), `grafo_tech.py` (escribe `frontend/public/grafo/grafo.json`), `actualizar.py` (pipeline) y `test_grafo.py` (`python -m unittest test_grafo`). Lo corre cada lunes `.github/workflows/grafo.yml`, que necesita el secret `SEC_USER_AGENT` |
| `src/lib/grafo.js` | Grafo de empresas tecnológicas (con `GrafoView.vue`): dibuja `public/grafo/grafo.json` en un canvas (grafo, burbujas y burbujas 3D) con filtros y evidencia |
| `src/lib/hint-pop.js`, `bunny.js`, `links.js` | Globo de ayuda táctil, conejito del pie y navegación SPA con los enlaces que arma Go |
| `src/styles/site.css` | Estilos, temas y reglas para móvil (≤ 640 px) |
| `src/**/*.test.js` | Tests de la lógica y los componentes (vitest + jsdom + @vue/test-utils) |

**Estabilidad del diseño.** Para que nada salte mientras cargan los datos (layout shift): `html` reserva el espacio de la barra de scroll (`scrollbar-gutter: stable`); `.page` ocupa al menos el alto de la pantalla y el pie queda al fondo; la cáscara, el detalle de Desviación y el panel del Grafo reservan su alto antes de que lleguen los datos; el encabezado de una tabla permanece oculto (`thead.sin-datos`, mantiene su espacio) hasta que la tabla tiene datos; y la primera celda de una fila lleva siempre un borde derecho transparente que el hover solo colorea. Al agregar una vista que carga datos tarde, reservar su alto o su ancho de la misma forma.

El sitio está pensado para PC y smartphones: en móvil las pestañas se acomodan en varias filas, las tablas se desplazan de lado con la primera columna fija, los campos y botones tienen tamaño táctil y las ayudas (`?`) se abren con un toque.

Los tests de Go están junto al código (`visor_test.go`, `pages_test.go`) y generan los datos con JSON de ejemplo.

**Agregar algo nuevo.** Un comando: una fila en `commands` (`backend/cmd/topwx/main.go`) y su `runX` en `commands.go`. Una página del sitio: un `<nombre>_page.go` que arma los datos, una plantilla en `templates/`, su paso en `build.go` y, si lleva pestaña, una entrada en `tabs` (`shell.go`); las tablas reutilizan `table.go`, `partials.html` y `static/table.js`.

**Tests.** Backend: un archivo de tests por paquete; no usan red (Yahoo se simula con un servidor local) y los datos son
sintéticos. Los indicadores técnicos, Ledoit-Wolf y Markowitz se comparan contra valores de referencia calculados con herramientas externas.

```
cd backend && go test ./...
cd frontend && npm test        # vitest + jsdom: chart.js y site.js
```

**Mantenimiento de los códigos de error.** El catálogo está en `backend/internal/errs`. Los IDs no se reutilizan ni se
renumeran; todo aviso o error usa `CODIGO.Msg("texto")` o `CODIGO.Errorf(...)`, y cada código nuevo se documenta en la tabla de arriba.


## Publicación (GitHub Actions y Pages)

`.github/workflows/deploy.yml` corre en días hábiles después del cierre de EE. UU., a mano (`workflow_dispatch`) y en cada
push a `main`:

1. Restaura la base SQLite desde el caché de Actions (`backend/data`), corre los tests y el pipeline.
2. Hace commit de `backend/history/history.json` si cambió (el commit del bot no
   dispara otra ejecución).
3. Arma el sitio (Vue + Vite) (`npm ci && npm test && npm run build` en `frontend/`, con `SITE_BASE` según el nombre del repositorio) y publica `frontend/dist` en GitHub Pages.

El paso del pipeline recibe el secreto `SEC_USER_AGENT` («Nombre correo@dominio.com», Settings > Secrets and variables > Actions; es el mismo que usa
`grafo.yml`). El Panel SP500 es un paso opcional: si el secreto falta o la SEC o Yahoo fallan, ese paso avisa (`TOP-PAN-001` o `TOP-PAN-003`) y el
resto del sitio se publica igual, con las páginas del panel indicando qué comando correr. El panel agrega unos 2 minutos a la corrida.

Requiere activar Settings > Pages > Source = **GitHub Actions**. Si el caché se pierde (GitHub lo borra tras 7 días sin
uso), la siguiente ejecución vuelve a bajar los precios (varios minutos) y restaura el historial desde el JSON. Si el
pipeline falla (por ejemplo, rate limit de Yahoo), no se publica nada y la web sigue con la versión anterior.

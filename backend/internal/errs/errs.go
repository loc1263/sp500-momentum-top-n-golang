// Package errs es el catálogo de códigos de error y aviso (al estilo ORA-00942): cada mensaje del log y de los errores
// lleva su ID.
//
// Formato: TOP-<ÁREA>-<NNN>. Áreas: CFG configuración, NET descargas, DAT datos, BKT backtest, ACT Top actual,
// ETF referencia libre de riesgo de los ETFs, GES ETFs por gestora, QNT modelo por score, EVA evaluador, VIS visor, DES canal de desviación estándar, SEC sectores, PAN Panel SP500. Los IDs no se reutilizan ni se renumeran: documentarlos en la tabla de errores del README.
//
// Fecha: 2026-11-19
package errs

import "fmt"

type Code struct {
	ID     string
	Level  string
	Title  string
	Action string
}

func (c Code) Msg(text string) string { return c.ID + ": " + text }

func (c Code) Errorf(format string, args ...any) error {
	return fmt.Errorf("%s: %s", c.ID, fmt.Sprintf(format, args...))
}

var Catalog = map[string]Code{}

func code(id, level, title, action string) Code {
	if _, dup := Catalog[id]; dup {
		panic("código de error repetido: " + id)
	}
	c := Code{id, level, title, action}
	Catalog[id] = c
	return c
}

var (
	CfgMissing = code("TOP-CFG-001", "warning", "No existe el archivo de configuración",
		"Se usan los valores por defecto. Crea config.toml o pasa --config con la ruta correcta.")
	CfgBadDates = code("TOP-CFG-002", "error", "start_date no es anterior a end_date",
		"Corrige [backtest] start_date / end_date o backtest_years en config.toml.")
	CfgShortHistory = code("TOP-CFG-003", "warning", "El período del backtest empieza antes del histórico descargado",
		"Sube [data] history_years (debe superar el mayor período + 1 año).")
	CfgUnknownKey = code("TOP-CFG-004", "error", "Sección o clave desconocida en la configuración",
		"Casi siempre es un typo en config.toml: compáralo con backend/config.toml.")
	CfgInvalid = code("TOP-CFG-005", "error", "Valor inválido en la configuración",
		"Corrige en config.toml las claves que indica el mensaje (por ejemplo batch_size o months en 0, o una fracción fuera de 0 a 1).")
)

var (
	NetComposition = code("TOP-NET-001", "error", "Falló la descarga de la composición del índice",
		"Revisa la conexión; se usa lo guardado en SQLite. Reintenta o usa --no-cache.")
	NetFallback = code("TOP-NET-002", "warning", "Se usa la composición guardada en SQLite",
		"Los datos pueden estar desactualizados; vuelve a correr cuando haya conexión.")
	NetCurrentList = code("TOP-NET-003", "error", "Falló la descarga de la lista actual del S&P 500",
		"Se usa la guardada en SQLite (puede ser vieja). Revisa la conexión.")
	NetWikiFormat = code("TOP-NET-004", "error", "No se encontró la tabla de cambios en Wikipedia",
		"Es probable que Wikipedia cambiara el formato de la página; hay que ajustar el lector.")
	NetRateLimit = code("TOP-NET-005", "error", "Yahoo limitó las solicitudes (rate limit) y quedaron tickers sin datos",
		"Ya se reintentó con espera. Vuelve a correr más tarde; los tickers afectados no entran en el ranking.")
	NetRateRetry = code("TOP-NET-006", "warning", "Yahoo limitó las solicitudes; se reintenta tras una espera",
		"No requiere acción: si el reintento funciona no se pierde nada.")
	NetYahoo = code("TOP-NET-007", "warning", "Yahoo informó un error al descargar datos",
		"Revisa el mensaje original; los tickers afectados pueden quedar sin datos.")
)

var (
	DatBadDates = code("TOP-DAT-001", "warning", "Filas con fecha no interpretable en la tabla de cambios",
		"Se ignoran. Si son muchas, el formato de la fuente cambió.")
	DatNoHistory = code("TOP-DAT-002", "warning", "Sin composición histórica para esa fecha",
		"Esa fecha queda sin constituyentes; revisa history_years y el CSV histórico.")
	DatNoShares = code("TOP-DAT-003", "warning", "Sin dato de acciones en circulación para algunos tickers",
		"Su capitalización queda en n/d y no entran en un universo filtrado por capitalización.")
	DatNoCurrent = code("TOP-DAT-004", "error", "No hay lista actual del S&P 500",
		"No se descargó ni existe en SQLite. Corre con conexión a internet.")
	DatNoOHLCV = code("TOP-DAT-006", "warning", "Sin precios de apertura, máximo, mínimo o volumen para algunos tickers",
		"Quedan fuera del score técnico y del ranking final; suele ser un límite de Yahoo o un ticker nuevo. "+
			"Vuelve a correr más tarde.")
	DatNoFundamentals = code("TOP-DAT-005", "warning", "Sin datos financieros para algunos tickers",
		"Quedan fuera del score de salud y del ranking final; suele ser un límite de Yahoo o un ticker "+
			"nuevo. Vuelve a correr más tarde.")
	DatDBNewer = code("TOP-DAT-007", "error", "La base SQLite es de una versión más nueva del programa",
		"Actualiza el código (git pull) o usa otra base en [data] db_path; no se modifica la base.")
)

var (
	BktEmpty = code("TOP-BKT-001", "error", "El backtest no generó ningún rebalanceo",
		"Revisa las fechas, el histórico descargado y que el universo no sea demasiado chico.")
	BktNoConstituents = code("TOP-BKT-002", "warning", "Sin constituyentes en la fecha de rebalanceo",
		"Se omite ese rebalanceo.")
	BktFewTickers = code("TOP-BKT-003", "warning", "Pocos tickers disponibles en la fecha de rebalanceo",
		"Se omiten esos rebalanceos (menos de 10 candidatos); se avisa una vez por universo y período con el "+
			"rango de fechas. Frecuente en mega-cap con períodos largos.")
	BktShortWindow = code("TOP-BKT-004", "warning", "Ventana de precios insuficiente para rankear",
		"Se omite ese rebalanceo.")
	BktNoPrices = code("TOP-BKT-005", "warning", "Sin precios para mantener la selección durante el período",
		"El retorno de ese período no se computa.")
	BktTermFailed = code("TOP-BKT-006", "warning", "Un plazo/calendario de arranque no produjo resultado",
		"Se omite ese calendario; el resto continúa.")
)

var (
	ActShortWindow = code("TOP-ACT-001", "error", "No hay ruedas de precios suficientes",
		"Descarga más historia (--no-cache) o reduce el plazo en meses.")
	ActGaps = code("TOP-ACT-002", "warning", "Tickers con huecos en la ventana quedan fuera del ranking",
		"Misma regla que el backtest. Revisa si Yahoo falló para esos tickers y reintenta.")
)

var (
	EtfNoRiskFree = code("TOP-ETF-005", "warning", "La referencia libre de riesgo no está disponible",
		"El score se calcula sin restarla (los ETFs casi sin riesgo quedan arriba). "+
			"Revisa [etfq] risk_free_ticker: debe ser un ETF de las gestoras y tener historia completa.")
)

var (
	GesNoFamily = code("TOP-GES-001", "warning", "Una gestora no devolvió ETFs",
		"Yahoo falló o no conoce ese nombre. Revisa [etfq] families: name debe ser el fundFamily de Yahoo (p. ej. 'iShares'). Las demás gestoras siguen.")
	GesNoCategory = code("TOP-GES-002", "warning", "ETFs sin categoría",
		"Yahoo no informó la categoría: esos ETFs se comparan entre sí como 'Sin categoría'. Se reintenta en la próxima corrida.")
	GesEmpty = code("TOP-GES-003", "error", "Ningún ETF de las gestoras se pudo rankear",
		"Revisa la conexión y [etfq] families; los ETFs nuevos entran cuando acumulan historia para el plazo más largo.")
)

var (
	QntNoSignal = code("TOP-QNT-001", "error", "No hay acciones suficientes para el ranking del modelo por score",
		"Descarga más historia (--no-cache) o baja [quant] top_n; revisa también TOP-DAT-005.")
)

var (
	EvaNoData = code("TOP-EVA-001", "warning", "Empresas sin datos fundamentales en Yahoo",
		"Quedan fuera del evaluador; se reintentan en la próxima corrida.")
	EvaTooFew = code("TOP-EVA-002", "error", "Se obtuvieron datos de muy pocas empresas",
		"No se guardó el resultado para no reemplazar el anterior con uno incompleto. Suele ser un límite de Yahoo: reintenta más tarde "+
			"o baja [evaluator] min_coverage.")
	EvaNoList = code("TOP-EVA-003", "warning", "Una de las listas de empresas está vacía",
		"El evaluador sigue con las demás. Para el S&P 500, corre antes topwx actual o el pipeline completo (bajan la lista actual del índice); "+
			"si no quieres ese universo, pon [evaluator] sp500 = false.")
)

var (
	VisNoRef = code("TOP-VIS-001", "error", "No se pudo bajar el historial de SPY",
		"SPY es la referencia de beta y de los rendimientos relativos. Revisa la conexión o reintenta más tarde (suele ser un límite de Yahoo).")
	VisNoUniverse = code("TOP-VIS-002", "error", "El screener de Yahoo no devolvió instrumentos",
		"Revisa la conexión y [visor] (cap_min_billions, etf_top, etf_aum_min_millions); reintenta más tarde.")
	VisNoData = code("TOP-VIS-003", "warning", "Instrumentos sin historial en Yahoo",
		"Quedan fuera de la tabla; se reintentan en la próxima corrida.")
	VisTooFew = code("TOP-VIS-004", "error", "Se obtuvieron datos de muy pocos instrumentos",
		"No se guardó el resultado para no reemplazar el anterior con uno incompleto. Suele ser un límite de Yahoo: reintenta más tarde "+
			"o baja [visor] min_coverage.")
)

var (
	DesUniverso = code("TOP-DES-001", "warning", "No se pudo calcular un universo del canal de desviación",
		"Se conserva el resultado anterior de ese universo y se sigue con los demás. Revisa la conexión o reintenta más tarde.")
	DesSinDatos = code("TOP-DES-002", "warning", "Instrumentos sin precios en Yahoo para el canal de desviación",
		"Quedan fuera del ranking; se reintentan en la próxima corrida.")
	DesPocos = code("TOP-DES-003", "error", "Se obtuvieron precios de muy pocos instrumentos del universo",
		"No se guardó el universo para no reemplazar el anterior con uno incompleto. Suele ser un límite de Yahoo: reintenta más tarde "+
			"o baja [desviacion] min_coverage.")
	DesTodos = code("TOP-DES-004", "error", "No se pudo calcular ningún universo del canal de desviación",
		"Revisa la conexión y el log de la corrida; reintenta más tarde.")
)

var (
	SecSinDatos = code("TOP-SEC-001", "warning", "ETF sectoriales sin precios en Yahoo",
		"Quedan fuera de la señal y del seguimiento; se reintentan en la próxima corrida.")
	SecPocos = code("TOP-SEC-002", "error", "Se obtuvieron precios de muy pocos ETF sectoriales",
		"No se guardó el resultado para no reemplazar el anterior con uno incompleto. Suele ser un límite de Yahoo: reintenta más tarde "+
			"o baja [sector] min_coverage.")
	SecCalculo = code("TOP-SEC-003", "error", "No se pudo calcular la señal o el seguimiento de sectores",
		"Faltan datos: la señal necesita [sector] lookback + 2 meses cerrados y el seguimiento 55 sesiones. Sube [sector] years o reintenta más tarde.")
)

var (
	PanSinContacto = code("TOP-PAN-001", "error", "Falta el contacto para la SEC",
		"La SEC exige identificarse con «Nombre correo@dominio.com». Define la variable de entorno SEC_USER_AGENT (en GitHub, el secreto del mismo nombre) "+
			"o [panel.sec] user_agent en config.local.toml.")
	PanSinDatos = code("TOP-PAN-002", "warning", "Símbolos sin datos en el Panel SP500",
		"Quedan fuera del panel; se reintentan en la próxima corrida. El detalle de cada causa está en el log.")
	PanPocos = code("TOP-PAN-003", "error", "Se superó el máximo de símbolos fallidos de una etapa del Panel SP500",
		"No se guardó la etapa para no reemplazar el resultado anterior con uno incompleto. Suele ser un límite de Yahoo o de la SEC: reintenta más tarde "+
			"o sube [panel] max_failed.")
	PanFaltaEntrada = code("TOP-PAN-004", "error", "Falta un archivo de una etapa anterior del Panel SP500",
		"Corre antes las etapas que lo generan: topwx panel precios sec (o sin etapas, para correr todas).")
	PanCartera = code("TOP-PAN-005", "warning", "No se pudo leer el 13F de un gestor",
		"Se omite ese trimestre o gestor; el resto de las carteras se publica igual.")
	PanDato = code("TOP-PAN-006", "warning", "Dato del Panel SP500 a revisar",
		"No se alteró ni se rellenó: el campo queda vacío o el símbolo fuera del cálculo, y el motivo está en el log.")
)

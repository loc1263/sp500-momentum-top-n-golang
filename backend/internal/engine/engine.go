// Ranking de acciones por retorno sobre la matriz de precios (lo usa el Top actual).
//
// Fecha: 2026-11-19

package engine

import (
	"fmt"
	"time"

	"github.com/loc1263/gologx"
	"topwx/internal/dateutil"
	"topwx/internal/errs"
)

// RankReturns ordena los tickers por retorno de las últimas lookback ruedas hasta when; ok es false si no hay ruedas suficientes.
func RankReturns(m *Matrix, tickers []string, when time.Time, lookback int) ([]Ranked, bool) {
	rows := m.RowsUntil(when)
	needed := lookback + 1
	if rows < needed {
		gologx.Warnf(errs.BktShortWindow.Msg("Ventana de precios insuficiente en %s%s, se omite"), dateutil.Day(when),
			fmt.Sprintf(" (solo %d filas de precios, <%d)", rows, needed))
		return nil, false
	}
	return m.Returns(tickers, when, lookback)
}

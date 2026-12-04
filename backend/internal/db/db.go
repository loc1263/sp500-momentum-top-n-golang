// Package db abre SQLite (un único archivo), aplica las migraciones y guarda los
// metadatos de caché.
//
// Fecha: 2026-11-19
package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/loc1263/gologx"
	"topwx/internal/errs"
)

type Migration struct {
	Version int
	Script  string
}

var Migrations = []Migration{
	{1, `
CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT);
CREATE TABLE IF NOT EXISTS constituents_history (date TEXT PRIMARY KEY, tickers TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS constituents_current (ticker TEXT PRIMARY KEY);
CREATE TABLE IF NOT EXISTS index_changes (
    date TEXT NOT NULL, added TEXT, removed TEXT, reason TEXT
);
CREATE TABLE IF NOT EXISTS prices (
    ticker TEXT NOT NULL, date TEXT NOT NULL, close REAL NOT NULL,
    PRIMARY KEY (ticker, date)
);
CREATE TABLE IF NOT EXISTS shares (ticker TEXT PRIMARY KEY, shares REAL, fetched TEXT);
CREATE TABLE IF NOT EXISTS no_data_tickers (ticker TEXT PRIMARY KEY, checked TEXT);
CREATE TABLE IF NOT EXISTS runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT, run_at TEXT, params TEXT,
    start_date TEXT, end_date TEXT,
    final_capital REAL, total_return REAL, cagr REAL
);
CREATE TABLE IF NOT EXISTS selections (
    run_id INTEGER, rebalance_date TEXT, rank INTEGER, ticker TEXT, return_lookback REAL
);
CREATE TABLE IF NOT EXISTS equity (run_id INTEGER, date TEXT, capital REAL);
CREATE TABLE IF NOT EXISTS actual_picks (
    run_at TEXT, as_of TEXT, months INTEGER, min_cap_billions REAL,
    rank INTEGER, ticker TEXT, return_lookback REAL, price REAL, market_cap REAL
);
CREATE TABLE IF NOT EXISTS actual_alternates (
    run_at TEXT, as_of TEXT, months INTEGER, min_cap_billions REAL,
    rank INTEGER, ticker TEXT, return_lookback REAL, price REAL, market_cap REAL
);
CREATE TABLE IF NOT EXISTS etf_scores (
    run_at TEXT, as_of TEXT, rank INTEGER, ticker TEXT, score REAL, vol REAL, max_dd REAL, sma_dist REAL,
    returns TEXT
);
CREATE TABLE IF NOT EXISTS fundamentals (ticker TEXT PRIMARY KEY, fetched TEXT, data TEXT);
CREATE TABLE IF NOT EXISTS ohlcv (
    ticker TEXT NOT NULL, date TEXT NOT NULL, open REAL, high REAL, low REAL, close REAL NOT NULL, volume REAL,
    PRIMARY KEY (ticker, date)
);
CREATE TABLE IF NOT EXISTS quant_runs (run_at TEXT PRIMARY KEY, as_of TEXT, payload TEXT);
CREATE INDEX IF NOT EXISTS idx_selections_run ON selections (run_id);
CREATE INDEX IF NOT EXISTS idx_equity_run ON equity (run_id);
CREATE INDEX IF NOT EXISTS idx_runs_run_at ON runs (run_at);
`},
	{2, `
CREATE INDEX IF NOT EXISTS idx_actual_picks_key ON actual_picks (months, min_cap_billions, as_of);
CREATE INDEX IF NOT EXISTS idx_actual_alternates_run ON actual_alternates (run_at);
CREATE INDEX IF NOT EXISTS idx_etf_scores_as_of ON etf_scores (as_of);
CREATE INDEX IF NOT EXISTS idx_prices_date ON prices (date);
`},
	{3, `
CREATE TABLE IF NOT EXISTS etfq_category (ticker TEXT PRIMARY KEY, category TEXT NOT NULL, fetched TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS etfq_runs (run_at TEXT PRIMARY KEY, as_of TEXT, payload TEXT);
`},
	{4, `
CREATE TABLE IF NOT EXISTS ipsa_runs (run_at TEXT PRIMARY KEY, as_of TEXT, payload TEXT);
`},
	{5, `
DROP TABLE IF EXISTS ipsa_runs;
`},
	{6, `
DROP TABLE IF EXISTS selections;
DROP TABLE IF EXISTS equity;
DROP TABLE IF EXISTS runs;
`},
}

func LatestVersion() int { return Migrations[len(Migrations)-1].Version }

func SchemaVersion(db *sql.DB) (int, error) {
	var v int
	err := db.QueryRow("PRAGMA user_version").Scan(&v)
	return v, err
}

func Migrate(db *sql.DB) error {
	current, err := SchemaVersion(db)
	if err != nil {
		return err
	}
	if current > LatestVersion() {
		return errs.DatDBNewer.Errorf("La base tiene el esquema v%d y este código llega a v%d.", current, LatestVersion())
	}
	for _, m := range Migrations {
		if m.Version <= current {
			continue
		}
		if _, err := db.Exec(m.Script); err != nil {
			return fmt.Errorf("migración v%d: %w", m.Version, err)
		}
		if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d", m.Version)); err != nil {
			return err
		}
		gologx.Debugf("Esquema SQLite migrado a v%d", m.Version)
	}
	return nil
}

const pragmas = "_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)" +
	"&_pragma=temp_store(MEMORY)&_pragma=cache_size(-65536)&_pragma=mmap_size(1073741824)&_pragma=wal_autocheckpoint(20000)"

func Open(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?"+pragmas)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := Migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	abs, _ := filepath.Abs(path)
	gologx.Debugf("SQLite abierta: %s", abs)
	return db, nil
}

func Tx(db *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func GetMeta(db *sql.DB, key string) (string, bool) {
	var v sql.NullString
	if err := db.QueryRow("SELECT value FROM meta WHERE key = ?", key).Scan(&v); err != nil || !v.Valid {
		return "", false
	}
	return v.String, true
}

func SetMeta(db *sql.DB, key string, value any) error {
	_, err := db.Exec("INSERT OR REPLACE INTO meta (key, value) VALUES (?, ?)", key, fmt.Sprint(value))
	return err
}

func FetchedToday(db *sql.DB, key string) bool {
	v, ok := GetMeta(db, key)
	return ok && v == Today()
}

func Today() string { return time.Now().Format("2006-01-02") }

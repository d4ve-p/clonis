package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

type Store struct {
	Db *sql.DB
}

var (
	s_db *Store
	dbMu sync.Mutex
)

func GetDatabase() (*Store, error) {
	dbMu.Lock()
	defer dbMu.Unlock()

	if s_db != nil {
		return s_db, nil
	}

	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./clonis_data"
	}
	dbPath := filepath.Join(dataDir, "clonis.db")

	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// modernc.org/sqlite handles concurrent access best with a single connection + busy_timeout.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	if _, err := db.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA journal_mode = WAL;"); err != nil {
		_ = db.Close()
		return nil, err
	}

	store := &Store{Db: db}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}

	s_db = store
	return s_db, nil
}
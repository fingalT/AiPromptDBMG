package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) Conn() *sql.DB {
	return d.conn
}

func (d *DB) migrate() error {
	sql := `CREATE TABLE IF NOT EXISTS history (
		id          TEXT PRIMARY KEY,
		raw_input   TEXT NOT NULL,
		refined     TEXT NOT NULL,
		model_used  TEXT DEFAULT '',
		created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
		tags        TEXT DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_history_created_at ON history(created_at);`
	_, err := d.conn.Exec(sql)
	return err
}

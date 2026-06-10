package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init(dbPath string) error {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	var err error
	DB, err = sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return err
	}

	DB.SetMaxOpenConns(1) // SQLite single-writer
	DB.SetMaxIdleConns(1)

	if err := DB.Ping(); err != nil {
		return err
	}

	if err := migrate(); err != nil {
		return err
	}

	log.Println("[DB] Database initialized successfully")
	return nil
}

func migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id            TEXT PRIMARY KEY,
		username      TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		display_name  TEXT NOT NULL DEFAULT '',
		created_at    INTEGER NOT NULL,
		updated_at    INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS refresh_tokens (
		id            TEXT PRIMARY KEY,
		user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		token_hash    TEXT NOT NULL,
		expires_at    INTEGER NOT NULL,
		created_at    INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);
	CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires ON refresh_tokens(expires_at);

	CREATE TABLE IF NOT EXISTS tables (
		id            TEXT PRIMARY KEY,
		owner_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		title         TEXT NOT NULL,
		description   TEXT NOT NULL DEFAULT '',
		table_date    TEXT NOT NULL,
		sort_order    INTEGER NOT NULL DEFAULT 0,
		color         TEXT NOT NULL DEFAULT '#2196F3',
		is_archived   INTEGER NOT NULL DEFAULT 0,
		version       INTEGER NOT NULL DEFAULT 1,
		created_at    INTEGER NOT NULL,
		updated_at    INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_tables_owner ON tables(owner_id);
	CREATE INDEX IF NOT EXISTS idx_tables_owner_date ON tables(owner_id, table_date);
	CREATE INDEX IF NOT EXISTS idx_tables_date ON tables(table_date);

	CREATE TABLE IF NOT EXISTS tasks (
		id            TEXT PRIMARY KEY,
		table_id      TEXT NOT NULL REFERENCES tables(id) ON DELETE CASCADE,
		title         TEXT NOT NULL,
		description   TEXT NOT NULL DEFAULT '',
		is_completed  INTEGER NOT NULL DEFAULT 0,
		priority      INTEGER NOT NULL DEFAULT 0,
		sort_order    INTEGER NOT NULL DEFAULT 0,
		due_time      INTEGER,
		completed_at  INTEGER,
		assigned_to   TEXT,
		version       INTEGER NOT NULL DEFAULT 1,
		created_at    INTEGER NOT NULL,
		updated_at    INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_tasks_table ON tasks(table_id);
	CREATE INDEX IF NOT EXISTS idx_tasks_completed ON tasks(table_id, is_completed);
	CREATE INDEX IF NOT EXISTS idx_tasks_priority ON tasks(table_id, priority);

	CREATE TABLE IF NOT EXISTS table_shares (
		id            TEXT PRIMARY KEY,
		table_id      TEXT NOT NULL REFERENCES tables(id) ON DELETE CASCADE,
		user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		permission    TEXT NOT NULL DEFAULT 'read',
		created_at    INTEGER NOT NULL
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_share_unique ON table_shares(table_id, user_id);
	CREATE INDEX IF NOT EXISTS idx_share_user ON table_shares(user_id);

	CREATE TABLE IF NOT EXISTS sync_log (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		entity_type   TEXT NOT NULL,
		entity_id     TEXT NOT NULL,
		operation     TEXT NOT NULL,
		payload       TEXT NOT NULL,
		version       INTEGER NOT NULL DEFAULT 1,
		created_at    INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_sync_log_user ON sync_log(user_id, id);
	CREATE INDEX IF NOT EXISTS idx_sync_log_entity ON sync_log(entity_type, entity_id);
	`

	_, err := DB.Exec(schema)
	return err
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}

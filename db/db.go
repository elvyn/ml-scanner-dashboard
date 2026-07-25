package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init(dbPath string) error {
	var err error
	DB, err = sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return err
	}

	if err = DB.Ping(); err != nil {
		return err
	}

	if err = migrate(); err != nil {
		return err
	}

	log.Printf("Database initialized: %s", dbPath)
	return nil
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}

func migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS scans (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		scan_time TEXT NOT NULL,
		hostname TEXT,
		platform TEXT,
		total_agents INTEGER DEFAULT 0,
		total_configs INTEGER DEFAULT 0,
		total_mcp_servers INTEGER DEFAULT 0,
		total_secrets INTEGER DEFAULT 0,
		critical_secrets INTEGER DEFAULT 0,
		high_secrets INTEGER DEFAULT 0,
		medium_secrets INTEGER DEFAULT 0,
		exposed_secrets INTEGER DEFAULT 0,
		world_readable_files INTEGER DEFAULT 0,
		agents_json TEXT,
		raw_json TEXT,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS secrets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		scan_id INTEGER REFERENCES scans(id) ON DELETE CASCADE,
		type TEXT,
		service TEXT,
		severity TEXT,
		location TEXT,
		masked_value TEXT,
		context TEXT,
		agent_name TEXT,
		line INTEGER,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_secrets_severity ON secrets(severity);
	CREATE INDEX IF NOT EXISTS idx_secrets_scan_id ON secrets(scan_id);
	CREATE INDEX IF NOT EXISTS idx_secrets_service ON secrets(service);
	CREATE INDEX IF NOT EXISTS idx_scans_time ON scans(scan_time);
	`

	_, err := DB.Exec(schema)
	return err
}

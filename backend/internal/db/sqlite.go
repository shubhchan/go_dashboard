package db

import (
	"database/sql"
	"fmt"
	"time"

	// Blank import registers the pure-Go SQLite driver with database/sql.
	_ "modernc.org/sqlite"
)

// Open connects to SQLite, enables WAL mode for better read/write concurrency,
// runs schema migrations, and seeds sample data if the database is empty.
func Open(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// WAL mode lets readers read while a writer is writing.
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	}
	for _, p := range pragmas {
		if _, err := conn.Exec(p); err != nil {
			conn.Close()
			return nil, fmt.Errorf("exec pragma %q: %w", p, err)
		}
	}

	if err := migrate(conn); err != nil {
		conn.Close()
		return nil, err
	}
	if err := seedIfEmpty(conn); err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
}

func migrate(conn *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		created_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS entries (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		mood_score INTEGER NOT NULL CHECK(mood_score BETWEEN 1 AND 5),
		note TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL,
		deleted INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	-- Index speeds up delta sync queries: WHERE updated_at > ?
	CREATE INDEX IF NOT EXISTS idx_entries_updated_at ON entries(updated_at);
	`
	if _, err := conn.Exec(schema); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	return nil
}

func seedIfEmpty(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil
	}

	now := time.Now().UTC()
	users := []struct{ id, name, email string }{
		{"u-1", "Aarav", "aarav@example.com"},
		{"u-2", "Maya", "maya@example.com"},
		{"u-3", "Liam", "liam@example.com"},
	}

	for i, u := range users {
		created := now.AddDate(0, 0, -(10 - i)).Format(time.RFC3339)
		if _, err := conn.Exec(
			"INSERT INTO users (id, name, email, created_at) VALUES (?, ?, ?, ?)",
			u.id, u.name, u.email, created,
		); err != nil {
			return fmt.Errorf("seed user %s: %w", u.id, err)
		}
	}

	// Seed 7 days of mood entries so the dashboard chart has data immediately.
	notes := []string{
		"Morning breathing session",
		"Short walk after lunch",
		"Busy afternoon, reset with tea",
		"Read for 20 minutes before bed",
		"Great sleep and calm start",
		"Evening journaling",
		"Steady focus all day",
	}
	for day := 6; day >= 0; day-- {
		for uIdx, u := range users {
			ts := now.AddDate(0, 0, -day).Add(time.Duration(uIdx) * time.Hour).Format(time.RFC3339)
			score := 3 + ((day + uIdx) % 3) // 3, 4, or 5
			id := fmt.Sprintf("e-%s-d%d", u.id, day)
			note := notes[(day+uIdx)%len(notes)]
			if _, err := conn.Exec(
				"INSERT INTO entries (id, user_id, mood_score, note, updated_at, deleted) VALUES (?, ?, ?, ?, ?, 0)",
				id, u.id, score, note, ts,
			); err != nil {
				return fmt.Errorf("seed entry %s: %w", id, err)
			}
		}
	}

	return nil
}

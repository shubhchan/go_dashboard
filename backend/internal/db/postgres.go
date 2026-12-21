package db

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	// Blank import registers the pgx driver with Go's standard database/sql package.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// HashPassword produces a deterministic salted SHA-256 hex digest.
// Note for learners: in production, replace this with golang.org/x/crypto/bcrypt.
func HashPassword(password string) string {
	sum := sha256.Sum256([]byte("calmly-salt:" + password))
	return hex.EncodeToString(sum[:])
}

// Open migrates without creating demo accounts unless explicitly requested.
func Open(databaseURL string) (*sql.DB, error) {
	conn, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if err := migrate(conn); err != nil {
		conn.Close()
		return nil, err
	}
	if err := migrateSync(conn); err != nil {
		conn.Close()
		return nil, err
	}
	if os.Getenv("CALMLY_DEMO") == "1" {
		if err := seedIfEmpty(conn); err != nil {
			conn.Close()
			return nil, err
		}

	}
	return conn, nil
}

func migrate(conn *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		role TEXT NOT NULL DEFAULT 'user',
		password_hash TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL,
		last_active TIMESTAMPTZ NOT NULL
	);

	CREATE TABLE IF NOT EXISTS sessions (
		token TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMPTZ NOT NULL
	);

	CREATE TABLE IF NOT EXISTS entries (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		mood_score INTEGER NOT NULL CHECK(mood_score BETWEEN 1 AND 5),
		note TEXT NOT NULL DEFAULT '',
		updated_at TIMESTAMPTZ NOT NULL,
		deleted BOOLEAN NOT NULL DEFAULT FALSE
	);

	CREATE TABLE IF NOT EXISTS journals (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		tags TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL
	);

	CREATE TABLE IF NOT EXISTS habits (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'mindfulness',
		streak INTEGER NOT NULL DEFAULT 0,
		completed_today BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL
	);

	CREATE TABLE IF NOT EXISTS gratitude_logs (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		prompt TEXT NOT NULL,
		text TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL
	);

	CREATE TABLE IF NOT EXISTS calm_sessions (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		kind TEXT NOT NULL,
		duration_minutes INTEGER NOT NULL,
		created_at TIMESTAMPTZ NOT NULL
	);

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
	users := []struct {
		id, name, email, role, password string
	}{
		{"u-admin", "Calmly Admin", "admin@calmly.app", "admin", "admin123"},
		{"u-1", "Aarav", "aarav@example.com", "user", "user123"},
		{"u-2", "Maya", "maya@example.com", "user", "user123"},
		{"u-3", "Liam", "liam@example.com", "user", "user123"},
	}

	for i, u := range users {
		ts := now.AddDate(0, 0, -(12 - i))
		if _, err := conn.Exec(
			"INSERT INTO users (id, name, email, role, password_hash, created_at, last_active) VALUES ($1, $2, $3, $4, $5, $6, $7)",
			u.id, u.name, u.email, u.role, HashPassword(u.password), ts, now,
		); err != nil {
			return fmt.Errorf("seed user %s: %w", u.id, err)
		}
	}

	notes := []string{
		"Morning breathing session",
		"Short walk after lunch",
		"Busy afternoon, reset with tea",
		"Read for 20 minutes before bed",
		"Great sleep and calm start",
		"Evening journaling",
		"Steady focus all day",
	}
	regularUsers := users[1:]
	for day := 6; day >= 0; day-- {
		for uIdx, u := range regularUsers {
			ts := now.AddDate(0, 0, -day).Add(time.Duration(uIdx) * time.Hour)
			score := 2 + ((day + uIdx) % 4)
			id := fmt.Sprintf("e-%s-d%d", u.id, day)
			_, _ = conn.Exec(
				"INSERT INTO entries (id, user_id, mood_score, note, updated_at, deleted) VALUES ($1, $2, $3, $4, $5, FALSE)",
				id, u.id, score, notes[(day+uIdx)%len(notes)], ts,
			)
			_, _ = conn.Exec(
				"INSERT INTO calm_sessions (id, user_id, kind, duration_minutes, created_at) VALUES ($1, $2, $3, $4, $5)",
				fmt.Sprintf("cs-%s-d%d", u.id, day), u.id, []string{"breathwork", "meditation", "body_scan", "soundscape"}[(day+uIdx)%4], 8+((day+uIdx)%15), ts,
			)
		}
	}

	journals := []struct{ id, uid, title, content, tags string }{
		{"j-1", "u-1", "Slowing down this week", "Noticed I feel steadier when I start the morning without checking notifications.", "morning,focus"},
		{"j-2", "u-2", "Evening reflection", "A 10-minute walk under the trees completely reset my stress levels.", "walk,nature"},
		{"j-3", "u-3", "Boundaries at work", "Saying no to one extra meeting gave me space to finish deep work calmly.", "work,balance"},
	}
	for i, j := range journals {
		ts := now.AddDate(0, 0, -i)
		_, _ = conn.Exec(
			"INSERT INTO journals (id, user_id, title, content, tags, created_at) VALUES ($1, $2, $3, $4, $5, $6)",
			j.id, j.uid, j.title, j.content, j.tags, ts,
		)
	}

	habits := []struct {
		id, uid, name, category string
		streak                  int
		done                    bool
	}{
		{"h-1", "u-1", "Morning Breathwork (5m)", "mindfulness", 14, true},
		{"h-2", "u-1", "No Screens Before Bed", "sleep", 6, false},
		{"h-3", "u-2", "Outdoor Walk (20m)", "movement", 9, true},
		{"h-4", "u-3", "Evening Gratitude Note", "mindfulness", 4, true},
	}
	for _, h := range habits {
		_, _ = conn.Exec(
			"INSERT INTO habits (id, user_id, name, category, streak, completed_today, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)",
			h.id, h.uid, h.name, h.category, h.streak, h.done, now,
		)
	}

	gratitudes := []struct{ id, uid, prompt, text string }{
		{"g-1", "u-1", "What made you smile today?", "A quiet cup of tea while watching the rain."},
		{"g-2", "u-2", "Who supported you recently?", "My friend checking in before my presentation."},
		{"g-3", "u-3", "One small win today", "Taking a proper lunch break away from my desk."},
	}
	for i, g := range gratitudes {
		ts := now.AddDate(0, 0, -i)
		_, _ = conn.Exec(
			"INSERT INTO gratitude_logs (id, user_id, prompt, text, created_at) VALUES ($1, $2, $3, $4, $5)",
			g.id, g.uid, g.prompt, g.text, ts,
		)
	}

	return nil
}

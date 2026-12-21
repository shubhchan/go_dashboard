package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"go_dashboard/backend/internal/models"
)

// API holds shared dependencies (like the database pool) for all HTTP handlers.
// This avoids global variables and makes testing straightforward.
type API struct {
	DB *sql.DB
}

// writeJSON is a small helper to consistently send JSON responses.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (a *API) ListUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, name, email, created_at FROM users ORDER BY created_at DESC",
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		users = append(users, u)
	}
	writeJSON(w, http.StatusOK, users)
}

func (a *API) GetStats(w http.ResponseWriter, r *http.Request) {
	var stats models.DashboardStats
	stats.Daily = []models.DailyPoint{}

	if err := a.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM users").Scan(&stats.TotalUsers); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if err := a.DB.QueryRowContext(r.Context(),
		"SELECT COUNT(*), COALESCE(AVG(mood_score), 0) FROM entries WHERE deleted = 0",
	).Scan(&stats.TotalEntries, &stats.AvgMood); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	rows, err := a.DB.QueryContext(r.Context(), `
		SELECT substr(updated_at, 1, 10) AS day, COUNT(*) AS cnt, AVG(mood_score) AS avg_mood
		FROM entries
		WHERE deleted = 0
		GROUP BY day
		ORDER BY day ASC
		LIMIT 30
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var p models.DailyPoint
		if err := rows.Scan(&p.Day, &p.EntriesCount, &p.AvgMood); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		stats.Daily = append(stats.Daily, p)
	}

	writeJSON(w, http.StatusOK, stats)
}

// SyncPull returns all entries updated after the `since` query parameter.
// If `since` is omitted, it returns all entries (initial sync).
func (a *API) SyncPull(w http.ResponseWriter, r *http.Request) {
	since := r.URL.Query().Get("since")

	rows, err := a.DB.QueryContext(r.Context(), `
		SELECT id, user_id, mood_score, note, updated_at, deleted
		FROM entries
		WHERE updated_at > ?
		ORDER BY updated_at ASC
	`, since)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	entries := []models.Entry{}
	for rows.Next() {
		var e models.Entry
		var deletedInt int
		if err := rows.Scan(&e.ID, &e.UserID, &e.MoodScore, &e.Note, &e.UpdatedAt, &deletedInt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		e.Deleted = deletedInt != 0
		entries = append(entries, e)
	}

	writeJSON(w, http.StatusOK, models.SyncPullResponse{
		ServerTime: time.Now().UTC().Format(time.RFC3339),
		Entries:    entries,
	})
}

// SyncPush accepts a batch of entries and performs idempotent upserts.
// Only overwrites an existing row if the incoming updated_at is newer.
func (a *API) SyncPush(w http.ResponseWriter, r *http.Request) {
	var req models.SyncPushRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	tx, err := a.DB.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(r.Context(), `
		INSERT INTO entries (id, user_id, mood_score, note, updated_at, deleted)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			mood_score = excluded.mood_score,
			note = excluded.note,
			updated_at = excluded.updated_at,
			deleted = excluded.deleted
		WHERE excluded.updated_at >= entries.updated_at
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer stmt.Close()

	now := time.Now().UTC().Format(time.RFC3339)
	for _, e := range req.Entries {
		if e.ID == "" || e.UserID == "" || e.MoodScore < 1 || e.MoodScore > 5 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "each entry requires id, user_id, and mood_score 1..5"})
			return
		}
		if e.UpdatedAt == "" {
			e.UpdatedAt = now
		}
		deletedInt := 0
		if e.Deleted {
			deletedInt = 1
		}
		if _, err := stmt.ExecContext(r.Context(), e.ID, e.UserID, e.MoodScore, e.Note, e.UpdatedAt, deletedInt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"synced":      len(req.Entries),
		"server_time": now,
	})
}

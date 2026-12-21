package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"go_dashboard/backend/internal/db"
	"go_dashboard/backend/internal/models"
)

// API holds shared dependencies for all HTTP handlers.
type API struct {
	DB *sql.DB
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (a *API) currentUser(r *http.Request) (*models.User, error) {
	auth := r.Header.Get("Authorization")
	token := strings.TrimPrefix(auth, "Bearer ")
	if token == "" || token == auth {
		return nil, sql.ErrNoRows
	}
	var u models.User
	err := a.DB.QueryRowContext(r.Context(), `
		SELECT u.id, u.name, u.email, u.role, u.created_at::text, u.last_active::text
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token = $1
	`, token).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.LastActive)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"db":     "postgres",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	var req models.AuthLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	var u models.User
	err := a.DB.QueryRowContext(r.Context(), `
		SELECT id, name, email, role, password_hash, created_at::text, last_active::text
		FROM users WHERE lower(email) = lower($1)
	`, strings.TrimSpace(req.Email)).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.PasswordHash, &u.CreatedAt, &u.LastActive)
	if err != nil || u.PasswordHash != db.HashPassword(req.Password) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
		return
	}

	token := newToken()
	now := time.Now().UTC()
	_, _ = a.DB.ExecContext(r.Context(), "INSERT INTO sessions (token, user_id, created_at) VALUES ($1, $2, $3)", token, u.ID, now)
	_, _ = a.DB.ExecContext(r.Context(), "UPDATE users SET last_active = $1 WHERE id = $2", now, u.ID)

	writeJSON(w, http.StatusOK, models.AuthResponse{Token: token, User: u})
}

func (a *API) Register(w http.ResponseWriter, r *http.Request) {
	var req models.AuthRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.Name == "" || req.Email == "" || len(req.Password) < 6 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name, email, and password (6+ chars) required"})
		return
	}

	now := time.Now().UTC()
	u := models.User{
		ID:         "u-" + newToken()[:8],
		Name:       strings.TrimSpace(req.Name),
		Email:      strings.ToLower(strings.TrimSpace(req.Email)),
		Role:       "user",
		CreatedAt:  now.Format(time.RFC3339),
		LastActive: now.Format(time.RFC3339),
	}
	if _, err := a.DB.ExecContext(r.Context(),
		"INSERT INTO users (id, name, email, role, password_hash, created_at, last_active) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		u.ID, u.Name, u.Email, u.Role, db.HashPassword(req.Password), now, now,
	); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "email already registered"})
		return
	}

	token := newToken()
	_, _ = a.DB.ExecContext(r.Context(), "INSERT INTO sessions (token, user_id, created_at) VALUES ($1, $2, $3)", token, u.ID, now)
	writeJSON(w, http.StatusCreated, models.AuthResponse{Token: token, User: u})
}

func (a *API) Me(w http.ResponseWriter, r *http.Request) {
	u, err := a.currentUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (a *API) Logout(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	token := strings.TrimPrefix(auth, "Bearer ")
	if token != "" && token != auth {
		_, _ = a.DB.ExecContext(r.Context(), "DELETE FROM sessions WHERE token = $1", token)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func (a *API) ListUsers(w http.ResponseWriter, r *http.Request) {
	u, err := a.currentUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	if u.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin access required"})
		return
	}

	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, name, email, role, created_at::text, last_active::text FROM users ORDER BY created_at DESC",
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var item models.User
		if err := rows.Scan(&item.ID, &item.Name, &item.Email, &item.Role, &item.CreatedAt, &item.LastActive); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		users = append(users, item)
	}
	writeJSON(w, http.StatusOK, users)
}

func (a *API) GetStats(w http.ResponseWriter, r *http.Request) {
	var stats models.DashboardStats
	stats.Daily = []models.DailyPoint{}
	stats.MoodDistribution = []models.MoodBucket{}

	_ = a.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM users").Scan(&stats.TotalUsers)
	_ = a.DB.QueryRowContext(r.Context(), "SELECT COUNT(*), COALESCE(AVG(mood_score), 0) FROM entries WHERE deleted = FALSE").Scan(&stats.TotalEntries, &stats.AvgMood)
	_ = a.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM journals").Scan(&stats.TotalJournals)
	_ = a.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM habits").Scan(&stats.TotalHabits)
	_ = a.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM gratitude_logs").Scan(&stats.TotalGratitudes)
	_ = a.DB.QueryRowContext(r.Context(), "SELECT COALESCE(SUM(duration_minutes), 0) FROM calm_sessions").Scan(&stats.TotalCalmMinutes)

	stats.FeatureUsage = []models.FeatureUsage{
		{Feature: "Mood", Count: stats.TotalEntries},
		{Feature: "Journal", Count: stats.TotalJournals},
		{Feature: "Habits", Count: stats.TotalHabits},
		{Feature: "Gratitude", Count: stats.TotalGratitudes},
		{Feature: "Calm", Count: stats.TotalCalmMinutes},
	}

	rows, err := a.DB.QueryContext(r.Context(), `
		SELECT TO_CHAR(updated_at, 'YYYY-MM-DD') AS day, COUNT(*) AS cnt, AVG(mood_score) AS avg_mood
		FROM entries WHERE deleted = FALSE
		GROUP BY day ORDER BY day ASC LIMIT 30
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var p models.DailyPoint
			if err := rows.Scan(&p.Day, &p.EntriesCount, &p.AvgMood); err == nil {
				stats.Daily = append(stats.Daily, p)
			}
		}
	}

	mrows, err := a.DB.QueryContext(r.Context(), `
		SELECT mood_score, COUNT(*) FROM entries WHERE deleted = FALSE
		GROUP BY mood_score ORDER BY mood_score ASC
	`)
	if err == nil {
		defer mrows.Close()
		for mrows.Next() {
			var b models.MoodBucket
			if err := mrows.Scan(&b.Score, &b.Count); err == nil {
				stats.MoodDistribution = append(stats.MoodDistribution, b)
			}
		}
	}

	writeJSON(w, http.StatusOK, stats)
}

func (a *API) ListJournals(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, user_id, title, content, tags, created_at::text FROM journals ORDER BY created_at DESC",
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	items := []models.Journal{}
	for rows.Next() {
		var j models.Journal
		if err := rows.Scan(&j.ID, &j.UserID, &j.Title, &j.Content, &j.Tags, &j.CreatedAt); err == nil {
			items = append(items, j)
		}
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) ListHabits(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, user_id, name, category, streak, completed_today, created_at::text FROM habits ORDER BY streak DESC",
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	items := []models.Habit{}
	for rows.Next() {
		var h models.Habit
		if err := rows.Scan(&h.ID, &h.UserID, &h.Name, &h.Category, &h.Streak, &h.Completed, &h.CreatedAt); err == nil {
			items = append(items, h)
		}
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) ListGratitude(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, user_id, prompt, text, created_at::text FROM gratitude_logs ORDER BY created_at DESC",
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	items := []models.GratitudeLog{}
	for rows.Next() {
		var g models.GratitudeLog
		if err := rows.Scan(&g.ID, &g.UserID, &g.Prompt, &g.Text, &g.CreatedAt); err == nil {
			items = append(items, g)
		}
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) ListCalmSessions(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, user_id, kind, duration_minutes, created_at::text FROM calm_sessions ORDER BY created_at DESC LIMIT 30",
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	items := []models.CalmSession{}
	for rows.Next() {
		var s models.CalmSession
		if err := rows.Scan(&s.ID, &s.UserID, &s.Kind, &s.DurationMinutes, &s.CreatedAt); err == nil {
			items = append(items, s)
		}
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) SyncPull(w http.ResponseWriter, r *http.Request) {
	since := r.URL.Query().Get("since")
	if since == "" {
		since = "1970-01-01T00:00:00Z"
	}
	rows, err := a.DB.QueryContext(r.Context(), `
		SELECT id, user_id, mood_score, note, updated_at::text, deleted
		FROM entries WHERE updated_at > $1::timestamptz ORDER BY updated_at ASC
	`, since)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	entries := []models.Entry{}
	for rows.Next() {
		var e models.Entry
		if err := rows.Scan(&e.ID, &e.UserID, &e.MoodScore, &e.Note, &e.UpdatedAt, &e.Deleted); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		entries = append(entries, e)
	}

	writeJSON(w, http.StatusOK, models.SyncPullResponse{
		ServerTime: time.Now().UTC().Format(time.RFC3339),
		Entries:    entries,
	})
}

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
		VALUES ($1, $2, $3, $4, $5::timestamptz, $6)
		ON CONFLICT(id) DO UPDATE SET
			mood_score = EXCLUDED.mood_score,
			note = EXCLUDED.note,
			updated_at = EXCLUDED.updated_at,
			deleted = EXCLUDED.deleted
		WHERE EXCLUDED.updated_at >= entries.updated_at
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
		if _, err := stmt.ExecContext(r.Context(), e.ID, e.UserID, e.MoodScore, e.Note, e.UpdatedAt, e.Deleted); err != nil {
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

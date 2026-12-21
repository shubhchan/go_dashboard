package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"golang.org/x/crypto/bcrypt"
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
		WHERE s.token = $1 AND s.created_at > now() - interval '30 days'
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
	legacy := err == nil && len(u.PasswordHash) == 64 && u.PasswordHash == db.HashPassword(req.Password)
	if err != nil || (!legacy && bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
		return
	}

	if legacy {
		hash, e := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if e == nil {
			_, _ = a.DB.ExecContext(r.Context(), "UPDATE users SET password_hash=$1 WHERE id=$2", string(hash), u.ID)
		}
	}
	token := newToken()
	now := time.Now().UTC()
	if _, err = a.DB.ExecContext(r.Context(), "INSERT INTO sessions (token, user_id, created_at) VALUES ($1, $2, $3)", token, u.ID, now); err != nil {
		fail(w, 500, "Could not start session.")
		return
	}
	_, _ = a.DB.ExecContext(r.Context(), "UPDATE users SET last_active = $1 WHERE id = $2", now, u.ID)

	writeJSON(w, http.StatusOK, models.AuthResponse{Token: token, User: u})
}

func (a *API) Register(w http.ResponseWriter, r *http.Request) {
	var req models.AuthRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	if req.Name == "" || !strings.Contains(req.Email, "@") || len(req.Password) < 6 || len(req.Password) > 72 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name, email, and password (6–72 bytes) required"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(w, 400, "Invalid password.")
		return
	}
	now := time.Now().UTC()
	u := models.User{
		ID:         "u-" + newToken()[:24],
		Name:       strings.TrimSpace(req.Name),
		Email:      strings.ToLower(strings.TrimSpace(req.Email)),
		Role:       "user",
		CreatedAt:  now.Format(time.RFC3339),
		LastActive: now.Format(time.RFC3339),
	}
	if _, err := a.DB.ExecContext(r.Context(),
		"INSERT INTO users (id, name, email, role, password_hash, created_at, last_active) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		u.ID, u.Name, u.Email, u.Role, string(hash), now, now,
	); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "email already registered"})
		return
	}

	token := newToken()
	if _, err = a.DB.ExecContext(r.Context(), "INSERT INTO sessions (token, user_id, created_at) VALUES ($1, $2, $3)", token, u.ID, now); err != nil {
		fail(w, 500, "Could not start session.")
		return
	}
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
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
	var stats models.DashboardStats
	stats.Daily = []models.DailyPoint{}
	stats.MoodDistribution = []models.MoodBucket{}

	stats.TotalUsers = 1
	err := a.DB.QueryRowContext(r.Context(), `SELECT
 (SELECT count(*) FROM entries WHERE user_id=$1 AND NOT deleted)+(SELECT count(*) FROM calmly_sync.mood_entries WHERE user_id=$1 AND NOT deleted),
 (SELECT coalesce(avg(mood_score),0) FROM entries WHERE user_id=$1 AND NOT deleted),
 (SELECT count(*) FROM journals WHERE user_id=$1)+(SELECT count(*) FROM calmly_sync.journal_entries WHERE user_id=$1 AND NOT deleted),
 (SELECT count(*) FROM habits WHERE user_id=$1)+(SELECT count(*) FROM calmly_sync.habits WHERE user_id=$1 AND NOT archived AND NOT deleted),
 (SELECT count(*) FROM gratitude_logs WHERE user_id=$1)+(SELECT count(*) FROM calmly_sync.gratitude_entries WHERE user_id=$1 AND NOT deleted),
 (SELECT coalesce(sum(duration_minutes),0) FROM calm_sessions WHERE user_id=$1)+(SELECT round(coalesce(sum(duration),0)/60)::bigint FROM calmly_sync.calm_sessions WHERE user_id=$1 AND NOT deleted)`, uid).Scan(&stats.TotalEntries, &stats.AvgMood, &stats.TotalJournals, &stats.TotalHabits, &stats.TotalGratitudes, &stats.TotalCalmMinutes)
	if err != nil {
		internal(w, err)
		return
	}

	stats.FeatureUsage = []models.FeatureUsage{
		{Feature: "Mood", Count: stats.TotalEntries},
		{Feature: "Journal", Count: stats.TotalJournals},
		{Feature: "Habits", Count: stats.TotalHabits},
		{Feature: "Gratitude", Count: stats.TotalGratitudes},
		{Feature: "Calm", Count: stats.TotalCalmMinutes},
	}

	rows, err := a.DB.QueryContext(r.Context(), `
		SELECT TO_CHAR(updated_at, 'YYYY-MM-DD') AS day, COUNT(*) AS cnt, AVG(mood_score) AS avg_mood
		FROM entries WHERE user_id=$1 AND deleted = FALSE
		GROUP BY day ORDER BY day ASC LIMIT 30
	`, uid)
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
		SELECT mood_score, COUNT(*) FROM entries WHERE user_id=$1 AND deleted = FALSE
		GROUP BY mood_score ORDER BY mood_score ASC
	`, uid)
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
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, user_id, title, content, tags, created_at::text FROM journals WHERE user_id=$1 UNION ALL SELECT id,user_id,title,body,tags,to_timestamp(created_at/1000)::text FROM calmly_sync.journal_entries WHERE user_id=$1 AND NOT deleted ORDER BY 6 DESC", uid,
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
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, user_id, name, category, streak, completed_today, created_at::text FROM habits WHERE user_id=$1 UNION ALL SELECT h.id,h.user_id,h.name,'habit',0,EXISTS(SELECT 1 FROM calmly_sync.habit_completions c WHERE c.user_id=h.user_id AND c.habit_id=h.id AND c.date=current_date::text AND c.completed AND NOT c.deleted),to_timestamp(h.created_at/1000)::text FROM calmly_sync.habits h WHERE h.user_id=$1 AND NOT h.deleted AND NOT h.archived ORDER BY 5 DESC", uid,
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
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, user_id, prompt, text, created_at::text FROM gratitude_logs WHERE user_id=$1 UNION ALL SELECT id,user_id,'',text,to_timestamp(created_at/1000)::text FROM calmly_sync.gratitude_entries WHERE user_id=$1 AND NOT deleted ORDER BY 5 DESC", uid,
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
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
	rows, err := a.DB.QueryContext(r.Context(),
		"SELECT id, user_id, kind, duration_minutes, created_at::text FROM calm_sessions WHERE user_id=$1 UNION ALL SELECT id,user_id,type,round(duration/60)::int,to_timestamp(created_at/1000)::text FROM calmly_sync.calm_sessions WHERE user_id=$1 AND NOT deleted ORDER BY 5 DESC LIMIT 30", uid,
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
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
	since := r.URL.Query().Get("since")
	if since == "" {
		since = "1970-01-01T00:00:00Z"
	}
	rows, err := a.DB.QueryContext(r.Context(), `
		SELECT id, user_id, mood_score, note, updated_at::text, deleted
		FROM entries WHERE user_id=$2 AND updated_at > $1::timestamptz ORDER BY updated_at ASC
	`, since, uid)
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
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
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
		WHERE entries.user_id=EXCLUDED.user_id AND EXCLUDED.updated_at >= entries.updated_at
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer stmt.Close()

	now := time.Now().UTC().Format(time.RFC3339)
	for _, e := range req.Entries {
		if e.ID == "" || e.UserID != uid || e.MoodScore < 1 || e.MoodScore > 5 {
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

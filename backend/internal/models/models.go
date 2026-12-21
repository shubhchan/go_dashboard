package models

// User represents a registered Calmly user or admin.
// PasswordHash is intentionally hidden from JSON (`json:"-"`).
type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"` // "user" or "admin"
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"created_at"`
	LastActive   string `json:"last_active"`
}

// Entry represents a synced mood check-in record.
type Entry struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	MoodScore int    `json:"mood_score"` // 1 (low) to 5 (calm)
	Note      string `json:"note"`
	UpdatedAt string `json:"updated_at"`
	Deleted   bool   `json:"deleted"`
}

// Journal represents a user's journal reflection.
type Journal struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Tags      string `json:"tags"`
	CreatedAt string `json:"created_at"`
}

// Habit represents a trackable daily habit.
type Habit struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Name      string `json:"name"`
	Category  string `json:"category"` // e.g. mindfulness, sleep, movement
	Streak    int    `json:"streak"`
	Completed bool   `json:"completed_today"`
	CreatedAt string `json:"created_at"`
}

// GratitudeLog represents a gratitude note.
type GratitudeLog struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Prompt    string `json:"prompt"`
	Text      string `json:"text"`
	CreatedAt string `json:"created_at"`
}

// CalmSession represents a breathwork, meditation, or body scan session.
type CalmSession struct {
	ID              string `json:"id"`
	UserID          string `json:"user_id"`
	Kind            string `json:"kind"` // breathwork, meditation, body_scan, soundscape
	DurationMinutes int    `json:"duration_minutes"`
	CreatedAt       string `json:"created_at"`
}

// DailyPoint holds one day's aggregated metrics for charts.
type DailyPoint struct {
	Day          string  `json:"day"`
	EntriesCount int     `json:"entries_count"`
	AvgMood      float64 `json:"avg_mood"`
	CalmMinutes  int     `json:"calm_minutes"`
}

// MoodBucket holds the count of entries for each mood score (1..5).
type MoodBucket struct {
	Score int `json:"score"`
	Count int `json:"count"`
}

// FeatureUsage summarizes activity counts across Calmly modules.
type FeatureUsage struct {
	Feature string `json:"feature"`
	Count   int    `json:"count"`
}

// DashboardStats is returned by GET /api/stats and GET /api/insights.
type DashboardStats struct {
	TotalUsers       int            `json:"total_users"`
	TotalEntries     int            `json:"total_entries"`
	TotalJournals    int            `json:"total_journals"`
	TotalHabits      int            `json:"total_habits"`
	TotalGratitudes  int            `json:"total_gratitudes"`
	TotalCalmMinutes int            `json:"total_calm_minutes"`
	AvgMood          float64        `json:"avg_mood"`
	Daily            []DailyPoint   `json:"daily"`
	MoodDistribution []MoodBucket   `json:"mood_distribution"`
	FeatureUsage     []FeatureUsage `json:"feature_usage"`
}

// SyncPushRequest is the body sent to POST /api/sync.
type SyncPushRequest struct {
	Entries []Entry `json:"entries"`
}

// SyncPullResponse is returned by GET /api/sync?since=<RFC3339>.
type SyncPullResponse struct {
	ServerTime string  `json:"server_time"`
	Entries    []Entry `json:"entries"`
}

// AuthLoginRequest is sent to POST /api/auth/login.
type AuthLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthRegisterRequest is sent to POST /api/auth/register.
type AuthRegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse returns a session token and user profile.
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

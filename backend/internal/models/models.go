package models

// User represents a registered Calmly user.
// Struct tags like `json:"id"` tell Go's encoding/json what field names to use in JSON.
type User struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

// Entry represents a synced user record (e.g. a daily mood/calmness log).
// Deleted=true acts as a tombstone so delta sync can tell clients to remove it.
type Entry struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	MoodScore int    `json:"mood_score"` // 1 (low) to 5 (calm)
	Note      string `json:"note"`
	UpdatedAt string `json:"updated_at"` // RFC3339 timestamp used for sync
	Deleted   bool   `json:"deleted"`
}

// DailyPoint holds one day's aggregated metrics for the analytics chart.
type DailyPoint struct {
	Day          string  `json:"day"`
	EntriesCount int     `json:"entries_count"`
	AvgMood      float64 `json:"avg_mood"`
}

// DashboardStats is returned by GET /api/stats.
type DashboardStats struct {
	TotalUsers   int          `json:"total_users"`
	TotalEntries int          `json:"total_entries"`
	AvgMood      float64      `json:"avg_mood"`
	Daily        []DailyPoint `json:"daily"`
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

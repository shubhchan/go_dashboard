package db

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
)

// The v4 WatermelonDB contract. Keeping the app schema separate preserves
// the older dashboard tables, whose IDs, timestamps and fields differ.
const AppVersion = 4

var Tables = map[string]map[string]string{
	"user_settings":       {"key": "text", "value": "text"},
	"mood_entries":        {"mood": "text", "intensity": "double precision", "stress": "double precision", "energy": "text", "context": "text", "needs": "text", "created_at": "double precision", "updated_at": "double precision"},
	"journal_entries":     {"type": "text", "title": "text", "body": "text", "mood": "text", "tags": "text", "favorite": "boolean", "image_uri": "text", "audio_uri": "text", "page_style": "text", "drawing": "text", "layout": "text", "created_at": "double precision", "updated_at": "double precision"},
	"habits":              {"name": "text", "icon": "text", "color": "text", "frequency": "text", "custom_days": "text", "reminder_time": "text", "goal": "double precision", "notes": "text", "archived": "boolean", "created_at": "double precision", "updated_at": "double precision"},
	"habit_completions":   {"habit_id": "text", "date": "text", "completed": "boolean", "created_at": "double precision"},
	"gratitude_entries":   {"text": "text", "mood": "text", "tags": "text", "image_uri": "text", "favorite": "boolean", "created_at": "double precision", "updated_at": "double precision"},
	"positive_moments":    {"text": "text", "mood": "text", "tags": "text", "favorite": "boolean", "resurfaced_at": "double precision", "created_at": "double precision", "updated_at": "double precision"},
	"calm_sessions":       {"type": "text", "preset": "text", "duration": "double precision", "completed": "boolean", "created_at": "double precision"},
	"breathing_sessions":  {"preset": "text", "duration": "double precision", "cycles_completed": "double precision", "created_at": "double precision"},
	"meditation_sessions": {"title": "text", "duration": "double precision", "completed": "boolean", "created_at": "double precision"},
	"sleep_entries":       {"bedtime": "double precision", "wake_time": "double precision", "quality": "double precision", "notes": "text", "created_at": "double precision"},
	"reflections":         {"type": "text", "period": "text", "content": "text", "mood_before": "double precision", "mood_after": "double precision", "created_at": "double precision"},
	"affirmations":        {"text": "text", "category": "text", "favorite": "boolean", "created_at": "double precision"},
	"favorites":           {"item_type": "text", "item_id": "text", "created_at": "double precision"},
	"tags":                {"name": "text", "color": "text", "created_at": "double precision"},
	"routines":            {"name": "text", "time_of_day": "text", "active": "boolean", "created_at": "double precision", "updated_at": "double precision"},
	"routine_items":       {"routine_id": "text", "habit_id": "text", "order": "double precision"},
	"goals":               {"title": "text", "description": "text", "target_date": "double precision", "completed": "boolean", "created_at": "double precision", "updated_at": "double precision"},
}

func migrateSync(conn *sql.DB) error {
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE SCHEMA IF NOT EXISTS calmly_sync;
 CREATE TABLE IF NOT EXISTS calmly_sync.revisions (
 user_id text primary key references public.users(id) on delete cascade,
 revision bigint not null default 1);`); err != nil {
		return err
	}
	for name, columns := range Tables {
		fields := []string{}
		for field, kind := range columns {
			fields = append(fields, fmt.Sprintf(`"%s" %s`, field, kind))
		}
		sort.Strings(fields)
		// A deletion keeps only its ID and revision until offline devices catch up.
		query := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS calmly_sync.%[1]s(
   user_id text not null references public.users(id) on delete cascade,
   id text not null, revision bigint not null, deleted boolean not null,
   %[2]s, primary key(user_id,id));
   CREATE INDEX IF NOT EXISTS %[1]s_changes ON calmly_sync.%[1]s(user_id,revision)`, name, strings.Join(fields, ","))
		if _, err = tx.Exec(query); err != nil {
			return fmt.Errorf("migrate %s: %w", name, err)
		}
	}
	return tx.Commit()
}

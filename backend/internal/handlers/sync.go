package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"go_dashboard/backend/internal/db"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

type record map[string]any
type changes struct {
	Created []record `json:"created"`
	Updated []record `json:"updated"`
	Deleted []string `json:"deleted"`
}
type syncRequest struct {
	Version int                `json:"schemaVersion"`
	Since   int64              `json:"lastPulledAt"`
	Changes map[string]changes `json:"changes"`
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
func internal(w http.ResponseWriter, err error) {
	log.Printf("sync transaction failed (%T)", err)
	fail(w, 500, "Could not synchronize. Please retry.")
}
func (a *API) owner(w http.ResponseWriter, r *http.Request) string {
	u, err := a.currentUser(r)
	if err != nil {
		fail(w, 401, "Sign in to synchronize.")
		return ""
	}
	w.Header().Set("Cache-Control", "no-store")
	return u.ID
}

// Pull uses one PostgreSQL snapshot so the returned cursor never skips a
// concurrent write, even when it touches several collections.
func (a *API) PullChanges(w http.ResponseWriter, r *http.Request) {
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
	q := r.URL.Query()
	since, err := strconv.ParseInt(q.Get("since"), 10, 64)
	if err != nil || since < 0 || q.Get("schemaVersion") != strconv.Itoa(db.AppVersion) {
		fail(w, 400, "Invalid cursor or unsupported schema.")
		return
	}
	ctx := r.Context()
	tx, err := a.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		internal(w, err)
		return
	}
	defer tx.Rollback()
	var revision int64
	err = tx.QueryRowContext(ctx, "select coalesce((select revision from calmly_sync.revisions where user_id=$1),1)", uid).Scan(&revision)
	if err != nil {
		internal(w, err)
		return
	}
	if since > revision {
		fail(w, 409, "Server history changed. Check your server and account.")
		return
	}
	result := map[string]changes{}
	for name := range db.Tables {
		batch := changes{[]record{}, []record{}, []string{}}
		rows, err := tx.QueryContext(ctx, `select id,deleted,to_jsonb(t)-'user_id'-'deleted'-'revision' from calmly_sync.`+name+` t where user_id=$1 and revision>$2 order by id`, uid, since)
		if err != nil {
			internal(w, err)
			return
		}
		for rows.Next() {
			var id string
			var deleted bool
			var data []byte
			if err = rows.Scan(&id, &deleted, &data); err != nil {
				rows.Close()
				internal(w, err)
				return
			}
			if deleted {
				batch.Deleted = append(batch.Deleted, id)
				continue
			}
			var item record
			if err = json.Unmarshal(data, &item); err != nil {
				rows.Close()
				internal(w, err)
				return
			}
			batch.Updated = append(batch.Updated, item)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			internal(w, err)
			return
		}
		result[name] = batch
	}
	if err = tx.Commit(); err != nil {
		internal(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"timestamp": revision, "changes": result})
}

var validID = regexp.MustCompile(`^[a-zA-Z0-9_.:-]{1,128}$`)

func validate(name string, item record) bool {
	id, ok := item["id"].(string)
	if !ok || !validID.MatchString(id) || id == "__proto__" || id == "constructor" || id == "prototype" {
		return false
	}
	columns := db.Tables[name]
	delete(item, "_status")
	delete(item, "_changed")
	for field := range item {
		if field != "id" && columns[field] == "" {
			return false
		}
	}
	for field, kind := range columns {
		if name == "journal_entries" && field == "layout" && item[field] == nil {
			continue
		}
		switch kind {
		case "text":
			_, ok = item[field].(string)
		case "double precision":
			_, ok = item[field].(float64)
		case "boolean":
			_, ok = item[field].(bool)
		}
		if !ok {
			return false
		}
	}
	if name == "user_settings" {
		// No PIN, biometric flags, tokens or device permissions on the server.
		if id != "preferences" || item["key"] != "preferences" {
			return false
		}
		var prefs map[string]any
		if json.Unmarshal([]byte(item["value"].(string)), &prefs) != nil || prefs == nil {
			return false
		}
		for k, v := range prefs {
			switch k {
			case "userName", "userMantra", "userBio", "accent", "theme":
				_, ok = v.(string)
			case "reducedMotion", "highContrast", "hapticsEnabled":
				_, ok = v.(bool)
			default:
				return false
			}
			if !ok {
				return false
			}
		}
	}
	return true
}

// Writers serialize per account. A stale client must pull and merge before retrying.
func (a *API) PushChanges(w http.ResponseWriter, r *http.Request) {
	uid := a.owner(w, r)
	if uid == "" {
		return
	}
	var req syncRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || dec.Decode(&struct{}{}) != io.EOF || req.Version != db.AppVersion || req.Since < 1 || req.Changes == nil {
		fail(w, 400, "Invalid change set or unsupported schema.")
		return
	}
	ctx := r.Context()
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		internal(w, err)
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "insert into calmly_sync.revisions(user_id) values ($1) on conflict do nothing", uid); err != nil {
		internal(w, err)
		return
	}
	var next int64
	err = tx.QueryRowContext(ctx, "update calmly_sync.revisions set revision=revision+1 where user_id=$1 and revision=$2 returning revision", uid, req.Since).Scan(&next)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, 409, "Another device synced. Sync again to merge its changes.")
		return
	}
	if err != nil {
		internal(w, err)
		return
	}
	count := 0
	for name, batch := range req.Changes {
		columns, ok := db.Tables[name]
		if !ok {
			fail(w, 400, "Unknown table.")
			return
		}
		seen := map[string]bool{}
		records := append(batch.Created, batch.Updated...)
		for _, item := range records {
			if !validate(name, item) || seen[item["id"].(string)] {
				fail(w, 400, "Invalid record in "+name)
				return
			}
			seen[item["id"].(string)] = true
			item["deleted"] = false
		}
		for _, id := range batch.Deleted {
			if !validID.MatchString(id) || seen[id] || strings.HasPrefix(id, "__") {
				fail(w, 400, "Invalid deleted ID.")
				return
			}
			seen[id] = true
			records = append(records, record{"id": id, "deleted": true})
		}
		if len(records) == 0 {
			continue
		}
		for _, item := range records {
			item["user_id"] = uid
			item["revision"] = next
		}
		updates := []string{"revision=excluded.revision", "deleted=excluded.deleted"}
		for col := range columns {
			updates = append(updates, fmt.Sprintf(`"%s"=excluded."%s"`, col, col))
		}
		// SQL identifiers come only from the compiled schema. Values stay bound.
		query := fmt.Sprintf(`insert into calmly_sync.%[1]s select * from jsonb_populate_recordset(null::calmly_sync.%[1]s,$1::jsonb)
    on conflict(user_id,id) do update set %[2]s`, name, strings.Join(updates, ","))
		data, err := json.Marshal(records)
		if err != nil {
			fail(w, 400, "Invalid records.")
			return
		}
		if _, err = tx.ExecContext(ctx, query, string(data)); err != nil {
			internal(w, err)
			return
		}
		count += len(records)
	}
	if err = tx.Commit(); err != nil {
		internal(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"synced": count, "timestamp": next})
}

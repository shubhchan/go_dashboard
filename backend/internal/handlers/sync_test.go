package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"go_dashboard/backend/internal/db"
	"go_dashboard/backend/internal/models"
)

func TestSyncPostgres(t *testing.T) {
	url := os.Getenv("CALMLY_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set CALMLY_TEST_DATABASE_URL to a disposable database")
	}
	conn, err := db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	api := API{DB: conn}
	call := func(fn http.HandlerFunc, token string, body any, status int) []byte {
		t.Helper()
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		method := "GET"
		if body != nil {
			method = "POST"
		}
		r := httptest.NewRequest(method, "/api/v1/sync?since=0&schemaVersion=4", bytes.NewReader(data))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		fn(w, r)
		if w.Code != status {
			t.Fatalf("got %d, expected %d", w.Code, status)
		}
		return w.Body.Bytes()
	}
	signup := func() string {
		var resp models.AuthResponse
		if err := json.Unmarshal(call(api.Register, "", record{"name": "test", "email": newToken() + "@example.invalid", "password": newToken()}, 201), &resp); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := conn.Exec("delete from users where id=$1", resp.User.ID); err != nil {
				t.Error(err)
			}
		})
		return resp.Token
	}
	a, b := signup(), signup()
	pull := func(token string) map[string]changes {
		var resp struct{ Changes map[string]changes }
		if err := json.Unmarshal(call(api.PullChanges, token, nil, 200), &resp); err != nil {
			t.Fatal(err)
		}
		return resp.Changes
	}
	call(api.PullChanges, "", nil, 401)
	req := syncRequest{db.AppVersion, 1, map[string]changes{}}
	for name, cols := range db.Tables {
		item := record{"id": "common"}
		for key, kind := range cols {
			item[key] = map[string]any{"text": "sample", "boolean": false, "double precision": 60}[kind]
		}
		if name == "user_settings" {
			item = record{"id": "preferences", "key": "preferences", "value": "{}"}
		}
		req.Changes[name] = changes{Updated: []record{item}}
	}
	req.Changes["user_settings"].Updated[0]["value"] = `{"pinHash":"private"}`
	call(api.PushChanges, a, req, 400)
	req.Changes["user_settings"].Updated[0]["value"] = "{}"
	call(api.PushChanges, a, req, 200)
	call(api.PushChanges, a, req, 409)
	own, other := pull(a), pull(b)
	if len(own) != 18 {
		t.Fatal(len(own))
	}
	for table := range db.Tables {
		if len(own[table].Updated) != 1 || len(other[table].Updated) != 0 {
			t.Fatal(table)
		}
	}
	for _, fn := range []http.HandlerFunc{api.ListJournals, api.ListHabits, api.ListGratitude, api.ListCalmSessions, api.GetStats} {
		call(fn, "", nil, 401)
		call(fn, a, nil, 200)
		if bytes.Contains(call(fn, b, nil, 200), []byte("sample")) {
			t.Fatal("other account received data")
		}
	}
	call(api.PushChanges, b, req, 200)
	call(api.PushChanges, a, syncRequest{4, 2, map[string]changes{"journal_entries": {Deleted: []string{"common"}}}}, 200)
	if len(pull(a)["journal_entries"].Deleted) != 1 || len(pull(b)["journal_entries"].Updated) != 1 {
		t.Fatal("delete isolation")
	}
}

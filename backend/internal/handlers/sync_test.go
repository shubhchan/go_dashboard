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
	signup := func() models.AuthResponse {
		var resp models.AuthResponse
		if err := json.Unmarshal(call(api.Register, "", record{"name": "test", "email": newToken() + "@example.invalid", "password": newToken()}, 201), &resp); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := conn.Exec("delete from users where id=$1", resp.User.ID); err != nil {
				t.Error(err)
			}
		})
		return resp
	}
	first, second := signup(), signup()
	a, b := first.Token, second.Token
	if first.User.ID == "" || second.User.ID == "" || first.User.ID == second.User.ID {
		t.Fatal("expected distinct user IDs")
	}
	pull := func(token string) map[string]changes {
		var resp struct{ Changes map[string]changes }
		if err := json.Unmarshal(call(api.PullChanges, token, nil, 200), &resp); err != nil {
			t.Fatal(err)
		}
		return resp.Changes
	}
	t.Run("remembered device", func(t *testing.T) {
		device := func(action, handle, token string, cookie *http.Cookie, code int) *httptest.ResponseRecorder {
			t.Helper()
			body, _ := json.Marshal(record{"action": action, "handle": handle})
			r := httptest.NewRequest("POST", "https://sync.example.org/api/auth/device", bytes.NewReader(body))
			if token != "" {
				r.Header.Set("Authorization", "Bearer "+token)
			}
			if cookie != nil {
				r.AddCookie(cookie)
			}
			w := httptest.NewRecorder()
			api.Device(w, r)
			if w.Code != code {
				t.Fatalf("%s returned %d", action, w.Code)
			}
			return w
		}
		device("remember", "", "", nil, 401)
		response := device("remember", "", a, nil, 200)
		var result struct{ Handle string }
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		cookies := response.Result().Cookies()
		if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].Path != "/api/auth/device" {
			t.Fatal("expected a scoped, secure device cookie")
		}
		cookie := cookies[0]
		device("resume", result.Handle, "", nil, 401)
		device("resume", newToken(), "", cookie, 401)
		resumed := device("resume", result.Handle, "", cookie, 200)
		var auth models.AuthResponse
		if err := json.Unmarshal(resumed.Body.Bytes(), &auth); err != nil || auth.User.ID != first.User.ID {
			t.Fatal("wrong resumed account")
		}
		forgotten := device("forget", result.Handle, "", cookie, 200)
		if forgotten.Result().Cookies()[0].MaxAge >= 0 {
			t.Fatal("expected cookie deletion")
		}
	})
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
	journal := req.Changes["journal_entries"].Updated[0]
	journal["user_id"] = second.User.ID
	call(api.PushChanges, a, req, 400)
	delete(journal, "user_id")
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
	journal["title"] = "second journal"
	call(api.PushChanges, b, req, 200)
	for table := range db.Tables {
		id := req.Changes[table].Updated[0]["id"]
		for _, owner := range []string{first.User.ID, second.User.ID} {
			var count int
			err := conn.QueryRow("SELECT count(*) FROM calmly_sync."+table+" WHERE user_id=$1 AND id=$2 AND NOT deleted", owner, id).Scan(&count)
			if err != nil || count != 1 {
				t.Fatalf("%s: expected one row per owner, got %d, error %v", table, count, err)
			}
		}
	}
	if pull(a)["journal_entries"].Updated[0]["title"] != "sample" || pull(b)["journal_entries"].Updated[0]["title"] != "second journal" {
		t.Fatal("same record ID mixed journal content across users")
	}
	call(api.PushChanges, a, syncRequest{4, 2, map[string]changes{"journal_entries": {Deleted: []string{"common"}}}}, 200)
	if len(pull(a)["journal_entries"].Deleted) != 1 || len(pull(b)["journal_entries"].Updated) != 1 {
		t.Fatal("delete isolation")
	}
}

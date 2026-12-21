package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"go_dashboard/backend/internal/models"
)

var deviceID = regexp.MustCompile("^[a-f0-9]{48}$")

// Resume requires both the app's random handle and a cookie scoped to this
// endpoint. The other API routes still require an explicit bearer token.
func (a *API) Device(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var req struct{ Action, Handle string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil {
		fail(w, 400, "Invalid device request.")
		return
	}
	if req.Action == "remember" {
		req.Handle = newToken()
	} else if !deviceID.MatchString(req.Handle) {
		fail(w, 400, "Invalid device handle.")
		return
	}
	cookie := &http.Cookie{Name: "calmly_" + req.Handle, Path: "/api/auth/device", HttpOnly: true, Secure: true, SameSite: http.SameSiteNoneMode, MaxAge: 30 * 86400}
	host := strings.Split(r.Host, ":")[0]
	if r.TLS == nil && (host == "localhost" || host == "127.0.0.1" || host == "10.0.2.2") {
		cookie.Secure = false
		cookie.SameSite = http.SameSiteLaxMode
	}
	switch req.Action {
	case "remember":
		if _, err := a.currentUser(r); err != nil {
			fail(w, 401, "Sign in again.")
			return
		}
		cookie.Value = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		http.SetCookie(w, cookie)
		writeJSON(w, 200, map[string]string{"handle": req.Handle})
	case "forget":
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
		writeJSON(w, 200, map[string]bool{"removed": true})
	case "resume":
		saved, err := r.Cookie(cookie.Name)
		if err != nil {
			fail(w, 401, "Sign in to resume automatic sync.")
			return
		}
		r.Header.Set("Authorization", "Bearer "+saved.Value)
		user, err := a.currentUser(r)
		if err != nil {
			fail(w, 401, "Sign in to resume automatic sync.")
			return
		}
		writeJSON(w, 200, models.AuthResponse{Token: saved.Value, User: *user})
	default:
		fail(w, 400, "Invalid device request.")
	}
}

package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"go_dashboard/backend/internal/db"
	"go_dashboard/backend/internal/handlers"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://calmly:calmly_dev_password@localhost:5432/calmly?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	conn, err := db.Open(databaseURL)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer conn.Close()

	api := &handlers.API{DB: conn}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
			"http://localhost:5174",
			"http://127.0.0.1:5174",
		},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
	}))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", api.Health)

		// Auth
		r.Post("/auth/login", api.Login)
		r.Post("/auth/register", api.Register)
		r.Get("/auth/me", api.Me)
		r.Post("/auth/logout", api.Logout)

		// Analytics & Calmly features
		r.Get("/stats", api.GetStats)
		r.Get("/insights", api.GetStats)
		r.Get("/journals", api.ListJournals)
		r.Get("/habits", api.ListHabits)
		r.Get("/gratitude", api.ListGratitude)
		r.Get("/calm-sessions", api.ListCalmSessions)

		// Admin-protected user list
		r.Get("/users", api.ListUsers)

		// Delta sync
		r.Get("/sync", api.SyncPull)
		r.Post("/sync", api.SyncPush)
	})

	addr := ":" + port
	log.Printf("Go backend listening on http://localhost%s (postgres)", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

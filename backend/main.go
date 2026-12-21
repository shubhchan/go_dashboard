package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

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
	origins := []string{"http://localhost:8095", "http://127.0.0.1:8095", "http://localhost:8081", "http://127.0.0.1:8081", "http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:5174", "http://127.0.0.1:5174"}
	if extra := os.Getenv("CALMLY_ORIGINS"); extra != "" {
		origins = append(origins, strings.Split(extra, ",")...)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
	}))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", api.Health)

		// Auth
		r.Post("/auth/login", api.Login)
		r.Post("/auth/register", api.Register)
		r.Get("/auth/me", api.Me)
		r.Post("/auth/logout", api.Logout)
		r.Post("/auth/device", api.Device)

		// Analytics & Calmly features
		r.Get("/stats", api.GetStats)
		r.Get("/insights", api.GetStats)
		r.Get("/journals", api.ListJournals)
		r.Get("/habits", api.ListHabits)
		r.Get("/gratitude", api.ListGratitude)
		r.Get("/calm-sessions", api.ListCalmSessions)

		// Admin-protected user list
		r.Get("/users", api.ListUsers)

		r.Get("/v1/sync", api.PullChanges)
		r.Post("/v1/sync", api.PushChanges)

		// Legacy dashboard sync
		r.Get("/sync", api.SyncPull)
		r.Post("/sync", api.SyncPush)
	})

	addr := os.Getenv("CALMLY_HOST") + ":" + port
	log.Printf("Go backend listening on http://%s (postgres)", addr)
	server := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 45 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

# Go Dashboard (Calmly Backend Learning Starter)

A clean, readable **Go (`chi` + SQLite)** backend paired with a **React (Vite + TypeScript + Recharts)** dashboard, built for learning Go step by step.

## Project Structure

```text
go_dashboard/
├── backend/
│   ├── main.go              # Entry point: DB, router, middleware, HTTP server
│   ├── go.mod
│   └── internal/
│       ├── db/              # SQLite connection, schema migration, seed data
│       ├── models/          # Go structs with JSON tags
│       └── handlers/        # HTTP handlers (health, stats, users, sync)
└── frontend/
    ├── src/
    │   ├── api.ts           # Typed API client calling the Go backend
    │   ├── components/      # Stat cards & analytics chart
    │   └── App.tsx          # Dashboard & sync demo UI
    └── package.json
```

## API Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/health` | Server health check |
| `GET` | `/api/stats` | Aggregated dashboard analytics |
| `GET` | `/api/users` | List users |
| `GET` | `/api/sync?since=<RFC3339>` | Incremental delta sync for entries |
| `POST` | `/api/sync` | Idempotent upsert batch of user entries |

## Running Locally

### Backend
```bash
cd backend
go mod tidy
go run .
```
Runs on `http://localhost:8080`.

### Frontend
```bash
cd frontend
bun install
bun run dev
```
Runs on `http://localhost:5173`.


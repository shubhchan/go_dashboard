# Calmly

The Expo React Native app in `calmly/` uses WatermelonDB for offline storage. The Go API in `backend/` adds optional, account-based PostgreSQL sync. The app and backend are separate Git repositories in this workspace.

## Run locally

Use a dedicated PostgreSQL database. With port 5432 free, `docker compose up -d postgres` starts the development database configured in this workspace. To use an existing Calmly database, set `DATABASE_URL` to its connection string before starting Go.

```sh
cd backend
CALMLY_HOST=127.0.0.1 go run .
```

Check [API health](http://127.0.0.1:8080/api/health). Startup creates the tables if missing. Demo accounts require an explicit `CALMLY_DEMO=1` on an empty database.

Start the app in another terminal.

```sh
cd calmly
bun install
bun run web --port 8095
```

Visit [Memory map](http://localhost:8095/insights/memory-map) in Insights. Check-ins and journal words are linked by local calendar day. Select a feeling or word, then a connected match to see shared days.

In [Me → Sync with server](http://localhost:8095/settings/sync), create an account and enable **Automatic sync** or select **Sync now** for a single sync. Repeat on another device with the same account. Sync merges changes, including deletions. Automatic sync runs after edits, on app resume and once a minute while active. Failed attempts retry with backoff. Closing the app pauses sync until the next launch. The first pull binds this local database to the account and server. Signing out leaves local entries in place. Automatic sync remembers the session for up to 30 days using an HttpOnly cookie and a separate device handle. If cross-site cookies are blocked, use a same-site API or sign in again. Disabling automatic sync removes the device handle. Signing out also revokes the active session on the server.

## Configuration and data

- Local web uses `http://127.0.0.1:8080/api`. For physical devices and hosted builds, set `EXPO_PUBLIC_API_URL` to a reachable HTTPS address ending in `/api` before starting or exporting Expo. The Calmly GitHub Actions builds read the `EXPO_PUBLIC_API_URL` repository variable. Set `CALMLY_ORIGINS` to additional comma-separated web origins on the API. Keep the development database private.
- The public schema holds users, sessions and older dashboard tables. The `calmly_sync` schema mirrors all 18 app tables at version 4 and stores per-account revisions. Each app record is keyed by account and record ID. Deletions retain an ID and revision for offline devices.
- Server operators can read synced content. The app sends journal text, drawings, attachment references and other structured records. It does not transfer separate media files. Only profile text, theme, accent, contrast, motion and haptic preferences are synced from settings. App lock credentials stay local. Encrypted Google Drive backup is separate.
- Register or log in at `POST /api/auth/register` or `POST /api/auth/login`. Use a Bearer token for `GET /api/v1/sync?schemaVersion=4&since=0` and `POST /api/v1/sync`. Push the returned timestamp as `lastPulledAt` with `schemaVersion` and per-table `changes`. A 409 on concurrent writes requires another pull. Requests are limited to 16 MiB per push. The legacy `/api/sync` route remains for numeric mood scores.
- Run `go test ./...` in backend with `CALMLY_TEST_DATABASE_URL` set to a disposable PostgreSQL database to exercise the sync integration tests. In calmly, run `bunx tsc --noEmit`, `bun run test:source`, `bun run test:reports` and `bun run build`.

# WordMemoo Repository Instructions

Global instructions: `/Users/giba/.codex/AGENTS.md`

Always consult the global instructions before applying these repository-specific rules.

## Project Layout
- Use this top-level layout:
  - `backend/` for the Go HTTP API.
  - `cli/` for the Go command-line client.
  - `android/` for the Kotlin Android app.
  - `db/` for PostgreSQL migrations and database assets.

## Backend
- Use Go with `chi` for HTTP routing.
- Use `pgx` for PostgreSQL access.
- Keep migrations backend-managed unless this is explicitly replaced.
- The MVP authentication model is header-based dev user identity until explicitly replaced.

## Android
- Use Kotlin with Jetpack Compose.
- Use MVVM-style screen architecture.
- Use Room for local persistence.
- Use WorkManager for background sync work.
- Android must be local-first: local writes are queued and later synced with the backend.

## Sync
- Treat queued local mutations and backend reconciliation as required behavior, not optional guidance.
- Preserve sync-related fields such as IDs, timestamps, deletion markers, and review progress when changing schemas.

## CLI
- The CLI must interact with the system through the backend HTTP API.
- Do not import backend internals into the CLI.

## Documentation
- When public API or schema changes are made, update matching docs and examples in the same change if they exist.

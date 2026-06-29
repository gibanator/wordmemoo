# WordMemoo

## Local Database

Start PostgreSQL with Docker Compose:

```sh
make db-up
```

Apply migrations from the host with `golang-migrate`:

```sh
make migrate
```

Check the current migration version:

```sh
make migrate-version
```

Run the backend against the local database:

```sh
make backend
```

Run the interactive CLI:

```sh
make cli
```

The CLI asks for:

- API URL, defaulting to `http://localhost:8080`
- User ID, defaulting to the current development user ID

Check backend health:

```sh
make health
```

Expected response when the backend is connected to PostgreSQL:

```json
{"database_configured":true,"status":"ok"}
```

The local database credentials are development-only defaults. Migration files live in `db/migrations` and use the `golang-migrate` naming convention, for example `001_init.up.sql`.
The Makefile disables backend auto-migrations when running `make backend`, so local setup uses `golang-migrate` as the migration owner.

You do not need to open a shell inside the database container for normal setup. The Makefile runs `golang-migrate` through Docker Compose from the host.

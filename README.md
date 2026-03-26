# game-library

A PostgreSQL-backed user and authentication API built with Go 1.26. It uses the [chi](https://github.com/go-chi/chi) router, JWT access tokens, and refresh tokens for session handling.

## Requirements

- Go 1.26+
- PostgreSQL 13+ (for `gen_random_uuid()` in the default schema)

## Setup

```bash
git clone <repo-url>
cd game-library-go
go mod download
```

Create a `.env` file in the project root:

| Variable     | Description                                                                                                        |
| ------------ | ------------------------------------------------------------------------------------------------------------------ |
| `PORT`       | Listen address, e.g. `:3000` (default `:3000`)                                                                     |
| `DB_ADDR`    | PostgreSQL connection string (`lib/pq` format), e.g. `postgres://user:pass@localhost:5432/gamelib?sslmode=disable` |
| `DB_USER`    | Username for startup logs (optional)                                                                               |
| `DB_NAME`    | Database name for startup logs (optional)                                                                          |
| `JWT_SECRET` | Secret used to sign JWTs                                                                                           |

On startup, the app creates the `users` table if it does not exist.

## Run

```bash
go run ./cmd
```

Health check: `GET http://localhost:3000/healthcheck` → `OK`

## API

### Auth (`/auth`)

| Method | Path                  | Auth                                                                               |
| ------ | --------------------- | ---------------------------------------------------------------------------------- |
| `POST` | `/auth/register`      | No — body: `first_name`, `last_name`, `email`, `password`                          |
| `POST` | `/auth/login`         | No — body: `email`, `password` — response includes `access_token`, `refresh_token` |
| `POST` | `/auth/logout`        | Bearer JWT                                                                         |
| `POST` | `/auth/refresh-token` | Bearer JWT — body: `refresh_token`                                                 |

### Users (`/users`)

Protected routes: `Authorization: Bearer <access_token>`

| Method | Path                    | Description                                                                                                          |
| ------ | ----------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `GET`  | `/users/profile`        | Current user profile                                                                                                 |
| `PUT`  | `/users/profile/update` | Body: `user` object with optional `first_name`, `last_name`, `email`, `password` (omitted fields are left unchanged) |

## Project layout

- `cmd/` — entrypoint and HTTP server setup
- `internal/config`, `internal/env` — configuration
- `internal/db` — PostgreSQL and schema
- `internal/store` — data access
- `internal/handler` — HTTP handlers
- `internal/route` — route registration
- `internal/middleware` — JWT validation
- `internal/auth` — JWT helpers

## License

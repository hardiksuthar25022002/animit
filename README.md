# animit

Login interface built with:

- **Frontend:** Next.js (App Router, TypeScript, Tailwind CSS, shadcn/ui) — `frontend/`
- **Backend:** Go + Gin REST API — `backend/`
- **Database:** PostgreSQL 17 via Docker Compose — `docker-compose.yml`

There is **no registration page**. Accounts are seeded by the API on startup from environment variables.

## Quick start

Prerequisites: Docker, Go 1.26+, Bun 1.3+.

```bash
# 1. Environment
cp .env.example .env
# Edit JWT_SECRET and ADMIN_PASSWORD for anything beyond local dev.

# 2. Start PostgreSQL
docker compose up -d db

# 3. Start the API (terminal 1) — runs migrations and seeds the admin user
cd backend
go run ./cmd/server

# 4. Start the frontend (terminal 2)
cd frontend
bun install
bun run dev
```

Open <http://localhost:3000> and sign in with the seeded account:

| Email             | Password     |
| ----------------- | ------------ |
| `admin@animit.dev` | `admin12345` |

Or use `make db-up`, `make api`, `make web` from the repo root.

> **Port conflicts?** If `5432` or `3000` is already in use, set `POSTGRES_PORT=5434` and the matching port in `DATABASE_URL` in `.env`, then run the frontend with `bun run dev --port 3001` (and update `ALLOWED_ORIGINS`). In this workspace the live dev setup is running on Postgres `5434`, API `8080`, and web `3001`.

## How auth works

1. The login form posts to `/api/auth/login` on the Next.js origin.
2. Next.js rewrites `/api/*` to the Go/Gin API (`API_URL`, default `http://localhost:8080`).
3. Gin looks up the user, verifies the password with **bcrypt**, and signs a **JWT** (HS256).
4. The JWT is set as an `httpOnly`, `SameSite=Lax` cookie (`animit_session`). "Keep me signed in" makes it persistent for 30 days; otherwise it is a session cookie.
5. `/dashboard` is a server component that validates the cookie against `GET /api/auth/me` and redirects unauthenticated visitors to `/`.
6. Login attempts are rate limited per IP (10/minute). Unknown emails still run a dummy bcrypt comparison to reduce timing leaks.

## API

Base URL: `http://localhost:8080`

| Method | Path              | Auth   | Description                                  |
| ------ | ----------------- | ------ | -------------------------------------------- |
| GET    | `/api/health`     | —      | Liveness + database ping                     |
| POST   | `/api/auth/login` | —      | `{ email, password, remember? }` → sets cookie |
| POST   | `/api/auth/logout`| —      | Clears the session cookie (204)              |
| GET    | `/api/auth/me`    | Cookie | Returns the signed-in user                   |

Errors use `{ "error": { "code": "...", "message": "..." } }`.

## Project layout

```text
.
├── docker-compose.yml          # Postgres only
├── .env.example                # All runtime configuration
├── Makefile
├── backend/
│   ├── cmd/server/main.go      # Entrypoint: config, DB, migrate, seed, serve
│   └── internal/
│       ├── auth/               # JWT issue/parse
│       ├── config/             # Env loading
│       ├── database/           # pgx pool + embedded SQL migrations
│       ├── httpapi/            # Router, handlers, middleware, rate limiter
│       ├── seed/               # Creates the admin account once
│       └── store/              # User queries
└── frontend/
    ├── app/
    │   ├── page.tsx            # Login page (/)
    │   └── (app)/
    │       ├── layout.tsx      # Fixed sidebar/topbar shell, auth guard
    │       └── dashboard/      # Overview, Account, Security (only main scrolls)
    ├── components/             # AppShell, LoginForm, UserMenu, BrandMark, ui/*
    └── lib/                    # API client, session helper, config
```

## Environment variables

See `.env.example`. Key values:

- `DATABASE_URL` — Postgres connection string
- `JWT_SECRET` — required in production (`APP_ENV=production`)
- `TOKEN_TTL` — token lifetime, default `24h`
- `COOKIE_SECURE` — set `true` behind HTTPS in production
- `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `ADMIN_NAME` — seeded account (created only if missing)
- `API_URL` — where Next.js proxies `/api/*` (default `http://localhost:8080`)

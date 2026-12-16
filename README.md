# animit

Login interface built with:

- **Frontend:** Next.js (App Router, TypeScript, Tailwind CSS, shadcn/ui) — `frontend/`
- **Backend:** Go + Gin REST API — `backend/`
- **Database:** PostgreSQL 17 via Docker Compose, accessed with **GORM** — `docker-compose.yml`

There is **no registration page**. Accounts are seeded by the API on startup from environment variables.

## Quick start

Prerequisites: Docker, Go 1.26+, Bun 1.3+.

```bash
# 1. Environment
cp .env.example .env
# Edit JWT_SECRET and ADMIN_PASSWORD for anything beyond local dev.

# 2. Start PostgreSQL
docker compose up -d db

# 3. Start the API (terminal 1) — auto-migrates, seeds RBAC defaults and the admin user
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

## User & role management (RBAC)

After signing in as an administrator, open **Users** and **Roles** in the sidebar.

- **Roles** define a set of permissions. Two roles are seeded: `Administrator` (system role, full access, cannot be edited/deleted) and `Member` (no admin permissions).
- **Users** can be created, edited, deactivated/reactivated and deleted. Accounts are never self-registered; admins provision them. Changing or resetting a password revokes the old credentials immediately.
- **Direct permissions (scopes)** can be granted to an individual user in addition to their role. A user's effective permissions are the union of their role permissions and their direct permissions, and changes apply immediately to existing sessions.
- **Permissions catalog**:
  - Users: `users.view`, `users.create`, `users.update`, `users.delete`
  - Roles: `roles.view`, `roles.create`, `roles.update`, `roles.delete`

### Example flow

1. Sign in as `admin@animit.dev`, open **Roles → New role**, create `User Manager` with `users.view`, `users.create`, `users.update`.
2. Open **Users → Add user**, create a new account and assign the `User Manager` role.
3. Sign in as that user: the sidebar shows **Users** (not **Roles**). They can create/edit/deactivate members, but cannot assign roles or touch administrators.
4. Back as admin, deactivate the user to block sign-in, or edit the role's permissions to see the change take effect on the next request.

### Safeguards

- Role and permission checks run on every request from the database, so role/status changes apply immediately (even to existing sessions).
- At least one active administrator must always remain; admins cannot deactivate or delete themselves.
- System roles cannot be edited or deleted; roles still assigned to users cannot be deleted.
- Non-admins cannot manage administrators, assign roles or direct permissions containing permissions they do not have, or edit users with more effective permissions than themselves. Users with `users.create/update` can list roles and the permission catalog (read-only) so they can assign allowed roles and direct permissions.

## API

Base URL: `http://localhost:8080`

| Method | Path                  | Permission / Auth       | Description                                     |
| ------ | --------------------- | ----------------------- | ----------------------------------------------- |
| GET    | `/api/health`         | —                       | Liveness + database ping                        |
| POST   | `/api/auth/login`     | —                       | `{ email, password, remember? }` → sets cookie  |
| POST   | `/api/auth/logout`    | —                       | Clears the session cookie (204)                 |
| GET    | `/api/auth/me`        | Cookie                  | Returns user with role and permissions          |
| GET    | `/api/users`          | `users.view`            | List users with role and status                 |
| POST   | `/api/users`          | `users.create`          | Create a user `{ name, email, password, roleId, isActive?, directPermissions? }` |
| PATCH  | `/api/users/:id`      | `users.update`          | Update profile, role, active status, password or `directPermissions` |
| DELETE | `/api/users/:id`      | `users.delete`          | Delete a user (204)                             |
| GET    | `/api/roles`          | `roles.view` or any `users.*` permission | List roles with permissions and user counts |
| POST   | `/api/roles`          | `roles.create`          | Create a role `{ name, description, permissions[] }` |
| PATCH  | `/api/roles/:id`      | `roles.update`          | Update role name, description and permissions   |
| DELETE | `/api/roles/:id`      | `roles.delete`          | Delete an unassigned, non-system role (204)     |
| GET    | `/api/permissions`    | `roles.view`, `roles.create`, `roles.update` or any `users.view/create/update` | Permission catalog |

Errors use `{ "error": { "code": "...", "message": "..." } }`.

## Project layout

```text
.
├── docker-compose.yml          # Postgres only
├── .env.example                # All runtime configuration
├── Makefile
├── backend/
│   ├── cmd/server/main.go      # Entrypoint: config, DB, AutoMigrate, seed, serve
│   └── internal/
│       ├── auth/               # JWT issue/parse
│       ├── config/             # Env loading
│       ├── database/           # GORM connection and AutoMigrate
│       ├── httpapi/            # Router, auth/user/role handlers, middleware, rate limiter
│       ├── seed/               # Seeds permissions, default roles and the admin account
│       └── store/              # GORM models, associations and user/role/permission queries
└── frontend/
    ├── app/
    │   ├── page.tsx            # Login page (/)
    │   └── (app)/
    │       ├── layout.tsx      # Fixed sidebar/topbar shell, auth guard
    │       └── dashboard/      # Overview, Account, Security, Users, Roles
    ├── components/             # AppShell, LoginForm, UsersManager, RolesManager, ui/*
    └── lib/                    # API client, session helper, permissions, config
```

## Environment variables

See `.env.example`. Key values:

- `DATABASE_URL` — Postgres connection string
- `JWT_SECRET` — required in production (`APP_ENV=production`)
- `TOKEN_TTL` — token lifetime, default `24h`
- `COOKIE_SECURE` — set `true` behind HTTPS in production
- `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `ADMIN_NAME` — seeded account (created only if missing)
- `API_URL` — where Next.js proxies `/api/*` (default `http://localhost:8080`)

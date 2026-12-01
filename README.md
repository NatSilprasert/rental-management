# Rentique

Multi-workspace rental management with a Thai LINE OA chatbot.

| Folder | What | Stack |
|---|---|---|
| `backend/` | API, auth, LINE webhook, chatbot | Go 1.24, Gin, GORM, Atlas, swaggo |
| `frontend/` | Admin web app | Next.js 16, TanStack Query, Orval, Tailwind |

## Local dev

```bash
make db                                  # Postgres 17 on localhost:5432
cp backend/.env.example backend/.env    # then fill in photo storage, see below
make dev-backend                         # http://localhost:8080  (swagger: /swagger/index.html)
make dev-frontend                        # http://localhost:3000  (/api/* is proxied to the backend)
```

Prerequisite for migrations: the Atlas CLI (`brew install ariga/tap/atlas`) and Docker. First run: `make migrate`.

### Signing in

Rentique signs in with Google only, so local development needs an OAuth client:

1. Google Cloud Console → APIs & Services → Credentials → Create credentials → OAuth client ID → Web application.
2. Add the authorized redirect URI `http://localhost:3000/api/auth/google/callback`.
3. Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` in `backend/.env`, then restart the backend.

### Photo storage

Photos live in a Cloudflare R2 bucket (any S3-compatible one works), in development too: set the `STORAGE_S3_*` values in `backend/.env`, or the API won't start. Use a separate bucket per environment.

Photos go straight from the browser to the bucket: the API hands out a 10-minute upload URL, then checks the file's bytes and moves it from `pending/` to its public key. Besides an API token limited to the bucket and a public URL, each bucket needs, in its settings:

- **CORS policy**, or the browser refuses to upload (list the web app's own origin):

  ```json
  [{ "AllowedOrigins": ["http://localhost:3000"], "AllowedMethods": ["PUT"], "AllowedHeaders": ["content-type"], "MaxAgeSeconds": 3600 }]
  ```

- **Object lifecycle rule** deleting objects with the prefix `pending/` after 1 day, which clears away unfinished uploads.

## Everyday commands

| Task | Command |
|---|---|
| Regenerate the API contract (Go → swagger → TS hooks) | `make gen` |
| New migration after changing GORM models | `make -C backend migrate-diff name=add_rooms` |
| Apply migrations | `make migrate` |
| Tests, lint, typecheck | `make test` |

## Backend conventions (hexagonal)

```
backend/internal/
├── modules/     business modules: auth, user, workspace, health
├── platform/    shared infrastructure, no business logic
└── config/      typed environment config
```

Each module in `backend/internal/modules/<module>/` is laid out as ports and adapters:

```
entity/              domain data and rules (no GORM, no Gin)
port/                inbound.go (UseCase) and outbound.go (what the use cases need)
service/             one file per use case; service.go holds the struct and New()
adapter/rest/        Gin handlers, DTOs, middleware, RegisterRoutes
adapter/postgres/    GORM models, entity mapping, repository
adapter/<other>/     other outbound adapters (e.g. auth/adapter/google)
```

A module only creates the folders it needs. Dependencies point inward: `adapter -> service -> port -> entity`. Only `cmd/api/main.go` knows which adapter fills which port.

**Adding an endpoint**: method in `port/inbound.go` → `service/<use_case>.go` → repository method in `port/outbound.go` and `adapter/postgres` if needed → DTO and handler in `adapter/rest` → `make gen`.

- New GORM models go in `cmd/atlasloader/main.go`, then `make -C backend migrate-diff name=...`.
- Repositories pass every error through `database.MapError`, and map GORM models to entities before returning.
- Handlers return errors with `_ = c.Error(err)`; `httpx.ErrorHandler` turns them into JSON.
- Use the `TxManager` port for atomic writes, and get the DB handle with `database.Conn(ctx, db)`.
- Every workspace-scoped query filters on `workspace_id`.
- Routes mount on `httpx.Routes`: `Public`, `Authed` or `Workspace`.

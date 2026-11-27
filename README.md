# Rental Management

Multi-workspace rental management with a Thai LINE OA chatbot.

| Folder | What | Stack |
|---|---|---|
| `backend/` | API, auth, LINE webhook, chatbot | Go 1.24, Gin, GORM, Atlas, swaggo |
| `frontend/` | Admin web app | Next.js 16, TanStack Query, Orval, Tailwind |

## Local dev

```bash
make db                                  # Postgres 17 on localhost:5432
cp backend/.env.example backend/.env
make dev-backend                         # http://localhost:8080  (swagger: /swagger/index.html)
make dev-frontend                        # http://localhost:3000  (/api/* is proxied to the backend)
```

Prerequisite for migrations: the Atlas CLI (`brew install ariga/tap/atlas`) and Docker.

## Everyday commands

| Task | Command |
|---|---|
| Regenerate the API contract (Go → swagger → TS hooks) | `make gen` |
| New migration after changing GORM models | `make -C backend migrate-diff name=add_rooms` |
| Apply migrations | `make migrate` |
| Tests, lint, typecheck | `make test` |

## Backend conventions

Each feature lives in `backend/internal/<feature>/` with these files: `handler.go` (Gin), `service.go` (business logic), `repository.go` (GORM), `model.go` and `dto.go`. Build everything in `cmd/api/main.go`, and don't use globals.

- Repositories pass every error through `database.MapError`.
- Handlers return errors with `_ = c.Error(err)`; `httpx.ErrorHandler` turns them into JSON.
- Use `database.TxManager.WithTx` for atomic writes, and get the DB handle with `database.Conn(ctx, db)`.
- Every workspace-scoped query uses `.Scopes(database.InWorkspace(wid))`.

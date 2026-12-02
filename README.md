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

### Chatbot

The bot answers tenants without any setup. One AI call reads each message (Jev, or Gemini as the alternative) and the code picks the path:

1. a **custom reply** the owner wrote, sent exactly as written
2. a **question about a room**, such as an agent asking whether "the 1-bedroom at Ideo for 12,000" is still free: the AI picks the project, the code reads the room number, kind, size, floor and rent from the message, finds the rooms that fit (or the nearest), and answers with each room's real status and LINE Flex cards, with no Gemini
3. any other question about renting, or a message the AI is unsure of, answered in plain text by **Gemini** from the rooms, the owner's custom replies and a free-text "information about your business"; if the facts don't hold the answer, a person is asked to reply
4. anything else is declined politely

The bot speaks as one of four characters the owner picks (Alice and Ben are friendly, Emma and Daniel professional; a woman says ค่ะ, a man ครับ). A character sets its name, its tone and wording in the answers about rooms and Gemini's answers, and the starting greeting, off-topic, handoff and goodbye replies, which the owner can rewrite. Haggling and asking for a person always go to staff; where a project is comes with a map pin, a room's photos are sent on request, a move-in date counts rooms that free up by then, a room question that asks something else too gets the cards and a Gemini answer, and a message in English is answered in English. The characters themselves are fixed, in `chatbot/entity/persona.go`.

Reading messages needs `JEV_API_KEY` (preferred when both are set) or `GEMINI_API_KEY`; step 3 needs `GEMINI_API_KEY`. `CHATBOT_CLASSIFIER=jev|gemini` picks the reader explicitly. Without keys everything but the Chatbot page's test chat works. Messages and room details are sent to those providers; Gemini's free tier may use them for training, so turn billing on before real tenant messages go there. Room "details" can be quoted to customers, so keep private notes out of them.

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
lib/<name>/          pure helpers the module owns that don't fit entity (e.g. chatbot/lib/thaitext reads Thai chat text); no I/O
```

A module only creates the folders it needs. Dependencies point inward: `adapter -> service -> port -> entity`. Only `cmd/api/main.go` knows which adapter fills which port.

**Adding an endpoint**: method in `port/inbound.go` → `service/<use_case>.go` → repository method in `port/outbound.go` and `adapter/postgres` if needed → DTO and handler in `adapter/rest` → `make gen`.

- New GORM models go in `cmd/atlasloader/main.go`, then `make -C backend migrate-diff name=...`.
- Repositories pass every error through `database.MapError`, and map GORM models to entities before returning.
- Handlers return errors with `_ = c.Error(err)`; `httpx.ErrorHandler` turns them into JSON.
- Use the `TxManager` port for atomic writes, and get the DB handle with `database.Conn(ctx, db)`.
- Every workspace-scoped query filters on `workspace_id`.
- Routes mount on `httpx.Routes`: `Public`, `Authed` or `Workspace`.

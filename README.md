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

The bot answers tenants without any setup. **Gemini decides, the code does it.** One Gemini call reads each message with the chat before it (the last 12 messages) and answers with a plan, as JSON: what to do, and what to say. It's told of the rooms only as properties (where, kinds of room, how many are free, rent and deposit ranges, room numbers, facilities); when it needs a room's details to answer ("how much is the deposit on 3001?") it asks, and is called a second time with just those rooms. About 2,000 input tokens a message, whatever the number of rooms.

What it can plan, and what the code then does:

| Action | When | The code |
|---|---|---|
| `rooms` | is a room free, find rooms, see a room, other properties | searches the rooms (nearest if nothing fits), writes each room's status itself and sends LINE Flex cards, then adds what Gemini said about anything else asked, or a push for a viewing |
| `reply` | a question answered in words | sends Gemini's answer, unless it holds a figure that's in none of the facts |
| `photos`, `location` | more photos, where it is | sends the room's photos, or the property's address and map pin |
| `custom` | a question that fits a question guideline the owner wrote, in any language | sends the owner's reply as written; to a customer writing in another language, a separate small Gemini call translates it (about 200 tokens), and if that fails, or comes back as the customer's own words or with another figure, the owner's words go as written |
| `greeting`, `off_topic`, `goodbye`, `handoff` | | sends the character's fixed reply; haggling and asking for a person always go to staff |

The bot speaks as one of four characters the owner picks (Alice and Ben are friendly, Emma and Daniel professional; a woman says ค่ะ, a man ครับ). A character sets its name and tone, and the greeting, off-topic, handoff and goodbye replies, which the owner can rewrite. Someone writing in English gets English: the code's sentences have English versions, and Gemini writes in the customer's language. The characters themselves are fixed, in `chatbot/entity/persona.go`; the prompt is in `chatbot/adapter/planner/prompt.go`.

Answering needs `GEMINI_API_KEY` (`GEMINI_MODEL` picks the model). Without it everything but the Chatbot page's test chat works. Messages and room details are sent to Gemini; its free tier may use them for training, so turn billing on before real tenant messages go there. Room "details" can be quoted to customers, so keep private notes out of them.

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

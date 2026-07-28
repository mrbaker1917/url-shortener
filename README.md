# URL Shortener (Go + PostgreSQL)

A REST API for shortening URLs. This is a learning project — the scaffold is in place; **you implement the business logic**.

## Project layout

```
url-shortener/
├── cmd/api/main.go           # Entry point (wired up — don't need to change much)
├── internal/
│   ├── config/               # Env-based configuration
│   ├── handler/              # HTTP handlers  ← start here after repository
│   ├── model/                # Data types
│   ├── repository/           # Database layer ← good first coding task
│   └── service/              # Business logic ← second coding task
├── migrations/               # SQL schema
├── docker-compose.yml
└── Makefile
```

## API spec

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check (works now) |
| `POST` | `/api/v1/links` | Create a short link |
| `GET` | `/api/v1/links/{code}` | Get link metadata (optional) |
| `GET` | `/{code}` | Redirect to original URL |

### Create link

```http
POST /api/v1/links
Content-Type: application/json

{
  "url": "https://example.com/long/path",
  "custom_code": "my-link"
}
```

Response `201`:

```json
{
  "code": "my-link",
  "url": "https://example.com/long/path",
  "short_url": "http://localhost:8080/my-link",
  "created_at": "2026-07-27T18:00:00Z"
}
```

## Getting started

### 1. Environment

```bash
cp .env.example .env
```

### 2. Start PostgreSQL

```bash
make db-up
```

### 3. Run migrations

Install [golang-migrate](https://github.com/golang-migrate/migrate) if needed:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Then:

```bash
export DATABASE_URL=postgres://shortener:shortener@localhost:5432/urlshortener?sslmode=disable
make db-migrate
```

Or apply the SQL manually:

```bash
docker compose exec db psql -U shortener -d urlshortener -f - < migrations/001_create_links.up.sql
```

### 4. Run the API

```bash
make run
```

Test health:

```bash
curl http://localhost:8080/health
```

## Suggested implementation order

Work through these in order — each layer builds on the last:

1. **`internal/repository/postgres.go`** — `Create` and `GetByCode`
2. **`internal/service/link.go`** — `CreateShortLink` and `ResolveURL`
3. **`internal/handler/handler.go`** — `CreateLink`, `GetLink`, `Redirect`

Replace each `panic("TODO: ...")` and `501 Not Implemented` as you go.

### Hints

- **Repository `Create`**: use `INSERT INTO links (code, url, expires_at) VALUES (...) RETURNING id, created_at`
- **Unique code conflict**: pgx returns an error you can check with `errors.As` for `*pgconn.PgError` where `Code == "23505"`
- **Random codes**: `crypto/rand` + base62, or use a short UUID slice
- **URL validation**: `net/url.ParseRequestURI` or require `http://` / `https://` prefix
- **Redirect**: `http.Redirect(w, r, url, http.StatusFound)` (302)

## Stretch goals (later)

- [ ] Click analytics table + `GET /api/v1/links/{code}/stats`
- [ ] API key middleware for `POST /api/v1/links`
- [ ] Rate limiting
- [ ] Table-driven tests with `httptest`
- [ ] Structured errors returned as JSON

## Dependencies

- [chi](https://github.com/go-chi/chi) — HTTP router
- [pgx](https://github.com/jackc/pgx) — PostgreSQL driver

Ask for help on any step — paste your code or describe where you're stuck.

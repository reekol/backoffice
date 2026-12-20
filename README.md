# JSON Storage API

A small Go HTTP service that accepts arbitrary JSON request bodies and stores the original payload, request headers, a server-generated ULID, and a UTC timestamp. GORM provides the ORM layer. SQLite is the default backend; PostgreSQL and MySQL are also supported.

## Requirements

- Go 1.23 or newer

## Build

Install Go 1.23 or newer. The SQLite driver uses CGO, so a C compiler and the platform C development toolchain must also be installed (for example, `gcc` and `libc6-dev` on Debian/Ubuntu).

Download and prepare the Go dependencies, then build the server binary:

```bash
go mod tidy
go build -trimpath -ldflags="-s -w" -o bin/json-storage ./cmd/server
```

Run the resulting binary from the project directory so the default relative SQLite path (`./data/requests.db`) resolves as expected:

```bash
./bin/json-storage
```

Useful Makefile shortcuts are also provided:

```bash
make tidy
make build
make test
make run
```

`make build` writes the binary to `bin/json-storage`; `make test` runs all Go tests.

### Build a Docker image manually

```bash
docker build -t json-storage:local .
```

The Dockerfile performs a multi-stage build and includes the runtime library needed by the SQLite driver. For a persistent deployment, prefer Docker Compose as described below.

## Run

```bash
go mod tidy
go run ./cmd/server
```

The default listener is `0.0.0.0:8080`. Open `http://localhost:8080/` for the web console. SQLite is created automatically at `./data/requests.db`; the data directory is created if needed.

Copy `.env.example` to `.env` if you want a reference configuration. The application reads environment variables directly and does not automatically load `.env` files.

## Run with Docker Compose

The repository includes `Dockerfile` and `docker-compose.yaml`. The default Compose setup runs the service with SQLite and persists the database in the named volume `json-storage-data`.

```bash
docker compose up -d --build
```

Open `http://localhost:8080/`. View logs with `docker compose logs -f json-storage`, and stop the service with `docker compose down`. The named database volume is retained by `docker compose down`; remove it only when you intentionally want to delete stored data:

```bash
docker compose down -v
```

The host port can be changed with `APP_PORT`, for example `APP_PORT=8090 docker compose up -d --build`. Compose also accepts the documented `DB_DRIVER`, `DB_DSN`, and API limit/redaction variables. For SQLite, keep `DB_DSN` under `/app/data` so it is stored in the persistent volume.

The container runs as an unprivileged user. The Dockerfile builds the SQLite CGO dependency and includes the required runtime C library.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `APP_HOST` | `0.0.0.0` | HTTP bind address |
| `APP_PORT` | `8080` | HTTP port |
| `DB_DRIVER` | `sqlite` | `sqlite`, `postgres`, or `mysql` |
| `DB_DSN` | `./data/requests.db` | Driver-specific connection string |
| `API_MAX_BODY_SIZE` | `10485760` | Maximum request body size in bytes |
| `API_DEFAULT_PAGE_SIZE` | `50` | Default list page size |
| `API_MAX_PAGE_SIZE` | `500` | Maximum list page size |
| `API_REDACT_HEADERS` | `Authorization,Cookie,Set-Cookie,Proxy-Authorization` | Comma-separated header names whose values are replaced before storage |

### PostgreSQL

Install/configure PostgreSQL, then set:

```bash
export DB_DRIVER=postgres
export DB_DSN='host=localhost user=app password=secret dbname=requests port=5432 sslmode=disable'
```

### MySQL

```bash
export DB_DRIVER=mysql
export DB_DSN='app:secret@tcp(localhost:3306)/requests?charset=utf8mb4&parseTime=True&loc=UTC'
```

GORM runs `AutoMigrate` on startup. For production schema governance, replace automatic migration with versioned migrations before deploying schema changes.

## Web console

The application serves a browser-based console at `/`:

- **Stored requests:** browse newest-first records, paginate, filter the current page by ULID or payload text, inspect payloads and captured headers, and delete records.
- **API sandbox:** send `GET`, `POST`, and `DELETE` requests to relative `/api/` endpoints, set request headers, edit JSON bodies, and inspect response status, headers, and body. `Ctrl+Enter` sends the current sandbox request.
- The sandbox deliberately blocks absolute URLs and non-`/api/` paths; it is not a general-purpose HTTP proxy.
- Static UI assets are embedded in the Go binary, so no separate frontend build or runtime is required.

**Security:** the console and API currently have no built-in authentication. The default listener binds to all interfaces (`0.0.0.0`), so run it only on a trusted network or put it behind an authenticated reverse proxy before exposing it. Header redaction remains enabled for the default sensitive headers.

## API

### `POST /api/requests`

Send any valid JSON value (object, array, string, number, boolean, or null). The body is retained as JSON. Headers are captured from Go's incoming HTTP request and stored as a JSON object; repeated header values remain arrays.

```bash
curl -i http://localhost:8080/api/requests \
  -H 'Content-Type: application/json' \
  -H 'X-Request-ID: demo-123' \
  -d '{"event":"user.login","user":12345,"metadata":{"source":"web"}}'
```

Returns `201 Created` with the stored record:

```json
{
  "id": 1,
  "ulid": "01J...",
  "json": {"event":"user.login","user":12345,"metadata":{"source":"web"}},
  "headers": {
    "Content-Type": ["application/json"],
    "X-Request-Id": ["demo-123"]
  },
  "timestamp": "2026-12-19T08:00:00Z"
}
```

By default, `Authorization`, `Cookie`, `Set-Cookie`, and `Proxy-Authorization` are redacted. Set `API_REDACT_HEADERS` to change the list. Set it to an empty value to disable redaction (not recommended).

### `GET /api/requests?ulid=01K...` — search requests by full ULID or ULID prefix (maximum 255 characters (supports compound IDs in the form `serverULID.payloadULID`)).
- `GET /api/requests`

List records, newest first.

- `limit`: page size (default 50, capped at 500)
- `offset`: number of records to skip (default 0)
- `since`: inclusive RFC3339 timestamp filter
- `until`: inclusive RFC3339 timestamp filter

```bash
curl 'http://localhost:8080/api/requests?limit=25&offset=0&since=2026-12-01T00:00:00Z'
```

Response shape:

```json
{"items":[],"total":0,"limit":25,"offset":0}
```

### `GET /api/requests/{ulid}`

Retrieve one record by ULID.

```bash
curl http://localhost:8080/api/requests/01J...
```

### `DELETE /api/requests/{ulid}`

Delete one record by ULID. Returns `204 No Content` on success.

### `GET /api/health`

Checks database connectivity and returns `{"status":"ok"}` or HTTP 503.

## Design notes

- HTTP handlers depend on a repository interface, not directly on GORM.
- The database connection is selected through `DB_DRIVER` and `DB_DSN`.
- SQL values are passed through GORM's parameterized query APIs.
- ULIDs and timestamps are generated by the server, not accepted from clients.
- The original JSON body is retained; no application-specific payload schema is imposed.
- Request body size is bounded. Pagination inputs and timestamps are validated.
- The service does not include authentication or TLS termination. Put it behind an authenticated reverse proxy or add an authentication layer before exposing it beyond a trusted network.

### ULID column compatibility

The canonical database column is `ulid`. On startup, the application detects the legacy GORM-generated `ul_id` column and renames it to `ulid` before running GORM AutoMigrate. This preserves existing request records.

## WebSocket live updates

The Stored Requests page includes a **Live update** checkbox. When enabled, the browser opens a same-origin WebSocket connection at `/api/ws`. The active ULID prefix is sent as the `ulid` query parameter, and the server only broadcasts newly persisted requests matching that prefix.

Messages are JSON events with this shape:

```json
{
  "type": "request.created",
  "request": {
    "id": 123,
    "ulid": "01...",
    "json": {"event": "example"},
    "headers": {},
    "timestamp": "2026-12-19T10:00:00Z"
  }
}
```

The browser reconnects automatically if the socket drops. Disable the checkbox to close the connection. When viewing the first page, matching records are inserted at the top immediately; when viewing a later page, the matching total is updated without disturbing the current page ordering.


### Stored request search

`GET /api/requests` supports `ulid` (case-insensitive ULID prefix), pagination, and timestamp filters. Example: `/api/requests?ulid=01J`. The WebSocket endpoint `/api/ws` accepts the same `ulid` prefix filter so live events match the active UI criteria.


### Endpoint CRC32

When an incoming JSON object contains a top-level string field named `endpoint`, the service calculates its IEEE CRC32 checksum and stores it in the `endpointCrc32` database column. The value is also returned in API responses and live WebSocket events. If `endpoint` is missing or empty, the column value is `0`. A non-string `endpoint` value is rejected with HTTP 400. Existing databases receive the column through GORM `AutoMigrate`; existing rows default to `0`.

## Transaction statistics

Every successfully stored request updates the `stats` table in the same database transaction as the request insert. Aggregates are grouped by `(endpointCrc32, name)`, where `name` is read from `json.state.engine.id`. `deposit_eur` and `withdraw_eur` are accumulated as numeric values, and `count` increments once per stored request. Missing values default to an empty name or zero amounts. Invalid non-numeric monetary values or a non-string engine ID are rejected with HTTP 400.

Retrieve the aggregate rows with `GET /api/stats`. The web interface exposes the same data under **Statistics**. Deleting a request does not decrement historical aggregate totals.


RTP is calculated per aggregate group as `sum(state.engine.game.total_win) / sum(state.engine.game.total_bet) * 100`. Both totals accept JSON numbers or numeric strings and are accumulated exactly as decimal text. The Statistics table displays RTP to two decimal places; it shows an em dash when accumulated total bet is zero. Existing databases are extended automatically with zero-initialized total bet and total win columns.

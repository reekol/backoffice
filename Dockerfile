# Build the Go service. The SQLite driver uses CGO.
FROM golang:1.23-bookworm AS build

WORKDIR /src
RUN apt-get update \
    && apt-get install -y --no-install-recommends gcc libc6-dev \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/json-storage ./cmd/server

# Small runtime image with the C runtime required by the SQLite driver.
FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10001 --home-dir /app --shell /usr/sbin/nologin app \
    && mkdir -p /app/data \
    && chown -R app:app /app

WORKDIR /app
COPY --from=build /out/json-storage /usr/local/bin/json-storage

ENV APP_HOST=0.0.0.0 \
    APP_PORT=8080 \
    DB_DRIVER=sqlite \
    DB_DSN=/app/data/requests.db

VOLUME ["/app/data"]
EXPOSE 8080
USER app:app
ENTRYPOINT ["/usr/local/bin/json-storage"]

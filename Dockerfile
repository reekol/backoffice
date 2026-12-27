# Frontend build
FROM node:24-bookworm-slim AS frontend

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public

RUN npm run build


# Go application build
FROM golang:1.27-bookworm AS backend

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

COPY --from=frontend /app/public/build ./public/build

RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /app/app .


# Runtime image
FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --no-create-home app

WORKDIR /app

COPY --from=backend /app/app ./app
COPY --from=backend /app/public ./public

RUN mkdir -p \
    storage/app/private \
    storage/app/public \
    storage/framework/sessions \
    storage/logs \
    && chown -R app:app /app

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8080 \
    DATABASE_URL=sqlite:storage/database.sqlite

USER app

EXPOSE 8080

CMD ["sh", "-c", "./app migrate --force && ./app admin:provision && exec ./app"]

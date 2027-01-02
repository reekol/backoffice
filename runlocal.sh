#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

require_command() {
    if ! command -v "$1" >/dev/null 2>&1; then
        printf 'Error: %s is required but was not found in PATH.\n' "$1" >&2
        exit 1
    fi
}

require_command go
require_command node
require_command npm

if [[ ! -f .env ]]; then
    cp .env.example .env
    echo "Created .env from .env.example."
fi

export SERVER_HOST="${SERVER_HOST:-127.0.0.1}"
export SERVER_PORT="${SERVER_PORT:-8080}"

# Fill missing local-development settings without overwriting user-provided values.
set_env_if_empty() {
    local key="$1"
    local value="$2"

    if grep -q "^\${key}=" .env; then
        if grep -q "^\${key}=$" .env; then
            sed -i "s|^\${key}=$|\${key}=\${value}|" .env
            return 0
        fi
    else
        printf '%s=%s\n' "$key" "$value" >> .env
        return 0
    fi
    return 1
}

# Keep the sample APP_URL in sync with the port used by the local server.
if grep -q '^APP_URL=$' .env || grep -q '^APP_URL=http://localhost:8000$' .env; then
    sed -i "s|^APP_URL=.*|APP_URL=http://localhost:${SERVER_PORT}|" .env
elif ! grep -q '^APP_URL=' .env; then
    printf 'APP_URL=http://localhost:%s\n' "$SERVER_PORT" >> .env
fi

set_env_if_empty ADMIN_NAME "Administrator" || true
set_env_if_empty ADMIN_EMAIL "admin@localhost" || true

if set_env_if_empty ADMIN_PASSWORD "$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')"; then
    echo "Generated a local administrator password and saved it in .env."
fi

mkdir -p storage/framework storage/logs

if [[ ! -d node_modules ]]; then
    echo "Installing frontend dependencies..."
    npm ci
fi

echo "Downloading Go dependencies..."
go mod download

echo "Checking that all Go packages compile..."
go build ./...

echo "Applying database migrations..."
go run . migrate --force

echo "Provisioning the administrator from .env..."
go run . admin:provision

echo "Starting backend, queue worker, and Vite..."
echo "Open http://localhost:${SERVER_PORT}/admin"
exec npm run dev

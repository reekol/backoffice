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
    cat <<'EOF'
Created .env from .env.example.

Edit .env before running the application. In particular, set ADMIN_EMAIL and
ADMIN_PASSWORD (at least 12 characters), and set SERVER_PORT=8080.
Then run ./runlocal.sh again.
EOF
    exit 1
fi

export SERVER_HOST="${SERVER_HOST:-127.0.0.1}"
export SERVER_PORT="${SERVER_PORT:-8080}"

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

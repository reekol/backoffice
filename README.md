# Backoffice

## Local development

### Requirements

- Go 1.27 or newer
- Node.js 22.18+ (or 24.11+) and npm
- Git

The application uses SQLite by default, so no separate database server is required.

### 1. Clone and configure

```bash
git clone https://github.com/reekol/backoffice.git
cd backoffice

cp .env.example .env
```

Edit `.env` and set the application URL and initial administrator credentials:

```dotenv
APP_NAME=Backoffice
APP_ENV=local
APP_DEBUG=true
APP_URL=http://localhost:8080

SERVER_HOST=127.0.0.1
SERVER_PORT=8080
DATABASE_URL=sqlite:storage/database.sqlite

ADMIN_NAME=Administrator
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=change-this-to-a-password-of-at-least-12-characters
```

Use a password of at least 12 characters. The administrator provisioning command creates the account if it does not exist, or updates its name and password if it already exists.

### 2. Install dependencies

```bash
go mod download
npm ci
```

### 3. Prepare the database and administrator

```bash
go run . migrate --force
go run . admin:provision
```

The SQLite database is created at `storage/database.sqlite`. Keep the `storage/` directory writable by the user running the application.

### 4. Run the application

For a one-command local startup, make the helper executable and run it:

```bash
chmod +x ./runlocal.sh
./runlocal.sh
```

The script creates `.env` from `.env.example` on its first run and asks you to configure it before continuing. It installs frontend dependencies when needed, downloads Go modules, applies migrations, provisions the administrator, and starts the backend, queue worker, and Vite development server together.

Alternatively, start the processes directly:

```bash
npm run dev
```

The development server watches Go and frontend files and rebuilds/reloads as you work. Keep this terminal running.

### 5. Open it locally

- Application: [http://localhost:8080](http://localhost:8080)
- Admin panel: [http://localhost:8080/admin](http://localhost:8080/admin)
- Health check: [http://localhost:8080/up](http://localhost:8080/up)

Sign in to the admin panel with the `ADMIN_EMAIL` and `ADMIN_PASSWORD` values from `.env`.

### Build without the development watchers

To build the frontend and compile the Go application:

```bash
npm run build
go build -o ./bin/backoffice .
```

Run the compiled application after preparing the database and administrator as described above:

```bash
./bin/backoffice
```

The server listens on the host and port configured by `SERVER_HOST` and `SERVER_PORT` (8080 in the example above).

### Run individual development processes

If you prefer separate terminals instead of `npm run dev`:

```bash
# Terminal 1: Go backend with automatic rebuilds
npm run dev:server

# Terminal 2: Queue worker
npm run dev:queue

# Terminal 3: Vite frontend assets
npm run dev:vite
```

### Useful commands

```bash
go run . list              # List available application commands
go run . migrate --force   # Apply database migrations
go run . admin:provision   # Create/update the configured administrator
go test ./...              # Run Go tests
npm run types:check        # Type-check the frontend
npm run check              # Lint and format checks
npm run build              # Build frontend assets
```

---

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Contributing

We welcome bug reports and feature ideas as [issues](https://github.com/laravel/go/issues). This repository doesn't accept pull requests from outside contributors. Instead, once the Laravel team approves an issue, an agent makes the change and opens the pull request. To learn what makes a good issue and what happens after you open one, check out the [contribution guide](CONTRIBUTING.md).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

Please review [our security policy](https://github.com/laravel/go/security/policy) on how to report security vulnerabilities.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).

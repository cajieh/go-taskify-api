# Taskify API

The Go server listens on port 8080 under `/api/v1`. It uses Gin, GORM, PostgreSQL, bcrypt and signed JWTs.

## Start with Compose

Follow the [Compose setup](../README.md#run-locally-with-compose) to create the project-root `.env` file once. To run only the database, migrations and API, use these commands from the project root.

```sh
docker compose up --build -d backend
docker compose ps -a
docker compose exec postgres-db psql -U taskmanager -d taskmanager
```

On a fresh volume, PostgreSQL creates the `taskmanager` login and database. The migration container should exit with code 0. Continue with [Verify the database](#verify-the-database) in the open SQL shell. Compose already starts Go.

## Start locally

Use this path to run without Docker. You need [Go 1.23 or later](https://go.dev/doc/install/), OpenSSL, curl and Bash or Zsh. Start in the repository root, alongside `docker-compose.yml`. Use one terminal for the setup steps. Stop any Compose stack using the same ports first.

### 1. Install and start PostgreSQL

Choose the commands for your operating system. If you already have a running PostgreSQL server, skip installation and check readiness.

**macOS with [Homebrew](https://formulae.brew.sh/formula/postgresql@17)**

```sh
brew install postgresql@17
export PATH="$(brew --prefix postgresql@17)/bin:$PATH"
brew services start postgresql@17
```

**[Ubuntu](https://documentation.ubuntu.com/server/how-to/databases/install-postgresql/) with systemd**

```sh
sudo apt update
sudo apt install postgresql postgresql-client
sudo systemctl enable --now postgresql
```

On either system, wait for `accepting connections` before proceeding.

```sh
pg_isready -h 127.0.0.1 -p 5432
```

### 2. Create the database login and database

Run the appropriate pair **once** for a fresh installation. At the prompts, enter the same password twice and keep it for the next step. You can generate a password with `openssl rand -hex 32`. The PostgreSQL login is separate from Taskify application accounts.

**macOS** with the default Homebrew database administrator

```sh
createuser --pwprompt taskmanager
createdb --owner=taskmanager taskmanager
```

**Ubuntu** with the PostgreSQL administrator

```sh
sudo -u postgres createuser --pwprompt taskmanager
sudo -u postgres createdb --owner=taskmanager taskmanager
```

If the role or database already exists, reuse its credentials. Only run the command for the missing item.

### 3. Configure the connection and test it

The Go process reads exported variables. Compose loads `.env` automatically, but a direct `go run` needs these variables in its shell. Enter the database password from step 2 at the hidden prompt. Keep the generated JWT secret in a private secret store and reuse it on later starts to keep existing tokens valid.

```sh
export DB_HOST=127.0.0.1 DB_PORT=5432 DB_USER=taskmanager DB_NAME=taskmanager
export DB_SSLMODE=disable HTTP_ADDR=127.0.0.1:8080
printf 'Database password: '
read -rs DB_PASSWORD
printf '\n'
export DB_PASSWORD
export JWT_SECRET="$(openssl rand -hex 32)"
```

Use `sslmode=disable` only for local development. Confirm that both columns below show `taskmanager`.

```sh
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" \
  -c 'SELECT current_database(), current_user;'
```

### 4. Install the migration CLI and apply the schema

Install the PostgreSQL-enabled CLI once. The version matches the Compose migration image. Set the path again when opening a new shell if needed.

```sh
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
export PATH="$(go env GOPATH)/bin:$PATH"
```

If you set a custom `GOBIN`, add that directory to `PATH` instead. Run migrations from the repository root before starting the API. Repeating `up` on an up-to-date database reports `no change`.

```sh
PGPASSWORD="$DB_PASSWORD" migrate -path database-migrations/migrations \
  -database "postgres://$DB_USER@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=$DB_SSLMODE" up
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME"
```

### Verify the database

In the `psql` session opened by either setup, run the following checks.

```sql
\dt
SELECT version, dirty FROM schema_migrations;
SELECT r.name, count(rp.permission_id) AS permissions
FROM roles r LEFT JOIN role_permissions rp ON rp.role_id = r.id
GROUP BY r.name ORDER BY r.name;
SELECT u.username, r.name AS role
FROM users u JOIN user_roles ur ON u.id = ur.user_id
JOIN roles r ON r.id = ur.role_id
WHERE u.username = 'admin';
\q
```

Expect seven application tables (`users`, `tokens`, `tasks`, `roles`, `user_roles`, `permissions`, `role_permissions`) plus `schema_migrations`. After the six supplied migrations, expect version 6 with `dirty = f`, eight permissions for `admin`, four for `user`, and the `admin` account assigned the `admin` role. If a migration failed, inspect its error before proceeding. A down migration can delete data.

### Start the Go API and check readiness

For a native installation, start the server from the repository root with the variables from step 3 still exported.

```sh
cd backend
go run .
```

In a second terminal, check either installation.

```sh
curl -i http://127.0.0.1:8080/healthz
```

Expect HTTP 200 with an empty body. Open [Swagger UI](http://127.0.0.1:8080/swagger/index.html) or try the [registration example](#authentication-and-task-example). For later native starts, start PostgreSQL if needed, restore the environment, apply any pending migrations and run Go. Stop the native API with Ctrl+C. To stop the database service, use `brew services stop postgresql@17` on macOS or `sudo systemctl stop postgresql` on Ubuntu. This affects all databases using that service.

### Set the admin password

Migration 1 seeds `admin` with a bcrypt hash. Migration 5 assigns the admin role by that account's UUID. All other existing users and new registrations receive the user role. To set a private password for the seeded account on a **fresh local installation**, generate a bcrypt hash interactively with `htpasswd -nBC 12 admin`. Copy only the hash after `admin:`. Run the following inside `psql` connected to the Taskify database, then paste the hash at the prompt.

```sql
\prompt 'Admin bcrypt hash: ' admin_hash
UPDATE users SET password = :'admin_hash', updated_at = now()
WHERE id = 'bd006d41-aded-4040-9934-2ba4e909ef9a' AND username = 'admin';
\unset admin_hash
```

## Authentication and task example

The examples use `curl` and `jq`. Choose a new username and password for a local test. Passwords are hashed with bcrypt at cost 12 and may contain at most 72 bytes.

```sh
api=http://localhost:8080/api/v1
curl -fsS "$api/auth/register" --json \
  '{"username":"alex","email":"alex@example.com","password":"local-demo-change-me"}'
pair=$(curl -fsS "$api/auth/login" --json \
  '{"username":"alex","password":"local-demo-change-me"}')
access=$(echo "$pair" | jq -er .access_token)
curl -fsS "$api/users/profile" -H "Authorization: Bearer $access"
task=$(curl -fsS "$api/tasks" -H "Authorization: Bearer $access" --json \
  '{"title":"Review report","description":"Check totals","due_date":"2030-03-20T17:00:00Z","priority":"High"}')
id=$(echo "$task" | jq -er .id)
curl -fsS -X PUT "$api/tasks/$id" -H "Authorization: Bearer $access" --json '{"completed":true}'
pair=$(echo "$pair" | jq '{refresh_token}' | curl -fsS "$api/auth/refresh" --json @-)
access=$(echo "$pair" | jq -er .access_token)
curl -fsS "$api/tasks" -H "Authorization: Bearer $access"
```

Login and refresh return `access_token`, `refresh_token` and `expires_in` (3600 seconds). Both JWTs expire one hour after issuance. Refresh before expiry and replace both tokens together. A refresh token can be consumed once. PostgreSQL stores its UUID (`jti`) in `tokens.refresh_token` alongside the user and expiry. The server validates the signed token and checks the active database row before issuing a replacement in one transaction.

Access tokens include `user_id`, `roles`, `is_admin` and `permissions` grouped by resource and actions. Each protected request checks the access token against current database grants. After a role or permission change, refresh to obtain updated claims. Deleted accounts lose access and their refresh tokens are revoked.

## Protected endpoints

Send `Authorization: Bearer <access_token>` on each request.

| Route | User | Admin |
|---|---|---|
| `GET /users/profile` | Self | Self |
| `GET /users/profile/:user_id` | Self | Any user |
| `GET /users`, `DELETE /users/:user_id` | Denied | Allowed |
| `POST /tasks` | Self | Any active owner |
| `GET /tasks`, `GET /users/:user_id/tasks` | Own tasks | All or filtered by user |
| `GET /tasks/:id`, `PUT /tasks/:id` | Own tasks | Any task |
| `DELETE /tasks/:id` | Denied | Any task |

Task creation requires a nonblank `title`. The owner defaults to the caller. Optional fields include `user_id`, `description`, `due_date` (RFC 3339), `priority` (`Low` by default, `Medium` or `High`), and `completed` (false by default). PUT changes only supplied fields. Pass a null `due_date` to clear a deadline. Ownership is immutable. Create returns 201 with the task, reads and updates return 200, and deletion returns 204.

Errors use `{"error":"message"}`. Invalid input returns 400, invalid credentials or tokens 401, denied permissions 403, missing or inaccessible task IDs 404, and duplicate registrations 409. Unexpected failures return 500.

Both list routes default to 20 items per page. See [sorting and pagination](../README.md#sorting-and-pagination) for query parameters and response headers. Run `go generate main.go` after editing handler annotations. The server exposes Swagger at `/swagger/index.html` and database readiness at `/healthz`.

## Tests

Run from `backend`. Without `TEST_DATABASE_DSN` the PostgreSQL tests skip. Use a dedicated test database with permission to create schemas. The tests use a random schema per test and drop it afterward.

```sh
export TEST_DATABASE_DSN="host=localhost port=5432 user=taskmanager password=$DB_PASSWORD dbname=taskmanager_test sslmode=disable"
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
```

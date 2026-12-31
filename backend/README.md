# Taskify API

The Go server listens on port 8080 under `/api/v1`. It uses Gin, GORM, PostgreSQL, bcrypt and signed JWTs.

## Start with Compose

From the project root, set two independent secrets. For a fresh local database, generate them once and keep them in a private environment file or secret store.

```sh
export DB_PASSWORD="$(openssl rand -hex 24)"
export JWT_SECRET="$(openssl rand -hex 32)"
docker compose up --build -d
```

Compose uses PostgreSQL 17, waits for migrations to complete, then starts the API. Reuse the database password when restarting with the same data directory. Changing the signing key invalidates existing JWTs. Use a URL-safe database password for the Compose migration URL. Before upgrading an existing installation, check that its database major version matches the image and that usernames are unique.

## Start locally

Use Go 1.23 or later, PostgreSQL 13 or later, and the `migrate` CLI from golang-migrate. Create a `taskmanager` database owned by the `taskmanager` role. Set `DB_PASSWORD` to that role's password and `JWT_SECRET` to a random secret of at least 32 bytes. Run from the project root.

```sh
export DB_HOST=localhost DB_PORT=5432 DB_USER=taskmanager DB_NAME=taskmanager
export DB_SSLMODE=disable  # local development only
migrate -path database-migrations/migrations \
  -database "postgres://$DB_USER:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=$DB_SSLMODE" up
cd backend
go run .
```

The first two migrations create users and tokens. Migrations 3 through 6 add tasks, authorization tables, role assignments and unique constraints. Each has a matching down migration. A rollback that drops tables deletes their data.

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

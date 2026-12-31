# Taskify

Taskify is a task manager for a team. Members create, prioritize, edit and complete their own tasks. Administrators can also assign and delete tasks, browse accounts and deactivate users.

## Run the database and backend

Choose one setup. Both use PostgreSQL on port 5432 and the Go API on port 8080 by default.

- **With Compose**, follow the [Compose setup](#run-locally-with-compose). Compose starts PostgreSQL, creates the `taskmanager` role and database on first initialization, and applies migrations before starting Go.
- **Without containers**, follow [Install PostgreSQL and start Taskify](backend/README.md#start-locally). It covers macOS and Ubuntu, creating the database and login, connecting with `psql`, applying migrations, verifying tables and roles, and starting Go.

Check the API with `curl -i http://localhost:8080/healthz`. HTTP 200 means the API can reach PostgreSQL. To inspect the Compose database, run `docker compose exec postgres-db psql -U taskmanager -d taskmanager` and use the [verification queries](backend/README.md#verify-the-database).

## Run locally with Compose

Use Docker Compose v2. Create a private `.env` next to `docker-compose.yml` using either the sample or the generator below. Git ignores this file. Keep it private and share only [`.env.example`](.env.example).

### Sample private `.env`

For a new installation, run `openssl rand -hex 32` twice. Replace each placeholder with a different result. If you already have a database, reuse its password.

```dotenv
DB_PASSWORD=<database-password>
JWT_SECRET=<jwt-signing-secret>
WEB_PORT=8081
API_PORT=8080
POSTGRES_PORT=5432
POSTGRES_DATA=taskify-data
```

### Generate the file automatically

Run this from the project root to generate both secrets and use the default ports. It leaves an existing `.env` untouched.

```sh
if [ ! -e .env ]; then
  (umask 077
   echo "DB_PASSWORD=$(openssl rand -hex 32)"
   echo "JWT_SECRET=$(openssl rand -hex 32)"
   echo "POSTGRES_DATA=taskify-data") > .env
fi
```

### Start the services

For PostgreSQL, migrations and the Go API only, run the following.

```sh
docker compose up --build -d backend
docker compose ps -a
```

To include the React web app, start the full stack.

```sh
docker compose up --build -d
docker compose ps -a
```

Open [Taskify](http://localhost:8081) and create an account. The [Swagger UI](http://localhost:8081/swagger/index.html) and [Swagger JSON](http://localhost:8081/swagger/doc.json) are served alongside the app. The API is directly accessible at `http://localhost:8080/api/v1`. Check readiness with `curl -f http://localhost:8080/healthz`.

- Compose builds `localhost/taskify-backend:local` and `localhost/taskify-frontend:local` on this machine. The initial build downloads public base images and dependencies. No registry login or application image push is required.
- PostgreSQL 17 starts first. The migration container exits with code 0 on success. The API waits for this exit. Nginx waits for the API to reach PostgreSQL. Inspect problems with `docker compose logs database-migrations backend`.
- `docker compose down` stops the services and preserves data. Keep the original database password for existing data. To reuse the original PostgreSQL 17 bind mount, set `POSTGRES_DATA=./data` instead of switching to a new volume. Back up before upgrading. Migration 6 requires distinct usernames and refresh UUIDs.
- [.env.example](.env.example) lists the loopback port overrides and storage choices. Use a URL-safe database password. Changing `JWT_SECRET` invalidates outstanding JWTs. Keep secrets out of source control.
- For administrator access, follow [How to log in as an administrator](#how-to-log-in-as-an-administrator).

### Podman alternative

With a running Podman machine and the standalone Compose CLI on macOS, use the same `.env` and build the images locally.

```sh
export DOCKER_HOST="unix://$(podman machine inspect --format '{{.ConnectionInfo.PodmanSocket.Path}}')"
podman build -t localhost/taskify-backend:local backend
podman build -t localhost/taskify-frontend:local frontend
docker-compose up -d --no-build
```

## How to log in as an administrator

The migrations create the `admin` account. If you already know its password, skip to [Sign in through the frontend](#sign-in-through-the-frontend). Otherwise, follow these steps to set a password on your local installation. Creating an account through the registration page gives you the regular `user` role.

### 1. Choose a password

Run this in your terminal and enter your new password twice. Keep the password for the sign-in screen.

```sh
htpasswd -nBC 12 admin
```

The output starts with `admin:`. Copy everything **after** that prefix, including the first `$`. This is the bcrypt hash that goes into PostgreSQL.

### 2. Open the Taskify database

Use **Podman** with the default project name. If your container has a different name, find it with `podman ps`.

```sh
podman exec -it go-taskify-app-postgres-db-1 psql -U taskmanager -d taskmanager
```

Alternatively, use **Docker Compose** from the repository root.

```sh
docker compose exec postgres-db psql -U taskmanager -d taskmanager
```

### 3. Save the hash

At the `psql` prompt, run this line by itself. When prompted, paste the hash and press Enter. `admin_hash` is a temporary variable name.

```sql
\prompt 'Admin bcrypt hash: ' admin_hash
```

Then run this block to update only the seeded administrator.

```sql
UPDATE users
SET password = :'admin_hash', updated_at = now()
WHERE id = 'bd006d41-aded-4040-9934-2ba4e909ef9a'
  AND username = 'admin' AND deleted_at IS NULL;
\unset admin_hash
\q
```

Expect `UPDATE 1`. If you see `UPDATE 0`, check that you connected to the correct database and that the [migrations completed](backend/README.md#verify-the-database).

### Sign in through the frontend

1. Open [Taskify](http://localhost:8081) using the port configured by `WEB_PORT`. If another account is active, select **Sign out**.
2. Enter `admin` as the username and the password you typed into `htpasswd`. The hash and `DB_PASSWORD` are never needed on this screen.
3. Select **Sign in**. Confirm that the page heading is **Team tasks** and **People** appears in the navigation. No container restart is needed.

## Architecture and design decisions

| Area | Decision and rationale |
|---|---|
| Browser | React uses a shared session and relative API URLs. Nginx forwards `/api/` and `/swagger/` to Go with the original host and port so browser requests stay on one origin. Client routes fall back to `index.html`. |
| API | Gin binds request types and validates inputs. Middleware enforces access before handlers call services. Services own transactions and ownership constraints. GORM uses a shared PostgreSQL connection pool. |
| Data | Numbered up/down migrations define the schema. UUID foreign keys link tasks, users, tokens and grants. Account creation and default role assignment are atomic. The seeded admin is identified by UUID. |
| Credentials | Passwords use bcrypt at cost 12. Profiles select only public fields with parameterized UUID lookups. JSON responses exclude password hashes. |
| Tokens | Login returns separate one-hour HS256 JWTs. The server checks algorithm, type, issuer, subject, token ID and expiry. PostgreSQL persists the refresh token's `jti` UUID and expiration. Consuming the previous identifier and saving a replacement in one transaction prevents concurrent replay. |
| Browser session | Session storage survives reloads in a tab. The client refreshes within the final minute while visible or before a request. Concurrent requests share one refresh. Signing out clears the browser session. An issued JWT can remain valid until expiration. |
| Authorization | Access tokens include roles and grouped permissions. The server reloads grants for every protected request and denies missing or stale grants. Only admins can delete tasks. Ownership filters run in SQL before counting or paging. Account deactivation revokes refresh tokens and blocks access. |
| Deployment | Multi-stage builds keep compilers and development tools out of runtime images. The Go process runs as a non-root user. Compose binds to loopback for local use. Configure HTTPS and appropriate secret storage before exposing a deployment. |

See the [backend guide](backend/README.md) for native setup, curl examples and the permission matrix. The [frontend guide](frontend/README.md) covers local React development.

## Sorting and pagination

`GET /api/v1/tasks` lists visible tasks. `GET /api/v1/users/{user_id}/tasks` filters by owner. Both return a JSON array, including `[]` for empty pages. **The default response is limited to 20 tasks.** Clients that previously fetched everything should iterate through the pages.

```http
GET /api/v1/tasks?sort=priority&order=desc&page=2&page_size=10
Authorization: Bearer <access_token>
```

| Parameter | Default | Accepted values |
|---|---|---|
| `page` | 1 | Positive one-based integer |
| `page_size` | 20 | 1–100 |
| `sort` | `created_at` | `created_at`, `updated_at`, `title`, `due_date`, `priority`, `completed` |
| `order` | `desc` | `asc` or `desc` |

Responses include `X-Total-Count`, `X-Page` and `X-Page-Size`. The total covers only tasks visible to the caller. Sorting uses fixed SQL expressions, a UUID tie-breaker, case-insensitive titles, semantic priority order and null dates last. Invalid options return 400. Offset pagination allows jumping to any page. Concurrent edits can move rows between pages.

## Swagger and automated tests

Use Go 1.23+, Node 22, npm and Make. Install frontend dependencies with `cd frontend && npm ci` and return to the project root.

- **Swagger** is generated from Go handler annotations and models. Edit the source and run `make docs`. Include both generated files under [backend/docs](backend/docs) with API changes. `make check-docs` regenerates them and fails if they were stale. The Go suite checks registered API routes and security requirements against the served document. In Swagger, sign in and use **Authorize** with `Bearer <access_token>`.
- **Unit and integration tests** run with `make test`, including Go vet, the race detector and React tests. Set `TEST_DATABASE_DSN` to a dedicated test PostgreSQL database using the [keyword connection format](backend/README.md#tests) to include migration and API integration tests. Otherwise those tests skip.
- **Postman and Newman** use the [Taskify collection](postman/Taskify.postman_collection.json). Import it and run in order or run `make test-api` against a running test stack. Override `API_URL` for Make or `baseUrl` in Postman. The collection creates random credentials and checks permissions, rotation, sorting and task changes. Set the environment variable `adminPassword` in Postman or export `TASKIFY_ADMIN_PASSWORD` for Make to include admin checks.
- **Browser tests** run with `make test-browser` against the web service. Install Chromium with `cd frontend && npx playwright install chromium` or set `CHROME_CHANNEL=chrome` to use installed Chrome. Override `TASKIFY_URL` for a different web address. Setting `TASKIFY_ADMIN_PASSWORD` enables the admin workflow.

Use an isolated database for end-to-end checks. The member tests leave generated accounts and tasks. The full Newman run deletes its tasks and deactivates its generated member. Never use a production admin password for tests.

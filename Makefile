COMPOSE ?= docker compose
API_URL ?= http://localhost:8080/api/v1

.PHONY: up down docs check-docs test test-api test-browser
up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

docs:
	cd backend && go generate main.go

check-docs:
	@cd backend && before=$$(cksum docs/docs.go docs/swagger.json) && go generate main.go && \
	after=$$(cksum docs/docs.go docs/swagger.json) && \
	{ test "$$before" = "$$after" || { echo 'Swagger changed. Review the regenerated files.'; exit 1; }; }

test: check-docs
	cd backend && go vet ./... && go test -race -count=1 ./...
	cd frontend && CI=true npm test -- --watchAll=false --runInBand

test-api:
	@npx --yes newman@6.2.1 run postman/Taskify.postman_collection.json --env-var "baseUrl=$(API_URL)" $${TASKIFY_ADMIN_PASSWORD:+--env-var "adminPassword=$$TASKIFY_ADMIN_PASSWORD"}

test-browser:
	cd frontend && npm run test:e2e

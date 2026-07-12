.PHONY: bootstrap fmt lint test vet typecheck build check dev local production-like down clean clean-all logs status migrate migrate-up migrate-down seed token inspector inspector-cli-list inspector-cli-call test-integration verify-local

PNPM := npx --yes pnpm@11.11.0
PRODUCTION_LIKE_COMPOSE := docker compose -f compose.yaml -f infra/local/compose/production-like.yaml

bootstrap:
	@test -f .env || cp .env.example .env
	go mod download
	$(PNPM) install --frozen-lockfile
	$(PNPM) --dir infra/local/inspector install --frozen-lockfile --ignore-workspace

fmt:
	gofmt -w $$(find apps/router -name '*.go')
	$(PNPM) exec biome format --write apps

lint:
	$(PNPM) lint

test:
	go test ./...
	$(PNPM) test

vet:
	go vet ./...

typecheck:
	$(PNPM) typecheck

build:
	go build ./...
	$(PNPM) build

check: lint test vet typecheck build

dev:
	docker compose --profile dev up --build --detach --wait
	$(MAKE) seed
	@printf '%s\n' 'Admin UI:        http://localhost:8080/admin'
	@printf '%s\n' 'Mock MCP Router: http://localhost:8080/mock/mcp'
	@printf '%s\n' 'Keycloak:        http://keycloak.localhost:8180'
	@printf '%s\n' 'Health:          http://localhost:8080/healthz'
	@printf '%s\n' 'Readiness:       http://localhost:8080/readyz'

local: dev

production-like:
	$(PRODUCTION_LIKE_COMPOSE) --profile production-like up --pull never

down:
	docker compose --profile dev down

clean:
	docker compose --profile dev down --remove-orphans

clean-all:
	docker compose --profile dev down --volumes --remove-orphans

logs:
	docker compose --profile dev logs -f

status:
	docker compose --profile dev ps

migrate:
	./scripts/migrate.sh up

migrate-up: migrate

migrate-down:
	./scripts/migrate.sh down

seed:
	./scripts/seed.sh

token:
	USER="$(USER)" ./scripts/token.sh

inspector:
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; ./scripts/inspector.sh http://localhost:8080/mock/mcp --transport http --header "Authorization: Bearer $$TOKEN"

inspector-cli-list:
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; ./scripts/inspector.sh --cli http://localhost:8080/mock/mcp --transport http --header "Authorization: Bearer $$TOKEN" --method tools/list

inspector-cli-call:
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; ./scripts/inspector.sh --cli http://localhost:8080/mock/mcp --transport http --header "Authorization: Bearer $$TOKEN" --method tools/call --tool-name get_weather --tool-arg city=Seoul --tool-arg unit=celsius

test-integration:
	./scripts/test-integration.sh

verify-local:
	sh ./scripts/verify-local.sh

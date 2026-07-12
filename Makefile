.PHONY: bootstrap fmt lint test vet typecheck build check dev local production-like down clean logs migrate migrate-up migrate-down seed token inspector inspector-cli-list inspector-cli-call inspector-router-cli-list test-integration verify-local

PNPM := npx --yes pnpm@11.11.0
PRODUCTION_LIKE_COMPOSE := docker compose -f compose.yaml -f infra/local/compose/production-like.yaml

bootstrap:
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
	docker compose --profile dev up --build

local: dev

production-like:
	$(PRODUCTION_LIKE_COMPOSE) --profile production-like up --pull never

down:
	docker compose --profile dev down

clean:
	docker compose --profile dev down --volumes --remove-orphans

logs:
	docker compose --profile dev logs -f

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
	./scripts/inspector.sh http://localhost:3000/mcp --transport http

inspector-cli-list:
	./scripts/inspector.sh --cli http://localhost:3000/mcp --transport http --method tools/list

inspector-cli-call:
	./scripts/inspector.sh --cli http://localhost:3000/mcp --transport http --method tools/call --tool-name get_weather --tool-arg city=Seoul --tool-arg unit=celsius

# Requires Integration's /mcp/mock wiring; set MCP_ROUTER_INTEGRATION=1 deliberately.
inspector-router-cli-list:
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; MCP_ROUTER_INTEGRATION="$${MCP_ROUTER_INTEGRATION:-}" ./scripts/inspector-router.sh --cli http://localhost:8080/mcp/mock --transport http --header "Authorization: Bearer $$TOKEN" --method tools/list

test-integration:
	./scripts/test-integration.sh

verify-local:
	sh ./scripts/verify-local.sh

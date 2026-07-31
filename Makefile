.PHONY: bootstrap fmt lint test vet typecheck build check test-verifiers init-local-env dev local production-like down clean clean-all logs status migrate migrate-up migrate-down seed token inspector inspector-cli-list inspector-cli-call inspector-router-cli-list inspector-router-cli-call test-integration test-inspector verify-local test-local-contracts verify-deploy verify-release-workflow verify-argocd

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

check: lint test vet typecheck build test-verifiers

test-verifiers:
	sh ./scripts/test-verifier-interruption.sh
	sh ./scripts/test-ci-evidence.sh

init-local-env:
	./scripts/init-local-env.sh

dev: init-local-env
	docker compose --profile dev up --build

local: dev

production-like:
	$(PRODUCTION_LIKE_COMPOSE) --profile production-like up --pull never

down:
	./scripts/local-lifecycle.sh down

clean:
	./scripts/local-lifecycle.sh clean

clean-all:
	./scripts/local-lifecycle.sh clean-all

logs:
	docker compose --profile dev logs -f

status:
	./scripts/local-lifecycle.sh status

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
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; MCP_ROUTER_INTEGRATION=1 ./scripts/inspector-router.sh http://127.0.0.1:8080/mock/mcp --transport http --header "Authorization: Bearer $$TOKEN"

inspector-cli-list:
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; MCP_ROUTER_INTEGRATION=1 ./scripts/inspector-router.sh --cli http://127.0.0.1:8080/mock/mcp --transport http --header "Authorization: Bearer $$TOKEN" --method tools/list

inspector-cli-call:
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; MCP_ROUTER_INTEGRATION=1 ./scripts/inspector-router.sh --cli http://127.0.0.1:8080/mock/mcp --transport http --header "Authorization: Bearer $$TOKEN" --method tools/call --tool-name get_weather --tool-arg city=Seoul --tool-arg unit=celsius

# Requires Integration's /mock/mcp wiring; set MCP_ROUTER_INTEGRATION=1 deliberately.
inspector-router-cli-list:
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; MCP_ROUTER_INTEGRATION="$${MCP_ROUTER_INTEGRATION:-}" ./scripts/inspector-router.sh --cli http://127.0.0.1:8080/mock/mcp --transport http --header "Authorization: Bearer $$TOKEN" --method tools/list

inspector-router-cli-call:
	TOKEN="$$(USER=dev-user ./scripts/token.sh)"; MCP_ROUTER_INTEGRATION="$${MCP_ROUTER_INTEGRATION:-}" ./scripts/inspector-router.sh --cli http://127.0.0.1:8080/mock/mcp --transport http --header "Authorization: Bearer $$TOKEN" --method tools/call --tool-name get_weather --tool-arg city=Seoul --tool-arg unit=celsius

test-integration:
	./scripts/test-integration.sh

test-inspector:
	MCP_ROUTER_INSPECTOR_ACCEPTANCE=1 ./scripts/test-integration.sh

verify-local:
	sh ./scripts/verify-local.sh

test-local-contracts:
	./scripts/test-local-contracts.sh

verify-deploy:
	./deploy/kustomize/verify.sh

verify-release-workflow:
	./scripts/verify-release-workflow.sh --template

verify-argocd:
	./scripts/verify-argocd.sh

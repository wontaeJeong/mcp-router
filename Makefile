.PHONY: bootstrap fmt lint test vet typecheck build check local down clean migrate-up migrate-down

PNPM := npx --yes pnpm@11.11.0

bootstrap:
	go mod download
	$(PNPM) install --frozen-lockfile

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

local:
	docker compose up --build

down:
	docker compose down

clean:
	docker compose down --volumes --remove-orphans

migrate-up:
	docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U "$${POSTGRES_USER}" -d "$${POSTGRES_DB}" < apps/router/migrations/000001_initial.up.sql

migrate-down:
	docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U "$${POSTGRES_USER}" -d "$${POSTGRES_DB}" < apps/router/migrations/000001_initial.down.sql

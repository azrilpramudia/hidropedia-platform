.PHONY: dev down logs frontend backend db storage migrate-up migrate-down migrate-version seed admin-bootstrap fmt lint

dev:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

frontend:
	cd frontend && bun run dev

backend:
	cd backend && air -c .air.toml

db:
	docker compose up -d db

storage:
	docker compose up -d garage

migrate-up:
	docker compose run --rm migrate up

migrate-down:
	docker compose run --rm migrate down 1

migrate-version:
	docker compose run --rm migrate version

seed:
	docker compose exec -T db sh -c 'psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"' < backend/seeds/dev.sql

admin-bootstrap:
	docker compose exec backend go run ./cmd/admin-bootstrap -name "$(ADMIN_NAME)" -email "$(ADMIN_EMAIL)"

fmt:
	find backend -name '*.go' -exec gofmt -w {} +

lint:
	cd frontend && bun run lint
	cd backend && go vet ./...

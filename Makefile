.PHONY: dev down logs frontend backend db fmt lint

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

fmt:
	find backend -name '*.go' -exec gofmt -w {} +

lint:
	cd frontend && bun run lint
	cd backend && go vet ./...
